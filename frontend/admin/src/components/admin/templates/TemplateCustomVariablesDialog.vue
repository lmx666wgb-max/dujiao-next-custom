<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Lock, Pencil, Plus, Trash2 } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import type { AdminCustomTemplateVariable } from '@/api/types'

const props = withDefaults(
  defineProps<{
    open: boolean
    variables: AdminCustomTemplateVariable[]
    saving?: boolean
    error?: string
  }>(),
  { saving: false, error: '' },
)

const emit = defineEmits<{
  'update:open': [value: boolean]
  save: [payload: { originalKey: string; key: string; label: string; value: string }]
  remove: [key: string]
}>()

const { t } = useI18n()
const editingKey = ref('')
const formVisible = ref(false)
const form = reactive({ key: '', label: '', value: '' })
const localError = ref('')

const tokenLabel = (key: string) => `{{${key}}}`

const resetForm = () => {
  editingKey.value = ''
  form.key = ''
  form.label = ''
  form.value = ''
  formVisible.value = false
  localError.value = ''
}

watch(
  () => props.open,
  (open) => {
    if (!open) resetForm()
  },
)

watch(
  () => props.error,
  (value) => {
    if (value) localError.value = value
  },
)

const openCreate = () => {
  resetForm()
  formVisible.value = true
}

const openEdit = (variable: AdminCustomTemplateVariable) => {
  editingKey.value = variable.key
  form.key = variable.key
  form.label = variable.label
  form.value = variable.value
  formVisible.value = true
  localError.value = ''
}

const submit = () => {
  localError.value = ''
  if (!form.label.trim()) {
    localError.value = t('admin.templateVariables.errors.labelRequired')
    return
  }
  emit('save', {
    originalKey: editingKey.value,
    key: form.key.trim(),
    label: form.label.trim(),
    value: form.value,
  })
}

const confirmRemove = (variable: AdminCustomTemplateVariable) => {
  if (!window.confirm(t('admin.templateVariables.deleteConfirm', { label: variable.label }))) return
  emit('remove', variable.key)
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogScrollContent class="w-[calc(100vw-0.75rem)] max-w-2xl p-4 sm:p-6" @interact-outside="(e) => e.preventDefault()">
      <DialogHeader>
        <DialogTitle class="flex items-center gap-2">
          {{ t('admin.templateVariables.dialogTitle') }}
        </DialogTitle>
      </DialogHeader>

      <div class="space-y-4">
        <div class="rounded-lg border border-status-info-border bg-status-info-bg p-3 text-xs text-status-info-fg">
          {{ t('admin.templateVariables.dialogDesc') }}
        </div>

        <div v-if="!formVisible" class="flex items-center justify-between gap-3">
          <div class="text-xs text-muted-foreground">
            {{ t('admin.templateVariables.customCount', { count: variables.length }) }}
          </div>
          <Button type="button" size="sm" class="gap-1.5" @click="openCreate">
            <Plus class="h-3.5 w-3.5" />
            {{ t('admin.templateVariables.add') }}
          </Button>
        </div>

        <form v-if="formVisible" class="space-y-3 rounded-lg border border-border bg-muted/20 p-3" @submit.prevent="submit">
          <div class="text-xs font-medium text-foreground">
            {{ editingKey ? t('admin.templateVariables.editTitle') : t('admin.templateVariables.addTitle') }}
          </div>
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.templateVariables.key') }}</label>
              <Input v-model="form.key" class="font-mono" :placeholder="t('admin.templateVariables.keyPlaceholder')" maxlength="32" />
              <p class="text-[11px] text-muted-foreground">{{ t('admin.templateVariables.keyHint') }}</p>
            </div>
            <div class="space-y-1.5">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.templateVariables.label') }}</label>
              <Input v-model="form.label" :placeholder="t('admin.templateVariables.labelPlaceholder')" maxlength="60" />
              <p class="text-[11px] text-muted-foreground">{{ t('admin.templateVariables.labelHint') }}</p>
            </div>
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.templateVariables.value') }}</label>
            <Textarea v-model="form.value" rows="3" :placeholder="t('admin.templateVariables.valuePlaceholder')" />
            <p class="text-[11px] text-muted-foreground">{{ t('admin.templateVariables.valueHint') }}</p>
          </div>
          <div v-if="localError" class="rounded-md border border-danger-border bg-danger-bg px-2.5 py-2 text-xs text-danger-fg">
            {{ localError }}
          </div>
          <div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <Button type="button" size="sm" variant="outline" @click="resetForm">{{ t('admin.common.cancel') }}</Button>
            <Button type="submit" size="sm" :disabled="saving">
              {{ saving ? t('admin.common.submitting') : t('admin.common.save') }}
            </Button>
          </div>
        </form>

        <div v-if="variables.length" class="overflow-hidden rounded-lg border border-border">
          <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] gap-3 border-b border-border bg-muted/40 px-3 py-2 text-[11px] font-medium text-muted-foreground">
            <span>{{ t('admin.templateVariables.key') }}</span>
            <span>{{ t('admin.templateVariables.label') }}</span>
            <span class="text-right">{{ t('admin.common.edit') }}</span>
          </div>
          <div
            v-for="variable in variables"
            :key="variable.key"
            class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto] items-center gap-3 border-b border-border/70 px-3 py-2 last:border-b-0"
          >
            <div class="min-w-0">
              <code class="block truncate font-mono text-xs text-foreground">{{ tokenLabel(variable.key) }}</code>
              <div class="truncate text-[11px] text-muted-foreground">{{ variable.value || '—' }}</div>
            </div>
            <div class="min-w-0 truncate text-xs text-foreground">{{ variable.label }}</div>
            <div class="flex items-center justify-end gap-1">
              <Button type="button" size="sm" variant="outline" class="h-7 gap-1 px-2" @click="openEdit(variable)">
                <Pencil class="h-3 w-3" />
                {{ t('admin.common.edit') }}
              </Button>
              <Button type="button" size="sm" variant="destructive-soft" class="h-7 gap-1 px-2" @click="confirmRemove(variable)">
                <Trash2 class="h-3 w-3" />
                {{ t('admin.common.delete') }}
              </Button>
            </div>
          </div>
        </div>

        <div v-else-if="!formVisible" class="rounded-lg border border-dashed border-border px-3 py-6 text-center text-xs text-muted-foreground">
          {{ t('admin.templateVariables.empty') }}
        </div>

        <div class="flex items-center gap-2 rounded-lg bg-muted/30 px-3 py-2 text-[11px] text-muted-foreground">
          <Lock class="h-3.5 w-3.5 shrink-0" />
          {{ t('admin.templateVariables.systemLocked') }}
        </div>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>
