<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type {
  AdminMedia,
  AdminMediaDeleteInUse,
  AdminMediaOrphanScan,
} from '@/api/types'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import {
  Dialog,
  DialogDescription,
  DialogScrollContent,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import ListPagination from '@/components/ListPagination.vue'
import { getImageUrl } from '@/utils/image'
import { notifyError, notifySuccess } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import FileInput from '@/components/FileInput.vue'
import {
  UPLOAD_ACCEPT,
  describeUploadReject,
  getUploadPolicy,
  prepareUploadFiles,
  type TranslateFn,
} from '@/utils/upload'

const { t } = useI18n()
const translate: TranslateFn = (key, params) => t(key as any, params as any) as string
const loading = ref(false)
const uploading = ref(false)
const uploadProgress = ref({ current: 0, total: 0 })
const batchMode = ref(false)
const batchOperating = ref(false)
const selectedIds = ref<Set<number>>(new Set())

const items = ref<AdminMedia[]>([])
const pagination = reactive({
  page: 1,
  page_size: 24,
  total: 0,
  total_page: 0,
})
const filters = reactive({
  search: '',
  scene: '__all__',
})

const allSelected = computed(() => items.value.length > 0 && items.value.every((item) => selectedIds.value.has(item.id)))

// Inline rename state
const editingId = ref<number | null>(null)
const editingName = ref('')

const sceneOptions = [
  { label: () => t('admin.media.filters.sceneAll'), value: '__all__' },
  { label: () => t('admin.media.scenes.product'), value: 'product' },
  { label: () => t('admin.media.scenes.banner'), value: 'banner' },
  { label: () => t('admin.media.scenes.category'), value: 'category' },
  { label: () => t('admin.media.scenes.post'), value: 'post' },
  { label: () => t('admin.media.scenes.editor'), value: 'editor' },
  { label: () => t('admin.media.scenes.common'), value: 'common' },
  { label: () => t('admin.media.scenes.telegram'), value: 'telegram' },
  { label: () => t('admin.media.scenes.upstream'), value: 'upstream' },
]

async function fetchMedia(page = 1) {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page,
      page_size: pagination.page_size,
    }
    if (filters.search) params.search = filters.search
    if (filters.scene !== '__all__') params.scene = filters.scene

    const res = await adminAPI.getMedia(params)
    items.value = (res.data.data as any)?.items || []
    const visibleIds = new Set(items.value.map((item) => item.id))
    selectedIds.value = new Set(Array.from(selectedIds.value).filter((id) => visibleIds.has(id)))
    const total = (res.data.data as any)?.total || 0
    pagination.total = total
    pagination.page = page
    pagination.total_page = Math.ceil(total / pagination.page_size)
  } catch {
    // silent on fetch error
  } finally {
    loading.value = false
  }
}

function clearSelection() {
  selectedIds.value = new Set()
}

function toggleBatchMode() {
  batchMode.value = !batchMode.value
  editingId.value = null
  if (!batchMode.value) {
    clearSelection()
  }
}

function toggleSelect(id: number) {
  const next = new Set(selectedIds.value)
  if (next.has(id)) {
    next.delete(id)
  } else {
    next.add(id)
  }
  selectedIds.value = next
}

function toggleSelectAll() {
  selectedIds.value = allSelected.value
    ? new Set()
    : new Set(items.value.map((item) => item.id))
}

function changePage(page: number) {
  if (page < 1 || page > pagination.total_page) return
  fetchMedia(page)
}

const pageSizeOptions = [10, 20, 50, 100]

function changePageSize(size: number) {
  if (size === pagination.page_size) return
  pagination.page_size = size
  fetchMedia(1)
}

const debouncedFetch = useDebounceFn(() => fetchMedia(1), 300)
watch(() => filters.search, debouncedFetch)
watch(() => filters.scene, () => fetchMedia(1))

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

