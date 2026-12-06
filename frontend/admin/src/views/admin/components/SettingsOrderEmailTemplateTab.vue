<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import TemplateVariablePicker from '@/components/admin/templates/TemplateVariablePicker.vue'
import TemplateCustomVariablesDialog from '@/components/admin/templates/TemplateCustomVariablesDialog.vue'
import { useTemplateVariables } from '@/composables/useTemplateVariables'
import { extractTemplateKeys, insertTemplateToken, unknownTemplateKeys } from '@/utils/templateVariables'
import { notifyError, notifyInfo, notifySuccess } from '@/utils/notify'
import { orderEmailSceneKeys } from '@/utils/orderEmailTemplates'

const { t } = useI18n()

const supportedLanguages = ['zh-CN', 'zh-TW', 'en-US'] as const
type SupportedLanguage = (typeof supportedLanguages)[number]

type OrderEmailLocalizedTemplate = { subject: string; body: string }
type OrderEmailSceneTemplate = Record<SupportedLanguage, OrderEmailLocalizedTemplate>

interface OrderEmailTemplateData {
  templates: {
    default: OrderEmailSceneTemplate
    paid: OrderEmailSceneTemplate
    delivered: OrderEmailSceneTemplate
    delivered_with_content: OrderEmailSceneTemplate
    refunded: OrderEmailSceneTemplate
    partially_refunded: OrderEmailSceneTemplate
  }
  guest_tip: Record<SupportedLanguage, string>
}

const sceneKeys = orderEmailSceneKeys
type SceneKey = (typeof sceneKeys)[number]

const props = defineProps<{
  data: OrderEmailTemplateData
  currentLang: SupportedLanguage
}>()

const emit = defineEmits<{
  saved: []
}>()

const submitting = ref(false)
const resetting = ref(false)
const currentScene = ref<SceneKey>('default')
const activeField = ref<'subject' | 'body'>('body')
const subjectInput = ref<{ $el?: HTMLInputElement } | null>(null)
const bodyInput = ref<{ $el?: HTMLTextAreaElement } | null>(null)

const variableStore = useTemplateVariables('orderEmail')
const showVariablesDialog = ref(false)
const variableSaving = ref(false)
const variableDialogError = ref('')
const showSamplePreview = ref(false)
const samplePreviewing = ref(false)
const sampleSubject = ref('')
const sampleBody = ref('')
const sampleWarnings = ref<string[]>([])

const unknownVariables = computed(() => {
  const known = variableStore.availableKeys.value
  const seen = new Set<string>()
  const result: string[] = []
  sceneKeys.forEach((scene) => {
    supportedLanguages.forEach((lang) => {
      const item = form.templates[scene]?.[lang]
      if (!item) return
      ;[...unknownTemplateKeys(item.subject, known), ...unknownTemplateKeys(item.body, known)].forEach((key) => {
        if (seen.has(key)) return
        seen.add(key)
        result.push(key)
      })
    })
  })
  return result
})

const variableCount = computed(() => {
  const item = form.templates[currentScene.value][props.currentLang]
  return new Set([...extractTemplateKeys(item.subject), ...extractTemplateKeys(item.body)]).size
})

const focusField = (field: 'subject' | 'body') => {
  activeField.value = field
}

const insertVariable = async (key: string) => {
  const token = `{{${key}}}`
  const target = activeField.value
  const model = form.templates[currentScene.value][props.currentLang]
  const element = target === 'subject' ? subjectInput.value?.$el : bodyInput.value?.$el
  const currentValue = target === 'subject' ? model.subject : model.body
  const next = insertTemplateToken(
    currentValue,
    token,
    element?.selectionStart ?? currentValue.length,
    element?.selectionEnd ?? currentValue.length,
  )
  if (target === 'subject') {
    model.subject = next.value
  } else {
    model.body = next.value
  }
  await nextTick()
  element?.focus()
  element?.setSelectionRange(next.cursor, next.cursor)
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
  sampleSubject.value = ''
  sampleBody.value = ''
  try {
    const response = await adminAPI.previewTemplateVariables({
      scope: 'orderEmail',
      subject: form.templates[currentScene.value][props.currentLang].subject,
      content: form.templates[currentScene.value][props.currentLang].body,
    })
    sampleSubject.value = response.data.data?.subject || ''
    sampleBody.value = response.data.data?.body || ''
    sampleWarnings.value = response.data.data?.warnings || []
  } catch (err: any) {
    sampleBody.value = err?.message || t('admin.templateVariables.previewFailed')
  } finally {
    samplePreviewing.value = false
  }
}

