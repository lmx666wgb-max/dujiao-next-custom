<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminAffiliateWithdraw } from '@/api/types'
import {
  AFFILIATE_WITHDRAW_STATUS_PAID,
  AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW,
  AFFILIATE_WITHDRAW_STATUS_REJECTED,
} from '@/constants/affiliate'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { confirmAction } from '@/utils/confirm'
import { notifyError, notifySuccess } from '@/utils/notify'
import { toRFC3339, formatDate } from '@/utils/format'
import { adminUrl } from '@/utils/adminBase'

const { t } = useI18n()
const loading = ref(true)
const exporting = ref(false)
const { refreshing, refreshList } = useListRefresh()
const operating = ref(false)
const rows = ref<AdminAffiliateWithdraw[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const filters = reactive({
  keyword: '',
  affiliateProfileId: '',
  status: '__all__',
  createdFrom: '',
  createdTo: '',
})

const detailsOpen = ref(false)
const selectedRow = ref<AdminAffiliateWithdraw | null>(null)
const rejectOpen = ref(false)
const rejectTarget = ref<AdminAffiliateWithdraw | null>(null)
const rejectReason = ref('')
const rejectSubmitting = ref(false)
const payOpen = ref(false)
const payTarget = ref<AdminAffiliateWithdraw | null>(null)
const payoutTxID = ref('')
const payoutReference = ref('')
const paySubmitting = ref(false)

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)
const resolveAffiliateUserID = (item: AdminAffiliateWithdraw) => Number(item?.affiliate_profile?.user_id || item?.affiliate_profile?.user?.id || 0)
const pendingRefundAmount = (item: AdminAffiliateWithdraw | null) => Number(item?.refunded_commission_amount || 0)
const hasPendingRefund = (item: AdminAffiliateWithdraw | null) => pendingRefundAmount(item) > 0
const processorName = (item: AdminAffiliateWithdraw) =>
  (typeof item?.processor === 'object' ? item?.processor?.username : item?.processor) || '-'

const isUSDTChannel = (channel?: string) => ['usdt', 'usdt_trc20', 'trc20', 'usdt-trc20'].includes(String(channel || '').toLowerCase())
const channelLabel = (channel?: string) => {
  if (isUSDTChannel(channel)) return 'USDT-TRC20'
  if (String(channel || '').toLowerCase() === 'alipay' || channel === '支付宝') return '支付宝'
  return channel || '-'
}
const amountText = (value: unknown, currency?: string) => {
  const parsed = Number(value)
  const number = Number.isFinite(parsed) ? parsed.toFixed(2) : '0.00'
  return `${number} ${currency || 'CNY'}`
}
const grossText = (item: AdminAffiliateWithdraw) =>
  amountText(item.gross_amount ?? item.amount, item.gross_currency || 'CNY')
const feeText = (item: AdminAffiliateWithdraw) => {
  const fee = Number(item.fee_amount || 0)
  if (!Number.isFinite(fee) || fee <= 0) return '-'
  return amountText(fee, item.fee_currency || 'CNY')
}
const netText = (item: AdminAffiliateWithdraw) =>
  amountText(item.net_amount ?? item.amount, item.net_currency || 'CNY')
const rateText = (item: AdminAffiliateWithdraw) => {
  const userRate = Number(item.effective_rate || 0)
  if (!isUSDTChannel(item.channel) || !Number.isFinite(userRate) || userRate <= 0) return '-'
  return `¥${userRate.toFixed(4)}`
}

const buildQueryParams = () => ({
  keyword: filters.keyword || undefined,
  affiliate_profile_id: filters.affiliateProfileId || undefined,
  status: normalizeFilterValue(filters.status) || undefined,
  created_from: toRFC3339(filters.createdFrom),
  created_to: toRFC3339(filters.createdTo),
})

const fetchRows = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getAffiliateWithdraws({
      page,
      page_size: pagination.value.page_size,
      ...buildQueryParams(),
    })
    rows.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
  } catch {
    if (!options.preserveRows) rows.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const handleSearch = () => {
  fetchRows(1, { preserveRows: true })
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const refreshCurrentPage = () => {
  refreshList(() => fetchRows(pagination.value.page, { preserveRows: true }))
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchRows(page)
}

const pageSizeOptions = [10, 20, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchRows(1)
}

const statusLabel = (status?: string) => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return t('admin.affiliatesWithdraws.status.pendingReview')
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return t('admin.affiliatesWithdraws.status.rejected')
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return t('admin.affiliatesWithdraws.status.paid')
  return status || '-'
}

const statusClass = (status?: string) => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return 'border-zinc-200 bg-zinc-50 text-zinc-700'
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  return 'border-border bg-muted/30 text-muted-foreground'
}