// Upload
async function handleFileChange(files: FileList | null) {
  if (!files || files.length === 0) return
  const total = files.length
  uploading.value = true
  uploadProgress.value = { current: 0, total }

  const policy = await getUploadPolicy()
  const { accepted: fileList, rejected } = await prepareUploadFiles(Array.from(files), policy)
  const reasons = Array.from(new Set(rejected.map(item => describeUploadReject(item, translate))))
  if (reasons.length > 0) {
    notifyError(reasons.join('；'))
  }
  uploadProgress.value.current = rejected.length
  if (fileList.length === 0) {
    uploading.value = false
    return
  }
  let failCount = rejected.length

  for (let i = 0; i < fileList.length; i += 3) {
    const batch = fileList.slice(i, i + 3)
    await Promise.allSettled(batch.map(async (file) => {
      const formData = new FormData()
      formData.append('file', file)
      try {
        await adminAPI.upload(formData, 'common')
      } catch (err: any) {
        failCount++
        const message = typeof err?.message === 'string' ? err.message.trim() : ''
        if (message && !reasons.includes(message)) reasons.push(message)
      } finally {
        uploadProgress.value.current++
      }
    }))
  }

  if (failCount > 0) {
    const reason = reasons[0] || translate('admin.media.errors.unknownReason')
    notifyError(failCount === total
      ? t('admin.media.errors.uploadFailed', { message: reason })
      : t('admin.media.errors.uploadPartialFailed', { fail: failCount, total, message: reason }))
  }
  fetchMedia(1)
  uploading.value = false
}

// Inline rename
function startRename(item: AdminMedia) {
  editingId.value = item.id
  editingName.value = item.name
}

async function saveRename(item: AdminMedia) {
  const name = editingName.value.trim()
  if (!name || name === item.name) {
    editingId.value = null
    return
  }
  try {
    await adminAPI.updateMedia(item.id, { name })
    item.name = name
    notifySuccess(t('admin.media.card.renameSaved'))
  } catch (err: any) {
    notifyError(t('admin.media.errors.renameFailed', { message: err?.message || '' }))
  } finally {
    editingId.value = null
  }
}

function handleRenameKeydown(e: KeyboardEvent, item: AdminMedia) {
  if (e.key === 'Enter') {
    e.preventDefault()
    saveRename(item)
  } else if (e.key === 'Escape') {
    editingId.value = null
  }
}

// Delete
const usageDialogOpen = ref(false)
const usageItems = ref<AdminMediaDeleteInUse[]>([])
const usageBatchIds = ref<number[]>([])
const usageOperating = ref(false)

const usageDialogTitle = computed(() => t('admin.media.usageTitle'))
const usageDialogText = computed(() => {
  const items = usageItems.value
  if (items.length === 0) return ''
  const totals: Record<string, number> = {}
  let usageCount = 0
  items.forEach((item) => {
    usageCount += item.usage.total || 0
    ;(item.usage.items || []).forEach((u) => {
      totals[u.type] = (totals[u.type] || 0) + u.count
    })
  })
  const summary = Object.entries(totals)
    .map(([type, count]) => `${t(`admin.media.usageTypes.${type}` as any)} ${count}`)
    .join('、')
  if (items.length === 1) {
    return t('admin.media.usageSingle', { count: usageCount, summary })
  }
  return t('admin.media.usageBatch', { count: items.length, usageCount, summary })
})

function openUsageDialog(items: AdminMediaDeleteInUse[], batchIds: number[]) {
  usageItems.value = items
  usageBatchIds.value = batchIds
  usageDialogOpen.value = true
}

function closeUsageDialog() {
  if (usageOperating.value) return
  usageDialogOpen.value = false
  usageItems.value = []
  usageBatchIds.value = []
}

async function finishDelete(ids: number[], mode: 'delete' | 'remove' | 'purge') {
  if (ids.length === 0) return
  if (ids.length === 1) {
    await adminAPI.deleteMedia(ids[0]!, mode)
  } else {
    await adminAPI.batchDeleteMedia(ids, mode)
  }
}

