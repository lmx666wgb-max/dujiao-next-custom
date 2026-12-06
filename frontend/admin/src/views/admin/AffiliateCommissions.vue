<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminAffiliateCommission } from '@/api/types'
import {
  AFFILIATE_COMMISSION_STATUS_AVAILABLE,
  AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM,
  AFFILIATE_COMMISSION_STATUS_REJECTED,
  AFFILIATE_COMMISSION_STATUS_WITHDRAWN,
} from '@/constants/affiliate'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { toRFC3339, formatDate } from '@/utils/format'
import { notifyError } from '@/utils/notify'
import { adminUrl } from '@/utils/adminBase'

const { t } = useI18n()
const loading = ref(true)
const exporting = ref(false)
const { refreshing, refreshList } = useListRefresh()
const rows = ref<AdminAffiliateCommission[]>([])
const detailsOpen = ref(false)
const selectedRow = ref<AdminAffiliateCommission | null>(null)
const openDetails = (item: AdminAffiliateCommission) => {
  selectedRow.value = item
  detailsOpen.value = true
}
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const filters = reactive({
  keyword: '',
  orderNo: '',
  affiliateProfileId: '',
  status: '__all__',
  createdFrom: '',
  createdTo: '',
})

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)
const resolveAffiliateUserID = (item: AdminAffiliateCommission) => Number(item?.affiliate_profile?.user_id || item?.affiliate_profile?.user?.id || 0)

const buildQueryParams = () => ({
  keyword: filters.keyword || undefined,
  order_no: filters.orderNo || undefined,
  affiliate_profile_id: filters.affiliateProfileId || undefined,
  status: normalizeFilterValue(filters.status) || undefined,
  created_from: toRFC3339(filters.createdFrom),
  created_to: toRFC3339(filters.createdTo),
})

