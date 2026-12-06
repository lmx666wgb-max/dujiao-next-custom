<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminCategory, AdminDeliveryTemplate, AdminProduct } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Switch } from '@/components/ui/switch'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import TableSkeleton from '@/components/TableSkeleton.vue'
import ListPagination from '@/components/ListPagination.vue'
import TableStatusSwitch from '@/components/admin/TableStatusSwitch.vue'
import TemplateVariablePicker from '@/components/admin/templates/TemplateVariablePicker.vue'
import TemplateCustomVariablesDialog from '@/components/admin/templates/TemplateCustomVariablesDialog.vue'
import { useTemplateVariables } from '@/composables/useTemplateVariables'
import { useListRefresh, type ListFetchOptions } from '@/composables/useListRefresh'
import { extractTemplateKeys, insertTemplateToken, unknownTemplateKeys } from '@/utils/templateVariables'
import { formatDate, getLocalizedText } from '@/utils/format'
import { notifyError, notifyInfo, notifySuccess } from '@/utils/notify'

const { t } = useI18n()

const variableStore = useTemplateVariables('delivery')
const showVariablesDialog = ref(false)
const variableSaving = ref(false)
const variableDialogError = ref('')
const showSamplePreview = ref(false)
const samplePreviewing = ref(false)
const samplePreviewContent = ref('')
const sampleWarnings = ref<string[]>([])
const contentInput = ref<{ $el?: HTMLTextAreaElement } | null>(null)

const loading = ref(true)
const { refreshing, refreshList } = useListRefresh()
const templates = ref<AdminDeliveryTemplate[]>([])
const pagination = ref({ page: 1, page_size: 20, total: 0, total_page: 1 })
const pageSizeOptions = [10, 20, 50, 100]
const filters = reactive({ search: '', enabled: '__all__' })

const categories = ref<AdminCategory[]>([])
const products = ref<AdminProduct[]>([])

const showEditor = ref(false)
const editingTemplate = ref<AdminDeliveryTemplate | null>(null)
const submitting = ref(false)
const editorError = ref('')
const form = reactive({
  name: '',
  scopeType: 'all' as 'all' | 'category' | 'product',
  scopeIds: [] as number[],
  deliveryTypes: ['manual'] as string[],
  content: '',
  isDefault: false,
  enabled: true,
})

const showPreview = ref(false)
const previewOrderId = ref('')
const previewCards = ref('')
const previewLoading = ref(false)
const previewError = ref('')
const previewResult = ref('')

const showDeleteConfirm = ref(false)
const statusLoadingId = ref<number | null>(null)
const deletingTemplate = ref<AdminDeliveryTemplate | null>(null)
const deleting = ref(false)

const categoryMap = computed(() => new Map(categories.value.map((item) => [Number(item.id), item])))
const productMap = computed(() => new Map(products.value.map((item) => [Number(item.id), item])))

const fetchTemplates = async (page = 1, options: ListFetchOptions = {}) => {
  if (!options.preserveRows) loading.value = true
  try {
    const response = await adminAPI.getDeliveryTemplates({
      page,
      page_size: pagination.value.page_size,
      search: filters.search.trim() || undefined,
      enabled: filters.enabled === '__all__' ? undefined : filters.enabled === 'enabled',
    })
    templates.value = response.data.data?.items || []
    pagination.value = {
      ...pagination.value,
      page,
      total: Number(response.data.data?.total || 0),
      total_page: Math.max(1, Math.ceil(Number(response.data.data?.total || 0) / pagination.value.page_size)),
    }
  } catch {
    if (!options.preserveRows) templates.value = []
  } finally {
    if (!options.preserveRows) loading.value = false
  }
}

const fetchOptions = async () => {
  try {
    const [categoryResponse, productResponse] = await Promise.all([
      adminAPI.getCategories(),
      adminAPI.getProducts({ page: 1, page_size: 200 }),
    ])
    categories.value = categoryResponse.data.data || []
    products.value = productResponse.data.data || []
  } catch {
    categories.value = []
    products.value = []
  }
}

const handleSearch = () => fetchTemplates(1, { preserveRows: true })

const refresh = () => {
  refreshList(() => fetchTemplates(pagination.value.page, { preserveRows: true }))
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.value.total_page) return
  fetchTemplates(page)
}

