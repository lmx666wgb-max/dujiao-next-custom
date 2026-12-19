<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <div class="prism-page-head border-b pb-4">
        <h1 class="at-h1">{{ t('guestOrders.title') }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ guestPasswordRequired ? t('guestOrders.subtitle') : t('guestOrders.subtitleEmailOnly') }}</p>
      </div>

      <!-- 查询表单卡 -->
      <section class="prism-card prism-page-head prism-card-pad rounded-[16px] bg-card">
        <div
          v-if="hasSavedAuth && !savedTypoVisible"
          class="mb-3 flex flex-col justify-between gap-2 rounded-[12px] border bg-background px-4 py-2.5 text-xs text-muted-foreground sm:flex-row sm:items-center"
        >
          <span class="break-all">{{ t('guestOrders.savedHint', { email: savedAuth.email || '-' }) }}</span>
          <Button type="button" variant="link" class="h-auto shrink-0 p-0 text-xs font-medium text-foreground" @click="handleClearSaved">
            {{ t('guestOrders.clearSaved') }}
          </Button>
        </div>

        <div class="grid grid-cols-1 gap-3" :class="guestPasswordRequired ? 'md:grid-cols-4' : 'md:grid-cols-3'">
          <EmailTypoInput
              enforce-allowed-domain
            ref="emailTypoRef"
            v-model="email"
            type="email"
            class="h-11 rounded-[12px]"
            eager
            :placeholder="t('guestOrders.emailPlaceholder')"
            @keydown.enter="handleSearch"
            @ignore="ignoreSavedEmailTypo"
            @apply="applySavedEmailFix"
          />
          <Input v-if="guestPasswordRequired" v-model="orderPassword" type="password" class="h-11 rounded-[12px]" :placeholder="t('guestOrders.passwordPlaceholder')" @keydown.enter="handleSearch" />
          <Input v-model="orderNo" type="text" class="h-11 rounded-[12px]" :placeholder="t('guestOrders.orderNoPlaceholder')" @keydown.enter="handleSearch" />
          <Button
            :disabled="loading"
            class="h-11 rounded-[11px] bg-primary px-6 font-semibold text-primary-foreground shadow-xs hover:bg-primary/90"
            @click="handleSearch"
          >
            <Search class="h-4 w-4" />
            {{ loading ? t('guestOrders.searching') : t('guestOrders.search') }}
          </Button>
        </div>

        <p class="mt-3 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs text-muted-foreground">
          <template v-if="searchedEmail">
            <span>{{ t('emailTypo.currentQuery') }}：</span>
            <span
              class="rounded-md px-1.5 py-0.5 font-mono text-[11px] font-medium"
              :class="searchedEmailTypo ? 'bg-amber-100 text-amber-800 dark:bg-amber-950/40 dark:text-amber-200' : 'bg-secondary text-foreground'"
            >{{ searchedEmail }}</span>
            <span aria-hidden="true">·</span>
          </template>
          <span>{{ guestPasswordRequired ? t('guestOrders.tip') : t('guestOrders.tipEmailOnly') }}</span>
        </p>
        <Alert v-if="error" variant="destructive" class="mt-4">
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </section>

      <PrismEmptyState
        v-if="orders.length === 0 && !loading"
        size="page"
        icon="order"
        :title="emptyMessage"
        :description="emptyDescription"
        :action-label="t('emptyState.goProducts')"
        action-to="/"
      />

      <div v-else class="prism-stack">
        <article
          v-for="order in orders"
          :key="order.order_no"
          class="prism-card prism-card-pad rounded-[16px] bg-card transition-colors hover:border-primary/30"
        >
          <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between md:gap-4">
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2 md:justify-start md:gap-3">
                <div class="min-w-0 break-all font-mono text-[11px] text-muted-foreground md:break-normal md:text-xs">
                  {{ t('orders.orderNo') }}：<span class="font-semibold text-foreground">{{ order.order_no }}</span>
                </div>
                <Badge :variant="statusVariant(order.status)" size="sm" class="shrink-0">
                  {{ statusLabel(order.status) }}
                </Badge>
              </div>

              <div v-if="orderItems(order).length" class="mt-2 space-y-1">
                <div
                  v-for="(item, index) in orderItems(order)"
                  :key="`${order.order_no}-${index}`"
                  class="flex items-start justify-between gap-3 text-xs md:text-sm"
                >
                  <span class="min-w-0 break-words text-foreground">{{ itemTitle(item) }}</span>
                  <span class="shrink-0 font-mono text-[11px] text-muted-foreground md:text-xs">× {{ item.quantity || 1 }}</span>
                </div>
              </div>

              <div class="mt-2.5 flex items-end justify-between gap-3">
                <div>
                  <div class="text-lg font-bold leading-none tracking-[-0.02em] tabular-nums text-foreground md:text-xl">
                    {{ formatMoney(order.total_amount, order.currency) }}
                  </div>
                  <div class="mt-1.5 font-mono text-[11px] text-muted-foreground md:text-xs">{{ formatDate(order.created_at) }}</div>
                </div>
              </div>
            </div>

            <div class="flex w-full flex-wrap items-center gap-2.5 md:w-auto md:shrink-0 md:justify-end">
              <Badge v-if="requiresLogin(order)" variant="neutral" size="sm" class="mr-auto md:mr-0">
                {{ t('guestOrders.accountOrder') }}
              </Badge>
              <RouterLink
                v-if="requiresLogin(order)"
                :to="loginLink(order)"
                class="inline-flex h-10 flex-1 items-center justify-center rounded-[10px] bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 md:flex-none"
              >
                {{ t('guestOrders.loginToView') }}
              </RouterLink>
              <template v-else>
                <RouterLink
                  v-if="canGuestPay(order)"
                  :to="`/pay?guest=1&order_no=${order.order_no}`"
                  class="inline-flex h-10 flex-1 items-center justify-center rounded-[10px] bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 md:flex-none"
                >
                  {{ t('guestOrders.payNow') }}
                </RouterLink>
                <RouterLink
                  v-if="canViewPickup(order.status)"
                  :to="{ name: 'guest-order-pickup', params: { order_no: order.order_no } }"
                  class="inline-flex h-10 flex-1 items-center justify-center rounded-[10px] bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 md:flex-none"
                >
                  {{ t('orderPickup.viewDelivered') }}
                </RouterLink>
                <RouterLink
                  :to="{ name: 'guest-order-detail', params: { order_no: order.order_no } }"
                  class="inline-flex h-10 shrink-0 items-center justify-center rounded-[10px] border bg-card px-4 text-xs font-semibold text-foreground transition-colors hover:border-primary/40"
                  :class="canGuestPay(order) || canViewPickup(order.status) ? '' : 'flex-1 bg-primary text-primary-foreground border-transparent shadow-xs hover:opacity-90 md:flex-none'"
                >
                  {{ t('guestOrders.viewDetails') }}
                </RouterLink>
              </template>
            </div>
          </div>
        </article>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import EmailTypoInput from '../../components/common/EmailTypoInput.vue'
import PrismEmptyState from './components/PrismEmptyState.vue'
import { useGuestOrders } from '../../features/guest-orders/useGuestOrders'
import { usePageSeo } from '../../composables/usePageSeo'
import { canViewPickupByStatus } from '../../composables/useOrderDelivery'

const { t } = useI18n()
usePageSeo({ title: () => t('guestOrders.title'), noindex: () => true })

const {
  savedAuth, email, orderPassword, orderNo, loading, error, orders, searchedEmail,
  hasSavedAuth, savedTypoVisible, searchedEmailTypo, ignoreSavedEmailTypo, applySavedEmailFix,
  guestPasswordRequired,
  clearSaved, handleSearch, emptyMessage, emptyDescription,
  statusLabel, statusVariant, formatMoney, orderItems, itemTitle,
  requiresLogin, canGuestPay, loginLink, formatDate,
} = useGuestOrders()

const canViewPickup = (status?: string) => canViewPickupByStatus(status)

const emailTypoRef = ref<{
  reset?: () => void
} | null>(null)

const handleClearSaved = () => {
  emailTypoRef.value?.reset?.()
  clearSaved()
}
</script>