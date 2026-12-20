<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <div class="prism-page-head flex flex-wrap items-end justify-between gap-x-8 gap-y-4 border-b pb-4">
        <div>
          <h1 class="at-h1">{{ t('checkout.title') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('checkout.subtitle') }}</p>
        </div>
        <PrismCheckoutSteps
          class="w-full sm:w-[22rem]"
          current-step="checkout"
          :step-keys="isBuyNowMode ? ['checkout', 'payment'] : ['cart', 'checkout', 'payment']"
        />
      </div>

      <PrismEmptyState
        v-if="cartItems.length === 0"
        size="page"
        icon="cart"
        :title="t('checkout.empty')"
        :description="t('emptyState.checkoutHint')"
        :action-label="t('checkout.emptyAction')"
        action-to="/"
      />

      <div v-else class="grid grid-cols-1 items-start gap-4 md:gap-5 lg:grid-cols-12">
        <!-- 左侧 7 列：商品清单 / 人工发货表单 / 购买方式 / 优惠码 -->
        <div class="flex flex-col gap-3 md:gap-4 lg:col-span-7">
          <section class="prism-card prism-card-pad rounded-[16px] bg-card">
            <h2 class="border-b pb-3 text-base font-bold tracking-[-0.015em]">{{ t('checkout.itemsTitle') }}</h2>
            <div class="mt-3 divide-y">
              <div
                v-for="item in cartItems"
                :key="cartItemKey(item)"
                class="flex items-center gap-3.5 py-3 first:pt-1 last:pb-0"
                :class="itemStockExceeded(item) && 'rounded-[12px] bg-warning-soft px-3'"
              >
                <div class="h-14 w-14 shrink-0 overflow-hidden rounded-[12px] border bg-background">
                  <SmartImage
                    :src="checkoutItemImage(item)"
                    alt=""
                    img-class="h-full w-full object-cover"
                    fallback-variant="brand"
                    :fallback-label="getLocalizedText(item.title)"
                  />
                </div>
                <div class="min-w-0 flex-1">
                  <RouterLink
                    :to="`/products/${item.slug}`"
                    class="line-clamp-2 text-sm font-semibold leading-snug text-foreground hover:underline"
                  >
                    {{ getLocalizedText(item.title) }}
                  </RouterLink>
                  <p class="mt-0.5 truncate text-xs text-muted-foreground">
                    <template v-if="itemSkuDisplay(item)">{{ itemSkuDisplay(item) }} · </template>× {{ item.quantity }}
                  </p>
                  <p
                    v-if="itemStockHint(item)"
                    class="mt-0.5 text-xs"
                    :class="itemStockExceeded(item) ? 'font-medium text-warning' : 'text-muted-foreground'"
                  >
                    {{ itemStockHint(item) }}
                  </p>
                </div>
                <div class="shrink-0 text-right tabular-nums">
                  <p
                    class="whitespace-nowrap text-[16px] font-bold leading-none tracking-[-0.02em]"
                    :class="checkoutItemHasPriceDiscount(item) ? 'text-danger' : 'text-foreground'"
                  >
                    <span v-if="checkoutItemCurrencyParts.prefix" class="mr-1 text-[12px] font-semibold opacity-75">{{ checkoutItemCurrencyParts.prefix }}</span>{{ checkoutItemPriceParts(item).integer }}<span class="text-xs opacity-75">{{ checkoutItemPriceParts(item).decimal }}</span>
                    <span v-if="checkoutItemCurrencyParts.suffix" class="ml-1 text-[12px] font-semibold text-muted-foreground">{{ checkoutItemCurrencyParts.suffix.trim() }}</span>
                  </p>
                  <p v-if="checkoutItemHasPriceDiscount(item)" class="mt-1 whitespace-nowrap text-[12px] text-muted-foreground">
                    <span class="line-through">{{ checkoutItemOriginalPriceParts(item).integer }}{{ checkoutItemOriginalPriceParts(item).decimal }}</span>
                    {{ checkoutItemPromotionLabel(item) }}
                  </p>
                </div>
              </div>
            </div>

            <p
              v-if="!userAuthStore.isAuthenticated && preview?.requires_login_for_discount"
              class="mt-3 rounded-[12px] border border-primary/20 bg-primary/5 px-3.5 py-2.5 text-xs font-medium text-primary"
            >
              登录后享 · 当前展示优惠价，登录后即可按优惠价结算
            </p>

            <div v-if="activityLimitRows.length" class="mt-3 space-y-1.5 rounded-[12px] border bg-background px-3.5 py-2.5">
              <div class="text-xs font-semibold text-foreground">活动限购</div>
              <div v-for="row in activityLimitRows" :key="row.key" class="flex flex-wrap items-center justify-between gap-x-3 gap-y-0.5 text-xs">
                <span class="font-medium text-foreground/90">{{ row.name }}</span>
                <span :class="row.danger ? 'font-medium text-danger' : 'text-muted-foreground'">{{ row.text }}</span>
              </div>
            </div>

            <div
              v-if="activityQuotaNotice && userAuthStore.isAuthenticated"
              class="mt-3 rounded-[12px] border border-warning/30 bg-warning-soft px-3.5 py-3 text-xs"
            >
              <div class="font-semibold text-foreground">{{ activityQuotaTitle }}</div>
              <p class="mt-1 leading-relaxed text-muted-foreground">
                {{ activityQuotaDescription }} 按原价可购买当前 {{ totalItems }} 件，金额 {{ formatPrice(totalAmount, previewCurrency) }}。
              </p>
              <div class="mt-2.5 flex flex-wrap gap-2">
                <Button
                  v-if="activityQuotaNotice.kind === 'limit' && activityQuotaNotice.remaining > 0"
                  size="sm"
                  class="h-8 rounded-lg"
                  @click="reduceQuantityForQuota"
                >
                  改为购买 {{ activityQuotaNotice.remaining }} 件
                </Button>
                <Button size="sm" variant="outline" class="h-8 rounded-lg bg-card" @click="buyOriginalForQuota">
                  按原价购买 {{ totalItems }} 件
                </Button>
                <Button size="sm" variant="ghost" class="h-8 rounded-lg" @click="openActivityQuotaModal">
                  查看说明
                </Button>
              </div>
            </div>
          </section>

          <CheckoutManualForm
            class="prism-card rounded-[16px]!"
            :manual-form-products="manualFormProducts"
            v-model="manualFormData"
            :submit-attempted="submitAttempted"
            :get-manual-field-label="getManualFieldLabel"
            :get-manual-field-placeholder="getManualFieldPlaceholder"
            :manual-field-error="manualFieldError"
          />

          <section v-if="!userAuthStore.isAuthenticated" class="prism-card prism-card-pad rounded-[16px] bg-card">
            <div class="flex flex-wrap items-center justify-between gap-3 border-b pb-3.5">
              <h2 class="text-base font-bold tracking-[-0.015em]">{{ t('checkout.modeTitle') }}</h2>
              <div class="inline-flex rounded-full bg-secondary p-1 text-xs font-semibold">
                <button
                  type="button"
                  class="h-8 rounded-full px-3.5 transition-colors"
                  :class="checkoutMode === 'guest' ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'"
                  :aria-pressed="checkoutMode === 'guest'"
                  @click="checkoutMode = 'guest'"
                >
                  {{ t('checkout.guestPurchase') }}
                </button>
                <RouterLink
                  to="/auth/login"
                  class="flex h-8 items-center rounded-full px-3.5 text-muted-foreground transition-colors hover:text-foreground"
                >
                  {{ t('checkout.memberPurchase') }}
                </RouterLink>
              </div>
            </div>

            <template v-if="checkoutMode === 'guest'">
              <div class="mt-4 grid grid-cols-1 gap-3" :class="guestPasswordRequired ? 'md:grid-cols-2' : ''">
                <EmailTypoInput
              enforce-allowed-domain v-model="guestEmail" type="email" class="h-11 rounded-[12px]" :placeholder="t('checkout.guestEmailPlaceholder')" />
                <Input v-if="guestPasswordRequired" v-model="guestPassword" type="password" class="h-11 rounded-[12px]" :placeholder="t('checkout.guestPasswordPlaceholder')" />
              </div>
              <p v-if="guestEmail && !guestEmailValid" class="mt-2 text-xs text-destructive">{{ t('error.email_invalid') }}</p>

              <div v-if="guestCaptchaEnabled" class="mt-4 space-y-2">
                <p class="text-[12.5px] font-semibold text-muted-foreground">{{ t('auth.common.captchaLabel') }}</p>
                <ImageCaptcha
                  v-if="captchaProvider === 'image'"
                  ref="guestImageCaptchaRef"
                  v-model="guestCaptchaPayload"
                  :disabled="submitting"
                  @config-stale="handleGuestCaptchaConfigStale"
                />
                <TurnstileCaptcha
                  v-else-if="captchaProvider === 'turnstile'"
                  ref="guestTurnstileRef"
                  v-model="guestTurnstileToken"
                  :site-key="guestTurnstileSiteKey"
                />
              </div>

              <div class="mt-4 rounded-[14px] border bg-background px-4 py-3 text-xs text-muted-foreground">
                <p class="font-semibold text-foreground">{{ t('checkout.guestInstructions.title') }}</p>
                <ul class="mt-1.5 list-disc space-y-1 pl-4">
                  <li>{{ t('checkout.guestInstructions.email') }}</li>
                  <li v-if="guestPasswordRequired">{{ t('checkout.guestInstructions.password') }}</li>
                </ul>
              </div>
            </template>
          </section>

          <section v-if="!isResellerTenant" class="prism-card prism-card-pad rounded-[16px] bg-card">
            <div class="flex items-center justify-between gap-3">
              <h2 class="text-base font-bold tracking-[-0.015em]">{{ t('checkout.couponTitle') }}</h2>
              <button
                v-if="isOriginalPriceMode"
                type="button"
                class="text-xs font-semibold text-primary hover:underline"
                @click="resetOriginalPriceMode"
              >
                恢复优惠价
              </button>
            </div>
            <p v-if="isOriginalPriceMode" class="mt-3 rounded-[10px] bg-secondary/60 px-3 py-2 text-xs text-muted-foreground">
              当前按原价购买，不参与活动与优惠券。
            </p>
            <Input
              v-model="couponCode"
              type="text"
              class="mt-3.5 h-11 rounded-[12px]"
              :disabled="isOriginalPriceMode"
              :placeholder="isOriginalPriceMode ? '原价购买不可使用优惠券' : t('checkout.couponPlaceholder')"
            />
            <p
              v-if="!isOriginalPriceMode && couponStackBlocked && couponCode.trim()"
              class="mt-2 text-xs leading-relaxed text-warning"
            >
              该活动商品不支持叠加优惠券，优惠券暂不生效，应付金额已按优惠价重算。
            </p>
          </section>
        </div>

        <!-- 右侧 5 列：吸顶结算账单 + 支付渠道 -->
        <aside class="prism-card prism-card-pad h-fit rounded-[16px] bg-card lg:sticky lg:top-[84px] lg:col-span-5">
          <h2 class="border-b pb-3.5 text-base font-bold tracking-[-0.015em]">{{ t('checkout.submitTitle') }}</h2>

          <dl class="mt-4 space-y-2.5 text-sm text-muted-foreground">
            <div class="flex items-center justify-between">
              <dt>{{ t('cart.itemsCount') }}</dt>
              <dd class="font-mono font-medium text-foreground">{{ totalItems }}</dd>
            </div>
            <div class="flex items-center justify-between">
              <dt>{{ t('checkout.previewOriginal') }}</dt>
              <dd class="tabular-nums text-foreground">{{ formatPrice(previewOriginal, previewCurrency) }}</dd>
            </div>
            <template v-if="!isResellerTenant">
              <div v-if="hasPositiveAmount(previewCoupon)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewCoupon') }}</dt>
                <dd class="tabular-nums text-danger">{{ formatDiscountPrice(previewCoupon, previewCurrency) }}</dd>
              </div>
              <div v-if="hasPositiveAmount(previewPromotion)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewPromotion') }}</dt>
                <dd class="tabular-nums text-danger">{{ formatDiscountPrice(previewPromotion, previewCurrency) }}</dd>
              </div>
              <div v-if="hasPositiveAmount(previewWholesale)" class="flex items-center justify-between">
                <dt>{{ t('checkout.previewWholesale') }}</dt>
                <dd class="tabular-nums text-success">{{ formatDiscountPrice(previewWholesale, previewCurrency) }}</dd>
              </div>
            </template>
            <div v-if="Number(previewMemberDiscount) > 0" class="flex items-center justify-between">
              <dt>{{ t('checkout.previewMemberDiscount') }}</dt>
              <dd class="tabular-nums text-warning">-{{ formatPrice(previewMemberDiscount, previewCurrency) }}</dd>
            </div>
            <div v-if="hasEstimatedPaymentFee" class="flex items-center justify-between gap-3">
              <dt class="min-w-0">{{ estimatedPaymentFeeLabel }}</dt>
              <dd class="shrink-0 font-medium tabular-nums text-warning">{{ estimatedPaymentFeeAmountDisplay }}</dd>
            </div>
          </dl>

          <div class="mt-4 rounded-[14px] border bg-background px-4 py-3.5">
            <div class="flex items-baseline justify-between gap-2">
              <span class="text-xs text-muted-foreground">{{ t('checkout.previewTotal') }}</span>
              <span
                class="flex items-baseline tabular-nums"
                :class="(previewLoading || couponRefreshing) && 'opacity-40'"
              >
                <span v-if="previewEstimatedTotalParts.prefix" class="mr-1 text-[17px] font-semibold text-muted-foreground">{{ previewEstimatedTotalParts.prefix }}</span>
                <b class="text-[30px] font-bold leading-none tracking-[-0.03em] text-foreground">{{ previewEstimatedTotalParts.amount }}</b>
                <span v-if="previewEstimatedTotalParts.suffix" class="ml-1.5 text-xs font-semibold text-muted-foreground">{{ previewEstimatedTotalParts.suffix.trim() }}</span>
              </span>
            </div>
            <p v-if="previewLoading || couponRefreshing" class="mt-1.5 text-right text-xs text-muted-foreground">
              {{ previewStatusText }}
            </p>
          </div>

          <Alert
            v-if="checkoutAlert && !(activityQuotaNotice && userAuthStore.isAuthenticated)"
            :variant="pageAlertVariant(checkoutAlert.level)"
            :class="['mt-4', pageAlertToneClass(checkoutAlert.level)]"
          >
            <AlertDescription>{{ checkoutAlert.message }}</AlertDescription>
          </Alert>

          <!-- 支付方式 -->
          <div class="mt-5">
            <h3 class="mb-2.5 text-[12.5px] font-semibold text-muted-foreground">{{ t('checkout.paymentMethod') }}</h3>

            <div v-if="showBalanceOption" class="mb-2.5 rounded-[14px] border bg-background px-4 py-3">
              <label class="flex cursor-pointer items-center justify-between gap-3">
                <span>
                  <span class="block text-xs text-muted-foreground">{{ t('payment.walletBalanceLabel') }}</span>
                  <span class="mt-0.5 block text-sm font-semibold tabular-nums">
                    {{ walletLoading ? t('common.loading') : formatPrice(walletBalance, previewCurrency) }}
                  </span>
                </span>
                <span class="inline-flex items-center gap-2 text-[13px] font-medium">
                  {{ t('payment.useBalance') }}
                  <Checkbox v-model="useBalance" class="bg-card" :disabled="walletOnlyPayment" />
                </span>
              </label>
              <div v-if="walletOnlyPayment" class="mt-2 text-xs text-warning">
                {{ t('payment.walletOnlyHint') }}
              </div>
              <div v-if="useBalance" class="mt-2 space-y-1 text-xs text-muted-foreground">
                <div>{{ t('payment.walletDeductLabel') }}：{{ expectedWalletPaidDisplay }}</div>
                <div v-if="!walletOnlyPayment">{{ t('payment.onlinePayLabel') }}：{{ expectedOnlinePayWithFeeDisplay }}</div>
                <div v-if="walletOnlyPayment && expectedOnlinePayCents > 0" class="text-warning">
                  {{ t('payment.walletInsufficientHint') }}
                </div>
              </div>
            </div>

            <div v-if="activityQuotaNotice && userAuthStore.isAuthenticated" class="mt-2.5 rounded-[14px] border bg-background px-4 py-3 text-xs leading-relaxed text-muted-foreground">
              请先选择「改为购买 N 件」或「按原价购买」，系统会重新计算应付金额后再选择支付方式。
            </div>
            <div v-else-if="paymentBlocked" class="mt-2.5 rounded-[14px] border border-warning/30 bg-warning-soft px-4 py-4">
              <div class="flex items-start gap-3">
                <Info class="mt-0.5 h-4 w-4 shrink-0 text-warning" aria-hidden="true" />
                <div class="min-w-0 flex-1">
                  <p class="text-sm font-semibold text-foreground">
                    {{ walletOnlyPayment ? t('checkout.walletInsufficientTitle') : t('checkout.noPaymentChannelsTitle') }}
                  </p>
                  <p class="mt-1 text-xs leading-relaxed text-muted-foreground">{{ paymentBlockedReason }}</p>
                  <div class="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs font-semibold">
                    <RouterLink
                      v-if="walletOnlyPayment && userAuthStore.isAuthenticated"
                      to="/me/wallet"
                      class="text-primary hover:underline"
                    >
                      {{ t('checkout.goRecharge') }}
                    </RouterLink>
                    <RouterLink to="/cart" class="text-foreground/80 hover:text-foreground">
                      {{ t('checkout.backToCart') }}
                    </RouterLink>
                    <RouterLink to="/about" class="text-foreground/80 hover:text-foreground">
                      {{ t('checkout.contactSupport') }}
                    </RouterLink>
                  </div>
                </div>
              </div>
            </div>

            <template v-else>
              <template v-if="!walletOnlyPayment">
                <div v-if="requiresOnlineChannel && paymentChannels.length > 0" class="grid auto-rows-fr grid-cols-2 gap-2 md:gap-2.5">
                  <button
                    v-for="channel in paymentChannels"
                    :key="channel.id"
                    type="button"
                    :disabled="isChannelDisabledForAmount(channel)"
                    :title="isChannelDisabledForAmount(channel) ? channelAmountLimitHint(channel) : ''"
                    :aria-pressed="selectedChannelId === channel.id"
                    class="relative flex min-h-[80px] min-w-0 flex-col justify-between gap-2 rounded-[14px] border-[1.5px] px-2.5 pb-2 pt-2.5 text-left transition-all focus-visible:outline-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-45 md:min-h-[86px] md:gap-2.5 md:px-3 md:pb-2.5 md:pt-3"
                    :class="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)
                      ? 'border-primary bg-primary/10 shadow-xs'
                      : 'border-border bg-card hover:border-hairline-strong'"
                    @click="handleSelectChannel(channel)"
                  >
                    <span
                      v-if="selectedChannelId === channel.id && !isChannelDisabledForAmount(channel)"
                      class="absolute right-1.5 top-1.5 grid h-4 w-4 place-items-center rounded-full bg-primary text-primary-foreground md:right-2 md:top-2"
                      aria-hidden="true"
                    >
                      <Check class="h-2.5 w-2.5" :stroke-width="3" />
                    </span>
                    <span class="flex min-w-0 items-center gap-2 pr-4">
                      <img v-if="channel.icon" :src="getImageUrl(channel.icon)" alt="" loading="lazy" class="h-5 w-5 shrink-0 rounded object-contain md:h-[22px] md:w-[22px]" />
                      <span class="block min-w-0 truncate text-[13px] font-semibold leading-tight">{{ channel.name }}</span>
                    </span>
                    <span class="flex min-w-0 flex-col gap-1.5">
                      <PaymentChannelFeeBadge :channel="channel" :currency="previewCurrency" />
                      <span v-if="isChannelDisabledForAmount(channel)" class="block text-[10.5px] font-medium leading-snug text-warning">
                        {{ channelAmountLimitHint(channel) }}
                      </span>
                    </span>
                  </button>
                </div>
                <div v-else-if="requiresOnlineChannel && paymentChannels.length === 0" class="text-xs text-muted-foreground">
                  {{ t('checkout.noPaymentChannels') }}
                </div>
              </template>

              <div v-if="!requiresOnlineChannel" class="mt-2 text-xs font-medium text-success">
                {{ t('checkout.walletCoversAll') }}
              </div>
            </template>
          </div>

          <Button
            v-if="!paymentBlocked && !activityQuotaNotice"
            class="mt-6 h-11.5 w-full rounded-[11px] bg-primary font-semibold text-primary-foreground shadow-xs hover:bg-primary/90"
            :disabled="!canSubmit"
            @click="handleSubmit"
          >
            <span>{{ submitting ? t('checkout.submitting') : t('checkout.submitButton') }}</span>
            <ArrowRight v-if="!submitting" class="h-4 w-4" />
          </Button>
          <p class="mt-3 text-xs leading-relaxed text-muted-foreground">{{ t('checkout.submitHint') }}</p>
        </aside>
      </div>
    </div>

    <div v-if="showDiscountLoginModal" class="fixed inset-0 z-[80] flex items-center justify-center bg-black/45 p-4" role="dialog" aria-modal="true">
      <div class="w-full max-w-[360px] rounded-[18px] border bg-card p-5 shadow-xl">
        <h3 class="text-base font-bold text-foreground">登录后享受优惠</h3>
        <p class="mt-1.5 text-sm leading-relaxed text-muted-foreground">当前价格已包含活动优惠，登录后即可按优惠价结算。</p>
        <div class="mt-5 flex flex-col gap-2.5">
          <Button class="h-10 w-full rounded-[10px]" @click="goLoginForDiscount">登录后享受优惠</Button>
          <Button variant="outline" class="h-10 w-full rounded-[10px]" @click="buyAtOriginalPrice">按原价购买</Button>
        </div>
      </div>
    </div>

    <div
      v-if="showActivityQuotaModal && activityQuotaNotice && userAuthStore.isAuthenticated"
      class="fixed inset-0 z-[80] flex items-center justify-center bg-black/45 p-4"
      role="dialog"
      aria-modal="true"
    >
      <div class="w-full max-w-[400px] rounded-[18px] border bg-card p-5 shadow-xl">
        <h3 class="text-base font-bold text-foreground">{{ activityQuotaTitle }}</h3>
        <p class="mt-1.5 text-sm leading-relaxed text-muted-foreground">{{ activityQuotaDescription }}</p>
        <div class="mt-3 rounded-[12px] border bg-background px-3.5 py-3 text-xs text-muted-foreground">
          按原价购买当前 {{ totalItems }} 件：<span class="font-semibold text-foreground">{{ formatPrice(totalAmount, previewCurrency) }}</span>
          <span class="ml-1">（不参与活动与优惠券）</span>
        </div>
        <div class="mt-5 flex flex-col gap-2.5">
          <Button
            v-if="activityQuotaNotice.kind === 'limit' && activityQuotaNotice.remaining > 0"
            class="h-10 w-full rounded-[10px]"
            @click="reduceQuantityForQuota"
          >
            改为购买 {{ activityQuotaNotice.remaining }} 件
          </Button>
          <Button
            :variant="activityQuotaNotice.kind === 'limit' && activityQuotaNotice.remaining > 0 ? 'outline' : 'default'"
            class="h-10 w-full rounded-[10px]"
            @click="buyOriginalForQuota"
          >
            按原价购买 {{ totalItems }} 件
          </Button>
          <Button variant="ghost" class="h-9 w-full rounded-[10px] text-muted-foreground" @click="closeActivityQuotaModal">
            返回修改
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowRight, Check, Info } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass } from '../../utils/alerts'
import ImageCaptcha from './components/captcha/ImageCaptcha.vue'
import TurnstileCaptcha from './components/captcha/TurnstileCaptcha.vue'
import CheckoutManualForm from './components/checkout/CheckoutManualForm.vue'
import EmailTypoInput from '../../components/common/EmailTypoInput.vue'
import PrismEmptyState from './components/PrismEmptyState.vue'
import SmartImage from './components/SmartImage.vue'
import PrismCheckoutSteps from './components/PrismCheckoutSteps.vue'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { useCheckout } from '../../composables/useCheckout'
import PaymentChannelFeeBadge from '@/components/payment/PaymentChannelFeeBadge.vue'
import { usePageSeo } from '../../composables/usePageSeo'

