<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <BreadcrumbNav
        class="mb-3 md:mb-4"
        :items="[
          { label: t('nav.home'), to: '/' },
          { label: t('orders.title'), to: '/me/orders' },
          { label: t('orderDetail.title') },
        ]"
      />

      <div class="prism-page-head border-b pb-4">
        <h1 class="at-h1">{{ t('orderDetail.title') }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('orderDetail.subtitle') }}</p>
      </div>

      <!-- 骨架屏 -->
      <div v-if="loading" class="prism-stack">
        <div class="prism-card prism-card-pad space-y-4 rounded-[16px] bg-card">
          <div class="flex flex-col justify-between gap-4 md:flex-row md:items-center">
            <div class="space-y-2">
              <div class="h-3 w-20 rounded theme-skeleton"></div>
              <div class="h-5 w-56 rounded theme-skeleton"></div>
            </div>
            <div class="h-7 w-24 rounded-full theme-skeleton"></div>
          </div>
          <div class="grid grid-cols-2 gap-4 border-t pt-4 md:grid-cols-4">
            <div v-for="i in 4" :key="i" class="space-y-2">
              <div class="h-3 w-16 rounded theme-skeleton"></div>
              <div class="h-4 w-24 rounded theme-skeleton"></div>
            </div>
          </div>
        </div>
        <div class="theme-skeleton h-64 rounded-[16px]"></div>
      </div>

      <PrismEmptyState
        v-else-if="!order"
        size="page"
        icon="alert"
        :title="t('orderDetail.notFound')"
        :description="t('emptyState.orderMissingHint')"
        :action-label="t('errorBoundary.retry')"
        @action="debouncedLoadOrder()"
      />

      <div v-else class="prism-stack">
        <!-- 订单摘要 -->
        <section class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="flex flex-col gap-4 md:flex-row md:items-center md:justify-between">
            <div class="flex min-w-0 items-start gap-3">
              <div class="prism-order-thumb">{{ t('orderPickup.summaryBadge') }}</div>
              <div class="min-w-0">
                <div class="break-all font-mono text-[13px] font-semibold text-foreground">{{ order.order_no }}</div>
                <div class="mt-1 text-[11px] text-muted-foreground">{{ summaryCountText }}</div>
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
              <div v-if="order.status === 'pending_payment'" class="flex flex-wrap items-center gap-2">
                <Button
                  as-child
                  size="sm"
                  class="rounded-[10px] bg-primary px-4 font-semibold text-primary-foreground hover:bg-primary/90"
                >
                  <RouterLink :to="`/pay?order_no=${order.order_no}`">{{ t('orderDetail.payNow') }}</RouterLink>
                </Button>
                <Button
                  v-if="!order.guest_email"
                  variant="destructive"
                  size="sm"
                  class="rounded-[10px] px-4"
                  @click="cancelOrder"
                >
                  {{ t('orderDetail.cancel') }}
                </Button>
              </div>
            </div>
          </div>
        </section>

        <PrismOrderDetailSections
          :order="order"
          :pickup-to="`/orders/${order.order_no}/pickup`"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import PrismEmptyState from './components/PrismEmptyState.vue'
import BreadcrumbNav from './components/BreadcrumbNav.vue'
import PrismOrderDetailSections from './components/order/PrismOrderDetailSections.vue'
import { useOrderDetail } from '../../composables/useOrderDetail'
import { useOrderDelivery } from '../../composables/useOrderDelivery'
import { usePageSeo } from '../../composables/usePageSeo'

const { t } = useI18n()
usePageSeo({ title: () => t('orderDetail.title'), noindex: () => true })

const { loading, order, debouncedLoadOrder, cancelOrder } = useOrderDetail()

const { totalQuantity, deliveredQuantity, statusLabel, statusVariant, formatMoney } = useOrderDelivery(order)

const summaryCountText = computed(() => {
  if (deliveredQuantity.value > 0) {
    return t('orderPickup.summaryCount', { total: totalQuantity.value, delivered: deliveredQuantity.value })
  }
  return t('orderPickup.summaryCountNone', { total: totalQuantity.value })
})
</script>