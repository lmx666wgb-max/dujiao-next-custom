export type PaymentResetReason = 'generic' | 'route_change' | 'change_payment_method'

export interface PaymentResetPolicy {
  resumeLatestPayment: boolean
  clearSelectedChannel: boolean
  stopActivePaymentWatch: boolean
}

export interface CachedPaymentRestorePolicy {
  startActivePaymentWatch: boolean
  autoOpenPayLink: boolean
}

export type PaymentPresentationMode = 'qr' | 'redirect'
export type PaymentLinkNavigationTarget = 'current-tab' | 'new-window'
export type PaymentInteractionLabelKey =
  | 'payment.modeQr'
  | 'payment.modeRedirect'
  | 'payment.modeWap'
  | 'payment.modePage'
export type PaymentResultTitleKey =
  | 'payment.resultTitle'
  | 'payment.resultRedirectTitle'
  | 'payment.modeWap'
  | 'payment.modePage'

const REDIRECT_PAYMENT_INTERACTION_MODES = new Set(['redirect', 'wap', 'page'])
const normalizeInteractionMode = (mode: unknown) => String(mode || '').trim().toLowerCase()

export const isCustomerSurchargePayment = (payment?: { fee_policy?: unknown } | null) => {
  const policy = String(payment?.fee_policy || '').trim().toLowerCase()
  return policy === 'customer_surcharge' || policy === 'legacy_customer_surcharge'
}

export const isRedirectPaymentInteractionMode = (mode: unknown) => {
  return REDIRECT_PAYMENT_INTERACTION_MODES.has(normalizeInteractionMode(mode))
}

export const resolvePaymentPresentationMode = (mode: unknown): PaymentPresentationMode => {
  return isRedirectPaymentInteractionMode(mode) ? 'redirect' : 'qr'
}

export const resolvePaymentLinkNavigationTarget = (automatic: boolean): PaymentLinkNavigationTarget => {
  return automatic ? 'current-tab' : 'new-window'
}

export const resolvePaymentInteractionLabelKey = (mode: unknown): PaymentInteractionLabelKey | null => {
  switch (normalizeInteractionMode(mode)) {
    case 'qr':
      return 'payment.modeQr'
    case 'redirect':
      return 'payment.modeRedirect'
    case 'wap':
      return 'payment.modeWap'
    case 'page':
      return 'payment.modePage'
    default:
      return null
  }
}

export const resolvePaymentResultTitleKey = (mode: unknown): PaymentResultTitleKey => {
  switch (normalizeInteractionMode(mode)) {
    case 'wap':
      return 'payment.modeWap'
    case 'page':
      return 'payment.modePage'
    case 'redirect':
      return 'payment.resultRedirectTitle'
    default:
      return 'payment.resultTitle'
  }
}

export const getPaymentResetPolicy = (reason: PaymentResetReason = 'generic'): PaymentResetPolicy => {
  if (reason === 'change_payment_method') {
    return {
      resumeLatestPayment: false,
      clearSelectedChannel: true,
      stopActivePaymentWatch: true,
    }
  }

  return {
    resumeLatestPayment: true,
    clearSelectedChannel: false,
    stopActivePaymentWatch: false,
  }
}

export const getCachedPaymentRestorePolicy = (): CachedPaymentRestorePolicy => ({
  startActivePaymentWatch: true,
  autoOpenPayLink: false,
})

const resolveHttpPaymentURL = (url: unknown): string => {
  const value = String(url || '').trim()
  if (value === '') return ''
  if (value.startsWith('/') && !value.startsWith('//')) return value
  try {
    const parsed = new URL(value)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:' ? value : ''
  } catch {
    return ''
  }
}

export const resolveCheckoutPaymentRedirectURL = (payment?: { interaction_mode?: unknown; pay_url?: unknown } | null) => {
  if (!payment || !isRedirectPaymentInteractionMode(payment.interaction_mode)) return ''
  return resolveHttpPaymentURL(payment.pay_url)
}

export const shouldAutoOpenPaymentLink = (payment?: { interaction_mode?: unknown; pay_url?: unknown; fee_policy?: unknown } | null) => {
  return resolveCheckoutPaymentRedirectURL(payment) !== ''
}

export type PaymentLaunchPhase = 'idle' | 'waiting' | 'timeout'
export type PaymentLaunchDecision = 'auto-launch' | 'manual-only' | 'none'

/**
 * 首次自动拉起期间拿到支付链接后的处理方式：
 * - auto-launch：等待态/无弹窗且未被中止，允许自动跳转收银台；
 * - manual-only：已超时或用户已中止自动拉起，只更新为手动打开，不自动跳转；
 * - none：不满足首次自动拉起条件，只按普通支付页逻辑展示。
 */
