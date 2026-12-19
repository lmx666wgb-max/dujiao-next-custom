<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <!-- 游客鉴权表单 -->
      <section v-if="viewState === 'auth'" class="prism-card mx-auto max-w-xl rounded-[16px] bg-card p-4 md:p-5">
        <h1 class="text-lg font-bold">{{ t('orderPickup.title') }}</h1>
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
        <RouterLink to="/guest/orders" class="mt-4 inline-flex text-xs font-semibold text-primary hover:underline">
          {{ t('orderPickup.backToSearch') }}
        </RouterLink>
      </section>

      <div v-else-if="viewState === 'loading'" class="prism-stack">
        <div class="theme-skeleton h-20 rounded-[16px]"></div>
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

      <PrismPickupView
        v-else-if="viewState === 'detail' && order"
        :order="order"
        back-to="/guest/orders"
        :detail-to="`/guest/orders/${order.order_no}`"
        is-guest
        :downloading="fulfillmentDownloading"
        @download="handleDownloadFulfillment"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmailTypoInput from '../../components/common/EmailTypoInput.vue'
import PrismEmptyState from './components/PrismEmptyState.vue'
import PrismPickupView from './components/order/PrismPickupView.vue'
import { useGuestOrderDetail } from '../../features/guest-orders/useGuestOrderDetail'
import { usePageSeo } from '../../composables/usePageSeo'

const { t } = useI18n()
usePageSeo({ title: () => t('orderPickup.title'), noindex: () => true })

const {
  order, authError, auth, viewState, guestPasswordRequired, handleAuthSubmit, clearAuth,
  fulfillmentDownloading, handleDownloadFulfillment,
} = useGuestOrderDetail()
</script>