const fetchRows = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getAffiliateCommissions({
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

const exportCSV = async () => {
  exporting.value = true
  try {
    const response = await adminAPI.exportAffiliateCommissions(buildQueryParams())
    const blob = new Blob([response.data], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    const timestamp = new Date().toISOString().replace(/[:.]/g, '-')
    link.href = url
    link.download = `affiliate-commissions_${timestamp}.csv`
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesCommissions.exportFailed'))
  } finally {
    exporting.value = false
  }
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
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return t('admin.affiliatesCommissions.status.pendingConfirm')
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return t('admin.affiliatesCommissions.status.available')
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return t('admin.affiliatesCommissions.status.rejected')
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return t('admin.affiliatesCommissions.status.withdrawn')
  return status || '-'
}

const statusClass = (status?: string) => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return 'border-zinc-200 bg-zinc-50 text-zinc-700'
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return 'border-status-info-border bg-status-info-bg text-status-info-fg'
  return 'border-border bg-muted/30 text-muted-foreground'
}

onMounted(() => {
  fetchRows()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-2xl font-semibold">{{ t('admin.affiliatesCommissions.title') }}</h1>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-full md:w-56">
          <Input v-model="filters.keyword" :placeholder="t('admin.affiliatesCommissions.filters.keyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-52">
          <Input v-model="filters.orderNo" :placeholder="t('admin.affiliatesCommissions.filters.orderNo')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Input v-model="filters.affiliateProfileId" :placeholder="t('admin.affiliatesCommissions.filters.profileId')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-48">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.affiliatesCommissions.filters.statusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.affiliatesCommissions.filters.statusAll') }}</SelectItem>
              <SelectItem :value="AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM">{{ t('admin.affiliatesCommissions.status.pendingConfirm') }}</SelectItem>
              <SelectItem :value="AFFILIATE_COMMISSION_STATUS_AVAILABLE">{{ t('admin.affiliatesCommissions.status.available') }}</SelectItem>
              <SelectItem :value="AFFILIATE_COMMISSION_STATUS_REJECTED">{{ t('admin.affiliatesCommissions.status.rejected') }}</SelectItem>
              <SelectItem :value="AFFILIATE_COMMISSION_STATUS_WITHDRAWN">{{ t('admin.affiliatesCommissions.status.withdrawn') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="w-full md:w-40">
          <Input v-model="filters.createdFrom" type="date" :aria-label="t('admin.affiliatesCommissions.filters.createdFrom')" @change="handleSearch" />
        </div>
        <div class="w-full md:w-40">
          <Input v-model="filters.createdTo" type="date" :aria-label="t('admin.affiliatesCommissions.filters.createdTo')" @change="handleSearch" />
        </div>
        <div class="flex-1"></div>
        <Button size="sm" variant="outline" :disabled="exporting" @click="exportCSV">{{ t('admin.common.exportCsv') }}</Button>
        <Button size="sm" variant="outline" :disabled="refreshing" @click="refreshCurrentPage">{{ t('admin.common.refresh') }}</Button>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table :dense="false" class="min-w-[1084px] table-fixed">
        <colgroup>
          <col style="width: 64px" />
          <col style="width: 190px" />
          <col style="width: 180px" />
          <col style="width: 110px" />
          <col style="width: 90px" />
          <col style="width: 130px" />
          <col style="width: 100px" />
          <col style="width: 120px" />
          <col style="width: 100px" />
        </colgroup>
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow class="h-10">
            <TableHead class="px-4 py-2">{{ t('admin.affiliatesCommissions.table.id') }}</TableHead>
            <TableHead class="px-4 py-2">{{ t('admin.affiliatesCommissions.table.user') }}</TableHead>
            <TableHead class="px-4 py-2">{{ t('admin.affiliatesCommissions.table.orderNo') }}</TableHead>
            <TableHead class="px-4 py-2 text-right">{{ t('admin.affiliatesCommissions.table.baseAmount') }}</TableHead>
            <TableHead class="px-4 py-2 text-right">{{ t('admin.affiliatesCommissions.table.rate') }}</TableHead>
            <TableHead class="px-4 py-2 text-right">{{ t('admin.affiliatesCommissions.table.commission') }}</TableHead>
            <TableHead class="px-4 py-2 text-center">{{ t('admin.affiliatesCommissions.table.status') }}</TableHead>
            <TableHead class="px-4 py-2 text-right">{{ t('admin.affiliatesCommissions.table.createdAt') }}</TableHead>
            <TableHead class="px-4 py-2 text-right">{{ t('admin.affiliatesCommissions.actions.details') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="9" class="p-0">
              <TableSkeleton :columns="9" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="rows.length === 0">
            <TableCell colspan="9" class="px-4 py-8 text-center text-muted-foreground">{{ t('admin.affiliatesCommissions.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="item in rows" :key="item.id" class="h-14 hover:bg-muted/30">
            <TableCell class="px-4 py-2 align-middle">
              <IdCell :value="item.id" />
            </TableCell>
            <TableCell class="px-4 py-2 align-middle text-xs text-muted-foreground">
              <div class="truncate text-foreground" :title="item?.affiliate_profile?.user?.display_name || '-'">{{ item?.affiliate_profile?.user?.display_name || '-' }}</div>
              <div v-if="item?.affiliate_profile?.user?.email" class="truncate text-[10px]" :title="item.affiliate_profile.user.email">{{ item.affiliate_profile.user.email }}</div>
              <div class="truncate text-[10px]">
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
            <TableCell class="px-4 py-2 align-middle font-mono text-xs text-foreground">
              <span class="block truncate" :title="item?.order?.order_no || '-'">{{ item?.order?.order_no || '-' }}</span>
            </TableCell>
            <TableCell class="px-4 py-2 text-right align-middle font-mono text-xs text-foreground">{{ item.base_amount || '0.00' }}</TableCell>
            <TableCell class="px-4 py-2 text-right align-middle font-mono text-xs text-foreground">{{ item.rate_percent || '0.00' }}%</TableCell>
            <TableCell class="px-4 py-2 text-right align-middle font-mono text-xs text-foreground">
              <div>{{ item.commission_amount || '0.00' }}</div>
              <div v-if="Number(item.pending_refund_amount || 0) > 0" class="mt-0.5 text-[10px] text-status-danger-fg">
                {{ t('admin.affiliatesCommissions.table.pendingRefund', { amount: item.pending_refund_amount }) }}
              </div>
            </TableCell>
            <TableCell class="px-4 py-2 text-center align-middle">
              <span class="inline-flex rounded-full border px-2 py-0.5 text-[11px]" :class="statusClass(item.status)">
                {{ statusLabel(item.status) }}
              </span>
            </TableCell>
            <TableCell class="px-4 py-2 text-right align-middle text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            <TableCell class="px-4 py-2 text-right align-middle">
              <Button size="sm" variant="ghost" class="h-7 px-2 text-xs" @click="openDetails(item)">{{ t('admin.affiliatesCommissions.actions.details') }}</Button>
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
          <DialogTitle>{{ t('admin.affiliatesCommissions.title') }} #{{ selectedRow?.id }}</DialogTitle>
        </DialogHeader>
        <div v-if="selectedRow" class="space-y-4 text-sm">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.user') }}</div>
              <div class="mt-1 break-all">{{ selectedRow?.affiliate_profile?.user?.display_name || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.orderNo') }}</div>
              <div class="mt-1 break-all font-mono text-xs">{{ selectedRow?.order?.order_no || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.baseAmount') }}</div>
              <div class="mt-1 font-mono">{{ selectedRow.base_amount || '0.00' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.rate') }}</div>
              <div class="mt-1 font-mono">{{ selectedRow.rate_percent || '0.00' }}%</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.commission') }}</div>
              <div class="mt-1 font-mono font-semibold">{{ selectedRow.commission_amount || '0.00' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.status') }}</div>
              <div class="mt-1">
                <span class="inline-flex rounded-full border px-2 py-0.5 text-[11px]" :class="statusClass(selectedRow.status)">{{ statusLabel(selectedRow.status) }}</span>
              </div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.confirmAt') }}</div>
              <div class="mt-1">{{ formatDate(selectedRow.confirm_at) || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.availableAt') }}</div>
              <div class="mt-1">{{ formatDate(selectedRow.available_at) || '-' }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesCommissions.table.createdAt') }}</div>
              <div class="mt-1">{{ formatDate(selectedRow.created_at) }}</div>
            </div>
            <div>
              <div class="text-xs text-muted-foreground">返利用户 ID / 联盟 ID</div>
              <div class="mt-1 break-all font-mono text-xs">#{{ resolveAffiliateUserID(selectedRow) }} / {{ selectedRow?.affiliate_profile?.code || '-' }}</div>
            </div>
            <div v-if="Number(selectedRow.pending_refund_amount || 0) > 0" class="sm:col-span-2 rounded-lg border border-status-danger-border bg-status-danger-bg px-3 py-2 text-status-danger-fg">
              {{ t('admin.affiliatesCommissions.table.pendingRefund', { amount: selectedRow.pending_refund_amount }) }}
            </div>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
