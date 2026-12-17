<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminUser, AdminMemberLevel } from '@/api/types'
import { userStatusLabel } from '@/utils/status'
import { formatDate, formatMoney, getLocalizedText, toRFC3339 } from '@/utils/format'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import EmailTypoInput from '@/components/common/EmailTypoInput.vue'
import { toggleArrayMember } from '@/lib/utils'
import { Textarea } from '@/components/ui/textarea'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { confirmAction } from '@/utils/confirm'
import { useFormValidation, rules } from '@/composables/useFormValidation'
import { ArrowDown, ArrowUp, ChevronsUpDown } from 'lucide-vue-next'

const { t } = useI18n()
const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const users = ref<AdminUser[]>([])
const selectedIds = ref<number[]>([])
const pagination = ref({
  page: 1,
  page_size: 15,
  total: 0,
  total_page: 1,
})
const filters = reactive({
  userId: '',
  keyword: '',
  status: '__all__',
  createdFrom: '',
  createdTo: '',
  lastLoginFrom: '',
  lastLoginTo: '',
})
const normalizeFilterValue = (value: string) => (value === '__all__' ? '' : value)

// 可排序列 + 三态排序状态（by 为空 = 默认 id 倒序）
type SortColumn = 'wallet_balance' | 'created_at' | 'last_login_at'
type SortDirection = '' | 'asc' | 'desc'
const sort = reactive<{ by: SortColumn | ''; order: SortDirection }>({ by: '', order: '' })

// 三态循环：无 → 降序 → 升序 → 无；点击其它列直接切到该列降序
const nextSortState = (
  current: { by: SortColumn | ''; order: SortDirection },
  column: SortColumn,
): { by: SortColumn | ''; order: SortDirection } => {
  if (current.by !== column) return { by: column, order: 'desc' }
  if (current.order === 'desc') return { by: column, order: 'asc' }
  return { by: '', order: '' }
}

const toggleSort = (column: SortColumn) => {
  const next = nextSortState(sort, column)
  sort.by = next.by
  sort.order = next.order
  fetchUsers(1)
}

const showModal = ref(false)
const submitting = ref(false)
const error = ref('')
const editingId = ref<number | null>(null)
const siteCurrency = ref('CNY')
const form = reactive({
  email: '',
  nickname: '',
  password: '',
  locale: 'zh-CN',
  email_verified: 'unverified',
  status: 'active',
  admin_note: '',
})

const { errors: formErrors, validate, clearErrors } = useFormValidation({
  email: [rules.required('This field is required'), rules.email('Invalid email')],
  nickname: [rules.required('This field is required')],
})