const { t } = useI18n()
usePageSeo({ title: () => t('checkout.title'), canonicalPath: () => '/checkout', noindex: () => true })

const {
  userAuthStore, getLocalizedText, formatPrice, getImageUrl,
  isBuyNowMode, cartItems, totalItems, cartItemKey, checkoutItemImage, itemSkuDisplay,
  itemStockExceeded, itemStockHint,
  checkoutItemCurrencyParts, checkoutItemPriceParts, checkoutItemOriginalPriceParts, checkoutItemHasPriceDiscount, checkoutItemPromotionLabel,
  manualFormProducts, manualFormData, submitAttempted, getManualFieldLabel, getManualFieldPlaceholder, manualFieldError,
  couponCode, isResellerTenant,
  checkoutMode, guestEmail, guestPassword, guestPasswordRequired, guestEmailValid,
  guestCaptchaEnabled, captchaProvider, guestCaptchaPayload, guestTurnstileToken, guestTurnstileSiteKey,
  guestImageCaptchaRef, guestTurnstileRef, handleGuestCaptchaConfigStale,
  previewCurrency, previewOriginal, previewCoupon, previewPromotion, previewWholesale, previewMemberDiscount,
  previewEstimatedTotalParts, hasEstimatedPaymentFee, estimatedPaymentFeeLabel, estimatedPaymentFeeAmountDisplay,
  previewLoading, couponRefreshing, previewStatusText, hasPositiveAmount, formatDiscountPrice, checkoutAlert,
  couponStackBlocked, activityLimitRows, activityQuotaNotice, showActivityQuotaModal,
  activityQuotaTitle, activityQuotaDescription, isOriginalPriceMode, totalAmount,
  closeActivityQuotaModal, openActivityQuotaModal, reduceQuantityForQuota, buyOriginalForQuota, resetOriginalPriceMode,
  showBalanceOption, walletLoading, walletBalance, useBalance, walletOnlyPayment,
  expectedWalletPaidDisplay, expectedOnlinePayWithFeeDisplay, expectedOnlinePayCents,
  requiresOnlineChannel, paymentChannels, selectedChannelId, isChannelDisabledForAmount, channelAmountLimitHint,
  paymentBlocked, paymentBlockedReason,
  handleSelectChannel,
  submitting, canSubmit, handleSubmit,
  preview, showDiscountLoginModal, goLoginForDiscount, buyAtOriginalPrice,
} = useCheckout()

void guestImageCaptchaRef
void guestTurnstileRef
</script>
