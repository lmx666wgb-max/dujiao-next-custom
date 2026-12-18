<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, ChevronDown, ExternalLink, Eye, EyeOff, Loader2, RefreshCw, ShieldCheck } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'
import SupportWidgetSettingsCard from './SupportWidgetSettingsCard.vue'

type TestState = 'idle' | 'success' | 'failed'
type StatusKey = 'pending' | 'disabled' | 'connected' | 'failed' | 'enabledUntested'

interface SupportConnectionForm {
  enabled: boolean
  libredesk_url: string
  admin_url: string
  inbox_id: string
  inbox_secret: string
  session_ttl_seconds: number
  request_timeout_seconds: number
}

const defaultForm = (): SupportConnectionForm => ({
  enabled: false,
  libredesk_url: '',
  admin_url: '',
  inbox_id: '',
  inbox_secret: '',
  session_ttl_seconds: 300,
  request_timeout_seconds: 5,
})

const { t, locale } = useI18n()
const emit = defineEmits<{ saved: [] }>()

const form = reactive<SupportConnectionForm>(defaultForm())
const loading = ref(false)
const submitting = ref(false)
const testing = ref(false)
const advancedOpen = ref(false)
const showSecret = ref(false)
const hasSecret = ref(false)
const testState = ref<TestState>('idle')
const testErrorCode = ref('')

const savedEnabled = ref(false)
const savedLibredeskUrl = ref('')
const savedAdminUrl = ref('')
const savedInboxId = ref('')

const supportWidgetRef = ref<InstanceType<typeof SupportWidgetSettingsCard>>()

const toInt = (value: unknown, fallback: number) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return fallback
  return Math.round(num)
}

const clampInt = (value: unknown, min: number, max: number, fallback: number) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return fallback
  return Math.min(max, Math.max(min, Math.round(num)))
}

const parseHttpUrl = (raw: string): URL | null => {
  const value = raw.trim()
  if (!value) return null
  try {
    const parsed = new URL(value)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return null
    if (!parsed.host || parsed.username || parsed.password) return null
    if (parsed.search || parsed.hash) return null
    return parsed
  } catch {
    return null
  }
}

const serverUrlError = computed(() => {
  const raw = form.libredesk_url.trim()
  if (!raw) return ''
  const parsed = parseHttpUrl(raw)
  if (!parsed || (parsed.pathname && parsed.pathname !== '/')) {
    return t('admin.settings.onlineSupport.errors.serverUrlInvalid')
  }
  return ''
})

const adminUrlError = computed(() => {
  const raw = form.admin_url.trim()
  if (!raw) return ''
  if (!parseHttpUrl(raw)) {
    return t('admin.settings.onlineSupport.errors.adminUrlInvalid')
  }
  return ''
})

const missingFields = computed(() => {
  const fields: string[] = []
  if (!form.libredesk_url.trim()) fields.push(t('admin.settings.onlineSupport.fieldNames.serverUrl'))
  if (!form.admin_url.trim()) fields.push(t('admin.settings.onlineSupport.fieldNames.adminUrl'))
  if (!form.inbox_id.trim()) fields.push(t('admin.settings.onlineSupport.fieldNames.inboxId'))
  if (!form.inbox_secret.trim() && !hasSecret.value) fields.push(t('admin.settings.onlineSupport.fieldNames.secret'))
  return fields
})

const formValid = computed(() => (
  missingFields.value.length === 0 && !serverUrlError.value && !adminUrlError.value
))

const savedComplete = computed(() => (
  savedLibredeskUrl.value.trim() !== ''
  && savedAdminUrl.value.trim() !== ''
  && savedInboxId.value.trim() !== ''
  && hasSecret.value
))

const status = computed<StatusKey>(() => {
  if (!savedComplete.value) return 'pending'
  if (!savedEnabled.value) return 'disabled'
  if (testState.value === 'success') return 'connected'
  if (testState.value === 'failed') return 'failed'
  return 'enabledUntested'
})