const openDetails = (row: AdminAffiliateWithdraw) => {
  selectedRow.value = row
  detailsOpen.value = true
}

const openReject = (row: AdminAffiliateWithdraw) => {
  rejectTarget.value = row
  rejectReason.value = ''
  rejectOpen.value = true
}

const submitReject = async () => {
  const target = rejectTarget.value
  const reason = rejectReason.value.trim()
  if (!target || !reason) return
  rejectSubmitting.value = true
  try {
    await adminAPI.rejectAffiliateWithdraw(target.id, { reason })
    notifySuccess(t('admin.affiliatesWithdraws.actions.rejectSuccess'))
    rejectOpen.value = false
    rejectTarget.value = null
    await fetchRows(pagination.value.page)
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesWithdraws.actions.rejectFailed'))
  } finally {
    rejectSubmitting.value = false
  }
}

const openPay = (row: AdminAffiliateWithdraw) => {
  payTarget.value = row
  payoutTxID.value = ''
  payoutReference.value = ''
  payOpen.value = true
}

const submitPay = async () => {
  const target = payTarget.value
  if (!target) return
  if (isUSDTChannel(target.channel) && !/^[0-9a-fA-F]{64}$/.test(payoutTxID.value.trim())) {
    notifyError('USDT-TRC20 打款必须填写 64 位 TxID')
    return
  }
  const confirmed = await confirmAction({
    description: hasPendingRefund(target)
      ? t('admin.affiliatesWithdraws.actions.payConfirmWithRefund', { id: target.id, amount: target.refunded_commission_amount })
      : t('admin.affiliatesWithdraws.actions.payConfirm', { id: target.id }),
  })
  if (!confirmed) return
  paySubmitting.value = true
  try {
    await adminAPI.payAffiliateWithdraw(target.id, {
      payout_txid: payoutTxID.value.trim(),
      payout_reference: payoutReference.value.trim(),
    })
    notifySuccess(t('admin.affiliatesWithdraws.actions.paySuccess'))
    payOpen.value = false
    payTarget.value = null
    await fetchRows(pagination.value.page)
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesWithdraws.actions.payFailed'))
  } finally {
    paySubmitting.value = false
  }
}

const payWithdraw = async (row: AdminAffiliateWithdraw) => {
  openPay(row)
}