async function resolveUsageAction(action: 'remove' | 'purge') {
  if (usageItems.value.length === 0) return
  const inUseIds = usageItems.value.map((item) => item.id)
  if (action === 'purge') {
    const confirmed = await confirmAction({
      title: t('admin.media.usagePurge'),
      description: t('admin.media.usagePurgeConfirm'),
      confirmText: t('admin.media.usagePurge'),
      variant: 'destructive',
    })
    if (!confirmed) return
  }
  usageOperating.value = true
  try {
    if (action === 'remove') {
      // 正在使用的只移出素材库；同一批里未被引用的仍按正常删除清理磁盘文件
      const remaining = usageBatchIds.value.filter((id) => !inUseIds.includes(id))
      if (remaining.length > 0) await finishDelete(remaining, 'delete')
      await finishDelete(inUseIds, 'remove')
      notifySuccess(t('admin.media.usageRemoveResult'))
    } else {
      // 用户明确选择彻底删除：整批直接 purge（含未引用项）
      const targetIds = usageBatchIds.value.length > 0 ? usageBatchIds.value : inUseIds
      await finishDelete(targetIds, 'purge')
      notifySuccess(t('admin.media.usagePurgeResult'))
    }
    closeUsageDialogForce()
    clearSelection()
    await fetchMedia(pagination.page)
  } catch (err: any) {
    notifyError(t('admin.media.errors.deleteFailed', { message: err?.message || '' }))
  } finally {
    usageOperating.value = false
  }
}

function closeUsageDialogForce() {
  usageDialogOpen.value = false
  usageItems.value = []
  usageBatchIds.value = []
}

async function handleDelete(item: AdminMedia) {
  const confirmed = await confirmAction({
    title: t('admin.media.confirmDelete', { name: item.name }),
    description: t('admin.media.deleteWarning'),
  })
  if (!confirmed) return
  try {
    const res = await adminAPI.deleteMedia(item.id)
    const data = res.data.data as { deleted?: boolean; in_use?: AdminMediaDeleteInUse } | null
    if (data && data.deleted === false && data.in_use) {
      openUsageDialog([data.in_use], [item.id])
      return
    }
    fetchMedia(pagination.page)
  } catch (err: any) {
    notifyError(t('admin.media.errors.deleteFailed', { message: err?.message || '' }))
  }
}