const changePageSize = (size: number) => {
  if (size === pagination.value.page_size) return
  pagination.value.page_size = size
  fetchTemplates(1)
}

const contentVariables = (content: string) => extractTemplateKeys(content || '')
const unknownVariables = computed(() => unknownTemplateKeys(form.content, variableStore.availableKeys.value))
const hasCardsVariable = computed(() => contentVariables(form.content).includes('cards'))

const scopeLabel = (template: AdminDeliveryTemplate) => {
  if (template.scope_type === 'all') return t('admin.deliveryTemplates.scope.all')
  if (template.scope_type === 'category') {
    const names = (template.scope_ids || []).map((id) => getLocalizedText(categoryMap.value.get(Number(id))?.name) || `#${id}`)
    return `${t('admin.deliveryTemplates.scope.category')} · ${names.slice(0, 2).join('、')}${names.length > 2 ? '…' : ''}`
  }
  const names = (template.scope_ids || []).map((id) => getLocalizedText(productMap.value.get(Number(id))?.title) || `#${id}`)
  return `${t('admin.deliveryTemplates.scope.product')} · ${names.slice(0, 2).join('、')}${names.length > 2 ? '…' : ''}`
}

const scopeOptions = computed(() => (form.scopeType === 'category' ? categories.value : products.value))
const optionLabel = (item: AdminCategory | AdminProduct) =>
  getLocalizedText('name' in item ? item.name : item.title) || `#${item.id}`

const resetForm = () => {
  form.name = ''
  form.scopeType = 'all'
  form.scopeIds = []
  form.deliveryTypes = ['manual']
  form.content = ''
  form.isDefault = false
  form.enabled = true
  editorError.value = ''
}

const openCreate = () => {
  editingTemplate.value = null
  resetForm()
  showEditor.value = true
}

const openEdit = (template: AdminDeliveryTemplate) => {
  editingTemplate.value = template
  form.name = template.name
  form.scopeType = template.scope_type
  form.scopeIds = [...(template.scope_ids || [])].map(Number)
  form.deliveryTypes = [...(template.delivery_types || [])]
  form.content = template.content
  form.isDefault = template.is_default
  form.enabled = template.enabled
  editorError.value = ''
  showEditor.value = true
}

const handleScopeTypeChange = () => {
  form.scopeIds = []
  if (form.scopeType !== 'all') form.isDefault = false
}

const toggleDeliveryType = (value: string) => {
  if (form.deliveryTypes.includes(value)) {
    form.deliveryTypes = form.deliveryTypes.filter((item) => item !== value)
  } else {
    form.deliveryTypes = [...form.deliveryTypes, value]
  }
}

const insertVariable = async (key: string) => {
  const token = `{{${key}}}`
  const element = contentInput.value?.$el
  const next = insertTemplateToken(
    form.content,
    token,
    element?.selectionStart ?? form.content.length,
    element?.selectionEnd ?? form.content.length,
  )
  form.content = next.value
  await nextTick()
  element?.focus()
  element?.setSelectionRange(next.cursor, next.cursor)
}

const validateForm = () => {
  if (!form.name.trim()) return t('admin.deliveryTemplates.errors.nameRequired')
  if (!form.content.trim()) return t('admin.deliveryTemplates.errors.contentRequired')
  if (!form.deliveryTypes.length) return t('admin.deliveryTemplates.errors.typesRequired')
  if (form.scopeType !== 'all' && !form.scopeIds.length) return t('admin.deliveryTemplates.errors.scopeRequired')
  return ''
}

const submitTemplate = async () => {
  editorError.value = validateForm()
  if (editorError.value) return
  submitting.value = true
  try {
    const payload = {
      name: form.name.trim(),
      scope_type: form.scopeType,
      scope_ids: form.scopeType === 'all' ? [] : form.scopeIds,
      delivery_types: form.deliveryTypes,
      content: form.content,
      is_default: form.scopeType === 'all' ? form.isDefault : false,
      enabled: form.enabled,
    }
    if (editingTemplate.value) {
      await adminAPI.updateDeliveryTemplate(editingTemplate.value.id, payload)
      notifySuccess(t('admin.deliveryTemplates.alerts.updated'))
    } else {
      await adminAPI.createDeliveryTemplate(payload)
      notifySuccess(t('admin.deliveryTemplates.alerts.created'))
    }
    showEditor.value = false
    if (unknownVariables.value.length) {
      notifyInfo(t('admin.templateVariables.unknownSaved', { vars: unknownVariables.value.join(', ') }))
    }
    await fetchTemplates(editingTemplate.value ? pagination.value.page : 1)
  } catch (err: any) {
    editorError.value = err?.message || t('admin.deliveryTemplates.errors.saveFailed')
  } finally {
    submitting.value = false
  }
}

