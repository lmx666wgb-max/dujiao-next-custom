import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useCartStore, type CartItem } from '../stores/cart'
import { useBuyNowStore } from '../stores/buyNow'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { guestOrderAPI, userOrderAPI, walletAPI, type CaptchaPayload } from '../api'
import { debounceAsync } from '../utils/debounce'
import { type PageAlert } from '../utils/alerts'
import { amountToCents, centsToAmount, parseInteger } from '../utils/money'
import { formatCurrencyParts } from '../utils/currency'
import { isFeatureFlagEnabled } from '../features/feature-flags/featureFlags'
import { buildSkuDisplayText, normalizeSkuId } from '../utils/sku'
import { refreshCartStockSnapshots, cartItemPurchaseLimit as itemPurchaseLimit, cartItemPurchaseMin as itemPurchaseMin } from '../utils/cartStock'
import { getImageUrl } from '../utils/image'
import { resolvePromotionLabel } from '../utils/promotionLabel'
import { getAffiliateCode, getAffiliateVisitorKey } from '../utils/affiliate'
import { saveGuestOrderAuth } from '../utils/guestOrderAuth'
import { resolveCheckoutPaymentRedirectURL } from '../utils/paymentResumePolicy'
import { calculateChannelFeeCents, resolveChannelFeeDisplay } from '../utils/paymentChannelFee'
import {
  isGuestPasswordRequired as resolveGuestPasswordRequired,
  isGuestPasswordValid,
  resolvePaymentBlock,
  validateGuestPassword,
} from '../features/guest-checkout/guestCheckoutPolicy'
import ImageCaptcha from '../components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from '../components/captcha/TurnstileCaptcha.vue'
import { useLocalized, useProductLabels } from './useProduct'
import { useEmailNotAllowedDialog } from './useEmailNotAllowedDialog'
import {
  getAllowedEmailDomainsFromConfig,
  isEmailDomainNotAllowedError,
  isUnsupportedEmailDomain,
} from '../utils/emailPolicy'

interface ManualFormField {
  key: string
  type: string
  required: boolean
  label?: Record<string, string>
  placeholder?: Record<string, string>
  regex?: string
  min?: number
  max?: number
  max_len?: number
  options: string[]
}

interface ManualFormProduct {
  itemKey: string
  productId: number
  title: any
  fields: ManualFormField[]
  skuCount: number
}

/**
 * 结算页共享逻辑（classic + vault 双模板共用）。
 * 完整保留原 views/Checkout.vue 的行为，仅抽离为 composable。
 */