async function handleBatchDelete() {
  const ids = Array.from(selectedIds.value)
  if (ids.length === 0) return
  const confirmed = await confirmAction({
    description: t('admin.media.batch.deleteConfirm', { count: ids.length }),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) return

  batchOperating.value = true
  try {
    const res = await adminAPI.batchDeleteMedia(ids)
    const data = res.data.data as {
      deleted?: boolean
      success_count?: number
      in_use_items?: AdminMediaDeleteInUse[]
    } | null
    if (data && data.deleted === false && (data.in_use_items?.length || 0) > 0) {
      openUsageDialog(data.in_use_items || [], ids)
      return
    }
    const successCount = data?.success_count || 0
    notifySuccess(t('admin.media.batch.deleteResult', { success: successCount, total: ids.length }))
    clearSelection()
    const nextPage = items.value.length <= successCount && pagination.page > 1 ? pagination.page - 1 : pagination.page
    await fetchMedia(nextPage)
  } catch (err: any) {
    notifyError(t('admin.media.errors.deleteFailed', { message: err?.message || '' }))
  } finally {
    batchOperating.value = false
  }
}

// P2-4 孤儿文件扫描与清理
const orphanDialogOpen = ref(false)
const orphanScanning = ref(false)
const orphanCleaning = ref(false)
const orphanScan = ref<AdminMediaOrphanScan | null>(null)

async function openOrphanDialog() {
  orphanDialogOpen.value = true
  await scanOrphans()
}

async function scanOrphans() {
  orphanScanning.value = true
  try {
    const res = await adminAPI.getMediaOrphans()
    orphanScan.value = (res.data.data as AdminMediaOrphanScan) || null
  } catch (err: any) {
    notifyError(t('admin.media.orphansScanFailed', { message: err?.message || '' }))
  } finally {
    orphanScanning.value = false
  }
}

async function handleCleanupOrphans() {
  const count = orphanScan.value?.orphan_count || 0
  if (count === 0) return
  const confirmed = await confirmAction({
    title: t('admin.media.orphansTitle'),
    description: t('admin.media.orphansCleanupConfirm', { count }),
    confirmText: t('admin.media.orphansCleanup'),
    variant: 'destructive',
  })
  if (!confirmed) return
  orphanCleaning.value = true
  try {
    const res = await adminAPI.cleanupMediaOrphans()
    const data = res.data.data as { removed_count?: number; removed_size?: number } | null
    notifySuccess(t('admin.media.orphansCleanupResult', {
      count: data?.removed_count || 0,
      size: formatFileSize(data?.removed_size || 0),
    }))
    await scanOrphans()
  } catch (err: any) {
    notifyError(t('admin.media.orphansCleanupFailed', { message: err?.message || '' }))
  } finally {
    orphanCleaning.value = false
  }
}

function onMediaThumbError(event: Event, item: AdminMedia) {
  const target = event.target as HTMLImageElement | null
  if (!target || !item.path) return
  const fallback = getImageUrl(item.path)
  if (!target.src.endsWith(fallback)) {
    target.src = fallback
  }
}

function usageSummary(item: AdminMediaDeleteInUse): string {
  return (item.usage.items || [])
    .map((u) => `${t(`admin.media.usageTypes.${u.type}` as any)} ${u.count}`)
    .join('、')
}

onMounted(() => fetchMedia(1))
</script>

<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-wrap items-center justify-between gap-4">
      <h1 class="text-2xl font-bold">{{ t('admin.media.title') }}</h1>
      <div class="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="outline" :disabled="loading || uploading || orphanScanning" @click="openOrphanDialog">
          {{ t('admin.media.orphansButton') }}
        </Button>
        <Button size="sm" :variant="batchMode ? 'secondary' : 'outline'" :disabled="loading || uploading" @click="toggleBatchMode">
          {{ batchMode ? t('admin.media.batch.exit') : t('admin.media.batch.mode') }}
        </Button>
        <FileInput
          :accept="UPLOAD_ACCEPT"
          :multiple="true"
          :disabled="uploading"
          :button-text="uploading ? t('admin.media.uploadProgress', uploadProgress) : t('admin.media.uploadNew')"
          @change="handleFileChange"
        />
      </div>
    </div>

    <!-- Filters -->
    <div class="flex flex-wrap items-center gap-3">
      <Input
        v-model="filters.search"
        :placeholder="t('admin.media.searchPlaceholder')"
        class="w-64"
      />
      <Select v-model="filters.scene">
        <SelectTrigger class="w-40">
          <SelectValue :placeholder="t('admin.media.filters.scenePlaceholder')" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="opt in sceneOptions" :key="opt.value" :value="opt.value">
            {{ opt.label() }}
          </SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div v-if="batchMode" class="flex flex-wrap items-center gap-3 rounded-lg border border-primary/20 bg-primary/5 px-4 py-3">
      <span class="text-sm font-medium">{{ t('admin.media.batch.selected', { count: selectedIds.size }) }}</span>
      <Button size="sm" variant="outline" :disabled="items.length === 0 || batchOperating" @click="toggleSelectAll">
        {{ allSelected ? t('admin.media.batch.deselectPage') : t('admin.media.batch.selectPage') }}
      </Button>
      <Button size="sm" variant="destructive-soft" :disabled="selectedIds.size === 0 || batchOperating" @click="handleBatchDelete">
        {{ t('admin.media.batch.delete') }}
      </Button>
      <button class="ml-auto text-xs text-muted-foreground hover:text-foreground" :disabled="batchOperating" @click="clearSelection">
        {{ t('admin.media.batch.clearSelection') }}
      </button>
    </div>

    <!-- Grid -->
    <div v-if="loading" class="flex items-center justify-center py-20">
      <div class="h-8 w-8 animate-spin rounded-full border-2 border-primary border-t-transparent"></div>
    </div>
    <div v-else-if="items.length === 0" class="flex flex-col items-center justify-center py-20 text-muted-foreground">
      <p>{{ t('admin.media.empty') }}</p>
    </div>
    <div v-else class="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
      <div
        v-for="item in items"
        :key="item.id"
        class="group relative overflow-hidden rounded-lg border bg-card transition-colors"
        :class="selectedIds.has(item.id) ? 'border-primary ring-2 ring-primary/20' : 'border-border'"
      >
        <!-- Thumbnail -->
        <div class="relative aspect-square overflow-hidden bg-muted">
          <img
            :src="getImageUrl(item.thumb_path || item.path)"
            :alt="item.name"
            class="h-full w-full object-contain"
            loading="lazy"
            @error="onMediaThumbError($event, item)"
          />
          <button
            v-if="batchMode"
            type="button"
            class="absolute inset-0 z-10 cursor-pointer"
            :aria-label="t('admin.media.batch.toggleItem', { name: item.name })"
            :aria-pressed="selectedIds.has(item.id)"
            @click="toggleSelect(item.id)"
          ></button>
          <div v-if="batchMode" class="absolute left-2 top-2 z-20 rounded bg-background/90 p-1 shadow-sm">
            <Checkbox :model-value="selectedIds.has(item.id)" @update:model-value="() => toggleSelect(item.id)" />
          </div>
          <!-- Hover overlay with delete -->
          <div v-if="!batchMode" class="absolute inset-0 flex items-center justify-center bg-black/40 opacity-0 transition-opacity group-hover:opacity-100">
            <Button size="sm" variant="destructive-soft" @click="handleDelete(item)">
              {{ t('admin.common.delete') }}
            </Button>
          </div>
        </div>
        <!-- Info -->
        <div class="space-y-1 p-2">
          <!-- Editable name -->
          <div v-if="editingId === item.id" class="flex">
            <Input
              v-model="editingName"
              class="h-7 text-xs"
              autofocus
              @blur="saveRename(item)"
              @keydown="handleRenameKeydown($event, item)"
            />
          </div>
          <p
            v-else
            class="cursor-pointer truncate text-xs font-medium hover:text-primary"
            :title="t('admin.media.card.editName')"
            @click="startRename(item)"
          >
            {{ item.name }}
          </p>
          <p class="truncate text-[10px] text-muted-foreground">
            {{ formatFileSize(item.size) }}
            <span v-if="item.width && item.height"> &middot; {{ item.width }} x {{ item.height }}</span>
          </p>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <ListPagination
      :page="pagination.page"
      :total-page="pagination.total_page"
      :total="pagination.total"
      :page-size="pagination.page_size"
      :page-size-options="pageSizeOptions"
      @change-page="changePage"
      @change-page-size="changePageSize"
    />

    <!-- 图片被引用时的处理弹窗 -->
    <Dialog :open="usageDialogOpen" @update:open="(open: boolean) => { if (!open) closeUsageDialog() }">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ usageDialogTitle }}</DialogTitle>
          <DialogDescription>{{ usageDialogText }}</DialogDescription>
        </DialogHeader>
        <div class="space-y-4">
          <div v-if="usageItems.length > 1" class="max-h-48 space-y-1.5 overflow-y-auto rounded-lg border bg-muted/30 p-3">
            <div v-for="item in usageItems" :key="item.id" class="flex items-center justify-between gap-3 text-xs">
              <span class="min-w-0 truncate font-medium">{{ item.name }}</span>
              <span class="shrink-0 text-muted-foreground">{{ usageSummary(item) }}</span>
            </div>
          </div>
          <div class="grid gap-2">
            <Button class="h-auto justify-start whitespace-normal py-3 text-left" :disabled="usageOperating" @click="resolveUsageAction('remove')">
              <span class="flex flex-col items-start gap-0.5">
                <span class="font-semibold">{{ t('admin.media.usageRemoveOnly') }}</span>
                <span class="text-xs font-normal opacity-75">{{ t('admin.media.usageRemoveOnlyHint') }}</span>
              </span>
            </Button>
            <Button
              variant="destructive-soft"
              class="h-auto justify-start whitespace-normal py-3 text-left"
              :disabled="usageOperating"
              @click="resolveUsageAction('purge')"
            >
              <span class="flex flex-col items-start gap-0.5">
                <span class="font-semibold">{{ t('admin.media.usagePurge') }}</span>
                <span class="text-xs font-normal opacity-75">{{ t('admin.media.usagePurgeHint') }}</span>
              </span>
            </Button>
            <Button variant="ghost" :disabled="usageOperating" @click="closeUsageDialog">
              {{ t('admin.common.cancel') }}
            </Button>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>

    <!-- 无主文件扫描与清理弹窗 -->
    <Dialog :open="orphanDialogOpen" @update:open="(open: boolean) => { orphanDialogOpen = open }">
      <DialogScrollContent class="max-w-xl">
        <DialogHeader>
          <DialogTitle>{{ t('admin.media.orphansTitle') }}</DialogTitle>
          <DialogDescription v-if="orphanScan">
            {{ t('admin.media.orphansSummary', {
              count: orphanScan.orphan_count,
              size: formatFileSize(orphanScan.orphan_size),
              missing: orphanScan.missing_count,
            }) }}
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-4">
          <div v-if="orphanScanning" class="py-8 text-center text-sm text-muted-foreground">
            {{ t('admin.media.orphansScanning') }}
          </div>
          <template v-else-if="orphanScan">
            <p v-if="orphanScan.orphan_count === 0" class="rounded-lg border bg-muted/30 px-4 py-6 text-center text-sm text-muted-foreground">
              {{ t('admin.media.orphansEmpty') }}
            </p>
            <div v-else class="max-h-64 space-y-1 overflow-y-auto rounded-lg border bg-muted/30 p-2">
              <div v-for="file in orphanScan.orphans.slice(0, 100)" :key="file.path" class="flex items-center justify-between gap-3 rounded px-2 py-1 text-xs">
                <span class="min-w-0 truncate font-mono">{{ file.path }}</span>
                <span class="shrink-0 text-muted-foreground">{{ formatFileSize(file.size) }}</span>
              </div>
              <p v-if="orphanScan.orphans.length > 100" class="px-2 py-1 text-[11px] text-muted-foreground">
                ... (+{{ orphanScan.orphans.length - 100 }})
              </p>
            </div>
            <div v-if="orphanScan.missing_count > 0" class="space-y-1 rounded-lg border border-amber-300/60 bg-amber-50/60 p-3 text-xs dark:border-amber-700/50 dark:bg-amber-950/20">
              <p class="font-medium">{{ t('admin.media.orphansMissingNote') }}</p>
              <p v-for="path in orphanScan.missing.slice(0, 10)" :key="path" class="truncate font-mono text-muted-foreground">{{ path }}</p>
            </div>
            <div class="flex justify-end gap-2">
              <Button variant="ghost" :disabled="orphanCleaning" @click="orphanDialogOpen = false">
                {{ t('admin.common.cancel') }}
              </Button>
              <Button
                variant="destructive-soft"
                :disabled="orphanCleaning || orphanScanning || orphanScan.orphan_count === 0"
                @click="handleCleanupOrphans"
              >
                {{ t('admin.media.orphansCleanup') }}
              </Button>
            </div>
          </template>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
