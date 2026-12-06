<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { AFFILIATE_PROFILE_STATUS_ACTIVE, AFFILIATE_PROFILE_STATUS_DISABLED } from '@/constants/affiliate'
import IdCell from '@/components/IdCell.vue'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { toggleArrayMember } from '@/lib/utils'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import TableStatusSwitch from '@/components/admin/TableStatusSwitch.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { formatDate } from '@/utils/format'
import { confirmAction } from '@/utils/confirm'
import { notifyError, notifySuccess } from '@/utils/notify'
import { adminUrl } from '@/utils/adminBase'

const { t } = useI18n()
const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const operatingProfileID = ref<number | null>(null)
const riskDialogOpen = ref(false)
const riskLoading = ref(false)
const riskUnlocking = ref(false)
const riskDetail = ref<any>(null)
const riskProfileID = ref(0)
const rows = ref<any[]>([])
const selectedIds = ref<number[]>([])
const pagination = ref({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const filters = reactive({
  keyword: '',
  code: '',
  status: '__all__',
})

const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)
const userDetailLink = (userId: number) => adminUrl(`/users/${userId}`)

const parseNumber = (value: unknown, fallback = 0) => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

const pickStatAmount = (stats: Record<string, unknown> | undefined, camelKey: string, snakeKey: string) => {
  const value = stats?.[snakeKey] ?? stats?.[camelKey]
  if (value === null || value === undefined || value === '') {
    return '0.00'
  }
  return String(value)
}

const pickStatNumber = (stats: Record<string, unknown> | undefined, camelKey: string, snakeKey: string) => {
  return parseNumber(stats?.[snakeKey] ?? stats?.[camelKey], 0)
}

const conversionRateText = (stats: Record<string, unknown> | undefined) => {
  const value = pickStatNumber(stats, 'ConversionRate', 'conversion_rate')
  return `${value.toFixed(2)}%`
}

const fetchRows = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getAffiliateUsers({
      page,
      page_size: pagination.value.page_size,
      keyword: filters.keyword || undefined,
      code: filters.code || undefined,
      status: normalizeFilterValue(filters.status) || undefined,
    })
    rows.value = (response.data.data as any[]) || []
    const currentIDs = new Set(
      rows.value
        .map((item) => resolveProfileID(item))
        .filter((id) => id > 0),
    )
    selectedIds.value = selectedIds.value.filter((id) => currentIDs.has(id))
    pagination.value = response.data.pagination || pagination.value
  } catch {
    if (!options.preserveRows) {
      rows.value = []
      selectedIds.value = []
    }
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const handleSearch = () => {
  fetchRows(1, { preserveRows: true })
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const reloadCurrentPage = () => fetchRows(pagination.value.page, { preserveRows: true })

const refreshCurrentPage = () => {
  refreshList(reloadCurrentPage)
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
  if (status === AFFILIATE_PROFILE_STATUS_ACTIVE) return t('admin.affiliatesUsers.status.active')
  if (status === AFFILIATE_PROFILE_STATUS_DISABLED) return t('admin.affiliatesUsers.status.disabled')
  return status || '-'
}

const statusClass = (status?: string) => {
  if (status === AFFILIATE_PROFILE_STATUS_ACTIVE) return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  if (status === AFFILIATE_PROFILE_STATUS_DISABLED) return 'border-zinc-200 bg-zinc-50 text-zinc-700'
  return 'border-border bg-muted/30 text-muted-foreground'
}

const resolveProfileID = (row: Record<string, unknown>) => Number((row?.profile as Record<string, unknown>)?.id || row?.id || 0)
const resolveUserID = (row: Record<string, unknown>) => Number((row?.profile as Record<string, unknown>)?.user_id || row?.user_id || 0)
const resolveProfileStatus = (row: Record<string, unknown>) => String((row?.profile as Record<string, unknown>)?.status || row?.status || '').trim()
const resolveRiskStrikes = (row: Record<string, unknown>) => Number((row?.profile as Record<string, unknown>)?.withdraw_risk_strikes || 0)
const resolveWithdrawDisabled = (row: Record<string, unknown>) => (row?.profile as Record<string, unknown>)?.withdraw_disabled === true
const canToggleStatus = (row: Record<string, unknown>) => resolveProfileID(row) > 0

const openRiskDialog = async (row: Record<string, unknown>) => {
  const profileID = resolveProfileID(row)
  if (profileID <= 0) return
  riskProfileID.value = profileID
  riskDetail.value = null
  riskDialogOpen.value = true
  riskLoading.value = true
  try {
    const res = await adminAPI.getAffiliateWithdrawRisk(profileID)
    riskDetail.value = res.data.data
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesUsers.risk.loadFailed'))
    riskDialogOpen.value = false
  } finally {
    riskLoading.value = false
  }
}

const unlockWithdrawRisk = async () => {
  const profileID = riskProfileID.value
  if (profileID <= 0) return
  const confirmed = await confirmAction({
    description: t('admin.affiliatesUsers.risk.unlockConfirm', { id: profileID }),
  })
  if (!confirmed) return
  riskUnlocking.value = true
  try {
    await adminAPI.unlockAffiliateWithdrawRisk(profileID)
    notifySuccess(t('admin.affiliatesUsers.risk.unlockSuccess'))
    await Promise.all([reloadCurrentPage(), refreshRiskDetail(profileID)])
  } catch (err: any) {
    notifyError(err?.message || t('admin.affiliatesUsers.risk.unlockFailed'))
  } finally {
    riskUnlocking.value = false
  }
}

const refreshRiskDetail = async (profileID: number) => {
  try {
    const res = await adminAPI.getAffiliateWithdrawRisk(profileID)
    riskDetail.value = res.data.data
  } catch {
    riskDetail.value = null
  }
}
const allSelected = computed(() => {
  if (rows.value.length === 0) return false
  return rows.value.every((item) => {
    const id = resolveProfileID(item)
    return id > 0 && selectedIds.value.includes(id)
  })
})

const toggleSelectAll = () => {
  if (allSelected.value) {
    selectedIds.value = []
    return
  }
  selectedIds.value = rows.value
    .map((item) => resolveProfileID(item))
    .filter((id) => id > 0)
}

const toggleAffiliateUserSelected = (id: number, v: boolean | 'indeterminate') => {
  toggleArrayMember(selectedIds, id, v)
}

const toggleProfileStatus = async (row: Record<string, unknown>, nextActive: boolean) => {
  const profileID = resolveProfileID(row)
  if (profileID <= 0) return
  const currentStatus = resolveProfileStatus(row)
  const isActive = currentStatus === AFFILIATE_PROFILE_STATUS_ACTIVE
  if (isActive === nextActive) return
  const nextStatus = nextActive ? AFFILIATE_PROFILE_STATUS_ACTIVE : AFFILIATE_PROFILE_STATUS_DISABLED

  const confirmed = await confirmAction({
    description: nextActive
      ? t('admin.affiliatesUsers.actions.enableConfirm', { id: profileID })
      : t('admin.affiliatesUsers.actions.disableConfirm', { id: profileID }),
  })
  if (!confirmed) return

  operatingProfileID.value = profileID
  try {
    await adminAPI.updateAffiliateUserStatus(profileID, { status: nextStatus })
    notifySuccess(
      nextActive
        ? t('admin.affiliatesUsers.actions.enableSuccess')
        : t('admin.affiliatesUsers.actions.disableSuccess'),
    )
    await reloadCurrentPage()
  } catch (err: any) {
    notifyError(
      err?.message
      || (nextActive
        ? t('admin.affiliatesUsers.actions.enableFailed')
        : t('admin.affiliatesUsers.actions.disableFailed')),
    )
  } finally {
    operatingProfileID.value = null
  }
}

const batchUpdateStatus = async (status: string) => {
  if (selectedIds.value.length === 0) return
  const isEnable = status === AFFILIATE_PROFILE_STATUS_ACTIVE
  const confirmed = await confirmAction({
    description: t('admin.affiliatesUsers.batch.confirm', { count: selectedIds.value.length }),
  })
  if (!confirmed) return

  try {
    await adminAPI.batchUpdateAffiliateUserStatus({
      profile_ids: selectedIds.value,
      status,
    })
    notifySuccess(
      isEnable
        ? t('admin.affiliatesUsers.batch.enableSuccess', { count: selectedIds.value.length })
        : t('admin.affiliatesUsers.batch.disableSuccess', { count: selectedIds.value.length }),
    )
    selectedIds.value = []
    await reloadCurrentPage()
  } catch (err: any) {
    notifyError(
      err?.message
      || (isEnable
        ? t('admin.affiliatesUsers.batch.enableFailed')
        : t('admin.affiliatesUsers.batch.disableFailed')),
    )
  }
}

onMounted(() => {
  fetchRows()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h1 class="text-2xl font-semibold">{{ t('admin.affiliatesUsers.title') }}</h1>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="flex flex-wrap items-center gap-3">
        <div class="w-full md:w-56">
          <Input v-model="filters.keyword" :placeholder="t('admin.affiliatesUsers.filters.keyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Input v-model="filters.code" :placeholder="t('admin.affiliatesUsers.filters.code')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="w-full md:w-44">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.affiliatesUsers.filters.statusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.affiliatesUsers.filters.statusAll') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_STATUS_ACTIVE">{{ t('admin.affiliatesUsers.status.active') }}</SelectItem>
              <SelectItem :value="AFFILIATE_PROFILE_STATUS_DISABLED">{{ t('admin.affiliatesUsers.status.disabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="flex-1"></div>
        <template v-if="selectedIds.length > 0">
          <Button
            size="sm"
            variant="outline"
            class="border-status-ok-border text-status-ok-fg hover:bg-status-ok-bg-hover"
            @click="batchUpdateStatus(AFFILIATE_PROFILE_STATUS_ACTIVE)"
          >
            {{ t('admin.affiliatesUsers.batch.enable') }}
          </Button>
          <Button
            size="sm"
            variant="outline"
            class="border-danger-border text-danger-fg hover:bg-danger-hover"
            @click="batchUpdateStatus(AFFILIATE_PROFILE_STATUS_DISABLED)"
          >
            {{ t('admin.affiliatesUsers.batch.disable') }}
          </Button>
        </template>
        <Button size="sm" variant="outline" :disabled="refreshing" @click="refreshCurrentPage">{{ t('admin.common.refresh') }}</Button>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table class="affiliate-users-table min-w-[1100px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="px-6 py-3">
              <Checkbox :model-value="allSelected" @update:model-value="toggleSelectAll" />
            </TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.id') }}</TableHead>
            <TableHead class="min-w-[160px] px-6 py-3">{{ t('admin.affiliatesUsers.table.user') }}</TableHead>
            <TableHead class="min-w-[140px] px-6 py-3">{{ t('admin.affiliatesUsers.table.code') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.clicks') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.validOrders') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.conversionRate') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.pending') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.available') }}</TableHead>
            <TableHead class="px-6 py-3">{{ t('admin.affiliatesUsers.table.withdrawn') }}</TableHead>
            <TableHead class="min-w-[90px] px-6 py-3">{{ t('admin.affiliatesUsers.table.status') }}</TableHead>
            <TableHead class="min-w-[110px] px-6 py-3">{{ t('admin.affiliatesUsers.table.withdrawRisk') }}</TableHead>
            <TableHead class="min-w-[140px] px-6 py-3">{{ t('admin.affiliatesUsers.table.createdAt') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="13" class="p-0">
              <TableSkeleton :columns="13" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="rows.length === 0">
            <TableCell colspan="13" class="px-6 py-8 text-center text-muted-foreground">{{ t('admin.affiliatesUsers.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="item in rows" :key="item?.profile?.id || item?.id" class="hover:bg-muted/30">
            <TableCell class="px-6 py-4">
              <Checkbox
                :model-value="selectedIds.includes(resolveProfileID(item))"
                :disabled="resolveProfileID(item) <= 0"
                @update:model-value="(v) => toggleAffiliateUserSelected(resolveProfileID(item), v)"
              />
            </TableCell>
            <TableCell class="px-6 py-4">
              <IdCell :value="item?.profile?.id || item?.id" />
            </TableCell>
            <TableCell class="min-w-[160px] px-6 py-4 text-xs text-muted-foreground">
              <div class="max-w-[240px]">
                <div>
                  <a
                    v-if="resolveUserID(item) > 0"
                    :href="userDetailLink(resolveUserID(item))"
                    target="_blank"
                    rel="noopener"
                    class="font-mono text-primary underline-offset-4 hover:underline"
                  >
                    #{{ resolveUserID(item) }}
                  </a>
                  <span v-else class="text-foreground">-</span>
                </div>
                <div v-if="item?.profile?.user?.display_name" class="mt-0.5 break-words text-foreground">{{ item.profile.user.display_name }}</div>
                <div v-if="item?.profile?.user?.email" class="mt-0.5 break-all">{{ item.profile.user.email }}</div>
              </div>
            </TableCell>
            <TableCell class="min-w-[140px] px-6 py-4">
              <span class="break-all rounded-md border border-border bg-muted/30 px-2 py-1 font-mono text-xs text-foreground">
                {{ item?.profile?.code || item?.profile?.affiliate_code || '-' }}
              </span>
            </TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatNumber(item?.stats, 'ClickCount', 'click_count') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatNumber(item?.stats, 'ValidOrderCount', 'valid_order_count') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ conversionRateText(item?.stats) }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'PendingCommission', 'pending_commission') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'AvailableCommission', 'available_commission') }}</TableCell>
            <TableCell class="px-6 py-4 font-mono text-xs text-foreground">{{ pickStatAmount(item?.stats, 'WithdrawnCommission', 'withdrawn_commission') }}</TableCell>
            <TableCell class="min-w-[90px] px-6 py-4 text-xs">
              <TableStatusSwitch
                v-if="canToggleStatus(item)"
                :model-value="resolveProfileStatus(item) === AFFILIATE_PROFILE_STATUS_ACTIVE"
                :loading="operatingProfileID === resolveProfileID(item)"
                :on-label="t('admin.affiliatesUsers.status.active')"
                :off-label="t('admin.affiliatesUsers.status.disabled')"
                :aria-label="`${resolveProfileID(item)} ${resolveProfileStatus(item) === AFFILIATE_PROFILE_STATUS_ACTIVE ? t('admin.affiliatesUsers.status.active') : t('admin.affiliatesUsers.status.disabled')}`"
                @update:model-value="(value) => toggleProfileStatus(item, value)"
              />
              <span v-else class="inline-flex rounded-full border px-2.5 py-1 text-xs" :class="statusClass(item?.profile?.status || item?.status)">
                {{ statusLabel(item?.profile?.status || item?.status) }}
              </span>
            </TableCell>
            <TableCell class="min-w-[110px] px-6 py-4 text-xs">
              <button
                type="button"
                class="inline-flex items-center gap-1 rounded-full border px-2.5 py-1 transition-colors hover:bg-muted"
                :class="resolveWithdrawDisabled(item)
                  ? 'border-danger-border bg-danger-bg text-danger-fg'
                  : resolveRiskStrikes(item) > 0
                    ? 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
                    : 'border-border bg-muted/30 text-muted-foreground'"
                @click="openRiskDialog(item)"
              >
                <span v-if="resolveWithdrawDisabled(item)">{{ t('admin.affiliatesUsers.risk.limited') }}</span>
                <span v-else-if="resolveRiskStrikes(item) > 0">{{ resolveRiskStrikes(item) }}/3</span>
                <span v-else>{{ t('admin.affiliatesUsers.risk.normal') }}</span>
                <span class="opacity-60">· {{ t('admin.affiliatesUsers.risk.view') }}</span>
              </button>
            </TableCell>
            <TableCell class="min-w-[140px] px-6 py-4 text-xs text-muted-foreground">{{ formatDate(item?.profile?.created_at || item?.created_at) }}</TableCell>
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

    <Dialog v-model:open="riskDialogOpen">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ t('admin.affiliatesUsers.risk.title') }}</DialogTitle>
        </DialogHeader>
        <div v-if="riskLoading" class="py-10 text-center text-sm text-muted-foreground">
          {{ t('admin.common.loading') }}
        </div>
        <div v-else-if="riskDetail" class="space-y-5">
          <div class="grid grid-cols-3 gap-3">
            <div class="rounded-lg border border-border bg-muted/20 p-3">
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesUsers.risk.strikes') }}</div>
              <div class="mt-1 text-xl font-semibold">{{ riskDetail.withdraw_risk_strikes }}/3</div>
            </div>
            <div class="rounded-lg border border-border bg-muted/20 p-3">
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesUsers.risk.status') }}</div>
              <div class="mt-1 text-sm font-semibold" :class="riskDetail.withdraw_disabled ? 'text-danger-fg' : 'text-status-ok-fg'">
                {{ riskDetail.withdraw_disabled ? t('admin.affiliatesUsers.risk.limited') : t('admin.affiliatesUsers.risk.normal') }}
              </div>
            </div>
            <div class="rounded-lg border border-border bg-muted/20 p-3">
              <div class="text-xs text-muted-foreground">{{ t('admin.affiliatesUsers.table.id') }}</div>
              <div class="mt-1 font-mono text-sm">#{{ riskDetail.profile_id }}</div>
            </div>
          </div>

          <div class="space-y-2">
            <div class="text-sm font-medium">{{ t('admin.affiliatesUsers.risk.events') }}</div>
            <div v-if="!riskDetail.events?.length" class="rounded-lg border border-dashed border-border px-3 py-6 text-center text-xs text-muted-foreground">
              {{ t('admin.affiliatesUsers.risk.noEvents') }}
            </div>
            <div
              v-for="event in riskDetail.events"
              :key="event.id"
              class="flex items-start justify-between gap-3 rounded-lg border border-border px-3 py-2.5 text-xs"
            >
              <div class="min-w-0">
                <div class="font-medium text-foreground">
                  {{ event.reason === 'admin_unlock' ? t('admin.affiliatesUsers.risk.reasonAdminUnlock') : t('admin.affiliatesUsers.risk.reasonAmountNotInteger') }}
                </div>
                <div v-if="event.raw_amount" class="mt-0.5 font-mono text-muted-foreground">
                  {{ t('admin.affiliatesUsers.risk.rawAmount') }}: {{ event.raw_amount }}
                </div>
              </div>
              <div class="shrink-0 text-right text-muted-foreground">
                <div>{{ event.strike_no > 0 ? t('admin.affiliatesUsers.risk.strikeNo', { n: event.strike_no }) : '-' }}</div>
                <div class="mt-0.5">{{ formatDate(event.created_at) }}</div>
              </div>
            </div>
          </div>

          <Button
            v-if="riskDetail.withdraw_disabled"
            class="w-full"
            variant="outline"
            :disabled="riskUnlocking"
            @click="unlockWithdrawRisk"
          >
            {{ riskUnlocking ? t('admin.common.saving') : t('admin.affiliatesUsers.risk.unlock') }}
          </Button>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