const createLocalizedTemplate = (): OrderEmailLocalizedTemplate => ({ subject: '', body: '' })
const createSceneTemplate = (): OrderEmailSceneTemplate => ({
  'zh-CN': createLocalizedTemplate(),
  'zh-TW': createLocalizedTemplate(),
  'en-US': createLocalizedTemplate(),
})

const deepCloneTemplate = (src: OrderEmailSceneTemplate): OrderEmailSceneTemplate => {
  const result = createSceneTemplate()
  ;(['zh-CN', 'zh-TW', 'en-US'] as const).forEach((lang) => {
    result[lang].subject = src[lang]?.subject || ''
    result[lang].body = src[lang]?.body || ''
  })
  return result
}

const form = reactive({
  templates: {
    default: createSceneTemplate(),
    paid: createSceneTemplate(),
    delivered: createSceneTemplate(),
    delivered_with_content: createSceneTemplate(),
    refunded: createSceneTemplate(),
    partially_refunded: createSceneTemplate(),
  },
  guest_tip: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' } as Record<SupportedLanguage, string>,
})

const syncFromProps = () => {
  sceneKeys.forEach((key) => {
    form.templates[key] = deepCloneTemplate(props.data.templates[key])
  })
  supportedLanguages.forEach((lang) => {
    form.guest_tip[lang] = props.data.guest_tip[lang] || ''
  })
}

syncFromProps()

watch(() => props.data, syncFromProps, { deep: true })

onMounted(() => {
  variableStore.load()
})

const notifyErrorIfNeeded = (err: unknown, fallback: string) => {
  const known = err as Error & { __notified?: boolean }
  if (known?.__notified) return
  notifyError(known?.message || fallback)
}

const save = async () => {
  submitting.value = true
  try {
    const payload: Record<string, unknown> = {
      templates: {} as Record<string, unknown>,
      guest_tip: { ...form.guest_tip },
    }
    const templates = payload.templates as Record<string, unknown>
    sceneKeys.forEach((key) => {
      const scene: Record<string, unknown> = {}
      supportedLanguages.forEach((lang) => {
        scene[lang] = {
          subject: form.templates[key][lang].subject,
          body: form.templates[key][lang].body,
        }
      })
      templates[key] = scene
    })
    await adminAPI.updateOrderEmailTemplateSettings(payload)
    notifySuccess(t('admin.settings.alerts.saveSuccess'))
    if (unknownVariables.value.length) {
      notifyInfo(t('admin.templateVariables.unknownSaved', { vars: unknownVariables.value.join(', ') }))
    }
    emit('saved')
  } catch (err) {
    notifyErrorIfNeeded(err, t('admin.settings.alerts.saveFailed'))
  } finally {
    submitting.value = false
  }
}

const resetToDefault = async () => {
  if (!confirm(t('admin.settings.orderEmailTemplate.resetConfirm'))) return
  resetting.value = true
  try {
    await adminAPI.resetOrderEmailTemplateSettings()
    notifySuccess(t('admin.settings.orderEmailTemplate.resetSuccess'))
    emit('saved')
  } catch (err) {
    notifyErrorIfNeeded(err, t('admin.settings.alerts.saveFailed'))
  } finally {
    resetting.value = false
  }
}

defineExpose({ save, submitting })
</script>