const statusText = computed(() => t(`admin.settings.onlineSupport.status.${status.value}`))

const statusPillClass = computed(() => {
  switch (status.value) {
    case 'connected':
      return 'border-primary/30 bg-primary/10 text-primary'
    case 'failed':
      return 'border-destructive/30 bg-destructive/10 text-destructive'
    case 'pending':
      return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
    case 'disabled':
      return 'border-border bg-muted text-muted-foreground'
    default:
      return 'border-primary/20 bg-primary/5 text-primary'
  }
})

const testErrorText = (code: string) => {
  switch (code) {
    case 'upstream_rejected':
      return t('admin.settings.onlineSupport.messages.testRejected')
    case 'upstream_unavailable':
      return t('admin.settings.onlineSupport.messages.testUnavailable')
    case 'invalid_config':
      return t('admin.settings.onlineSupport.messages.testInvalid')
    default:
      return t('admin.settings.onlineSupport.messages.testUnknown')
  }
}

const statusDetail = computed(() => {
  switch (status.value) {
    case 'pending': {
      if (missingFields.value.length > 0) {
        const separator = String(locale.value).startsWith('zh') ? '、' : ', '
        return t('admin.settings.onlineSupport.messages.pendingMissing', {
          fields: missingFields.value.join(separator),
        })
      }
      return t('admin.settings.onlineSupport.messages.pendingSave')
    }
    case 'disabled':
      return t('admin.settings.onlineSupport.messages.disabled')
    case 'connected':
      return t('admin.settings.onlineSupport.messages.connected')
    case 'failed':
      return t('admin.settings.onlineSupport.messages.failed', { reason: testErrorText(testErrorCode.value) })
    default:
      return t('admin.settings.onlineSupport.messages.enabledUntested')
  }
})

const displayServerUrl = computed(() => savedLibredeskUrl.value.trim()
  || form.libredesk_url.trim()
  || t('admin.settings.onlineSupport.summary.notFilled'))

const displayInboxId = computed(() => {
  const raw = savedInboxId.value.trim() || form.inbox_id.trim()
  if (!raw) return t('admin.settings.onlineSupport.summary.notFilled')
  if (raw.length <= 14) return raw
  return `${raw.slice(0, 6)}…${raw.slice(-4)}`
})

const frontendEnabled = computed(() => savedComplete.value && savedEnabled.value)

const adminUrlDirty = computed(() => form.admin_url.trim() !== savedAdminUrl.value.trim())

const canOpenAdmin = computed(() => savedAdminUrl.value.trim() !== '' && !adminUrlDirty.value)

const openAdminHint = computed(() => {
  if (!savedAdminUrl.value.trim()) return t('admin.settings.onlineSupport.openAdminEmptyHint')
  if (adminUrlDirty.value) return t('admin.settings.onlineSupport.openAdminUnsavedHint')
  return t('admin.settings.onlineSupport.openAdminHint', { url: savedAdminUrl.value.trim() })
})

const openAdmin = () => {
  if (!canOpenAdmin.value) return
  window.open(savedAdminUrl.value.trim(), '_blank', 'noopener,noreferrer')
}

const buildPayload = () => ({
  enabled: form.enabled,
  libredesk_url: form.libredesk_url.trim(),
  admin_url: form.admin_url.trim(),
  inbox_id: form.inbox_id.trim(),
  inbox_secret: form.inbox_secret.trim(),
  session_ttl_seconds: clampInt(form.session_ttl_seconds, 30, 3600, 300),
  request_timeout_seconds: clampInt(form.request_timeout_seconds, 1, 60, 5),
})