export const resolvePaymentLaunchDecision = (input: {
  shouldAutoLaunch: boolean
  phase: PaymentLaunchPhase
  suppressed: boolean
}): PaymentLaunchDecision => {
  if (!input.shouldAutoLaunch) return 'none'
  if (input.phase === 'timeout' || input.suppressed) return 'manual-only'
  return 'auto-launch'
}

export interface PaymentStorageLike {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

const AUTO_LAUNCH_STORAGE_PREFIX = 'djpay:auto-launch:'
const RETURN_PROMPT_STORAGE_PREFIX = 'djpay:return-prompt:'

const normalizePaymentKeyPart = (value: unknown) => String(value ?? '').trim()

/** 生成本次支付尝试的稳定标识：订单号 + 支付记录 ID。 */
export const resolvePaymentAttemptKey = (orderNo: unknown, paymentID: unknown): string => {
  const normalizedOrderNo = normalizePaymentKeyPart(orderNo)
  const normalizedPaymentID = normalizePaymentKeyPart(paymentID)
  if (normalizedOrderNo === '' || normalizedPaymentID === '' || normalizedPaymentID === '0') return ''
  return `${normalizedOrderNo}:${normalizedPaymentID}`
}

export const resolvePaymentAttemptKeyFromPayment = (
  orderNo: unknown,
  payment?: { payment_id?: unknown; id?: unknown } | null,
): string => {
  const paymentID = payment?.payment_id ?? payment?.id
  return resolvePaymentAttemptKey(orderNo, paymentID)
}

export const hasPaymentAutoLaunched = (storage: PaymentStorageLike | null | undefined, key: string): boolean => {
  if (!storage || !key) return false
  try {
    return storage.getItem(`${AUTO_LAUNCH_STORAGE_PREFIX}${key}`) === '1'
  } catch {
    return false
  }
}

export const markPaymentAutoLaunched = (storage: PaymentStorageLike | null | undefined, key: string): boolean => {
  if (!storage || !key) return false
  try {
    storage.setItem(`${AUTO_LAUNCH_STORAGE_PREFIX}${key}`, '1')
    return true
  } catch {
    return false
  }
}

/**
 * 判断是否应该自动打开外部收银台：
 * 1. 必须是跳转类支付且链接合法；
 * 2. 只允许从结算页进入且带 launch=1 时触发；
 * 3. 同一订单 + 支付记录在本次浏览会话中只自动打开一次。
 */
export const shouldAutoLaunchPaymentOnce = (
  payment: { interaction_mode?: unknown; pay_url?: unknown; payment_id?: unknown; id?: unknown } | null | undefined,
  launchRequested: boolean,
  storage: PaymentStorageLike | null | undefined,
  orderNo: unknown,
): boolean => {
  if (!storage || !launchRequested || !shouldAutoOpenPaymentLink(payment)) return false
  const key = resolvePaymentAttemptKeyFromPayment(orderNo, payment)
  if (!key) return false
  return !hasPaymentAutoLaunched(storage, key)
}

export const isInactiveLatestPayment = (payment?: { status?: unknown } | null): boolean => {
  const status = normalizeInteractionMode(payment?.status)
  return status === 'superseded' || status === 'inactive'
}

export const markPaymentReturnPrompt = (storage: PaymentStorageLike | null | undefined, key: string): boolean => {
  if (!storage || !key) return false
  try {
    storage.setItem(`${RETURN_PROMPT_STORAGE_PREFIX}${key}`, '1')
    return true
  } catch {
    return false
  }
}

export const hasPaymentReturnPrompt = (storage: PaymentStorageLike | null | undefined, key: string): boolean => {
  if (!storage || !key) return false
  try {
    return storage.getItem(`${RETURN_PROMPT_STORAGE_PREFIX}${key}`) === '1'
  } catch {
    return false
  }
}

export const consumePaymentReturnPrompt = (storage: PaymentStorageLike | null | undefined, key: string): boolean => {
  if (!hasPaymentReturnPrompt(storage, key)) return false
  try {
    storage?.removeItem(`${RETURN_PROMPT_STORAGE_PREFIX}${key}`)
  } catch {
    // ignore storage errors
  }
  return true
}

export const clearPaymentReturnPrompt = (storage: PaymentStorageLike | null | undefined, key: string): void => {
  if (!storage || !key) return
  try {
    storage.removeItem(`${RETURN_PROMPT_STORAGE_PREFIX}${key}`)
  } catch {
    // ignore storage errors
  }
}

export const shouldPromptPaymentResultDialog = (
  payment?: { interaction_mode?: unknown; pay_url?: unknown } | null,
): boolean => shouldAutoOpenPaymentLink(payment)
