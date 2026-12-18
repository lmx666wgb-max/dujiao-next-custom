<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <div v-if="loading" class="prism-stack">
        <div class="theme-skeleton h-20 rounded-[16px]"></div>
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

      <PrismPickupView
        v-else
        :order="order"
        back-to="/me/orders"
        :detail-to="`/orders/${order.order_no}`"
        :downloading="fulfillmentDownloading"
        @download="handleDownloadFulfillment"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import PrismEmptyState from './components/PrismEmptyState.vue'
import PrismPickupView from './components/order/PrismPickupView.vue'
import { useOrderDetail } from '../../composables/useOrderDetail'
import { usePageSeo } from '../../composables/usePageSeo'

const { t } = useI18n()
usePageSeo({ title: () => t('orderPickup.title'), noindex: () => true })

const {
  loading, order, debouncedLoadOrder, fulfillmentDownloading, handleDownloadFulfillment,
} = useOrderDetail()
</script>