const applyServerData = (data: Record<string, unknown>, fallbackHasSecret = false) => {
  form.enabled = data.enabled === true
  form.libredesk_url = String(data.libredesk_url || '')
  form.admin_url = String(data.admin_url || '')
  form.inbox_id = String(data.inbox_id || '')
  form.inbox_secret = ''
  hasSecret.value = data.has_secret === true || fallbackHasSecret
  form.session_ttl_seconds = toInt(data.session_ttl_seconds, 300)
  form.request_timeout_seconds = toInt(data.request_timeout_seconds, 5)

  savedEnabled.value = form.enabled
  savedLibredeskUrl.value = form.libredesk_url
  savedAdminUrl.value = form.admin_url
  savedInboxId.value = form.inbox_id
}

const runTest = async (silent = false) => {
  if (!formValid.value) {
    if (!silent) notifyError(t('admin.settings.onlineSupport.errors.incomplete'))
    return
  }
  testing.value = true
  try {
    const res = await adminAPI.testSupportConnectionSettings(buildPayload())
    const result = (res.data?.data || {}) as { ok?: boolean; code?: string }
    if (result.ok === true) {
      testState.value = 'success'
      testErrorCode.value = ''
      if (!silent) notifySuccess(t('admin.settings.onlineSupport.messages.testSuccess'))
    } else {
      testState.value = 'failed'
      testErrorCode.value = String(result.code || 'unknown')
      if (!silent) notifyError(testErrorText(testErrorCode.value))
    }
  } catch (err: any) {
    testState.value = 'failed'
    testErrorCode.value = 'unknown'
    if (!silent) notifyError(err?.message || t('admin.settings.onlineSupport.messages.testUnknown'))
  } finally {
    testing.value = false
  }
}

const load = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getSupportConnectionSettings()
    applyServerData((res.data?.data || {}) as Record<string, unknown>)
    if (savedComplete.value && savedEnabled.value) {
      void runTest(true)
    }
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.onlineSupport.messages.loadFailed'))
  } finally {
    loading.value = false
  }
}

const saveConnection = async () => {
  if (!formValid.value) {
    notifyError(t('admin.settings.onlineSupport.errors.incomplete'))
    return false
  }
  submitting.value = true
  try {
    const typedSecret = form.inbox_secret.trim() !== ''
    const res = await adminAPI.updateSupportConnectionSettings(buildPayload())
    const data = (res.data?.data || {}) as Record<string, unknown>
    applyServerData(data, typedSecret)
    testState.value = 'idle'
    testErrorCode.value = ''
    await supportWidgetRef.value?.save({ silent: true })
    notifySuccess(t('admin.settings.onlineSupport.messages.saved'))
    emit('saved')
    if (form.enabled) {
      void runTest(true)
    }
    return true
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.onlineSupport.messages.saveFailed'))
    return false
  } finally {
    submitting.value = false
  }
}

watch(
  () => [
    form.enabled,
    form.libredesk_url,
    form.admin_url,
    form.inbox_id,
    form.inbox_secret,
    form.session_ttl_seconds,
    form.request_timeout_seconds,
  ],
  () => {
    if (testState.value !== 'idle') {
      testState.value = 'idle'
      testErrorCode.value = ''
    }
  },
)

const blockingSave = computed(() => loading.value || submitting.value || testing.value || !formValid.value)

onMounted(load)

defineExpose({ save: saveConnection, submitting, loading, testing, blockingSave })
</script>