const toggleEnabled = async (template: AdminDeliveryTemplate, enabled: boolean) => {
  if (statusLoadingId.value === template.id) return
  statusLoadingId.value = template.id
  const previous = template.enabled
  template.enabled = enabled
  try {
    await adminAPI.updateDeliveryTemplate(template.id, {
      name: template.name,
      scope_type: template.scope_type,
      scope_ids: template.scope_ids || [],
      delivery_types: template.delivery_types,
      content: template.content,
      is_default: template.is_default,
      enabled,
    })
    await fetchTemplates(pagination.value.page, { preserveRows: true })
  } catch {
    template.enabled = previous
    notifyError(t('admin.deliveryTemplates.errors.saveFailed'))
  } finally {
    statusLoadingId.value = null
  }
}

const askDelete = (template: AdminDeliveryTemplate) => {
  deletingTemplate.value = template
  showDeleteConfirm.value = true
}

const confirmDelete = async () => {
  if (!deletingTemplate.value) return
  deleting.value = true
  try {
    await adminAPI.deleteDeliveryTemplate(deletingTemplate.value.id)
    notifySuccess(t('admin.deliveryTemplates.alerts.deleted'))
    showDeleteConfirm.value = false
    const targetPage = templates.value.length === 1 && pagination.value.page > 1 ? pagination.value.page - 1 : pagination.value.page
    await fetchTemplates(targetPage)
  } catch (err: any) {
    notifyError(err?.message || t('admin.deliveryTemplates.errors.deleteFailed'))
  } finally {
    deleting.value = false
  }
}

const openPreview = () => {
  previewOrderId.value = ''
  previewCards.value = 'TEST-CARD-0001\nTEST-CARD-0002'
  previewResult.value = ''
  previewError.value = ''
  showPreview.value = true
}

const runPreview = async () => {
  previewError.value = ''
  previewResult.value = ''
  if (!previewOrderId.value.trim()) return
  previewLoading.value = true
  try {
    const response = await adminAPI.previewDeliveryTemplate({
      template_id: editingTemplate.value?.id,
      content: form.content,
      order_id: Number(previewOrderId.value),
      cards_text: previewCards.value,
    })
    previewResult.value = response.data.data?.content || ''
  } catch (err: any) {
    previewError.value = err?.message || t('admin.deliveryTemplates.preview.failed')
  } finally {
    previewLoading.value = false
  }
}

const saveVariable = async (payload: { originalKey: string; key: string; label: string; value: string }) => {
  variableSaving.value = true
  variableDialogError.value = ''
  try {
    if (payload.originalKey) {
      await variableStore.updateVariable(payload.originalKey, payload)
    } else {
      await variableStore.createVariable(payload)
    }
    notifySuccess(t('admin.templateVariables.alerts.saved'))
    showVariablesDialog.value = false
  } catch (err: any) {
    variableDialogError.value = err?.message || t('admin.templateVariables.errors.saveFailed')
  } finally {
    variableSaving.value = false
  }
}

const removeVariable = async (key: string) => {
  variableSaving.value = true
  variableDialogError.value = ''
  try {
    await variableStore.deleteVariable(key)
    notifySuccess(t('admin.templateVariables.alerts.deleted'))
  } catch (err: any) {
    variableDialogError.value = err?.message || t('admin.templateVariables.errors.deleteFailed')
  } finally {
    variableSaving.value = false
  }
}

const openSamplePreview = async () => {
  showSamplePreview.value = true
  samplePreviewing.value = true
  sampleWarnings.value = []
  samplePreviewContent.value = ''
  try {
    const response = await adminAPI.previewTemplateVariables({ scope: 'delivery', content: form.content })
    samplePreviewContent.value = response.data.data?.body || ''
    sampleWarnings.value = response.data.data?.warnings || []
  } catch (err: any) {
    samplePreviewContent.value = err?.message || t('admin.templateVariables.previewFailed')
  } finally {
    samplePreviewing.value = false
  }
}