<template>
  <div class="space-y-6">
    <div class="rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-6 py-4">
        <h2 class="text-lg font-semibold">{{ t('admin.settings.orderEmailTemplate.title') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.subtitle') }}</p>
      </div>

      <div class="space-y-6 p-6">
        <TemplateVariablePicker
          scope="orderEmail"
          :system-variables="variableStore.systemVariables.value"
          :custom-variables="variableStore.customVariables.value"
          :loading="variableStore.loading.value"
          @insert="insertVariable"
          @manage="showVariablesDialog = true"
        />

        <!-- 场景选择 -->
        <div class="space-y-2">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.scene') }}</label>
          <Select v-model="currentScene">
            <SelectTrigger class="w-full sm:w-64">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="key in sceneKeys" :key="key" :value="key">
                {{ t(`admin.settings.orderEmailTemplate.scenes.${key}`) }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- 当前场景模板编辑 -->
        <div class="space-y-4 rounded-lg border border-border p-4">
          <div class="flex items-center justify-between gap-2">
            <div class="text-xs text-muted-foreground">
              {{ t('admin.templateVariables.currentVariables', { count: variableCount }) }}
            </div>
            <Button type="button" size="sm" variant="outline" class="h-7" @click="openSamplePreview">
              {{ t('admin.templateVariables.previewSample') }}
            </Button>
          </div>
          <div class="space-y-2">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.subject') }}</label>
            <Input
              ref="subjectInput"
              v-model="form.templates[currentScene][currentLang].subject"
              @focus="focusField('subject')"
              @click="focusField('subject')"
            />
          </div>
          <div class="space-y-2">
            <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.body') }}</label>
            <Textarea
              ref="bodyInput"
              v-model="form.templates[currentScene][currentLang].body"
              rows="8"
              class="font-mono text-sm"
              @focus="focusField('body')"
              @click="focusField('body')"
            />
          </div>
          <div v-if="unknownVariables.length" class="rounded-md border border-status-warn-border bg-status-warn-bg px-3 py-2 text-[11px] text-status-warn-fg">
            {{ t('admin.templateVariables.unknownWarning', { vars: unknownVariables.join(', ') }) }}
          </div>
        </div>

        <!-- 游客提示 -->
        <div class="space-y-2">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.guestTip') }}</label>
          <p class="text-xs text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.guestTipDesc') }}</p>
          <Textarea v-model="form.guest_tip[currentLang]" rows="2" class="font-mono text-sm" />
        </div>

        <!-- 操作按钮 -->
        <div class="flex items-center gap-3">
          <Button :disabled="submitting || resetting" @click="save">
            <span v-if="submitting" class="mr-2 h-3 w-3 animate-spin rounded-full border-2 border-primary/30 border-t-primary"></span>
            {{ submitting ? t('admin.settings.actions.saving') : t('admin.settings.actions.save') }}
          </Button>
          <Button variant="outline" :disabled="submitting || resetting" @click="resetToDefault">
            <span v-if="resetting" class="mr-2 h-3 w-3 animate-spin rounded-full border-2 border-primary/30 border-t-primary"></span>
            {{ t('admin.settings.orderEmailTemplate.resetToDefault') }}
          </Button>
        </div>
      </div>
    </div>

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
          <template v-else>
            <div class="space-y-1">
              <div class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.subject') }}</div>
              <pre class="whitespace-pre-wrap break-words rounded-lg bg-muted/30 p-3 text-sm text-foreground">{{ sampleSubject || '—' }}</pre>
            </div>
            <div class="space-y-1">
              <div class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.orderEmailTemplate.body') }}</div>
              <pre class="max-h-80 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-muted/30 p-3 text-sm text-foreground">{{ sampleBody || '—' }}</pre>
            </div>
            <div v-if="sampleWarnings.length" class="rounded-md border border-status-warn-border bg-status-warn-bg px-3 py-2 text-xs text-status-warn-fg">
              {{ t('admin.templateVariables.unknownWarning', { vars: sampleWarnings.join(', ') }) }}
            </div>
          </template>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