<template>
  <div class="space-y-6">
    <!-- 状态与后台入口 -->
    <div class="rounded-xl border border-border bg-card p-5 sm:p-6">
      <div class="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
        <div class="flex min-w-0 items-start gap-3.5">
          <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl border border-primary/20 bg-primary/10 text-primary">
            <ShieldCheck class="h-5 w-5" />
          </div>
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h2 class="text-base font-semibold">{{ t('admin.settings.onlineSupport.title') }}</h2>
              <span
                class="inline-flex h-6 items-center gap-1.5 rounded-full border px-2.5 text-[11px] font-medium"
                :class="statusPillClass"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-current" />
                {{ statusText }}
              </span>
            </div>
            <p class="mt-1.5 text-xs leading-relaxed text-muted-foreground">
              {{ t('admin.settings.onlineSupport.summary.server') }}
              <span class="font-medium text-foreground">{{ displayServerUrl }}</span>
              · {{ t('admin.settings.onlineSupport.summary.inbox') }}
              <span class="font-medium text-foreground">{{ displayInboxId }}</span>
              · {{ frontendEnabled ? t('admin.settings.onlineSupport.summary.frontendOn') : t('admin.settings.onlineSupport.summary.frontendOff') }}
            </p>
            <p
              class="mt-1 text-xs leading-relaxed"
              :class="status === 'failed' ? 'text-destructive' : 'text-muted-foreground'"
            >
              {{ statusDetail }}
            </p>
            <div class="mt-2.5 flex flex-wrap gap-1.5">
              <span class="inline-flex items-center rounded-md border border-border bg-muted/30 px-2 py-1 text-[11px] text-muted-foreground">
                {{ t('admin.settings.onlineSupport.tags.immediate') }}
              </span>
              <span class="inline-flex items-center rounded-md border border-border bg-muted/30 px-2 py-1 font-mono text-[10.5px] text-muted-foreground">
                /support-api
              </span>
              <span class="inline-flex items-center rounded-md border border-border bg-muted/30 px-2 py-1 font-mono text-[10.5px] text-muted-foreground">
                /support-ws
              </span>
            </div>
          </div>
        </div>

        <div class="flex shrink-0 flex-col gap-1.5 sm:items-start lg:items-end">
          <Button class="w-full sm:w-auto" :disabled="!canOpenAdmin" @click="openAdmin">
            {{ t('admin.settings.onlineSupport.openAdmin') }}
            <ExternalLink class="ml-1.5 h-3.5 w-3.5" />
          </Button>
          <p class="text-[11px] leading-relaxed text-muted-foreground lg:text-right">{{ openAdminHint }}</p>
        </div>
      </div>
    </div>

    <!-- 连接配置 -->
    <div class="rounded-xl border border-border bg-card">
      <div class="flex flex-col gap-3 border-b border-border bg-muted/20 px-5 py-4 sm:flex-row sm:items-start sm:justify-between sm:px-6">
        <div>
          <h2 class="text-lg font-semibold">{{ t('admin.settings.onlineSupport.connection.title') }}</h2>
          <p class="mt-1 text-sm leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.subtitle') }}</p>
        </div>
        <span class="inline-flex shrink-0 items-center gap-1.5 self-start rounded-full border border-primary/25 bg-primary/10 px-2.5 py-1 text-[11px] font-medium text-primary">
          <Check class="h-3 w-3" />
          {{ t('admin.settings.onlineSupport.connection.badge') }}
        </span>
      </div>

      <div v-if="loading" class="flex items-center justify-center gap-2 py-12 text-sm text-muted-foreground">
        <Loader2 class="h-4 w-4 animate-spin" />
        {{ t('common.loading') }}
      </div>

      <template v-else>
        <div class="space-y-5 p-5 sm:p-6">
          <div class="flex items-center justify-between gap-4 rounded-lg border border-border bg-muted/20 px-4 py-3">
            <div class="min-w-0">
              <div class="text-sm font-medium text-foreground">{{ t('admin.settings.onlineSupport.connection.enableTitle') }}</div>
              <p class="mt-0.5 text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.enableHint') }}</p>
            </div>
            <Switch
              v-model="form.enabled"
              :aria-label="t('admin.settings.onlineSupport.connection.enableTitle')"
              :disabled="submitting || testing"
            />
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <div class="min-w-0 space-y-1.5">
              <label for="support-server-url" class="flex items-center gap-1 text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.onlineSupport.connection.serverUrlLabel') }}
                <span class="text-destructive">*</span>
              </label>
              <Input
                id="support-server-url"
                v-model="form.libredesk_url"
                class="font-mono"
                :class="serverUrlError ? 'border-destructive focus-visible:ring-destructive' : ''"
                :placeholder="t('admin.settings.onlineSupport.connection.serverUrlPlaceholder')"
                :disabled="submitting || testing"
                autocomplete="off"
              />
              <p v-if="serverUrlError" class="text-xs leading-relaxed text-destructive">{{ serverUrlError }}</p>
              <p v-else class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.serverUrlHelp') }}</p>
            </div>

            <div class="min-w-0 space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <label for="support-admin-url" class="flex items-center gap-1 text-xs font-medium text-muted-foreground">
                  {{ t('admin.settings.onlineSupport.connection.adminUrlLabel') }}
                  <span class="text-destructive">*</span>
                </label>
                <span class="rounded-full border border-primary/25 bg-primary/10 px-2 py-0.5 text-[10px] font-medium text-primary">
                  {{ t('admin.settings.onlineSupport.connection.adminUrlFlag') }}
                </span>
              </div>
              <Input
                id="support-admin-url"
                v-model="form.admin_url"
                class="font-mono"
                :class="adminUrlError ? 'border-destructive focus-visible:ring-destructive' : ''"
                :placeholder="t('admin.settings.onlineSupport.connection.adminUrlPlaceholder')"
                :disabled="submitting || testing"
                autocomplete="off"
              />
              <p v-if="adminUrlError" class="text-xs leading-relaxed text-destructive">{{ adminUrlError }}</p>
              <p v-else class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.adminUrlHelp') }}</p>
            </div>

            <div class="min-w-0 space-y-1.5">
              <label for="support-inbox-id" class="flex items-center gap-1 text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.onlineSupport.connection.inboxIdLabel') }}
                <span class="text-destructive">*</span>
              </label>
              <Input
                id="support-inbox-id"
                v-model="form.inbox_id"
                class="font-mono"
                :placeholder="t('admin.settings.onlineSupport.connection.inboxIdPlaceholder')"
                :disabled="submitting || testing"
                autocomplete="off"
              />
              <p class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.inboxIdHelp') }}</p>
            </div>

            <div class="min-w-0 space-y-1.5">
              <div class="flex items-center justify-between gap-2">
                <label for="support-inbox-secret" class="flex items-center gap-1 text-xs font-medium text-muted-foreground">
                  {{ t('admin.settings.onlineSupport.connection.secretLabel') }}
                  <span class="text-destructive">*</span>
                </label>
                <span
                  v-if="hasSecret"
                  class="rounded-full border border-primary/25 bg-primary/10 px-2 py-0.5 text-[10px] font-medium text-primary"
                >
                  {{ t('admin.settings.onlineSupport.connection.secretConfigured') }}
                </span>
              </div>
              <div class="relative">
                <Input
                  id="support-inbox-secret"
                  v-model="form.inbox_secret"
                  :type="showSecret ? 'text' : 'password'"
                  class="pr-10 font-mono"
                  :placeholder="hasSecret
                    ? t('admin.settings.onlineSupport.connection.secretPlaceholderSaved')
                    : t('admin.settings.onlineSupport.connection.secretPlaceholderEmpty')"
                  :disabled="submitting || testing"
                  autocomplete="new-password"
                />
                <button
                  type="button"
                  class="absolute inset-y-0 right-0 flex w-9 items-center justify-center text-muted-foreground transition-colors hover:text-foreground disabled:opacity-50"
                  :aria-label="showSecret
                    ? t('admin.settings.onlineSupport.connection.hideSecret')
                    : t('admin.settings.onlineSupport.connection.showSecret')"
                  :disabled="submitting || testing"
                  @click="showSecret = !showSecret"
                >
                  <EyeOff v-if="showSecret" class="h-4 w-4" />
                  <Eye v-else class="h-4 w-4" />
                </button>
              </div>
              <p class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.secretHelp') }}</p>
            </div>
          </div>

          <div class="border-t border-border pt-4">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-3 text-left"
              :aria-expanded="advancedOpen"
              @click="advancedOpen = !advancedOpen"
            >
              <span class="flex items-center gap-1.5 text-sm font-medium text-foreground">
                <ChevronDown class="h-4 w-4 transition-transform" :class="advancedOpen ? 'rotate-180' : ''" />
                {{ t('admin.settings.onlineSupport.connection.advanced') }}
                <span class="rounded-full border border-border bg-muted px-2 py-0.5 text-[10px] font-medium text-muted-foreground">
                  {{ t('admin.settings.onlineSupport.connection.optional') }}
                </span>
              </span>
              <span class="hidden text-right text-xs text-muted-foreground sm:block">
                {{ t('admin.settings.onlineSupport.connection.advancedSummary', {
                  ttl: form.session_ttl_seconds,
                  timeout: form.request_timeout_seconds,
                }) }}
              </span>
            </button>
            <p class="mt-1 text-xs leading-relaxed text-muted-foreground sm:hidden">
              {{ t('admin.settings.onlineSupport.connection.advancedSummary', {
                ttl: form.session_ttl_seconds,
                timeout: form.request_timeout_seconds,
              }) }}
            </p>

            <div v-show="advancedOpen" class="mt-4 grid gap-4 rounded-lg border border-border bg-muted/20 p-4 sm:grid-cols-2">
              <div class="min-w-0 space-y-1.5">
                <label for="support-session-ttl" class="block text-xs font-medium text-muted-foreground">
                  {{ t('admin.settings.onlineSupport.connection.ttlLabel') }}
                </label>
                <Input
                  id="support-session-ttl"
                  v-model.number="form.session_ttl_seconds"
                  type="number"
                  min="30"
                  max="3600"
                  :disabled="submitting || testing"
                />
                <p class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.ttlHelp') }}</p>
              </div>
              <div class="min-w-0 space-y-1.5">
                <label for="support-request-timeout" class="block text-xs font-medium text-muted-foreground">
                  {{ t('admin.settings.onlineSupport.connection.timeoutLabel') }}
                </label>
                <Input
                  id="support-request-timeout"
                  v-model.number="form.request_timeout_seconds"
                  type="number"
                  min="1"
                  max="60"
                  :disabled="submitting || testing"
                />
                <p class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.settings.onlineSupport.connection.timeoutHelp') }}</p>
              </div>
              <p class="text-xs leading-relaxed text-muted-foreground sm:col-span-2">
                {{ t('admin.settings.onlineSupport.connection.proxyFixed') }}
              </p>
            </div>
          </div>
        </div>

        <div class="flex flex-col gap-3 border-t border-border px-5 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Check class="h-3.5 w-3.5 text-primary" />
            {{ t('admin.settings.onlineSupport.connection.saveImmediate') }}
          </p>
          <div class="flex flex-col-reverse gap-2 sm:flex-row sm:items-center">
            <Button
              variant="outline"
              :disabled="!formValid || loading || submitting || testing"
              @click="runTest(false)"
            >
              <Loader2 v-if="testing" class="mr-1.5 h-4 w-4 animate-spin" />
              <RefreshCw v-else class="mr-1.5 h-4 w-4" />
              {{ testing
                ? t('admin.settings.onlineSupport.connection.testing')
                : status === 'failed'
                  ? t('admin.settings.onlineSupport.connection.retest')
                  : t('admin.settings.onlineSupport.connection.test') }}
            </Button>
            <Button
              :disabled="!formValid || loading || submitting || testing"
              @click="saveConnection"
            >
              <Loader2 v-if="submitting" class="mr-1.5 h-4 w-4 animate-spin" />
              {{ submitting
                ? t('admin.settings.onlineSupport.connection.saving')
                : t('admin.settings.onlineSupport.connection.save') }}
            </Button>
          </div>
        </div>
      </template>
    </div>

    <!-- 原有「客服入口」位置卡片（保留样式与行为） -->
    <SupportWidgetSettingsCard ref="supportWidgetRef" @saved="emit('saved')" />
  </div>
</template>