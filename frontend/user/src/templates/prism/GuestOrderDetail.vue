<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <div class="prism-page-head flex flex-wrap items-end justify-between gap-4 border-b pb-4">
        <div>
          <h1 class="at-h1">{{ t('guestOrderDetail.title') }}</h1>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('guestOrderDetail.subtitle') }}</p>
        </div>
        <RouterLink to="/guest/orders" class="theme-pill-link pl-2.5 pr-3.5">
          <ChevronLeft class="h-3.5 w-3.5" aria-hidden="true" />
          {{ t('guestOrderDetail.backSearch') }}
        </RouterLink>
      </div>

      <!-- 游客鉴权表单 -->
      <section v-if="viewState === 'auth'" class="prism-card mx-auto max-w-xl rounded-[16px] bg-card p-4 md:p-5">
        <h2 class="text-lg font-bold">{{ t('guestOrderDetail.authTitle') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ guestPasswordRequired ? t('guestOrderDetail.authHint') : t('guestOrderDetail.authHintEmailOnly') }}</p>
        <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
          <EmailTypoInput
              enforce-allowed-domain v-model="auth.email" type="email" class="h-11 rounded-[12px]" :placeholder="t('guestOrders.emailPlaceholder')" @keydown.enter="handleAuthSubmit" />
          <Input v-if="guestPasswordRequired" v-model="auth.order_password" type="password" class="h-11 rounded-[12px]" :placeholder="t('guestOrders.passwordPlaceholder')" @keydown.enter="handleAuthSubmit" />
        </div>
        <Alert v-if="authError" variant="destructive" class="mt-4">
          <AlertDescription>{{ authError }}</AlertDescription>
        </Alert>
        <div class="mt-5 flex items-center gap-3">
          <Button class="h-10.5 rounded-[11px] bg-primary px-6 font-semibold text-primary-foreground shadow-xs hover:bg-primary/90" @click="handleAuthSubmit">
            {{ t('guestOrderDetail.authSubmit') }}
          </Button>
          <Button type="button" variant="link" class="h-auto p-0 text-xs text-muted-foreground hover:text-foreground" @click="clearAuth">
            {{ t('guestOrderDetail.authClear') }}
          </Button>
        </div>
      </section>

      <div v-else-if="viewState === 'loading'" class="prism-stack">
        <div class="theme-skeleton h-28 rounded-[16px]"></div>
        <div class="theme-skeleton h-64 rounded-[16px]"></div>
      </div>

      <PrismEmptyState
        v-else-if="viewState === 'empty'"
        size="page"
        icon="alert"
        :title="t('guestOrderDetail.notFound')"
        :description="t('emptyState.orderMissingHint')"
        :action-label="t('guestOrderDetail.backSearch')"
        action-to="/guest/orders"
      />

      <div v-else-if="viewState === 'detail' && order" class="prism-stack">
        <!-- 订单摘要 -->
        <section class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="flex min-w-0 items-start gap-3">
              <div class="prism-order-thumb">{{ t('orderPickup.summaryBadge') }}</div>
              <div class="min-w-0">
                <div class="break-all font-mono text-[13px] font-semibold text-foreground">{{ order.order_no }}</div>
                <div class="mt-1 text-[11px] text-muted-foreground">
                  {{ summaryCountText }}
                </div>
                <div v-if="order.guest_email" class="mt-0.5 break-all text-[11px] text-muted-foreground">
                  {{ t('orderPickup.summaryEmail') }}：{{ order.guest_email }}
                </div>
              </div>
              <Badge :variant="statusVariant(order.status)" size="sm" class="shrink-0">
                {{ statusLabel(order.status) }}
              </Badge>
            </div>
            <div class="flex items-end justify-between gap-4 md:shrink-0 md:flex-col md:items-end md:gap-2">
              <div class="md:text-right">
                <div class="text-[11px] text-muted-foreground">{{ t('orderDetail.amountTotal') }}</div>
                <div class="mt-1 text-xl font-bold leading-none tracking-[-0.025em] tabular-nums text-foreground md:text-2xl">
                  {{ formatMoney(order.total_amount, order.currency) }}
                </div>
              </div>
              <Button
                v-if="order.status === 'pending_payment'"
                as-child
                size="sm"
                class="rounded-[10px] bg-primary px-4 font-semibold text-primary-foreground hover:bg-primary/90"
              >
                <RouterLink :to="`/pay?guest=1&order_no=${order.order_no}`">{{ t('orders.payNow') }}</RouterLink>
              </Button>
            </div>
          </div>
        </section>

        <PrismOrderDetailSections
          :order="order"
          :pickup-to="`/guest/orders/${order.order_no}/pickup`"
          is-guest
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeft } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmailTypoInput from '../../components/common/EmailTypoInput.vue'
import PrismEmptyState from './components/PrismEmptyState.vue'
import PrismOrderDetailSections from './components/order/PrismOrderDetailSections.vue'
import { useGuestOrderDetail } from '../../features/guest-orders/useGuestOrderDetail'
import { useOrderDelivery } from '../../composables/useOrderDelivery'
import { usePageSeo } from '../../composables/usePageSeo'

const { t } = useI18n()
usePageSeo({ title: () => t('guestOrderDetail.title'), noindex: () => true })

const {
  order, authError, auth, viewState, guestPasswordRequired, handleAuthSubmit, clearAuth,
} = useGuestOrderDetail()

const { totalQuantity, deliveredQuantity, statusLabel, statusVariant, formatMoney } = useOrderDelivery(order)

const summaryCountText = computed(() => {
  if (deliveredQuantity.value > 0) {
    return t('orderPickup.summaryCount', { total: totalQuantity.value, delivered: deliveredQuantity.value })
  }
  return t('orderPickup.summaryCountNone', { total: totalQuantity.value })
})
</script>