const fetchUsers = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getUsers({
      page,
      page_size: pagination.value.page_size,
      user_id: filters.userId || undefined,
      keyword: filters.keyword || undefined,
      status: normalizeFilterValue(filters.status) || undefined,
      created_from: toRFC3339(filters.createdFrom),
      created_to: toRFC3339(filters.createdTo),
      last_login_from: toRFC3339(filters.lastLoginFrom),
      last_login_to: toRFC3339(filters.lastLoginTo),
      sort_by: sort.by || undefined,
      sort_order: sort.by ? sort.order : undefined,
    })
    users.value = response.data.data || []
    pagination.value = response.data.pagination || pagination.value
    selectedIds.value = []
  } catch {
    if (!options.preserveRows) users.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const fetchSiteCurrency = async () => {
  try {
    const response = await adminAPI.getSettings({ key: 'site_config' })
    const data = response.data?.data as Record<string, unknown>
    const raw = String(data?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(raw) ? raw : 'CNY'
  } catch {
    siteCurrency.value = 'CNY'
  }
}

const memberLevelsMap = ref<Map<number, AdminMemberLevel>>(new Map())

const fetchMemberLevels = async () => {
  try {
    const response = await adminAPI.getMemberLevels({ page: 1, page_size: 100 })
    const list = response.data.data || []
    const map = new Map<number, AdminMemberLevel>()
    list.forEach((l: AdminMemberLevel) => map.set(l.id, l))
    memberLevelsMap.value = map
  } catch {
    // ignore
  }
}

const getMemberLevelLabel = (user: AdminUser) => {
  const levelId = Number(user.member_level_id || 0)
  if (!levelId) return '-'
  const level = memberLevelsMap.value.get(levelId)
  if (!level) return `#${levelId}`
  const icon = level.icon ? level.icon + ' ' : ''
  return icon + getLocalizedText(level.name)
}

const handleSearch = () => {
  fetchUsers(1)
}
const debouncedSearch = useDebounceFn(handleSearch, 300)

const refresh = () => {
  refreshList(() => fetchUsers(pagination.value.page, { preserveRows: true }))
}

const resetFilters = () => {
  filters.userId = ''
  filters.keyword = ''
  filters.status = '__all__'
  filters.createdFrom = ''
  filters.createdTo = ''
  filters.lastLoginFrom = ''
  filters.lastLoginTo = ''
  fetchUsers(1)
}

// router-link 的 :to 走 vue-router，base 前缀由 router 自己带上，这里不能再拼
const userDetailLink = (userId: number) => `/users/${userId}`

const allSelected = computed(() => {
  if (users.value.length === 0) return false
  return users.value.every((item) => selectedIds.value.includes(item.id))
})

const toggleSelectAll = () => {
  if (allSelected.value) {
    selectedIds.value = []
    return
  }
  selectedIds.value = users.value.map((item) => item.id)
}

const toggleUserSelected = (id: number, v: boolean | 'indeterminate') => {
  toggleArrayMember(selectedIds, id, v)
}

const batchUpdateStatus = async (status: string) => {
  if (selectedIds.value.length === 0) return
  const confirmed = await confirmAction(t('admin.users.batch.confirm', { count: selectedIds.value.length }))
  if (!confirmed) return
  try {
    await adminAPI.batchUpdateUserStatus({
      user_ids: selectedIds.value,
      status,
    })
    fetchUsers(pagination.value.page)
  } catch (err: any) {
    error.value = err?.message || t('admin.users.errors.updateFailed')
  }
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchUsers(page)
}

const pageSizeOptions = [15, 30, 50, 100]

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchUsers(1)
}

const openEditModal = (user: AdminUser) => {
  editingId.value = user.id
  form.email = user.email || ''
  form.nickname = user.display_name || ''
  form.password = ''
  form.locale = user.locale || 'zh-CN'
  form.email_verified = user.email_verified_at ? 'verified' : 'unverified'
  form.status = user.status || 'active'
  form.admin_note = (user.admin_note as string) || ''
  error.value = ''
  clearErrors()
  showModal.value = true
}

const closeModal = () => {
  showModal.value = false
  editingId.value = null
  error.value = ''
  clearErrors()
}

const handleSubmit = async () => {
  if (!editingId.value) return
  if (!validate({ email: form.email, nickname: form.nickname } as Record<string, unknown>)) return
  submitting.value = true
  try {
    await adminAPI.updateUser(editingId.value, {
      email: form.email,
      nickname: form.nickname,
      password: form.password || undefined,
      locale: form.locale,
      email_verified: form.email_verified === 'verified',
      status: form.status,
      admin_note: form.admin_note,
    })
    closeModal()
    fetchUsers(pagination.value.page)
  } catch (err: any) {
    error.value = err?.message || t('admin.users.errors.updateFailed')
  } finally {
    submitting.value = false
  }
}

const statusLabel = (status: string) => userStatusLabel(t, status)

onMounted(() => {
  fetchSiteCurrency()
  fetchUsers()
  fetchMemberLevels()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between gap-3">
      <div class="min-w-0">
        <h1 class="text-[22px] font-semibold leading-tight">{{ t('admin.users.title') }}</h1>
        <p class="mt-1 hidden truncate text-ui-xs text-muted-foreground md:block">共 {{ pagination.total }} 位用户 · 邮箱、状态、余额、累计消费全部单行</p>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card p-3 shadow-sm">
      <div class="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap sm:items-center">
        <div class="hidden w-full md:block md:w-32">
          <Input v-model="filters.userId" :placeholder="t('admin.users.filterUserId')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="col-span-2 w-full md:w-64">
          <Input v-model="filters.keyword" :placeholder="t('admin.users.filterKeyword')" @update:modelValue="debouncedSearch" />
        </div>
        <div class="col-span-2 w-full md:w-40">
          <Select v-model="filters.status" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
            <SelectValue :placeholder="t('admin.users.filterStatusAll')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">{{ t('admin.users.filterStatusAll') }}</SelectItem>
            <SelectItem value="active">{{ t('admin.users.status.active') }}</SelectItem>
            <SelectItem value="disabled">{{ t('admin.users.status.disabled') }}</SelectItem>
          </SelectContent>
        </Select>
        </div>
        <div class="hidden w-full flex-col gap-2 md:flex md:w-auto md:flex-row md:flex-wrap md:items-center">
          <span class="text-xs text-muted-foreground whitespace-nowrap">{{ t('admin.users.filterCreatedRange') }}</span>
          <Input
            v-model="filters.createdFrom"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.users.filterCreatedFrom')"
            @update:modelValue="handleSearch"
          />
          <span class="hidden text-muted-foreground md:inline">-</span>
          <Input
            v-model="filters.createdTo"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.users.filterCreatedTo')"
            @update:modelValue="handleSearch"
          />
        </div>
        <div class="hidden w-full flex-col gap-2 md:flex md:w-auto md:flex-row md:flex-wrap md:items-center">
          <span class="text-xs text-muted-foreground whitespace-nowrap">{{ t('admin.users.filterLastLoginRange') }}</span>
          <Input
            v-model="filters.lastLoginFrom"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.users.filterLastLoginFrom')"
            @update:modelValue="handleSearch"
          />
          <span class="hidden text-muted-foreground md:inline">-</span>
          <Input
            v-model="filters.lastLoginTo"
            type="datetime-local"
            class="h-9 w-full md:w-auto"
            :placeholder="t('admin.users.filterLastLoginTo')"
            @update:modelValue="handleSearch"
          />
        </div>
        <div class="hidden flex-1 sm:block"></div>
        <div class="col-span-2 flex w-full flex-row gap-2 sm:w-auto">
          <Button size="sm" variant="outline" class="w-full sm:w-auto" @click="resetFilters">{{ t('admin.common.reset') }}</Button>
          <Button size="sm" class="w-full sm:w-auto" :disabled="refreshing" @click="refresh">{{ t('admin.common.refresh') }}</Button>
        </div>
      </div>
    </div>

    <div class="hidden overflow-hidden rounded-xl border border-border bg-card md:block">
      <Table class="min-w-[980px]">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="w-9 px-3 py-2">
              <Checkbox :model-value="allSelected" @update:model-value="toggleSelectAll" />
            </TableHead>
            <TableHead class="min-w-[240px] px-3 py-2">{{ t('admin.users.table.email') }}</TableHead>
            <TableHead class="px-3 py-2">{{ t('admin.users.table.status') }}</TableHead>
            <TableHead
              class="px-3 py-2"
              :aria-sort="sort.by === 'wallet_balance' ? (sort.order === 'asc' ? 'ascending' : 'descending') : 'none'"
            >
              <button type="button" class="inline-flex items-center gap-1 uppercase transition-colors hover:text-foreground" @click="toggleSort('wallet_balance')">
                {{ t('admin.users.table.walletBalance') }}
                <ArrowUp v-if="sort.by === 'wallet_balance' && sort.order === 'asc'" class="h-3 w-3" />
                <ArrowDown v-else-if="sort.by === 'wallet_balance' && sort.order === 'desc'" class="h-3 w-3" />
                <ChevronsUpDown v-else class="h-3 w-3 opacity-40" />
              </button>
            </TableHead>
            <TableHead class="px-3 py-2">累计消费</TableHead>
            <TableHead class="min-w-[110px] px-3 py-2">{{ t('admin.users.table.memberLevel') }}</TableHead>
            <TableHead
              class="px-3 py-2"
              :aria-sort="sort.by === 'created_at' ? (sort.order === 'asc' ? 'ascending' : 'descending') : 'none'"
            >
              <button type="button" class="inline-flex items-center gap-1 uppercase transition-colors hover:text-foreground" @click="toggleSort('created_at')">
                {{ t('admin.users.table.createdAt') }}
                <ArrowUp v-if="sort.by === 'created_at' && sort.order === 'asc'" class="h-3 w-3" />
                <ArrowDown v-else-if="sort.by === 'created_at' && sort.order === 'desc'" class="h-3 w-3" />
                <ChevronsUpDown v-else class="h-3 w-3 opacity-40" />
              </button>
            </TableHead>
            <TableHead class="px-3 py-2 text-right">{{ t('admin.users.table.action') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="8" class="p-0">
              <TableSkeleton :columns="8" :rows="5" />
            </TableCell>
          </TableRow>
          <TableRow v-else-if="users.length === 0">
            <TableCell colspan="8" class="px-6 py-10 text-center text-muted-foreground">{{ t('admin.users.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="user in users" :key="user.id" class="hover:bg-muted/30">
            <TableCell class="w-9 px-3 py-2">
              <Checkbox :model-value="selectedIds.includes(user.id)" @update:model-value="(v) => toggleUserSelected(user.id, v)" />
            </TableCell>
            <TableCell class="min-w-[320px] px-3 py-2">
              <div class="flex min-w-0 items-center gap-2.5">
                <span class="grid h-7 w-7 shrink-0 place-items-center rounded-full border border-[var(--paper-line)] bg-[var(--paper-panel-2)] text-ui-xs font-semibold text-[var(--paper-ink-2)]">
                  {{ (user.display_name || user.email || '?').slice(0, 1).toUpperCase() }}
                </span>
                <div class="flex min-w-0 items-baseline gap-1.5">
                  <span class="max-w-[38%] truncate text-[12px] font-medium text-foreground">{{ user.display_name || user.email.split('@')[0] }}</span>
                  <span class="max-w-[58%] truncate font-mono text-ui-xs text-muted-foreground">· {{ user.email }}</span>
                </div>
              </div>
            </TableCell>
            <TableCell class="px-3 py-2">
              <span class="mobile-dense-status" :class="user.status === 'active' ? 'ok' : 'bad'">{{ statusLabel(user.status) }}</span>
            </TableCell>
            <TableCell class="px-3 py-2 font-mono text-ui-xs text-foreground">{{ formatMoney(user.wallet_balance, siteCurrency) }}</TableCell>
            <TableCell class="px-3 py-2 font-mono text-ui-xs text-muted-foreground">{{ formatMoney(user.total_spent, siteCurrency) }}</TableCell>
            <TableCell class="min-w-[110px] px-3 py-2"><span class="block max-w-[140px] truncate text-ui-xs text-muted-foreground">{{ getMemberLevelLabel(user) }}</span></TableCell>
            <TableCell class="px-3 py-2 font-mono text-ui-xs text-muted-foreground">{{ formatDate(user.created_at) }}</TableCell>
            <TableCell class="px-3 py-2 text-right">
              <div class="flex items-center justify-end gap-2">
                <router-link :to="userDetailLink(user.id)" class="text-ui-xs font-semibold text-[var(--paper-accent)] hover:underline">{{ t('admin.users.actions.detail') }}</router-link>
                <button type="button" class="text-ui-xs font-semibold text-muted-foreground hover:text-foreground" @click="openEditModal(user)">{{ t('admin.users.actions.edit') }}</button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <div class="border-t border-[var(--paper-line)]">
        <ListPagination
          :page="pagination.page"
          :total-page="pagination.total_page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="pageSizeOptions"
          @change-page="changePage"
          @change-page-size="changePageSize"
        >
          <template #actions>
            <div v-if="selectedIds.length > 0" class="flex items-center gap-2">
              <Button size="sm" variant="outline" class="border-status-ok-border text-status-ok-fg hover:bg-status-ok-bg-hover" @click="batchUpdateStatus('active')">{{ t('admin.users.batch.enable') }}</Button>
              <Button size="sm" variant="outline" class="border-danger-border text-danger-fg hover:bg-danger-hover" @click="batchUpdateStatus('disabled')">{{ t('admin.users.batch.disable') }}</Button>
            </div>
          </template>
        </ListPagination>
      </div>
    </div>

    <div class="md:hidden">
      <div class="mobile-dense-list">
        <template v-if="loading">
          <div v-for="index in 5" :key="`user-mobile-skeleton-${index}`" class="mobile-dense-row">
            <div class="paper-skeleton h-3 w-2/3" />
            <div class="paper-skeleton mt-2 h-3 w-1/2" />
          </div>
        </template>
        <div v-else-if="users.length === 0" class="px-4 py-10 text-center text-sm text-muted-foreground">{{ t('admin.users.empty') }}</div>
        <template v-else>
          <article v-for="user in users" :key="`user-mobile-${user.id}`" class="mobile-dense-row">
            <div class="flex min-w-0 items-center gap-2">
              <span class="grid h-8 w-8 shrink-0 place-items-center rounded-full border border-[var(--paper-line)] bg-[var(--paper-panel-2)] text-ui-xs font-semibold text-[var(--paper-ink-2)]">
                {{ (user.display_name || user.email || '?').slice(0, 1).toUpperCase() }}
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex min-w-0 items-center gap-2">
                  <span class="mobile-dense-title min-w-0">{{ user.display_name || user.email.split('@')[0] }}</span>
                  <span class="mobile-dense-status" :class="user.status === 'active' ? 'ok' : 'bad'">{{ statusLabel(user.status) }}</span>
                </div>
                <div class="mobile-dense-meta mt-0.5">{{ user.email }}</div>
              </div>
              <div class="flex shrink-0 items-center gap-2">
                <router-link :to="userDetailLink(user.id)" class="touch-target inline-flex min-h-8 min-w-[44px] items-center justify-center text-ui-xs font-semibold text-[var(--paper-accent)]">{{ t('admin.users.actions.detail') }}</router-link>
                <button type="button" class="touch-target inline-flex min-h-8 min-w-[44px] items-center justify-center text-ui-xs font-semibold text-muted-foreground" @click="openEditModal(user)">{{ t('admin.users.actions.edit') }}</button>
              </div>
            </div>
            <div class="mt-1 flex items-center justify-between gap-2">
              <span class="mobile-dense-meta min-w-0">累计 {{ formatMoney(user.total_spent, siteCurrency) }} · {{ getMemberLevelLabel(user) }}</span>
              <span class="mobile-dense-money">{{ formatMoney(user.wallet_balance, siteCurrency) }}</span>
            </div>
            <div class="mobile-dense-meta mt-0.5">注册 {{ formatDate(user.created_at) || '-' }}</div>
          </article>
        </template>
      </div>
      <div class="mt-2 overflow-hidden rounded-xl border border-border bg-card">
        <ListPagination
          :page="pagination.page"
          :total-page="pagination.total_page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="pageSizeOptions"
          @change-page="changePage"
          @change-page-size="changePageSize"
        >
          <template #actions>
            <div v-if="selectedIds.length > 0" class="flex items-center gap-2">
              <Button size="sm" variant="outline" class="border-status-ok-border text-status-ok-fg hover:bg-status-ok-bg-hover" @click="batchUpdateStatus('active')">{{ t('admin.users.batch.enable') }}</Button>
              <Button size="sm" variant="outline" class="border-danger-border text-danger-fg hover:bg-danger-hover" @click="batchUpdateStatus('disabled')">{{ t('admin.users.batch.disable') }}</Button>
            </div>
          </template>
        </ListPagination>
      </div>
    </div>

    <Dialog v-model:open="showModal" @update:open="(value) => { if (!value) closeModal() }">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-xl p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.users.modal.editTitle') }}</DialogTitle>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="handleSubmit">
          <div class="grid grid-cols-1 gap-4">
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.email') }}</label>
              <EmailTypoInput v-model="form.email" type="email" :placeholder="t('admin.users.form.emailPlaceholder')" />
              <p v-if="formErrors.email" class="text-xs text-danger-fg mt-1">{{ formErrors.email }}</p>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.nickname') }}</label>
              <Input v-model="form.nickname" :placeholder="t('admin.users.form.nicknamePlaceholder')" maxlength="32" />
              <p v-if="formErrors.nickname" class="text-xs text-danger-fg mt-1">{{ formErrors.nickname }}</p>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.password') }}</label>
              <Input v-model="form.password" type="password" :placeholder="t('admin.users.form.passwordPlaceholder')" />
              <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.users.form.passwordTip') }}</p>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.locale') }}</label>
              <Select v-model="form.locale">
                <SelectTrigger class="h-9 w-full">
                  <SelectValue :placeholder="t('admin.common.lang.zhCN')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="zh-CN">{{ t('admin.common.lang.zhCN') }}</SelectItem>
                  <SelectItem value="zh-TW">{{ t('admin.common.lang.zhTW') }}</SelectItem>
                  <SelectItem value="en-US">{{ t('admin.common.lang.enUS') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.emailVerifiedStatus') }}</label>
              <Select v-model="form.email_verified">
                <SelectTrigger class="h-9 w-full">
                  <SelectValue :placeholder="t('admin.users.emailVerification.verified')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="verified">{{ t('admin.users.emailVerification.verified') }}</SelectItem>
                  <SelectItem value="unverified">{{ t('admin.users.emailVerification.unverified') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.status') }}</label>
              <Select v-model="form.status">
                <SelectTrigger class="h-9 w-full">
                  <SelectValue :placeholder="t('admin.users.status.active')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="active">{{ t('admin.users.status.active') }}</SelectItem>
                  <SelectItem value="disabled">{{ t('admin.users.status.disabled') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div>
              <label class="block text-xs font-medium text-muted-foreground mb-1.5">{{ t('admin.users.form.adminNote') }}</label>
              <Textarea v-model="form.admin_note" :placeholder="t('admin.users.form.adminNotePlaceholder')" rows="3" />
            </div>
          </div>

          <div v-if="error" class="rounded-lg border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">
            {{ error }}
          </div>

          <div class="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Button class="w-full sm:w-auto" type="button" variant="outline" @click="closeModal">{{ t('admin.common.cancel') }}</Button>
            <Button class="w-full sm:w-auto" type="submit" :disabled="submitting">{{ t('admin.common.save') }}</Button>
          </div>
        </form>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