const exportCSV = async () => {
  exporting.value = true
  try {
    const response = await adminAPI.exportAffiliateWithdraws(buildQueryParams())
    const blob = new Blob([response.data], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const timestamp = new Date().toISOString().replace(/[:.]/g, '-')
    link.href = url
    link.download = `affiliate-withdraws_${timestamp}.csv`
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesWithdraws.exportFailed'))
  } finally {
    exporting.value = false
  }
}

onMounted(() => {
  fetchRows()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-2xl font-semibold">{{ t('admin.affiliatesWithdraws.title') }}</h1>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-full md:w-56">
          <Input v-model="filters.keyword" :placeholder="t('admin.affiliatesWithdraws.filters.keyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Input v-model="filters.affiliateProfileId" :placeholder="t('admin.affiliatesWithdraws.filters.profileId')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-48">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.affiliatesWithdraws.filters.statusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.affiliatesWithdraws.filters.statusAll') }}</SelectItem>
              <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW">{{ t('admin.affiliatesWithdraws.status.pendingReview') }}</SelectItem>
              <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_REJECTED">{{ t('admin.affiliatesWithdraws.status.rejected') }}</SelectItem>
              <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_PAID">{{ t('admin.affiliatesWithdraws.status.paid') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="w-full md:w-40">
          <Input v-model="filters.createdFrom" type="date" :aria-label="t('admin.affiliatesWithdraws.filters.createdFrom')" @change="handleSearch" />
        </div>
        <div class="w-full md:w-40">
          <Input v-model="filters.createdTo" type="date" :aria-label="t('admin.affiliatesWithdraws.filters.createdTo')" @change="handleSearch" />
        </div>
        <div class="flex-1"></div>
        <Button size="sm" variant="outline" :disabled="exporting" @click="exportCSV">{{ t('admin.common.exportCsv') }}</Button>
        <Button size="sm" variant="outline" :disabled="refreshing" @click="refreshCurrentPage">{{ t('admin.common.refresh') }}</Button>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table class="min-w-[1580px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesWithdraws.table.id') }}</TableHead>
            <TableHead class="min-w-[100px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.user') }}</TableHead>
            <TableHead class="px-6 py-3">申请金额</TableHead>
            <TableHead class="px-6 py-3">手续费</TableHead>
            <TableHead class="px-6 py-3">实际到账</TableHead>
            <TableHead class="px-6 py-3">用户汇率</TableHead>
            <TableHead class="min-w-[100px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.channel') }}</TableHead>
            <TableHead class="min-w-[160px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.account') }}</TableHead>
            <TableHead class="min-w-[90px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.status') }}</TableHead>
            <TableHead class="min-w-[130px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.refund') }}</TableHead>
            <TableHead class="min-w-[160px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.rejectReason') }}</TableHead>
            <TableHead class="min-w-[100px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.processedBy') }}</TableHead>
            <TableHead class="min-w-[100px] px-6 py-3">{{ t('admin.affiliatesWithdraws.table.createdAt') }}</TableHead>
            <TableHead class="min-w-[150px] px-6 py-3 text-right">{{ t('admin.affiliatesWithdraws.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="14" class="p-0">
              <TableSkeleton :columns="14" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="rows.length === 0">
            <TableCell colspan="14" class="px-6 py-8 text-center text-muted-foreground">{{ t('admin.affiliatesWithdraws.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="item in rows" :key="item.id" class="hover:bg-muted/30">
            <TableCell class="px-6 py-4">
              <IdCell :value="item.id" />
            </TableCell>
            <TableCell class="min-w-[100px] px-6 py-4 text-xs text-muted-foreground">
              <div class="text-foreground">
                <span class="break-words">{{ item?.affiliate_profile?.user?.display_name || '-' }}</span>
              </div>
              <div v-if="item?.affiliate_profile?.user?.email" class="mt-0.5 break-all">{{ item.affiliate_profile.user.email }}</div>
              <div class="mt-0.5 break-all">
                <a
                  v-if="resolveAffiliateUserID(item) > 0"
                  :href="userDetailLink(resolveAffiliateUserID(item))"
                  target="_blank"
                  rel="noopener"
                  class="font-mono text-primary underline-offset-4 hover:underline"
                >
                  #{{ resolveAffiliateUserID(item) }}
                </a>
                <span v-else class="font-mono text-foreground">-</span>
                <span class="ml-1 font-mono text-muted-foreground">/ {{ item?.affiliate_profile?.code || '-' }}</span>
              </div>
            </TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ grossText(item) }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-muted-foreground">{{ feeText(item) }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs font-semibold text-foreground">{{ netText(item) }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-primary">{{ rateText(item) }}</TableCell>
            <TableCell class="min-w-[100px] px-6 py-4 text-xs text-foreground break-words">{{ channelLabel(item.channel) }}</TableCell>
            <TableCell class="min-w-[160px] px-6 py-4 text-xs text-muted-foreground break-all">{{ item.account || '-' }}</TableCell>
            <TableCell class="min-w-[90px] px-6 py-4 text-xs">
              <span class="inline-flex rounded-full border px-2.5 py-1 text-xs" :class="statusClass(item.status)">
                {{ statusLabel(item.status) }}
              </span>
            </TableCell>
            <TableCell class="min-w-[130px] px-6 py-4 text-xs">
              <div v-if="item.has_refunded_orders" class="space-y-1">
                <span class="inline-flex rounded-full border border-status-danger-border bg-status-danger-bg px-2 py-0.5 text-[11px] text-status-danger-fg">
                  {{ t('admin.affiliatesWithdraws.refund.badge') }}
                </span>
                <div v-if="hasPendingRefund(item)" class="font-mono text-[11px] text-status-danger-fg">
                  {{ t('admin.affiliatesWithdraws.refund.pending', { amount: item.refunded_commission_amount }) }}
                </div>
              </div>
              <span v-else class="text-muted-foreground">-</span>
            </TableCell>
            <TableCell class="min-w-[160px] px-6 py-4 text-xs text-muted-foreground break-words">{{ item.reject_reason || '-' }}</TableCell>
            <TableCell class="min-w-[100px] px-6 py-4 text-xs text-muted-foreground">
              <div class="break-words">{{ processorName(item) }}</div>
              <div class="mt-0.5">{{ formatDate(item.processed_at) || '-' }}</div>
            </TableCell>
            <TableCell class="min-w-[100px] px-6 py-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            <TableCell class="min-w-[150px] px-6 py-4 text-right">
              <div class="flex flex-wrap items-center justify-end gap-2">
                <Button size="sm" variant="ghost" @click="openDetails(item)">{{ t('admin.affiliatesWithdraws.actions.details') }}</Button>
                <template v-if="item.status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW">
                  <Button size="sm" variant="outline" :disabled="operating" @click="openReject(item)">
                    {{ t('admin.affiliatesWithdraws.actions.reject') }}
                  </Button>
                  <Button size="sm" :disabled="operating" @click="payWithdraw(item)">
                    {{ t('admin.affiliatesWithdraws.actions.pay') }}
                  </Button>                </template>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <ListPagination
        :page="pagination.page"
        :total-page="pagination.total_page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :page-size-options="pageSizeOptions"
        @change-page="changePage"
        @change-page-size="changePageSize"
      />
    </div>

    <Dialog v-model:open="detailsOpen">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-2xl p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.affiliatesWithdraws.detail.title', { id: selectedRow?.id }) }}</DialogTitle>
        </DialogHeader>
        <div v-if="selectedRow" class="space-y-4 text-sm">
          <div class="grid grid-cols-2 gap-3">
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.user') }}</div>
              <div class="mt-1 break-all">{{ selectedRow?.affiliate_profile?.user?.email || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">申请金额</div>
              <div class="mt-1 font-mono">{{ grossText(selectedRow) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">手续费</div>
              <div class="mt-1 font-mono">{{ feeText(selectedRow) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">实际到账</div>
              <div class="mt-1 font-mono font-semibold">{{ netText(selectedRow) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">扣减金额</div>
              <div class="mt-1 font-mono">{{ amountText(selectedRow.debit_amount ?? selectedRow.amount, 'CNY') }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">市场汇率 / 用户汇率</div>
              <div class="mt-1 font-mono">{{ Number(selectedRow.market_rate || 0).toFixed(4) }} / {{ rateText(selectedRow) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.channel') }}</div>
              <div class="mt-1">{{ selectedRow.channel || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.account') }}</div>
              <div class="mt-1 break-all">{{ selectedRow.account || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.status') }}</div>
              <div class="mt-1">{{ statusLabel(selectedRow.status) }}</div>
            </div>
            <div v-if="selectedRow.payout_txid" class="col-span-2">
              <div class="text-xs text-muted-foreground">打款 TxID</div>
              <div class="mt-1 break-all font-mono text-xs">{{ selectedRow.payout_txid }}</div>
            </div>
            <div v-if="selectedRow.payout_reference" class="col-span-2">
              <div class="text-xs text-muted-foreground">打款参考号</div>
              <div class="mt-1 break-all font-mono text-xs">{{ selectedRow.payout_reference }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.createdAt') }}</div>
              <div class="mt-1">{{ formatDate(selectedRow.created_at) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.processedBy') }}</div>
              <div class="mt-1">{{ processorName(selectedRow) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.detail.processedAt') }}</div>
              <div class="mt-1">{{ formatDate(selectedRow.processed_at) || '-' }}</div>
            </div>
          </div>

          <div v-if="selectedRow.reject_reason" class="rounded-lg border border-border bg-muted/30 px-3 py-2">
            <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.table.rejectReason') }}</div>
            <div class="mt-1 whitespace-pre-wrap">{{ selectedRow.reject_reason }}</div>
          </div>

          <div v-if="selectedRow.has_refunded_orders" class="rounded-lg border border-status-danger-border bg-status-danger-bg px-3 py-3 text-status-danger-fg">
            <div class="font-medium">{{ t('admin.affiliatesWithdraws.detail.refundTitle') }}</div>
            <p class="mt-1 text-xs leading-5">
              {{ t('admin.affiliatesWithdraws.detail.refundHint', { amount: selectedRow.refunded_commission_amount || '0.00' }) }}
            </p>
          </div>

          <div>
            <div class="mb-2 text-xs font-medium text-muted-foreground">{{ t('admin.affiliatesWithdraws.detail.relatedOrders') }}</div>
            <div v-if="selectedRow.related_orders?.length" class="overflow-x-auto rounded-lg border border-border">
              <Table class="min-w-[520px]">
                <TableHeader>
                  <TableRow>
                    <TableHead class="px-3 py-2">{{ t('admin.affiliatesWithdraws.detail.orderNo') }}</TableHead>
                    <TableHead class="px-3 py-2">{{ t('admin.affiliatesWithdraws.detail.orderStatus') }}</TableHead>
                    <TableHead class="px-3 py-2">{{ t('admin.affiliatesWithdraws.detail.refundedAmount') }}</TableHead>
                    <TableHead class="px-3 py-2">{{ t('admin.affiliatesWithdraws.detail.commissionAmount') }}</TableHead>
                    <TableHead class="px-3 py-2">{{ t('admin.affiliatesWithdraws.detail.pendingRefund') }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-for="order in selectedRow.related_orders" :key="order.order_id">
                    <TableCell class="px-3 py-2 font-mono text-xs">{{ order.order_no }}</TableCell>
                    <TableCell class="px-3 py-2 text-xs">{{ order.order_status }}</TableCell>
                    <TableCell class="px-3 py-2 font-mono text-xs">{{ order.refunded_amount }}</TableCell>
                    <TableCell class="px-3 py-2 font-mono text-xs">{{ order.commission_amount }}</TableCell>
                    <TableCell class="px-3 py-2 font-mono text-xs text-status-danger-fg">{{ order.pending_refund_amount }}</TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
            <div v-else class="text-xs text-muted-foreground">{{ t('admin.affiliatesWithdraws.detail.noRelatedOrders') }}</div>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="payOpen">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-lg p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>确认打款 #{{ payTarget?.id }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4 text-sm">
          <div class="rounded-xl border border-border bg-muted/30 p-4 text-xs">
            <div class="flex items-center justify-between">
              <span class="text-muted-foreground">申请金额</span>
              <span class="font-mono font-semibold">{{ payTarget ? grossText(payTarget) : '-' }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-muted-foreground">手续费</span>
              <span class="font-mono">{{ payTarget ? feeText(payTarget) : '-' }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-muted-foreground">实际到账</span>
              <span class="font-mono font-semibold text-primary">{{ payTarget ? netText(payTarget) : '-' }}</span>
            </div>
            <div class="mt-2 flex items-center justify-between">
              <span class="text-muted-foreground">收款账号</span>
              <span class="max-w-[60%] break-all text-right font-mono">{{ payTarget?.account || '-' }}</span>
            </div>
          </div>

          <div v-if="payTarget && isUSDTChannel(payTarget.channel)" class="space-y-2">
            <Label>链上 TxID（必填，64 位十六进制）</Label>
            <Input v-model="payoutTxID" placeholder="输入 TRON 交易哈希" class="font-mono" />
            <p class="text-xs text-muted-foreground">系统会校验格式并查重，避免同一笔链上交易被重复确认。</p>
          </div>
          <div class="space-y-2">
            <Label>打款参考号（选填）</Label>
            <Input v-model="payoutReference" placeholder="支付宝流水号或内部备注" />
          </div>

          <div class="flex justify-end gap-2 pt-2">
            <Button size="sm" variant="outline" :disabled="paySubmitting" @click="payOpen = false">
              {{ t('admin.common.cancel') }}
            </Button>
            <Button size="sm" :disabled="paySubmitting" @click="submitPay">
              {{ t('admin.affiliatesWithdraws.actions.pay') }}
            </Button>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="rejectOpen">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-md p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.affiliatesWithdraws.rejectDialog.title', { id: rejectTarget?.id }) }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-3 text-sm">
          <p class="text-muted-foreground">{{ t('admin.affiliatesWithdraws.rejectDialog.hint') }}</p>
          <div v-if="hasPendingRefund(rejectTarget)" class="rounded-lg border border-status-danger-border bg-status-danger-bg px-3 py-2 text-xs leading-5 text-status-danger-fg">
            {{ t('admin.affiliatesWithdraws.rejectDialog.refundWarning', { amount: rejectTarget?.refunded_commission_amount }) }}
          </div>
          <Textarea
            v-model="rejectReason"
            rows="3"
            :placeholder="t('admin.affiliatesWithdraws.rejectDialog.reasonPlaceholder')"
            :aria-label="t('admin.affiliatesWithdraws.rejectDialog.reasonLabel')"
          />
          <div class="flex justify-end gap-2 pt-2">
            <Button size="sm" variant="outline" :disabled="rejectSubmitting" @click="rejectOpen = false">
              {{ t('admin.common.cancel') }}
            </Button>
            <Button size="sm" variant="destructive" :disabled="rejectSubmitting || !rejectReason.trim()" @click="submitReject">
              {{ t('admin.affiliatesWithdraws.rejectDialog.submit') }}
            </Button>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