onMounted(() => {
  fetchTemplates()
  fetchOptions()
  variableStore.load()
})
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div>
        <h1 class="text-2xl font-semibold">{{ t('admin.deliveryTemplates.title') }}</h1>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.deliveryTemplates.subtitle') }}</p>
      </div>
      <Button size="sm" class="w-full gap-2 sm:w-auto" @click="openCreate">
        <svg class="h-4 w-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
        </svg>
        {{ t('admin.deliveryTemplates.create') }}
      </Button>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm">
      <div class="grid grid-cols-1 gap-3 md:grid-cols-12">
        <div class="md:col-span-6">
          <Input v-model="filters.search" :placeholder="t('admin.deliveryTemplates.filterSearch')" @keyup.enter="handleSearch" />
        </div>
        <div class="md:col-span-3">
          <Select v-model="filters.enabled" @update:modelValue="handleSearch">
            <SelectTrigger class="h-9 w-full">
              <SelectValue :placeholder="t('admin.deliveryTemplates.filterStatusAll')" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__all__">{{ t('admin.deliveryTemplates.filterStatusAll') }}</SelectItem>
              <SelectItem value="enabled">{{ t('admin.deliveryTemplates.status.enabled') }}</SelectItem>
              <SelectItem value="disabled">{{ t('admin.deliveryTemplates.status.disabled') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="md:col-span-3 flex items-center justify-end">
          <Button size="sm" class="w-full md:w-auto" @click="handleSearch">{{ t('admin.common.search') }}</Button>
        </div>
      </div>
    </div>

    <div class="rounded-xl border border-border bg-card overflow-x-auto">
      <Table class="min-w-[1100px] table-fixed">
        <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
          <TableRow>
            <TableHead class="w-[260px] px-4 py-3">{{ t('admin.deliveryTemplates.table.name') }}</TableHead>
            <TableHead class="w-[140px] px-4 py-3">{{ t('admin.deliveryTemplates.table.scope') }}</TableHead>
            <TableHead class="w-[150px] px-4 py-3">{{ t('admin.deliveryTemplates.table.types') }}</TableHead>
            <TableHead class="w-[145px] px-4 py-3">{{ t('admin.deliveryTemplates.table.variables') }}</TableHead>
            <TableHead class="w-[55px] px-4 py-3">{{ t('admin.deliveryTemplates.table.version') }}</TableHead>
            <TableHead class="w-[80px] px-4 py-3">{{ t('admin.deliveryTemplates.table.status') }}</TableHead>
            <TableHead class="w-[140px] px-4 py-3">{{ t('admin.deliveryTemplates.table.updatedAt') }}</TableHead>
            <TableHead class="w-[145px] px-4 py-3 text-right">{{ t('admin.deliveryTemplates.table.actions') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody class="divide-y divide-border">
          <TableRow v-if="loading">
            <TableCell :colspan="8" class="p-0"><TableSkeleton :columns="8" :rows="4" /></TableCell>
          </TableRow>
          <TableRow v-else-if="templates.length === 0">
            <TableCell colspan="8" class="px-4 py-8 text-center text-muted-foreground">{{ t('admin.deliveryTemplates.empty') }}</TableCell>
          </TableRow>
          <TableRow v-for="template in templates" :key="template.id" class="!h-auto hover:bg-muted/30">
            <TableCell class="!h-auto overflow-hidden px-4 py-3">
              <div class="flex min-w-0 flex-wrap items-center gap-2">
                <span class="max-w-full truncate font-medium text-foreground">{{ template.name }}</span>
                <span v-if="template.is_default" class="inline-flex shrink-0 rounded-full border border-status-info-border bg-status-info-bg px-2 py-0.5 text-[11px] text-status-info-fg">
                  {{ t('admin.deliveryTemplates.defaultBadge') }}
                </span>
              </div>
              <div class="mt-1 w-full truncate font-mono text-[11px] text-muted-foreground">{{ template.content }}</div>
            </TableCell>
            <TableCell class="!h-auto overflow-hidden !whitespace-normal px-4 py-3 text-xs text-muted-foreground"><div class="break-words">{{ scopeLabel(template) }}</div></TableCell>
            <TableCell class="!h-auto overflow-hidden !whitespace-normal px-4 py-3">
              <div class="flex !flex-wrap gap-1">
                <span v-for="type in template.delivery_types" :key="type" class="shrink-0 rounded-full border border-border bg-muted/30 px-2 py-0.5 text-[11px] text-muted-foreground">
                  {{ t(`admin.deliveryTemplates.types.${type}`) }}
                </span>
              </div>
            </TableCell>
            <TableCell class="!h-auto overflow-hidden whitespace-normal px-4 py-3">
              <div class="truncate font-mono text-[11px] text-foreground" :title="contentVariables(template.content).join(', ')">
                {{ contentVariables(template.content).slice(0, 2).join(' · ') }}
                <span v-if="contentVariables(template.content).length > 2" class="text-muted-foreground"> +{{ contentVariables(template.content).length - 2 }}</span>
              </div>
              <div v-if="template.unknown_variables?.length" class="mt-1 truncate text-[11px] text-status-warn-fg" :title="template.unknown_variables.join(', ')">
                {{ t('admin.deliveryTemplates.unknownVars') }}: {{ template.unknown_variables.join(', ') }}
              </div>
            </TableCell>
            <TableCell class="!h-auto overflow-hidden px-4 py-3 font-mono text-xs text-foreground">v{{ template.version }}</TableCell>
            <TableCell class="!h-auto overflow-hidden px-4 py-3">
              <TableStatusSwitch
                :model-value="template.enabled"
                :loading="statusLoadingId === template.id"
                :on-label="t('admin.deliveryTemplates.status.enabled')"
                :off-label="t('admin.deliveryTemplates.status.disabled')"
                :aria-label="`${template.name} ${template.enabled ? t('admin.deliveryTemplates.status.enabled') : t('admin.deliveryTemplates.status.disabled')}`"
                @update:model-value="(value) => toggleEnabled(template, value)"
              />
            </TableCell>
            <TableCell class="!h-auto overflow-hidden px-4 py-3 text-xs text-muted-foreground">{{ formatDate(template.updated_at) || '-' }}</TableCell>
            <TableCell class="!h-auto overflow-hidden px-4 py-3 text-right">
              <div class="flex flex-wrap items-center justify-end gap-1">
                <Button size="sm" variant="outline" @click="openEdit(template)">{{ t('admin.common.edit') }}</Button>
                <Button size="sm" variant="destructive-soft" @click="askDelete(template)">{{ t('admin.common.delete') }}</Button>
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
      >
        <template #actions>
          <Button size="sm" variant="outline" class="h-8" :disabled="refreshing" @click="refresh">{{ t('admin.common.refresh') }}</Button>
        </template>
      </ListPagination>
    </div>

    <Dialog v-model:open="showEditor">
      <DialogScrollContent class="w-[calc(100vw-0.75rem)] max-w-5xl p-4 sm:p-6" @interact-outside="(e) => e.preventDefault()">
        <DialogHeader>
          <DialogTitle>{{ editingTemplate ? t('admin.deliveryTemplates.modal.editTitle') : t('admin.deliveryTemplates.modal.createTitle') }}</DialogTitle>
        </DialogHeader>
        <form class="space-y-4" @submit.prevent="submitTemplate">
          <div class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1fr)_320px]">
            <div class="space-y-4">
              <div class="space-y-1.5">
                <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.form.name') }}</label>
                <Input v-model="form.name" maxlength="120" :placeholder="t('admin.deliveryTemplates.form.namePlaceholder')" />
              </div>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.form.scopeType') }}</label>
                  <Select v-model="form.scopeType" @update:modelValue="handleScopeTypeChange">
                    <SelectTrigger class="h-9 w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="all">{{ t('admin.deliveryTemplates.scope.all') }}</SelectItem>
                      <SelectItem value="category">{{ t('admin.deliveryTemplates.scope.category') }}</SelectItem>
                      <SelectItem value="product">{{ t('admin.deliveryTemplates.scope.product') }}</SelectItem>
                    </SelectContent>
                  </Select>
                  <p class="text-[11px] text-muted-foreground">{{ t('admin.deliveryTemplates.form.scopeHint') }}</p>
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.form.deliveryTypes') }}</label>
                  <div class="flex flex-wrap gap-2">
                    <button
                      v-for="type in ['auto', 'manual', 'upstream']"
                      :key="type"
                      type="button"
                      class="rounded-full border px-2.5 py-1 text-xs"
                      :class="form.deliveryTypes.includes(type) ? 'border-primary bg-primary/10 text-foreground' : 'border-border bg-background text-muted-foreground'"
                      @click="toggleDeliveryType(type)"
                    >
                      {{ t(`admin.deliveryTemplates.types.${type}`) }}
                    </button>
                  </div>
                  <p class="text-[11px] text-muted-foreground">{{ t('admin.deliveryTemplates.form.deliveryTypesHint') }}</p>
                </div>
              </div>

              <div v-if="form.scopeType !== 'all'" class="space-y-1.5">
                <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.form.scopeIds') }}</label>
                <div class="max-h-36 overflow-auto rounded-lg border border-border bg-background p-2">
                  <label v-for="item in scopeOptions" :key="item.id" class="flex cursor-pointer items-center gap-2 rounded px-1.5 py-1 text-xs hover:bg-muted/40">
                    <input v-model="form.scopeIds" type="checkbox" :value="Number(item.id)" class="h-3.5 w-3.5 rounded border-border" />
                    <span class="text-foreground">{{ optionLabel(item) }}</span>
                    <span class="ml-auto font-mono text-[11px] text-muted-foreground">#{{ item.id }}</span>
                  </label>
                </div>
              </div>

              <div class="space-y-1.5">
                <div class="flex items-center justify-between gap-2">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.form.content') }}</label>
                  <div class="flex items-center gap-1.5">
                    <Button type="button" size="sm" variant="outline" class="h-7" @click="openSamplePreview">
                      {{ t('admin.templateVariables.previewSample') }}
                    </Button>
                    <Button type="button" size="sm" variant="outline" class="h-7" @click="openPreview">
                      {{ t('admin.deliveryTemplates.preview.run') }}
                    </Button>
                  </div>
                </div>
                <Textarea
                  ref="contentInput"
                  v-model="form.content"
                  rows="9"
                  class="font-mono text-xs"
                  :placeholder="t('admin.deliveryTemplates.form.contentPlaceholder')"
                />
                <div class="text-[11px] text-muted-foreground">
                  {{ t('admin.templateVariables.currentVariables', { count: contentVariables(form.content).length }) }}
                </div>
                <div v-if="!hasCardsVariable" class="rounded-md border border-status-warn-border bg-status-warn-bg px-2 py-1.5 text-[11px] text-status-warn-fg">
                  {{ t('admin.deliveryTemplates.form.noCardsWarning') }}
                </div>
                <div v-if="unknownVariables.length" class="rounded-md border border-status-warn-border bg-status-warn-bg px-2 py-1.5 text-[11px] text-status-warn-fg">
                  {{ t('admin.templateVariables.unknownWarning', { vars: unknownVariables.join(', ') }) }}
                </div>
              </div>
            </div>

            <div class="space-y-4">
              <TemplateVariablePicker
                scope="delivery"
                :system-variables="variableStore.systemVariables.value"
                :custom-variables="variableStore.customVariables.value"
                :loading="variableStore.loading.value"
                compact
                @insert="insertVariable"
                @manage="showVariablesDialog = true"
              />

              <div class="space-y-3 rounded-lg border border-border bg-background p-3">
                <label class="flex items-center justify-between gap-3 text-xs text-foreground">
                  <span>{{ t('admin.deliveryTemplates.form.isDefault') }}</span>
                  <Switch v-model="form.isDefault" :disabled="form.scopeType !== 'all'" />
                </label>
                <label class="flex items-center justify-between gap-3 text-xs text-foreground">
                  <span>{{ t('admin.deliveryTemplates.form.enabled') }}</span>
                  <Switch v-model="form.enabled" />
                </label>
              </div>

              <div class="rounded-lg border border-border bg-muted/20 p-3 text-[11px] text-muted-foreground">
                <div>{{ t('admin.deliveryTemplates.scope.all') }} → {{ t('admin.deliveryTemplates.scope.category') }} → {{ t('admin.deliveryTemplates.scope.product') }}</div>
                <div class="mt-1">v{{ editingTemplate?.version || 1 }}</div>
              </div>
            </div>
          </div>

          <div v-if="editorError" class="rounded-lg border border-danger-border bg-danger-bg px-3 py-2 text-sm text-danger-fg">
            {{ editorError }}
          </div>
          <div class="flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
            <Button type="button" variant="outline" class="w-full sm:w-auto" @click="showEditor = false">{{ t('admin.common.cancel') }}</Button>
            <Button type="submit" class="w-full sm:w-auto" :disabled="submitting">
              {{ submitting ? t('admin.common.submitting') : t('admin.common.confirm') }}
            </Button>
          </div>
        </form>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showPreview">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-2xl p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.deliveryTemplates.modal.previewTitle') }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-3">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.preview.orderId') }}</label>
              <Input v-model="previewOrderId" :placeholder="t('admin.deliveryTemplates.preview.orderIdPlaceholder')" />
            </div>
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.preview.cards') }}</label>
              <Textarea v-model="previewCards" rows="3" class="font-mono text-xs" :placeholder="t('admin.deliveryTemplates.preview.cardsPlaceholder')" />
            </div>
          </div>
          <div class="flex justify-end">
            <Button size="sm" :disabled="previewLoading" @click="runPreview">
              {{ previewLoading ? t('admin.common.loading') : t('admin.deliveryTemplates.preview.run') }}
            </Button>
          </div>
          <div v-if="previewError" class="rounded-lg border border-danger-border bg-danger-bg p-3 text-sm text-danger-fg">{{ previewError }}</div>
          <div v-else-if="previewResult">
            <div class="mb-1 text-xs font-medium text-muted-foreground">{{ t('admin.deliveryTemplates.preview.result') }}</div>
            <pre class="max-h-72 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-muted/30 p-3 font-mono text-xs text-foreground">{{ previewResult }}</pre>
          </div>
          <p v-else class="rounded-lg bg-muted/30 p-3 text-xs text-muted-foreground">{{ t('admin.deliveryTemplates.preview.empty') }}</p>
        </div>
      </DialogScrollContent>
    </Dialog>

    <Dialog v-model:open="showDeleteConfirm">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-md p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.common.delete') }}</DialogTitle>
        </DialogHeader>
        <p class="text-sm text-muted-foreground">{{ t('admin.deliveryTemplates.deleteConfirm', { name: deletingTemplate?.name || '' }) }}</p>
        <div class="mt-4 flex flex-col-reverse gap-3 sm:flex-row sm:justify-end">
          <Button variant="outline" class="w-full sm:w-auto" @click="showDeleteConfirm = false">{{ t('admin.common.cancel') }}</Button>
          <Button variant="destructive" class="w-full sm:w-auto" :disabled="deleting" @click="confirmDelete">
            {{ deleting ? t('admin.common.submitting') : t('admin.common.delete') }}
          </Button>
        </div>
      </DialogScrollContent>
    </Dialog>

    <TemplateCustomVariablesDialog
      v-model:open="showVariablesDialog"
      :variables="variableStore.customVariables.value"
      :saving="variableSaving"
      :error="variableDialogError"
      @save="saveVariable"
      @remove="removeVariable"
    />

    <Dialog v-model:open="showSamplePreview">
      <DialogScrollContent class="w-[calc(100vw-1rem)] max-w-2xl p-4 sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.templateVariables.previewTitle') }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-3">
          <p class="text-xs text-muted-foreground">{{ t('admin.templateVariables.previewHint') }}</p>
          <div v-if="samplePreviewing" class="rounded-lg bg-muted/30 p-4 text-sm text-muted-foreground">
            {{ t('admin.common.loading') }}
          </div>
          <pre v-else class="max-h-80 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-muted/30 p-3 font-mono text-xs text-foreground">{{ samplePreviewContent || '—' }}</pre>
          <div v-if="sampleWarnings.length" class="rounded-md border border-status-warn-border bg-status-warn-bg px-3 py-2 text-xs text-status-warn-fg">
            {{ t('admin.templateVariables.unknownWarning', { vars: sampleWarnings.join(', ') }) }}
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