export function useCheckout() {
  const router = useRouter()
  const route = useRoute()
  const cartStore = useCartStore()
  const buyNowStore = useBuyNowStore()
  const appStore = useAppStore()
  const userAuthStore = useUserAuthStore()
  const { t } = useI18n()
  const { openEmailNotAllowed } = useEmailNotAllowedDialog()

  const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
  const { resolveWholesalePriceAmount } = useProductLabels()

  const isBuyNowMode = computed(() => route.query.mode === 'buynow')
  const cartItems = computed<CartItem[]>(() => {
    if (isBuyNowMode.value) {
      return buyNowStore.item ? [buyNowStore.item] : []
    }
    return cartStore.items
  })
  const totalItems = computed(() => cartItems.value.reduce((sum, item) => sum + item.quantity, 0))
  const couponCode = ref('')
  const normalizedCouponCode = computed(() => couponCode.value.trim())
  const submitting = ref(false)
  const error = ref('')
  const preview = ref<any>(null)
  const previewLoading = ref(false)
  const previewError = ref('')
  const previewRequestId = ref(0)
  const couponRefreshing = ref(false)
  const syncingStock = ref(false)
  const orderPaymentChannels = ref<any[]>([])
  const orderPaymentChannelsRequestId = ref(0)

  // Payment state
  const selectedChannelId = ref<number | null>(null)
  const useBalance = ref(false)
  const walletLoading = ref(false)
  const walletBalance = ref('0')

  // Payment channels
  const paymentChannels = computed(() => {
    const list = userAuthStore.isAuthenticated
      ? orderPaymentChannels.value
      : appStore.config?.payment_channels
    if (!Array.isArray(list)) return []
    let filtered = list.filter((channel: any) => {
      const providerType = String(channel?.provider_type || '').toLowerCase()
      const channelType = String(channel?.channel_type || '').toLowerCase()
      if (providerType === 'epay') {
        return ['wechat', 'wxpay', 'alipay', 'qqpay'].includes(channelType)
      }
      return true
    })
    // 按购物车中商品允许的支付渠道交集过滤
    const items = cartItems.value
    if (items.length > 0) {
      let intersectionArr: number[] | null = null
      for (const item of items) {
        const ids = item.paymentChannelIds
        if (!Array.isArray(ids) || ids.length === 0) continue
        const idSet = new Set(ids.map(Number))
        if (intersectionArr === null) {
          intersectionArr = [...idSet]
        } else {
          intersectionArr = intersectionArr.filter((id) => idSet.has(id))
        }
      }
      if (intersectionArr !== null && intersectionArr.length > 0) {
        const allowedSet = new Set(intersectionArr)
        filtered = filtered.filter((ch: any) => allowedSet.has(Number(ch?.id)))
      } else if (intersectionArr !== null) {
        filtered = []
      }
    }
    return filtered.filter((ch: any) => !isChannelHiddenForAmount(ch))
  })

  const walletOnlyPayment = computed(() => !!appStore.config?.wallet_only_payment)
  // 分销白标店内后端会清零优惠券/促销/会员/批发等所有折扣（reseller 定价为固定加价），
  // 据此在结算页隐藏优惠券输入与恒为 0 的折扣预览行，避免买家填了无效优惠码。
  const isResellerTenant = computed(() => appStore.isResellerTenant)
  const showBalanceOption = computed(() => userAuthStore.isAuthenticated)
  const expectedWalletPaidCents = computed(() => {
    if (!showBalanceOption.value || !useBalance.value) return 0
    const balance = amountToCents(walletBalance.value)
    const total = amountToCents(previewTotal.value)
    if (balance === null || total === null) return 0
    return Math.min(balance, total)
  })
  const expectedOnlinePayCents = computed(() => {
    const total = amountToCents(previewTotal.value)
    if (total === null) return 0
    return Math.max(total - expectedWalletPaidCents.value, 0)
  })
  const expectedWalletPaidDisplay = computed(() => formatPrice(centsToAmount(expectedWalletPaidCents.value), previewCurrency.value))
  const expectedOnlinePayDisplay = computed(() => formatPrice(centsToAmount(expectedOnlinePayCents.value), previewCurrency.value))
  const requiresOnlineChannel = computed(() => {
    if (!userAuthStore.isAuthenticated) return true
    if (!useBalance.value) return true
    return expectedOnlinePayCents.value > 0
  })

  const paymentBlock = computed(() => resolvePaymentBlock({
    walletOnlyPayment: walletOnlyPayment.value,
    expectedOnlinePayCents: expectedOnlinePayCents.value,
    requiresOnlineChannel: requiresOnlineChannel.value,
    paymentChannelCount: paymentChannels.value.length,
  }))

  const paymentBlocked = computed(() => paymentBlock.value !== null)

  const paymentBlockedReason = computed(() => {
    return paymentBlock.value === 'walletInsufficient'
      ? t('payment.walletInsufficientHint')
      : t('checkout.noPaymentChannelsHint')
  })

  const selectedPaymentChannel = computed(() => {
    if (!selectedChannelId.value) return null
    return paymentChannels.value.find((item: any) => Number(item?.id) === Number(selectedChannelId.value)) || null
  })

  // 仅当已选在线渠道时预估手续费；未选择或免手续费渠道均返回 0。
  const estimatedPaymentFeeCents = computed(() => {
    if (!requiresOnlineChannel.value || !selectedPaymentChannel.value) return 0
    return calculateChannelFeeCents(selectedPaymentChannel.value, expectedOnlinePayCents.value)
  })

  const hasEstimatedPaymentFee = computed(() => estimatedPaymentFeeCents.value > 0)

  const estimatedPaymentFeeAmountDisplay = computed(() => {
    if (!hasEstimatedPaymentFee.value) return ''
    return `+${formatPrice(centsToAmount(estimatedPaymentFeeCents.value), previewCurrency.value)}`
  })

  const estimatedPaymentFeeLabel = computed(() => {
    if (!hasEstimatedPaymentFee.value || !selectedPaymentChannel.value) return ''
    const channel = selectedPaymentChannel.value
    const fee = resolveChannelFeeDisplay(channel)
    const rateText = fee.rate ? `${fee.rate}%` : ''
    const fixedText = fee.fixed ? formatPrice(fee.fixed, previewCurrency.value) : ''
    let detail = ''
    if (rateText && fixedText) {
      detail = t('checkout.previewFeeCombined', { rate: rateText, amount: fixedText })
    } else if (rateText) {
      detail = rateText
    } else if (fixedText) {
      detail = t('checkout.previewFeeFixed', { amount: fixedText })
    }
    if (!detail) return ''
    return t('checkout.previewFeeLabel', {
      channel: String(channel?.name || ''),
      detail,
    })
  })

  const previewEstimatedTotal = computed(() => {
    if (!hasEstimatedPaymentFee.value) return previewTotal.value
    const totalCents = amountToCents(previewTotal.value)
    if (totalCents === null) return previewTotal.value
    return centsToAmount(totalCents + estimatedPaymentFeeCents.value)
  })

  const previewEstimatedTotalParts = computed(() => formatCurrencyParts(
    previewEstimatedTotal.value,
    previewCurrency.value,
    appStore.locale,
    isFeatureFlagEnabled(appStore.config, 'currency_format'),
  ))

  const expectedOnlinePayWithFeeDisplay = computed(() => {
    const onlineCents = expectedOnlinePayCents.value + estimatedPaymentFeeCents.value
    return formatPrice(centsToAmount(onlineCents), previewCurrency.value)
  })

  const channelLimitMeta = (channel?: any) => {
    const minCents = amountToCents(String(channel?.min_amount ?? ''))
    const maxCents = amountToCents(String(channel?.max_amount ?? ''))
    return {
      minCents,
      maxCents,
      hasMin: minCents !== null && minCents > 0,
      hasMax: maxCents !== null && maxCents > 0,
      hideAmountOutRange: Boolean(channel?.hide_amount_out_range),
    }
  }

  const isChannelHiddenForAmount = (channel?: any) => {
    if (!channel?.hide_amount_out_range) return false
    if (!requiresOnlineChannel.value) return false
    const targetAmount = expectedOnlinePayCents.value
    if (targetAmount <= 0) return false
    const meta = channelLimitMeta(channel)
    const lessThanMin = meta.hasMin && meta.minCents !== null && targetAmount < meta.minCents
    const greaterThanMax = meta.hasMax && meta.maxCents !== null && targetAmount > meta.maxCents
    return lessThanMin || greaterThanMax
  }

  const isChannelDisabledForAmount = (channel?: any) => {
    if (!requiresOnlineChannel.value) return false
    const targetAmount = expectedOnlinePayCents.value
    if (targetAmount <= 0) return false

    const meta = channelLimitMeta(channel)
    if (!meta.hasMin && !meta.hasMax) return false

    const lessThanMin = meta.hasMin && meta.minCents !== null && targetAmount < meta.minCents
    const greaterThanMax = meta.hasMax && meta.maxCents !== null && targetAmount > meta.maxCents
    if (!lessThanMin && !greaterThanMax) return false

    // 仅在“超出区间隐藏”未开启时，展示但置灰。
    return !meta.hideAmountOutRange
  }

  const channelAmountLimitHint = (channel?: any) => {
    const meta = channelLimitMeta(channel)
    if (meta.hasMin && meta.hasMax && meta.minCents !== null && meta.maxCents !== null) {
      return t('checkout.channelAmountLimitHint', {
        min: formatPrice(centsToAmount(meta.minCents), previewCurrency.value),
        max: formatPrice(centsToAmount(meta.maxCents), previewCurrency.value),
      })
    }
    if (meta.hasMin && meta.minCents !== null) {
      return t('checkout.channelAmountMinHint', {
        min: formatPrice(centsToAmount(meta.minCents), previewCurrency.value),
      })
    }
    if (meta.hasMax && meta.maxCents !== null) {
      return t('checkout.channelAmountMaxHint', {
        max: formatPrice(centsToAmount(meta.maxCents), previewCurrency.value),
      })
    }
    return ''
  }

  const handleSelectChannel = (channel?: any) => {
    if (!channel || isChannelDisabledForAmount(channel)) return
    selectedChannelId.value = Number(channel.id) || null
  }

  const selectedChannelAmountHint = computed(() => {
    const channel = paymentChannels.value.find((item: any) => Number(item?.id) === Number(selectedChannelId.value))
    if (!channel) return ''
    if (!isChannelDisabledForAmount(channel)) return ''
    return channelAmountLimitHint(channel)
  })

  const totalAmount = computed(() => {
    const totalCents = cartItems.value.reduce((sum, item) => {
      const amountCents = amountToCents(item.priceAmount)
      const qty = parseInteger(item.quantity)
      if (amountCents === null || qty === null) return sum
      return sum + amountCents * qty
    }, 0)
    return centsToAmount(totalCents)
  })

  const totalCurrency = computed(() => siteCurrency.value || 'CNY')

  const previewCurrency = computed(() => preview.value?.currency || totalCurrency.value)
  const previewOriginal = computed(() => preview.value?.original_amount ?? totalAmount.value)
  const previewCoupon = computed(() => preview.value?.discount_amount ?? '0')
  const previewPromotion = computed(() => preview.value?.promotion_discount_amount ?? '0')
  const previewWholesale = computed(() => preview.value?.wholesale_discount_amount ?? '0')
  const previewMemberDiscount = computed(() => preview.value?.member_discount_amount ?? '0')
  const previewTotal = computed(() => preview.value?.total_amount ?? totalAmount.value)
  const previewTotalParts = computed(() => formatCurrencyParts(previewTotal.value, previewCurrency.value, appStore.locale, isFeatureFlagEnabled(appStore.config, 'currency_format')))
  // 作者原版结算页仍读取字符串币种；保留别名，避免还原 views 后断链。
  const checkoutItemCurrency = computed(() => previewCurrency.value)
  const checkoutItemCurrencyParts = computed(() => {
    const parts = formatCurrencyParts('0', previewCurrency.value, appStore.locale, isFeatureFlagEnabled(appStore.config, 'currency_format'))
    return { prefix: parts.prefix, suffix: parts.suffix }
  })

  const previewItemsByKey = computed(() => {
    const map = new Map<string, any>()
    const items = Array.isArray(preview.value?.items) ? preview.value.items : []
    for (const item of items) {
      map.set(`${item.product_id}:${normalizeSkuId(item.sku_id)}`, item)
    }
    return map
  })

  const couponStackBlocked = computed(() => Boolean(preview.value?.coupon_stack_blocked))

  const activityLimitRows = computed(() => {
    if (isOriginalPriceMode.value) return []
    const list = Array.isArray(preview.value?.activity_limits) ? preview.value.activity_limits : []
    const seen = new Set<string>()
    const rows: Array<{ key: string; name: string; text: string; danger: boolean }> = []
    for (const raw of list) {
      const promotionId = Number(raw?.promotion_id || 0)
      const period = String(raw?.period || '')
      const key = `${promotionId}:${period}`
      if (seen.has(key)) continue
      seen.add(key)
      const name = String(raw?.name || '活动')
      const limit = Number(raw?.limit || 0)
      const used = Number(raw?.used || 0)
      const remaining = Math.max(0, Number(raw?.remaining ?? Math.max(0, limit - used)))
      let text = ''
      if (period === 'per_order') text = `每单限购 ${limit} 件`
      else if (period === 'daily') text = `今日已享 ${used}/${limit} 件，还可 ${remaining} 件`
      else if (period === 'total_per_user') text = `累计已享 ${used}/${limit} 件，还可 ${remaining} 件`
      else if (period === 'total') text = `活动名额剩余 ${remaining}/${limit} 件`
      else if (limit > 0) text = `已用 ${used}/${limit}，还可 ${remaining}`
      if (!text) continue
      rows.push({ key, name, text, danger: remaining <= 0 && period !== 'per_order' })
    }
    return rows
  })

  const isActivityQuotaError = (err: any) => {
    const code = String(err?.errorCode || '')
    return code === 'error.activity_limit_exceeded' || code === 'error.activity_sold_out'
  }

  const extractActivityQuotaNotice = (err: any) => {
    const raw = err?.errorData && typeof err.errorData === 'object' ? err.errorData : {}
    const code = String(err?.errorCode || '')
    return {
      kind: (code === 'error.activity_sold_out' ? 'sold_out' : 'limit') as 'limit' | 'sold_out',
      promotionId: Number((raw as any).promotion_id || 0),
      name: String((raw as any).name || '活动'),
      period: String((raw as any).period || ''),
      limit: Number((raw as any).limit || 0),
      used: Number((raw as any).used || 0),
      remaining: Math.max(0, Number((raw as any).remaining || 0)),
      productId: Number((raw as any).product_id || 0),
      skuId: Number((raw as any).sku_id || 0),
    }
  }

  const activityQuotaTitle = computed(() => {
    if (!activityQuotaNotice.value) return ''
    return activityQuotaNotice.value.kind === 'sold_out' ? '活动名额已抢完' : '超出活动限购'
  })

  const activityQuotaDescription = computed(() => {
    const notice = activityQuotaNotice.value
    if (!notice) return ''
    const limit = notice.limit
    const used = notice.used
    const remaining = notice.remaining
    let rule = ''
    if (notice.period === 'per_order') rule = `每单限购 ${limit} 件`
    else if (notice.period === 'daily') rule = `每日限购 ${limit} 件，今日已用 ${used} 件`
    else if (notice.period === 'total_per_user') rule = `每人累计限购 ${limit} 件，已用 ${used} 件`
    else if (notice.period === 'total') rule = `活动总名额 ${limit} 件，已使用 ${used} 件`
    if (notice.kind === 'sold_out') {
      return `活动「${notice.name}」名额已抢完，当前商品暂不能按活动价购买。`
    }
    const tail = remaining > 0 ? `当前最多还可按活动价购买 ${remaining} 件。` : '当前已达活动限购上限。'
    return `活动「${notice.name}」${rule ? `：${rule}。` : '。'}${tail}`
  })

  const cartProductQuantities = computed(() => {
    const map = new Map<number, number>()
    for (const item of cartItems.value) {
      const productId = Number(item.productId || 0)
      const qty = parseInteger(item.quantity)
      if (!Number.isFinite(productId) || productId <= 0 || qty === null || qty <= 0) continue
      map.set(productId, (map.get(productId) || 0) + qty)
    }
    return map
  })

  const hasPositiveAmount = (amount: any) => {
    const cents = amountToCents(amount)
    return cents !== null && cents > 0
  }

  const formatDiscountPrice = (amount: any, currency?: any) => {
    return hasPositiveAmount(amount) ? `-${formatPrice(amount, currency)}` : formatPrice(amount, currency)
  }

  // 有推广归因时不允许游客下单，默认进入会员登录流程；无归因保留游客购买。
  const checkoutMode = ref<'guest' | 'member'>(getAffiliateCode() ? 'member' : 'guest')
  const guestPriceMode = ref<'standard' | 'original'>('standard')
  const isOriginalPriceMode = computed(() => guestPriceMode.value === 'original')
  const activityQuotaNotice = ref<{
    kind: 'limit' | 'sold_out'
    promotionId: number
    name: string
    period: string
    limit: number
    used: number
    remaining: number
    productId: number
    skuId: number
  } | null>(null)
  const showActivityQuotaModal = ref(false)
  const showDiscountLoginModal = ref(false)
  const guestEmail = ref('')
  const guestPassword = ref('')
  const guestPasswordRequired = computed(() => resolveGuestPasswordRequired(appStore.config))
  const guestPasswordValid = computed(() => isGuestPasswordValid(guestPassword.value, guestPasswordRequired.value))
  const guestCaptchaPayload = ref<CaptchaPayload>({})
  const guestTurnstileToken = ref('')
  const guestImageCaptchaRef = ref<InstanceType<typeof ImageCaptcha> | null>(null)
  const guestTurnstileRef = ref<InstanceType<typeof TurnstileCaptcha> | null>(null)

  const manualFieldTypes = new Set(['text', 'textarea', 'phone', 'email', 'number', 'select', 'radio', 'checkbox'])
  const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  const phonePattern = /^\+?[0-9\-()\s]{6,20}$/
  const findLastUnescapedSlash = (value: string) => {
    for (let index = value.length - 1; index > 0; index -= 1) {
      if (value[index] !== '/') {
        continue
      }
      let backslashes = 0
      for (let cursor = index - 1; cursor >= 0 && value[cursor] === '\\'; cursor -= 1) {
        backslashes += 1
      }
      if (backslashes % 2 === 0) {
        return index
      }
    }
    return -1
  }

  const compileManualRegex = (rawRegex?: string) => {
    const text = String(rawRegex || '').trim()
    if (!text) {
      return null
    }

    if (text.startsWith('/')) {
      const lastSlashIndex = findLastUnescapedSlash(text)
      if (lastSlashIndex > 0) {
        const pattern = text.slice(1, lastSlashIndex)
        const flags = text.slice(lastSlashIndex + 1)
        if (/^[gimsuy]*$/.test(flags)) {
          try {
            return new RegExp(pattern, flags)
          } catch {
            return null
          }
        }
      }
    }

    try {
      return new RegExp(text)
    } catch {
      return null
    }
  }

  const manualFormData = ref<Record<string, Record<string, any>>>({})
  const submitAttempted = ref(false)

  const normalizeManualFormSchema = (rawSchema: any): ManualFormField[] => {
    const rawFields = Array.isArray(rawSchema?.fields) ? rawSchema.fields : []
    return rawFields
      .map((rawField: any) => {
        const key = String(rawField?.key || '').trim()
        const type = String(rawField?.type || '').trim()
        if (!key || !manualFieldTypes.has(type)) {
          return null
        }
        const options = Array.isArray(rawField?.options)
          ? rawField.options.map((item: any) => String(item || '').trim()).filter(Boolean)
          : []
        const minValue = Number(rawField?.min)
        const maxValue = Number(rawField?.max)
        const maxLenValue = Number(rawField?.max_len)
        return {
          key,
          type,
          required: Boolean(rawField?.required),
          label: rawField?.label || undefined,
          placeholder: rawField?.placeholder || undefined,
          regex: String(rawField?.regex || '').trim() || undefined,
          min: Number.isFinite(minValue) ? minValue : undefined,
          max: Number.isFinite(maxValue) ? maxValue : undefined,
          max_len: Number.isFinite(maxLenValue) ? maxLenValue : undefined,
          options: Array.from(new Set(options)),
        } as ManualFormField
      })
      .filter(Boolean) as ManualFormField[]
  }

  const manualFormProducts = computed<ManualFormProduct[]>(() => {
    const grouped = new Map<number, ManualFormProduct>()
    cartItems.value.forEach((item) => {
      // 按 schema 而非发货类型判断：对接商品对外展示为 auto 时也可能需要发货资料
      const fields = normalizeManualFormSchema(item.manualFormSchema)
      if (fields.length === 0) {
        return
      }
      const productId = Number(item.productId)
      if (!Number.isFinite(productId) || productId <= 0) {
        return
      }
      const normalizedProductId = Math.trunc(productId)
      const existing = grouped.get(normalizedProductId)
      if (existing) {
        existing.skuCount += 1
        return
      }
      grouped.set(normalizedProductId, {
        itemKey: String(normalizedProductId),
        productId: normalizedProductId,
        title: item.title,
        fields,
        skuCount: 1,
      })
    })
    return Array.from(grouped.values())
  })

  watch(manualFormProducts, (products) => {
    const nextData: Record<string, Record<string, any>> = {}
    products.forEach((product) => {
      const key = product.itemKey
      const current = manualFormData.value[key] || {}
      const formValues: Record<string, any> = {}
      product.fields.forEach((field) => {
        const currentValue = current[field.key]
        if (field.type === 'checkbox') {
          formValues[field.key] = Array.isArray(currentValue)
            ? currentValue.map((item: any) => String(item)).filter(Boolean)
            : []
        } else {
          formValues[field.key] = currentValue == null ? '' : String(currentValue)
        }
      })
      nextData[key] = formValues
    })
    manualFormData.value = nextData
  }, { immediate: true, deep: true })

  const resolveLocalizedText = (jsonData?: Record<string, string>, fallback = '') => {
    if (!jsonData) return fallback
    const locale = appStore.locale
    return jsonData[locale] || jsonData['zh-CN'] || jsonData['en-US'] || fallback
  }

  const getManualFieldLabel = (field: ManualFormField) => {
    const resolved = resolveLocalizedText(field.label, '')
    if (field.type === 'phone' && (!resolved || resolved === field.key || /^shouji$/i.test(resolved))) {
      return t('checkout.phoneLabel')
    }
    return resolved || field.key
  }

  const getManualFieldPlaceholder = (field: ManualFormField) => {
    const resolved = resolveLocalizedText(field.placeholder, '')
    if (field.type === 'phone' && (!resolved || resolved === field.key || /^shouji$/i.test(resolved))) {
      return t('checkout.phonePlaceholder')
    }
    return resolved
  }

  const manualFieldErrorKey = (itemKey: string, fieldKey: string) => `${itemKey}:${fieldKey}`

  const manualFormValidation = computed(() => {
    const errors: Record<string, string> = {}
    let firstError = ''

    const setError = (itemKey: string, field: ManualFormField, message: string) => {
      const errorKey = manualFieldErrorKey(itemKey, field.key)
      if (!errors[errorKey]) {
        errors[errorKey] = message
        if (!firstError) {
          firstError = message
        }
      }
    }

    manualFormProducts.value.forEach((product) => {
      const values = manualFormData.value[product.itemKey] || {}
      product.fields.forEach((field) => {
        const fieldLabel = getManualFieldLabel(field)
        const rawValue = values[field.key]
        if (field.type === 'checkbox') {
          const list = Array.isArray(rawValue)
            ? rawValue.map((item: any) => String(item).trim()).filter(Boolean)
            : []
          if (field.required && list.length === 0) {
            setError(product.itemKey, field, t('checkout.manualFormFieldRequired', { name: fieldLabel }))
            return
          }
          if (list.length > 0 && field.options.length > 0 && list.some((item) => !field.options.includes(item))) {
            setError(product.itemKey, field, t('checkout.manualFormFieldOptionInvalid', { name: fieldLabel }))
          }
          return
        }

        const text = rawValue == null ? '' : String(rawValue).trim()
        if (field.required && !text) {
          setError(product.itemKey, field, t('checkout.manualFormFieldRequired', { name: fieldLabel }))
          return
        }
        if (!text) {
          return
        }

        if ((field.type === 'text' || field.type === 'textarea' || field.type === 'phone' || field.type === 'email') && field.max_len && text.length > field.max_len) {
          setError(product.itemKey, field, t('checkout.manualFormFieldMaxLength', { name: fieldLabel, max: field.max_len }))
          return
        }
        if ((field.type === 'phone' && !phonePattern.test(text)) || (field.type === 'email' && !emailPattern.test(text))) {
          setError(product.itemKey, field, t('checkout.manualFormFieldInvalid', { name: fieldLabel }))
          return
        }
        if (field.type === 'number') {
          const numberValue = Number(text)
          if (!Number.isFinite(numberValue)) {
            setError(product.itemKey, field, t('checkout.manualFormFieldNumberInvalid', { name: fieldLabel }))
            return
          }
          if ((field.min !== undefined && numberValue < field.min) || (field.max !== undefined && numberValue > field.max)) {
            setError(product.itemKey, field, t('checkout.manualFormFieldNumberRange', { name: fieldLabel }))
            return
          }
        }
        if ((field.type === 'select' || field.type === 'radio') && field.options.length > 0 && !field.options.includes(text)) {
          setError(product.itemKey, field, t('checkout.manualFormFieldOptionInvalid', { name: fieldLabel }))
          return
        }
        if (field.regex) {
          const regex = compileManualRegex(field.regex)
          if (!regex || !regex.test(text)) {
            setError(product.itemKey, field, t('checkout.manualFormFieldInvalid', { name: fieldLabel }))
          }
        }
      })
    })

    return {
      valid: Object.keys(errors).length === 0,
      errors,
      firstError,
    }
  })

  const manualFieldError = (itemKey: string, fieldKey: string) => {
    return manualFormValidation.value.errors[manualFieldErrorKey(itemKey, fieldKey)] || ''
  }

  const buildManualFormDataPayload = () => {
    const payload: Record<string, any> = {}
    manualFormProducts.value.forEach((product) => {
      const values = manualFormData.value[product.itemKey] || {}
      const row: Record<string, any> = {}
      product.fields.forEach((field) => {
        const rawValue = values[field.key]
        if (field.type === 'checkbox') {
          const list = Array.isArray(rawValue)
            ? rawValue.map((item: any) => String(item).trim()).filter(Boolean)
            : []
          if (list.length > 0) {
            row[field.key] = list
          }
          return
        }
        const text = rawValue == null ? '' : String(rawValue).trim()
        if (text) {
          row[field.key] = text
        }
      })
      payload[product.itemKey] = row
    })
    return payload
  }

  const manualFormFingerprint = computed(() => JSON.stringify(manualFormData.value))

  const isGuestCheckout = computed(() => !userAuthStore.isAuthenticated && checkoutMode.value === 'guest')
  const guestEmailValid = computed(() => {
    if (!isGuestCheckout.value) return true
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(guestEmail.value.trim())
  })

  const captchaConfig = computed(() => appStore.config?.captcha || null)
  const captchaProvider = computed(() => String(captchaConfig.value?.provider || 'none'))
  const guestCaptchaEnabled = computed(() => {
    if (!isGuestCheckout.value) return false
    return !!captchaConfig.value?.scenes?.guest_create_order && captchaProvider.value !== 'none'
  })
  const guestTurnstileSiteKey = computed(() => String(captchaConfig.value?.turnstile?.site_key || ''))

  const getGuestCaptchaPayload = (): CaptchaPayload | undefined => {
    if (!guestCaptchaEnabled.value) return undefined
    if (captchaProvider.value === 'image') {
      return {
        captcha_id: guestCaptchaPayload.value.captcha_id || '',
        captcha_code: guestCaptchaPayload.value.captcha_code || '',
      }
    }
    if (captchaProvider.value === 'turnstile') {
      return {
        turnstile_token: guestTurnstileToken.value,
      }
    }
    return undefined
  }

  const handleGuestCaptchaConfigStale = async () => {
    await appStore.loadConfig(true)
    guestCaptchaPayload.value = {}
    guestTurnstileToken.value = ''
  }

  const canSubmit = computed(() => {
    if (syncingStock.value) return false
    if (submitting.value) return false
    if (cartItems.value.length === 0) return false
    if (!manualFormValidation.value.valid) return false
    if (cartItems.value.some((item) => itemStockExceeded(item))) return false
    if (cartItems.value.some((item) => itemMinNotMet(item))) return false
    if (walletOnlyPayment.value && expectedOnlinePayCents.value > 0) return false
    if (!walletOnlyPayment.value && requiresOnlineChannel.value && !selectedChannelId.value) return false
    if (requiresOnlineChannel.value && selectedChannelAmountHint.value) return false
    if (userAuthStore.isAuthenticated) return true
    if (checkoutMode.value !== 'guest') return false
    if (!guestEmail.value.trim() || !guestEmailValid.value) return false
    if (guestPasswordRequired.value && (!guestPassword.value.trim() || !guestPasswordValid.value)) return false
    if (!guestCaptchaEnabled.value) return true
    if (captchaProvider.value === 'image') {
      return Boolean(guestCaptchaPayload.value.captcha_id && guestCaptchaPayload.value.captcha_code)
    }
    if (captchaProvider.value === 'turnstile') {
      return Boolean(guestTurnstileToken.value)
    }
    return false
  })

  const submitBlockedReason = computed(() => {
    if (syncingStock.value) return t('checkout.stockSyncing')
    if (cartItems.value.length === 0) return t('checkout.errors.emptyCart')
    if (!manualFormValidation.value.valid) {
      return manualFormValidation.value.firstError || t('checkout.errors.manualFormInvalid')
    }
    const stockBlockedItem = cartItems.value.find((item) => itemStockExceeded(item))
    if (stockBlockedItem) {
      return itemStockHint(stockBlockedItem) || t('cart.stockOut')
    }
    const minBlockedItem = cartItems.value.find((item) => itemMinNotMet(item))
    if (minBlockedItem) {
      return t('cart.minPurchaseNotMet', { count: itemPurchaseMin(minBlockedItem) })
    }
    if (walletOnlyPayment.value && expectedOnlinePayCents.value > 0) return t('payment.walletInsufficientHint')
    if (paymentBlocked.value) return paymentBlockedReason.value
    if (!walletOnlyPayment.value && requiresOnlineChannel.value && !selectedChannelId.value) return t('checkout.errors.selectPayment')
    if (requiresOnlineChannel.value && selectedChannelAmountHint.value) return selectedChannelAmountHint.value
    if (userAuthStore.isAuthenticated) return ''
    if (checkoutMode.value !== 'guest') return t('checkout.errors.loginOrGuest')
    if (!guestEmail.value.trim()) return guestPasswordRequired.value ? t('checkout.errors.missingGuest') : t('checkout.errors.missingGuestEmail')
    if (!guestEmailValid.value) return t('error.email_invalid')
    const guestPasswordIssue = validateGuestPassword(guestPassword.value, guestPasswordRequired.value)
    if (guestPasswordIssue === 'missing') return t('checkout.errors.missingGuest')
    if (guestPasswordIssue === 'tooShort') return t('checkout.errors.guestPasswordTooShort')
    if (guestCaptchaEnabled.value) {
      if (captchaProvider.value === 'image' && (!guestCaptchaPayload.value.captcha_id || !guestCaptchaPayload.value.captcha_code)) {
        return t('auth.common.captchaRequired')
      }
      if (captchaProvider.value === 'turnstile' && !guestTurnstileToken.value) {
        return t('auth.common.captchaRequired')
      }
    }
    return ''
  })

  const previewStatusText = computed(() => couponRefreshing.value
    ? t('checkout.couponRefreshing')
    : t('checkout.previewLoading'))

  const checkoutAlert = computed<PageAlert | null>(() => {
    if (error.value) {
      return { level: 'error' as const, message: error.value }
    }
    if (previewError.value) {
      return { level: 'error' as const, message: previewError.value }
    }
    if (!canSubmit.value && submitBlockedReason.value) {
      if (paymentBlocked.value && submitBlockedReason.value === paymentBlockedReason.value) return null
      return { level: 'warning' as const, message: submitBlockedReason.value }
    }
    return null
  })

  const buildItemsPayload = () => cartItems.value.map(item => ({
    product_id: item.productId,
    sku_id: normalizeSkuId(item.skuId) || undefined,
    quantity: item.quantity,
    fulfillment_type: item.fulfillmentType || undefined,
  }))

  const buildOrderPayload = () => ({
    coupon_code: guestPriceMode.value === 'original' ? undefined : (normalizedCouponCode.value || undefined),
    price_mode: guestPriceMode.value === 'original' ? 'original' : undefined,
    affiliate_code: getAffiliateCode() || undefined,
    affiliate_visitor_key: getAffiliateVisitorKey() || undefined,
    items: buildItemsPayload(),
    manual_form_data: buildManualFormDataPayload(),
  })

  const loadOrderPaymentChannels = async () => {
    if (!userAuthStore.isAuthenticated) {
      orderPaymentChannels.value = []
      return
    }
    if (!requiresOnlineChannel.value) {
      orderPaymentChannels.value = []
      return
    }
    if (cartItems.value.length === 0 || !preview.value) {
      orderPaymentChannels.value = []
      return
    }
    const requestId = ++orderPaymentChannelsRequestId.value
    try {
      const response = await userOrderAPI.getPaymentChannels({
        amount: centsToAmount(expectedOnlinePayCents.value),
        items: buildItemsPayload(),
      })
      if (requestId !== orderPaymentChannelsRequestId.value) return
      const channels = response.data.data
      orderPaymentChannels.value = Array.isArray(channels) ? channels : []
    } catch {
      if (requestId !== orderPaymentChannelsRequestId.value) return
      const fallback = preview.value?.payment_channels
      orderPaymentChannels.value = Array.isArray(fallback) ? fallback : []
    }
  }

  const debouncedLoadOrderPaymentChannels = debounceAsync(loadOrderPaymentChannels, 250)

  const syncCartStockSnapshots = async () => {
    if (isBuyNowMode.value) return
    if (syncingStock.value) return
    syncingStock.value = true
    try {
      await refreshCartStockSnapshots(cartStore)
    } finally {
      syncingStock.value = false
    }
  }

  const loadPreview = async () => {
    if (syncingStock.value) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }
    if (cartItems.value.length === 0) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }
    if (isGuestCheckout.value && (!guestEmail.value.trim() || !guestEmailValid.value || (guestPasswordRequired.value && !guestPassword.value.trim()))) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }
    if (isGuestCheckout.value && isUnsupportedEmailDomain(guestEmail.value.trim(), getAllowedEmailDomainsFromConfig(appStore.config))) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }

    if (cartItems.value.some((item) => itemStockExceeded(item))) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }
    if (cartItems.value.some((item) => itemMinNotMet(item))) {
      preview.value = null
      orderPaymentChannels.value = []
      previewError.value = ''
      couponRefreshing.value = false
      return
    }

    const requestId = ++previewRequestId.value
    previewLoading.value = true
    previewError.value = ''

    try {
      const payload: any = buildOrderPayload()

      let response
      if (userAuthStore.isAuthenticated) {
        response = await userOrderAPI.preview(payload)
      } else {
        response = await guestOrderAPI.preview({
          ...payload,
          email: guestEmail.value.trim(),
          order_password: guestPassword.value,
        })
      }

      if (requestId !== previewRequestId.value) return
      preview.value = response.data.data
      activityQuotaNotice.value = null
      showActivityQuotaModal.value = false
      if (userAuthStore.isAuthenticated) {
        debouncedLoadOrderPaymentChannels()
      } else {
        orderPaymentChannels.value = []
      }
    } catch (err: any) {
      if (requestId !== previewRequestId.value) return
      preview.value = null
      orderPaymentChannels.value = []
      if (isEmailDomainNotAllowedError(err)) {
        previewError.value = ''
        openEmailNotAllowed({ email: resolveDomainErrorEmail() })
      } else if (isActivityQuotaError(err)) {
        previewError.value = err.message || t('checkout.previewFailed')
        activityQuotaNotice.value = extractActivityQuotaNotice(err)
        showActivityQuotaModal.value = userAuthStore.isAuthenticated
      } else {
        previewError.value = err.message || t('checkout.previewFailed')
      }
    } finally {
      if (requestId === previewRequestId.value) {
        previewLoading.value = false
        couponRefreshing.value = false
      }
    }
  }

  const debouncedLoadPreview = debounceAsync(loadPreview, 300)

  const loadPreviewNow = async () => {
    debouncedLoadPreview.cancel()
    debouncedLoadOrderPaymentChannels.cancel()
    await loadPreview()
  }

  const clearSourceStore = () => {
    if (isBuyNowMode.value) {
      buyNowStore.clear()
    } else {
      cartStore.clear()
    }
  }

  const findUnsupportedManualFormEmail = (): string => {
    const allowedDomains = getAllowedEmailDomainsFromConfig(appStore.config)
    for (const product of manualFormProducts.value) {
      for (const field of product.fields) {
        if (field.type !== 'email') continue
        const raw = manualFormData.value?.[product.itemKey]?.[field.key]
        const value = String(raw ?? '').trim()
        if (!value || !emailPattern.test(value)) continue
        if (isUnsupportedEmailDomain(value, allowedDomains)) return value
      }
    }
    return ''
  }

  const resolveDomainErrorEmail = (): string => {
    return findUnsupportedManualFormEmail() || guestEmail.value.trim()
  }

  const handleSubmit = async () => {
    submitAttempted.value = true
    error.value = ''
    previewError.value = ''
    if (!canSubmit.value) {
      error.value = submitBlockedReason.value || t('checkout.errors.submitFailed')
      return
    }
    if (isGuestCheckout.value && isUnsupportedEmailDomain(guestEmail.value.trim(), getAllowedEmailDomainsFromConfig(appStore.config))) {
      openEmailNotAllowed({ email: guestEmail.value.trim() })
      return
    }
    const unsupportedManualEmail = findUnsupportedManualFormEmail()
    if (unsupportedManualEmail) {
      openEmailNotAllowed({ email: unsupportedManualEmail })
      return
    }

    submitting.value = true
    try {
      await loadPreviewNow()
      if (previewError.value) {
        if (userAuthStore.isAuthenticated && activityQuotaNotice.value) {
          showActivityQuotaModal.value = true
          error.value = ''
        } else {
          error.value = previewError.value
        }
        return
      }
      if (!userAuthStore.isAuthenticated && preview.value?.requires_login_for_discount && guestPriceMode.value !== 'original') {
        submitting.value = false
        showDiscountLoginModal.value = true
        return
      }

      const payload = {
        ...buildOrderPayload(),
        channel_id: requiresOnlineChannel.value ? (selectedChannelId.value || undefined) : undefined,
        use_balance: useBalance.value,
      }

      let responseData: any

      if (userAuthStore.isAuthenticated) {
        const response = await userOrderAPI.createAndPay(payload)
        responseData = response.data.data
      } else {
        const response = await guestOrderAPI.createAndPay({
          ...payload,
          email: guestEmail.value.trim(),
          order_password: guestPassword.value,
          captcha_payload: getGuestCaptchaPayload(),
        })
        saveGuestOrderAuth({
          email: guestEmail.value.trim(),
          order_password: guestPassword.value,
        })
        responseData = response.data.data
      }

      if (!responseData?.order_no) {
        throw new Error(t('checkout.errors.submitFailed'))
      }

      clearSourceStore()
      guestPriceMode.value = 'standard'
      activityQuotaNotice.value = null
      showActivityQuotaModal.value = false

      // 统一先进入站内支付页：历史栈变成「商品页 → 干净的 /pay → 外部收银台」，
      // 用户从支付密码页返回时会落在发起支付页，而不是购物车已清空的结算页。
      // 跳转类支付带 launch=1，由 /pay 根据本次支付尝试只自动打开一次外部链接；
      // 二维码支付和创建失败仍进入 /pay 展示扫码或回退入口。
      const query = new URLSearchParams()
      query.set('order_no', responseData.order_no)
      if (!userAuthStore.isAuthenticated) {
        query.set('guest', '1')
      }
      if (resolveCheckoutPaymentRedirectURL(responseData)) {
        query.set('launch', '1')
      }
      router.replace(`/pay?${query.toString()}`)
    } catch (err: any) {
      if (isEmailDomainNotAllowedError(err)) {
        error.value = ''
        openEmailNotAllowed({ email: resolveDomainErrorEmail() })
      } else {
        error.value = err.message || t('checkout.errors.submitFailed')
      }
      if (guestCaptchaEnabled.value && captchaProvider.value === 'image') {
        guestImageCaptchaRef.value?.refresh()
      }
      if (guestCaptchaEnabled.value && captchaProvider.value === 'turnstile') {
        guestTurnstileRef.value?.reset()
        guestTurnstileToken.value = ''
      }
    } finally {
      submitting.value = false
    }
  }

  const closeActivityQuotaModal = () => {
    showActivityQuotaModal.value = false
  }

  const openActivityQuotaModal = () => {
    if (!activityQuotaNotice.value) return
    showActivityQuotaModal.value = true
  }

  const applyQuotaAdjustedQuantity = (productId: number, skuId: number, quantity: number) => {
    const targetQty = Math.max(1, Math.floor(quantity))
    if (isBuyNowMode.value && buyNowStore.item) {
      const item = buyNowStore.item
      const sameProduct = !productId || Number(item.productId) === productId
      const sameSku = !skuId || Number(normalizeSkuId(item.skuId) || 0) === Number(normalizeSkuId(skuId) || 0)
      if (sameProduct && sameSku) {
        buyNowStore.setItem({ ...item, quantity: targetQty })
      }
      return
    }
    const fallback = cartItems.value[0]
    const pid = productId || Number(fallback?.productId || 0)
    const sid = skuId || normalizeSkuId(fallback?.skuId)
    if (!pid) return
    cartStore.updateQuantity(pid, targetQty, sid)
  }

  const reduceQuantityForQuota = async () => {
    const notice = activityQuotaNotice.value
    if (!notice || notice.remaining <= 0) return
    showActivityQuotaModal.value = false
    error.value = ''
    previewError.value = ''
    applyQuotaAdjustedQuantity(notice.productId, notice.skuId, notice.remaining)
    await loadPreviewNow()
  }

  const buyOriginalForQuota = async () => {
    showActivityQuotaModal.value = false
    error.value = ''
    previewError.value = ''
    guestPriceMode.value = 'original'
    await loadPreviewNow()
  }

  const resetOriginalPriceMode = async () => {
    error.value = ''
    previewError.value = ''
    guestPriceMode.value = 'standard'
    await loadPreviewNow()
  }

  watch(
    () => [cartItems.value, manualFormFingerprint.value, normalizedCouponCode.value, checkoutMode.value, guestEmail.value, guestPassword.value, userAuthStore.isAuthenticated],
    () => {
      debouncedLoadPreview()
    },
    { deep: true }
  )

  watch(walletOnlyPayment, (v) => {
    if (v) useBalance.value = true
  }, { immediate: true })

  watch(normalizedCouponCode, (value, previous) => {
    if (value === previous) return
    couponRefreshing.value = true
    error.value = ''
    previewError.value = ''
  })

  watch(
    () => [userAuthStore.isAuthenticated, requiresOnlineChannel.value, expectedOnlinePayCents.value, preview.value?.total_amount],
    () => {
      debouncedLoadOrderPaymentChannels()
    }
  )

  watch(
    () => [paymentChannels.value, expectedOnlinePayCents.value, requiresOnlineChannel.value],
    () => {
      if (!selectedChannelId.value) return
      const selected = paymentChannels.value.find((item: any) => Number(item?.id) === Number(selectedChannelId.value))
      if (!selected || isChannelDisabledForAmount(selected)) {
        selectedChannelId.value = null
      }
    },
    { deep: true }
  )

  const loadWalletBalance = async () => {
    if (!userAuthStore.isAuthenticated) return
    walletLoading.value = true
    try {
      const response = await walletAPI.account()
      walletBalance.value = String(response.data.data?.balance || '0')
    } catch {
      walletBalance.value = '0'
    } finally {
      walletLoading.value = false
    }
  }

  onMounted(async () => {
    if (!appStore.config) {
      await appStore.loadConfig()
    }
    await syncCartStockSnapshots()
    debouncedLoadPreview()
    loadWalletBalance()
  })

  onUnmounted(() => {
    debouncedLoadPreview.cancel()
    debouncedLoadOrderPaymentChannels.cancel()
  })

  const cartItemKey = (item: CartItem) => `${item.productId}:${normalizeSkuId(item.skuId)}`

  const itemSkuDisplay = (item: CartItem) => buildSkuDisplayText({
    skuCode: item.skuCode,
    specValues: item.skuSpecValues,
    fallback: t('productDetail.skuFallback'),
    locale: appStore.locale,
  })

  const checkoutItemImage = (item: CartItem) => {
    const rawImage = String(item.image || '').trim()
    if (!rawImage) return ''
    return getImageUrl(rawImage)
  }

  const cartItemSubtotalCents = (item: CartItem) => {
    const amountCents = amountToCents(item.priceAmount)
    const qty = parseInteger(item.quantity)
    if (amountCents === null || qty === null) {
      return null
    }
    return amountCents * qty
  }

  const cartItemWholesaleSubtotalCents = (item: CartItem) => {
    const qty = parseInteger(item.quantity)
    if (qty === null || qty <= 0 || !Array.isArray(item.wholesalePrices)) {
      return null
    }
    const productId = Number(item.productId || 0)
    const matchQuantity = cartProductQuantities.value.get(productId) || qty
    const matchedPriceCents = amountToCents(resolveWholesalePriceAmount(
      item,
      item.priceAmount,
      matchQuantity,
      item.skuId,
      item.skuCode,
      qty,
    ))
    if (matchedPriceCents === null) return null
    return matchedPriceCents * qty
  }

  const checkoutItemPreview = (item: CartItem) => previewItemsByKey.value.get(cartItemKey(item))

  const checkoutItemOriginalCents = (item: CartItem) => {
    const previewItem = checkoutItemPreview(item)
    const previewOriginalCents = amountToCents(previewItem?.original_total_price)
    if (previewOriginalCents !== null) return previewOriginalCents
    return cartItemSubtotalCents(item)
  }

  const checkoutItemPayableCents = (item: CartItem) => {
    const previewItem = checkoutItemPreview(item)
    const previewPayableCents = amountToCents(previewItem?.total_price)
    if (previewPayableCents !== null) {
      const couponDiscountCents = amountToCents(previewItem?.coupon_discount_amount) || 0
      return Math.max(0, previewPayableCents - couponDiscountCents)
    }
    const wholesaleSubtotal = cartItemWholesaleSubtotalCents(item)
    if (wholesaleSubtotal !== null) return wholesaleSubtotal
    return checkoutItemOriginalCents(item)
  }

  const pricePartsFromCents = (cents: number | null) => {
    if (cents === null) return { integer: '-', decimal: '' }
    const amount = centsToAmount(Math.max(0, cents))
    const [integer, decimal = ''] = amount.split('.')
    return {
      integer,
      decimal: decimal ? `.${decimal}` : '',
    }
  }

  const checkoutItemPriceParts = (item: CartItem) => pricePartsFromCents(checkoutItemPayableCents(item))

  const checkoutItemOriginalPriceParts = (item: CartItem) => pricePartsFromCents(checkoutItemOriginalCents(item))

  const checkoutItemHasPriceDiscount = (item: CartItem) => {
    const originalCents = checkoutItemOriginalCents(item)
    const payableCents = checkoutItemPayableCents(item)
    return originalCents !== null && payableCents !== null && originalCents > payableCents
  }

  const checkoutItemPromotionLabel = (item: CartItem) => {
    const previewItem = checkoutItemPreview(item)
    if (!previewItem || !previewItem.promotion_type) return t('products.promotionTag')
    return resolvePromotionLabel({
      promotion_type: previewItem.promotion_type,
      promotion_per_order_limit: previewItem.promotion_per_order_limit,
      promotion_daily_limit: previewItem.promotion_daily_limit,
      promotion_per_user_total_limit: previewItem.promotion_per_user_total_limit,
      promotion_total_quota: previewItem.promotion_total_quota,
    }, t)
  }

  const normalizeStockNumber = (value: unknown) => {
    const numberValue = Number(value)
    if (!Number.isFinite(numberValue)) return 0
    return Math.max(Math.floor(numberValue), 0)
  }

  const normalizeManualStockTotal = (value: unknown) => {
    const numberValue = Number(value)
    if (!Number.isFinite(numberValue)) return 0
    const integerValue = Math.floor(numberValue)
    if (integerValue === -1) return -1
    return Math.max(integerValue, 0)
  }

  const hasItemStockSnapshot = (item: CartItem) => Boolean(String(item.skuStockSnapshotAt || '').trim())

  const shouldEnforceItemStock = (item: CartItem) => {
    if (item.skuStockQuantityHidden === true) return false
    if (item.fulfillmentType === 'auto') return true
    if (item.fulfillmentType === 'upstream') return true
    if (item.fulfillmentType !== 'manual') return false
    if (!hasItemStockSnapshot(item)) return false
    const total = normalizeManualStockTotal(item.skuManualStockTotal)
    if (total === -1) return false
    if (item.skuStockEnforced === true) return true
    if (item.skuStockEnforced === false) return false
    return true
  }

  const itemAvailableStock = (item: CartItem) => {
    if (item.skuStockQuantityHidden === true) {
      return item.skuStockStatus === 'out_of_stock' ? 0 : null
    }
    if (!shouldEnforceItemStock(item)) return null
    if (item.fulfillmentType === 'upstream') {
      const upstreamStock = Number(item.skuUpstreamStock ?? 0)
      if (upstreamStock === -1) return null // 无限库存
      return Math.max(upstreamStock, 0)
    }
    if (item.fulfillmentType === 'auto') {
      return normalizeStockNumber(item.skuAutoStockAvailable)
    }
    const total = normalizeManualStockTotal(item.skuManualStockTotal)
    if (total === -1) return null
    return total
  }

  const itemMaxQuantity = (item: CartItem) => {
    const available = itemAvailableStock(item)
    const purchaseLimit = itemPurchaseLimit(item)
    if (available === null && purchaseLimit === null) return Number.MAX_SAFE_INTEGER
    if (available === null) return purchaseLimit || 0
    if (purchaseLimit === null) return Math.max(available, 0)
    return Math.max(Math.min(available, purchaseLimit), 0)
  }

  const itemStockExceeded = (item: CartItem) => {
    const qty = parseInteger(item.quantity)
    if (qty === null) return true
    return qty > itemMaxQuantity(item)
  }

  const itemMinNotMet = (item: CartItem) => {
    const qty = parseInteger(item.quantity)
    if (qty === null) return false
    return qty < itemPurchaseMin(item)
  }

  const itemStockHint = (item: CartItem) => {
    const available = itemAvailableStock(item)
    const purchaseLimit = itemPurchaseLimit(item)
    const maxQuantity = itemMaxQuantity(item)
    if (itemMinNotMet(item)) {
      return t('cart.minPurchaseNotMet', { count: itemPurchaseMin(item) })
    }
    if (available === null && purchaseLimit === null) return ''
    if (maxQuantity <= 0) return t('cart.stockOut')
    if (itemStockExceeded(item)) {
      if (purchaseLimit !== null && maxQuantity === purchaseLimit && (available === null || purchaseLimit < available)) {
        return t('cart.maxPurchaseExceeded', { count: purchaseLimit })
      }
      return t('cart.stockExceeded', { count: maxQuantity })
    }
    if (available === null) return ''
    if (available <= 0) return t('cart.stockOut')
    return t('cart.stockRemaining', { count: available })
  }

  return {
    // stores / helpers
    userAuthStore,
    getLocalizedText,
    formatPrice,
    getImageUrl,
    // mode / items
    isBuyNowMode,
    cartItems,
    totalItems,
    cartItemKey,
    checkoutItemImage,
    itemSkuDisplay,
    itemStockExceeded,
    itemStockHint,
    checkoutItemCurrency,
    checkoutItemCurrencyParts,
    checkoutItemPriceParts,
    checkoutItemOriginalPriceParts,
    checkoutItemHasPriceDiscount,
    checkoutItemPromotionLabel,
    // manual form
    manualFormProducts,
    manualFormData,
    submitAttempted,
    getManualFieldLabel,
    getManualFieldPlaceholder,
    manualFieldError,
    // coupon
    couponCode,
    isResellerTenant,
    // mode select / guest
    checkoutMode,
    guestEmail,
    guestPassword,
    guestPasswordRequired,
    guestEmailValid,
    guestCaptchaEnabled,
    captchaProvider,
    guestCaptchaPayload,
    guestTurnstileToken,
    guestTurnstileSiteKey,
    guestImageCaptchaRef,
    guestTurnstileRef,
    handleGuestCaptchaConfigStale,
    // preview amounts
    preview,
    previewCurrency,
    previewOriginal,
    previewCoupon,
    previewPromotion,
    previewWholesale,
    previewMemberDiscount,
    previewTotal,
    previewTotalParts,
    previewEstimatedTotalParts,
    couponStackBlocked,
    activityLimitRows,
    activityQuotaNotice,
    showActivityQuotaModal,
    activityQuotaTitle,
    activityQuotaDescription,
    isOriginalPriceMode,
    totalAmount,
    closeActivityQuotaModal,
    openActivityQuotaModal,
    reduceQuantityForQuota,
    buyOriginalForQuota,
    resetOriginalPriceMode,
    hasEstimatedPaymentFee,
    estimatedPaymentFeeLabel,
    estimatedPaymentFeeAmountDisplay,
    previewLoading,
    couponRefreshing,
    previewStatusText,
    hasPositiveAmount,
    formatDiscountPrice,
    checkoutAlert,
    // wallet / balance
    showBalanceOption,
    walletLoading,
    walletBalance,
    useBalance,
    walletOnlyPayment,
    expectedWalletPaidDisplay,
    expectedOnlinePayDisplay,
    expectedOnlinePayWithFeeDisplay,
    expectedOnlinePayCents,
    // payment channels
    requiresOnlineChannel,
    paymentChannels,
    paymentBlocked,
    paymentBlockedReason,
    selectedChannelId,
    isChannelDisabledForAmount,
    channelAmountLimitHint,
    handleSelectChannel,
    // submit
    submitting,
    canSubmit,
    guestPriceMode,
    showDiscountLoginModal,
    goLoginForDiscount: () => {
      showDiscountLoginModal.value = false
      router.push({ path: '/login', query: { redirect: router.currentRoute.value.fullPath } })
    },
    buyAtOriginalPrice: async () => {
      showDiscountLoginModal.value = false
      guestPriceMode.value = 'original'
      await loadPreviewNow()
      await handleSubmit()
    },
    handleSubmit,
  }
}
