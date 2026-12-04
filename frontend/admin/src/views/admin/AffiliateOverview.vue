<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminAffiliateOverview } from '@/api/types'
import { Button } from '@/components/ui/button'
import { notifyError } from '@/utils/notify'
import { formatMoney } from '@/utils/format'
import { adminUrl } from '@/utils/adminBase'

const { t } = useI18n()
const loading = ref(true)
const overview = ref<AdminAffiliateOverview | null>(null)

const fetchOverview = async () => {
  loading.value = true
  try {
    const response = await adminAPI.getAffiliateOverview()
    overview.value = response.data.data
  } catch (err: any) {
    overview.value = null
    notifyError(err?.message || t('admin.affiliatesOverview.loadFailed'))
  } finally {
    loading.value = false
  }
}

const stats = computed(() => {
  const row = overview.value
  if (!row) return []
  return [
    {
      label: t('admin.affiliatesOverview.cards.promoters'),
      value: String(row.total_profiles ?? 0),
      hint: t('admin.affiliatesOverview.cards.activePromoters', { count: row.active_profiles ?? 0 }),
      tone: 'text-status-info-fg',
    },
    {
      label: t('admin.affiliatesOverview.cards.totalCommission'),
      value: formatMoney(row.total_commission, 'USDT'),
      hint: t('admin.affiliatesOverview.cards.commissionBreakdown', {
        pending: row.pending_commission,
        available: row.available_commission,
        withdrawn: row.withdrawn_commission,
      }),
      tone: 'text-status-ok-fg',
    },
    {
      label: t('admin.affiliatesOverview.cards.pendingWithdraw'),
      value: formatMoney(row.pending_withdraw_amount, 'USDT'),
      hint: t('admin.affiliatesOverview.cards.pendingWithdrawHint', { count: row.pending_withdraw_count ?? 0 }),
      tone: 'text-status-warn-fg',
    },
    {
      label: t('admin.affiliatesOverview.cards.pendingRefund'),
      value: formatMoney(row.pending_refund_amount, 'USDT'),
      hint: t('admin.affiliatesOverview.cards.pendingRefundHint', { count: row.pending_refund_count ?? 0 }),
      tone: 'text-status-danger-fg',
    },
  ]
})

onMounted(fetchOverview)
</script>

<template>
  <div class="affiliate-overview space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h1 class="text-2xl font-semibold">{{ t('admin.affiliatesOverview.title') }}</h1>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.affiliatesOverview.subtitle') }}</p>
      </div>
      <Button size="sm" variant="outline" :disabled="loading" @click="fetchOverview">{{ t('admin.common.refresh') }}</Button>
    </div>

    <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
      <div v-for="n in 4" :key="n" class="h-32 animate-pulse rounded-xl border border-border bg-muted/30"></div>
    </div>
    <div v-else-if="!overview" class="rounded-xl border border-border bg-card px-6 py-10 text-center text-sm text-muted-foreground">
      {{ t('admin.affiliatesOverview.loadFailed') }}
    </div>
    <template v-else>
      <div class="affiliate-stats grid gap-4 md:grid-cols-2 xl:grid-cols-4">
        <div v-for="card in stats" :key="card.label" class="affiliate-stat rounded-xl border border-border bg-card p-5 shadow-sm">
          <div class="text-sm text-muted-foreground">{{ card.label }}</div>
          <div class="mt-3 text-2xl font-semibold" :class="card.tone">{{ card.value }}</div>
          <div class="mt-2 text-xs leading-5 text-muted-foreground">{{ card.hint }}</div>
        </div>
      </div>

      <div class="grid gap-4 lg:grid-cols-3">
        <div class="rounded-xl border border-border bg-card p-5 shadow-sm lg:col-span-2">
          <div class="text-base font-semibold">{{ t('admin.affiliatesOverview.performance.title') }}</div>
          <div class="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-4">
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesOverview.performance.clicks') }}</div>
              <div class="mt-1 text-xl font-semibold">{{ overview.click_count ?? 0 }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesOverview.performance.validOrders') }}</div>
              <div class="mt-1 text-xl font-semibold">{{ overview.valid_order_count ?? 0 }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesOverview.performance.conversion') }}</div>
              <div class="mt-1 text-xl font-semibold">{{ overview.conversion_rate ?? 0 }}%</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesOverview.performance.paidWithdraw') }}</div>
              <div class="mt-1 text-xl font-semibold">{{ formatMoney(overview.paid_withdraw_amount, 'USDT') }}</div>
            </div>
          </div>
        </div>

        <div class="rounded-xl border border-border bg-card p-5 shadow-sm">
          <div class="text-base font-semibold">{{ t('admin.affiliatesOverview.quick.title') }}</div>
          <div class="mt-4 space-y-2">
            <a :href="adminUrl('/affiliates/users')" target="_blank" rel="noopener" class="block rounded-lg border border-border px-3 py-2 text-sm hover:bg-muted/40">
              {{ t('admin.affiliatesOverview.quick.users') }}
            </a>
            <a :href="adminUrl('/affiliates/commissions')" target="_blank" rel="noopener" class="block rounded-lg border border-border px-3 py-2 text-sm hover:bg-muted/40">
              {{ t('admin.affiliatesOverview.quick.commissions') }}
            </a>
            <a :href="adminUrl('/affiliates/withdraws')" target="_blank" rel="noopener" class="block rounded-lg border border-border px-3 py-2 text-sm hover:bg-muted/40">
              {{ t('admin.affiliatesOverview.quick.withdraws') }}
            </a>
          </div>
        </div>
      </div>

      <div
        v-if="overview.pending_refund_count > 0"
        class="rounded-xl border border-status-danger-border bg-status-danger-bg px-5 py-4 text-sm text-status-danger-fg"
      >
        <div class="font-semibold">{{ t('admin.affiliatesOverview.refundAlert.title') }}</div>
        <p class="mt-1 leading-6">{{ t('admin.affiliatesOverview.refundAlert.body', { count: overview.pending_refund_count, amount: overview.pending_refund_amount }) }}</p>
        <a :href="adminUrl('/affiliates/withdraws')" target="_blank" rel="noopener" class="mt-2 inline-flex font-medium underline underline-offset-4">
          {{ t('admin.affiliatesOverview.refundAlert.action') }}
        </a>
      </div>
    </template>
  </div>
</template>
