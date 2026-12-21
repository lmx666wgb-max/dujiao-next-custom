<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlertTriangle, CheckCircle2, Globe2, Loader2, Mail, Plus, RotateCcw, Send, X } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import EmailTypoInput from '@/components/common/EmailTypoInput.vue'
import { notifyError, notifySuccess } from '@/utils/notify'
import {
  createDefaultSMTPData,
  isChannelConfigured,
  isChannelFilled,
  isValidDomainRule,
  normalizeDomainRuleInput,
  normalizeSMTPData,
  type SMTPAdminData,
  type SMTPChannelKey,
} from '@/utils/smtpSettings'

const { t } = useI18n()

const props = defineProps<{
  data: SMTPAdminData
}>()

const emit = defineEmits<{
  saved: []
}>()

type TestMode = 'auto' | 'domestic' | 'overseas'

interface TestRoute {
  recipient_domain: string
  channel: string
  primary_channel: string
  matched_domain: string
  reason: string
  failover_used: boolean
  attempted_channels: string[]
  duration_ms: number
}

interface TestResult {
  success: boolean
  mode: TestMode
  email: string
  message?: string
  route?: TestRoute
}

const channelKeys: SMTPChannelKey[] = ['domestic', 'overseas']

const submitting = ref(false)
const testLoading = ref<'' | TestMode>('')
const smtpTesting = computed(() => testLoading.value !== '')

const form = reactive<SMTPAdminData>(createDefaultSMTPData())
const testEmail = ref('')
const testResult = ref<TestResult | null>(null)
const domainInputs = reactive<Record<SMTPChannelKey, string>>({ domestic: '', overseas: '' })
const expandedChannels = reactive<Record<SMTPChannelKey, boolean>>({ domestic: false, overseas: false })

const cloneData = (value: SMTPAdminData): SMTPAdminData => JSON.parse(JSON.stringify(value)) as SMTPAdminData

const syncFromProps = () => {
  const cloned = cloneData(props.data || createDefaultSMTPData())
  Object.assign(form, cloned)
  for (const key of channelKeys) {
    form.channels[key].password = ''
    if (isChannelFilled(form.channels[key])) {
      expandedChannels[key] = true
    }
  }
}

syncFromProps()

watch(() => props.data, () => {
  syncFromProps()
}, { deep: true })

const channelName = (key: SMTPChannelKey | string) => (
  String(key) === 'overseas' ? t('admin.settings.smtp.channelOverseas') : t('admin.settings.smtp.channelDomestic')
)

const channelSub = (key: SMTPChannelKey) => (
  key === 'overseas' ? t('admin.settings.smtp.channelOverseasSub') : t('admin.settings.smtp.channelDomesticSub')
)

const activeDomestic = computed(() => isChannelConfigured(form.channels.domestic))
const activeOverseas = computed(() => isChannelConfigured(form.channels.overseas))
const activeCount = computed(() => Number(activeDomestic.value) + Number(activeOverseas.value))
const singleMode = computed(() => activeCount.value === 1)
const singleChannelKey = computed<SMTPChannelKey>(() => (activeDomestic.value ? 'domestic' : 'overseas'))
const singleChannelName = computed(() => channelName(singleChannelKey.value))
const dualReady = computed(() => activeCount.value === 2)
const routingEffective = computed(() => dualReady.value && form.routing.enabled)

const channelStatus = (key: SMTPChannelKey) => {
  const channel = form.channels[key]
  const active = key === 'domestic' ? activeDomestic.value : activeOverseas.value
  if (active) {
    return {
      label: singleMode.value && singleChannelKey.value === key
        ? t('admin.settings.smtp.statusInUse')
        : t('admin.settings.smtp.statusEnabled'),
      tone: 'ok' as const,
    }
  }
  if (channel.enabled) {
    return { label: t('admin.settings.smtp.statusIncomplete'), tone: 'warn' as const }
  }
  if (isChannelFilled(channel)) {
    return { label: t('admin.settings.smtp.statusDisabled'), tone: 'muted' as const }
  }
  return { label: t('admin.settings.smtp.statusUnconfigured'), tone: 'muted' as const }
}

const channelList = (key: SMTPChannelKey) => (
  key === 'domestic' ? form.routing.domestic_domains : form.routing.overseas_domains
)

const defaultList = (key: SMTPChannelKey) => (
  key === 'domestic' ? form.default_domains.domestic_domains : form.default_domains.overseas_domains
)

const domainStats = (key: SMTPChannelKey) => {
  const list = channelList(key)
  const defaults = new Set(defaultList(key))
  const builtin = list.filter((item) => defaults.has(item)).length
  return { total: list.length, builtin, custom: Math.max(0, list.length - builtin) }
}

const coveredCount = (key: SMTPChannelKey) => channelList(key).length

const isLegacyTarget = (key: SMTPChannelKey) => (
  !!form.legacy_migration?.migrated && form.legacy_migration.target_channel === key
)

const legacySubText = computed(() => {
  const migration = form.legacy_migration
  if (!migration?.migrated || !migration.sender_domain) {
    return t('admin.settings.smtp.legacyChannelSub')
  }
  return t('admin.settings.smtp.legacyChannelSubWithDomain', { domain: migration.sender_domain })
})

const banner = computed<{ tone: 'warn' | 'info'; title: string; text: string } | null>(() => {
  if (activeCount.value === 1) {
    const migration = form.legacy_migration
    if (migration?.migrated) {
      const targetName = channelName(migration.target_channel)
      const text = migration.unrecognized
        ? t('admin.settings.smtp.migrationBannerUnknownText', {
          domain: migration.sender_domain || '—',
          channel: targetName,
        })
        : t('admin.settings.smtp.migrationBannerText', {
          domain: migration.sender_domain || '—',
          channel: targetName,
        })
      return {
        tone: 'warn',
        title: t('admin.settings.smtp.migrationBannerTitle', { channel: singleChannelName.value }),
        text,
      }
    }
    return {
      tone: 'info',
      title: t('admin.settings.smtp.migrationBannerTitle', { channel: singleChannelName.value }),
      text: t('admin.settings.smtp.singleBannerText'),
    }
  }
  if (activeCount.value === 0) {
    return {
      tone: 'warn',
      title: t('admin.settings.smtp.noActiveChannelBannerTitle'),
      text: t('admin.settings.smtp.noActiveChannelBannerText'),
    }
  }
  return null
})

const expandChannel = (key: SMTPChannelKey) => {
  expandedChannels[key] = true
  const channel = form.channels[key]
  if (!isChannelFilled(channel)) {
    channel.port = 587
    channel.use_tls = true
    channel.use_ssl = false
  }
}

const setChannelSecurity = (key: SMTPChannelKey, kind: 'tls' | 'ssl', value: boolean) => {
  const channel = form.channels[key]
  if (kind === 'tls') {
    channel.use_tls = value
    if (value) channel.use_ssl = false
    return
  }
  channel.use_ssl = value
  if (value) channel.use_tls = false
}

const restoreDefaultRules = () => {
  if (!dualReady.value) return
  form.routing.domestic_domains = [...form.default_domains.domestic_domains]
  form.routing.overseas_domains = [...form.default_domains.overseas_domains]
  domainInputs.domestic = ''
  domainInputs.overseas = ''
}

const addDomain = (key: SMTPChannelKey) => {
  if (!dualReady.value) return
  const normalized = normalizeDomainRuleInput(domainInputs[key])
  if (!normalized) return
  if (!isValidDomainRule(normalized)) {
    notifyError(t('admin.settings.smtp.domainInvalid'))
    return
  }
  const current = channelList(key)
  if (current.includes(normalized)) {
    notifyError(t('admin.settings.smtp.domainDuplicate'))
    return
  }
  const otherKey: SMTPChannelKey = key === 'domestic' ? 'overseas' : 'domestic'
  if (channelList(otherKey).includes(normalized)) {
    notifyError(t('admin.settings.smtp.domainConflict'))
    return
  }
  current.push(normalized)
  domainInputs[key] = ''
}

const removeDomain = (key: SMTPChannelKey, domain: string) => {
  if (!dualReady.value) return
  const list = channelList(key)
  const index = list.indexOf(domain)
  if (index >= 0) list.splice(index, 1)
}

const retryAt = computed(() => {
  const value = Math.trunc(Number(form.verify_code_retry.switch_on_attempt) || 3)
  return Math.min(5, Math.max(2, value))
})
const retryLastPrimary = computed(() => retryAt.value - 1)
const retryExamplePrimaryKey = computed<SMTPChannelKey>(() => (
  routingEffective.value ? 'domestic' : form.routing.default_channel
))
const retryExampleBackupKey = computed<SMTPChannelKey>(() => (
  retryExamplePrimaryKey.value === 'domestic' ? 'overseas' : 'domestic'
))
const retrySteps = computed(() => {
  const steps = []
  for (let index = 1; index <= 4; index += 1) {
    const switched = index >= retryAt.value
    const key = switched ? retryExampleBackupKey.value : retryExamplePrimaryKey.value
    steps.push({ index, switched, key, label: channelName(key) })
  }
  return steps
})

const notifyErrorIfNeeded = (err: unknown, fallback: string) => {
  const known = err as Error & { __notified?: boolean }
  if (known?.__notified) return
  notifyError(known?.message || fallback)
}

const buildPayload = () => ({
  enabled: form.enabled,
  order_notification_enabled: form.order_notification_enabled,
  routing: {
    enabled: form.routing.enabled,
    default_channel: form.routing.default_channel,
    domestic_domains: [...form.routing.domestic_domains],
    overseas_domains: [...form.routing.overseas_domains],
  },
  channels: {
    domestic: {
      ...form.channels.domestic,
      port: Number(form.channels.domestic.port) || 587,
      password: form.channels.domestic.password,
    },
    overseas: {
      ...form.channels.overseas,
      port: Number(form.channels.overseas.port) || 587,
      password: form.channels.overseas.password,
    },
  },
  verify_code_retry: {
    enabled: form.verify_code_retry.enabled,
    switch_on_attempt: retryAt.value,
    failover_enabled: form.verify_code_retry.failover_enabled,
  },
  verify_code: {
    expire_minutes: Number(form.verify_code.expire_minutes),
    send_interval_seconds: Number(form.verify_code.send_interval_seconds),
    max_attempts: Number(form.verify_code.max_attempts),
    length: Number(form.verify_code.length),
  },
})

const save = async () => {
  submitting.value = true
  try {
    form.verify_code_retry.switch_on_attempt = retryAt.value
    const res = await adminAPI.updateSMTPSettings(buildPayload())
    const raw = res.data?.data as Record<string, unknown> | undefined
    if (raw) {
      const normalized = normalizeSMTPData(raw)
      Object.assign(form, normalized)
      for (const key of channelKeys) {
        form.channels[key].password = ''
        if (isChannelFilled(form.channels[key])) {
          expandedChannels[key] = true
        }
      }
    } else {
      for (const key of channelKeys) {
        const channel = form.channels[key]
        channel.has_password = channel.has_password || channel.password !== ''
        channel.password = ''
      }
    }
    notifySuccess(t('admin.settings.alerts.saveSuccess'))
    emit('saved')
  } catch (err) {
    notifyErrorIfNeeded(err, t('admin.settings.alerts.saveFailed'))
  } finally {
    submitting.value = false
  }
}

const normalizeTestRoute = (raw: Record<string, unknown> | undefined): TestRoute => {
  const route = raw || {}
  return {
    recipient_domain: String(route.recipient_domain || ''),
    channel: String(route.channel || 'domestic'),
    primary_channel: String(route.primary_channel || route.channel || 'domestic'),
    matched_domain: String(route.matched_domain || ''),
    reason: String(route.reason || ''),
    failover_used: !!route.failover_used,
    attempted_channels: Array.isArray(route.attempted_channels)
      ? route.attempted_channels.map((item) => String(item))
      : [],
    duration_ms: Number(route.duration_ms) || 0,
  }
}

const runTest = async (mode: TestMode) => {
  const email = testEmail.value.trim()
  if (!email) {
    notifyError(t('admin.settings.smtp.testEmailRequired'))
    return
  }
  if (smtpTesting.value) return
  testLoading.value = mode
  try {
    const res = await adminAPI.testSMTPSettings({ to_email: email, mode })
    const raw = res.data?.data as Record<string, unknown> | undefined
    testResult.value = {
      success: true,
      mode,
      email,
      route: normalizeTestRoute(raw),
    }
    notifySuccess(t('admin.settings.smtp.testSuccess'))
  } catch (err) {
    const known = err as Error & { __notified?: boolean }
    testResult.value = {
      success: false,
      mode,
      email,
      message: known?.message || t('admin.settings.smtp.testFailed'),
    }
    notifyErrorIfNeeded(err, t('admin.settings.smtp.testFailed'))
  } finally {
    testLoading.value = ''
  }
}

const testResultDetail = computed(() => {
  const result = testResult.value
  if (!result) return ''
  if (!result.success) return result.message || t('admin.settings.smtp.testFailed')
  const route = result.route
  if (!route) return ''
  const channel = channelName(route.channel)
  if (result.mode !== 'auto') {
    return t('admin.settings.smtp.testResultForcedDetail', { channel, email: result.email })
  }
  const matchedChannel = channelName(route.matched_domain ? (route.reason === 'domain_match' ? route.channel : route.primary_channel) : route.channel)
  if (route.reason === 'single_channel') {
    return t('admin.settings.smtp.testResultSingleDetail', { email: result.email, channel })
  }
  if (route.failover_used) {
    const primaryChannel = channelName(route.primary_channel)
    if (route.matched_domain) {
      return t('admin.settings.smtp.testResultFailoverMatchedDetail', {
        email: result.email,
        matched: route.matched_domain,
        primaryChannel,
        channel,
      })
    }
    return t('admin.settings.smtp.testResultFailoverUnknownDetail', {
      email: result.email,
      primaryChannel,
      channel,
    })
  }
  if (route.reason === 'routing_disabled') {
    return t('admin.settings.smtp.testResultRoutingDisabledDetail', { email: result.email, channel })
  }
  if (route.matched_domain) {
    return t('admin.settings.smtp.testResultAutoDetail', {
      email: result.email,
      matched: route.matched_domain,
      channel: matchedChannel,
    })
  }
  return t('admin.settings.smtp.testResultUnknownDetail', { email: result.email, channel })
})

const testResultDuration = computed(() => {
  const ms = testResult.value?.route?.duration_ms || 0
  return t('admin.settings.smtp.testResultDuration', { duration: (ms / 1000).toFixed(1) })
})

const testSubtitle = computed(() => (
  dualReady.value ? t('admin.settings.smtp.testSubtitleDual') : t('admin.settings.smtp.testSubtitleSingle')
))

const autoTestButtonLabel = computed(() => (
  dualReady.value ? t('admin.settings.smtp.testButtonAuto') : t('admin.settings.smtp.testButtonSingle')
))

defineExpose({ save, submitting, smtpTesting })
</script>

<template>
  <div class="space-y-5">
    <!-- 顶部迁移 / 单通道提示 -->
    <div
      v-if="banner"
      class="flex items-start gap-3 rounded-xl border px-4 py-3.5"
      :class="banner.tone === 'warn'
        ? 'border-[#e6c98f] bg-[#fbf4e4] text-[#6b4b12]'
        : 'border-border bg-muted/30 text-foreground'"
    >
      <AlertTriangle class="mt-0.5 size-4 shrink-0" />
      <div class="min-w-0 space-y-1">
        <div class="text-sm font-semibold leading-5">{{ banner.title }}</div>
        <div class="text-xs leading-5 opacity-80">{{ banner.text }}</div>
      </div>
    </div>

    <!-- 总控 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card">
      <div class="flex flex-col gap-3 border-b border-border bg-muted/40 px-5 py-4 md:flex-row md:items-center md:justify-between">
        <div>
          <h2 class="flex flex-wrap items-center gap-2 text-base font-semibold">
            {{ t('admin.settings.smtp.title') }}
            <span
              v-if="dualReady && form.routing.enabled"
              class="inline-flex items-center gap-1 rounded-full border border-primary/20 bg-primary/10 px-2 py-0.5 text-[11px] font-medium text-primary"
            >
              <span class="size-1.5 rounded-full bg-primary" />
              {{ t('admin.settings.smtp.dualBadge') }}
            </span>
            <span
              v-else-if="singleMode"
              class="inline-flex items-center rounded-full border border-border bg-background px-2 py-0.5 text-[11px] font-medium text-muted-foreground"
            >
              {{ t('admin.settings.smtp.singleBadge') }}
            </span>
          </h2>
          <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.smtp.subtitle') }}</p>
        </div>
        <div class="flex flex-wrap gap-2 text-[11px]">
          <span
            v-for="key in channelKeys"
            :key="key"
            class="inline-flex items-center gap-1 rounded-full border px-2 py-0.5 font-medium"
            :class="(key === 'domestic' ? activeDomestic : activeOverseas)
              ? 'border-primary/20 bg-primary/10 text-primary'
              : 'border-border bg-background text-muted-foreground'"
          >
            <span class="size-1.5 rounded-full" :class="(key === 'domestic' ? activeDomestic : activeOverseas) ? 'bg-primary' : 'bg-muted-foreground/40'" />
            {{ channelName(key) }}：{{ (key === 'domestic' ? activeDomestic : activeOverseas)
              ? t('admin.settings.smtp.statusEnabled')
              : t('admin.settings.smtp.statusUnconfigured') }}
          </span>
        </div>
      </div>

      <div class="space-y-4 p-5">
        <div class="grid grid-cols-1 gap-3 md:grid-cols-3">
          <div class="rounded-lg border border-border bg-muted/15 px-4 py-3">
            <div class="flex items-start justify-between gap-3">
              <div>
                <div class="text-[11px] font-medium text-muted-foreground">{{ t('admin.settings.smtp.masterSwitchLabel') }}</div>
                <div class="mt-0.5 text-sm font-semibold">{{ t('admin.settings.smtp.enabled') }}</div>
              </div>
              <Switch id="smtp-enabled" v-model="form.enabled" />
            </div>
            <p class="mt-2 text-[11px] leading-4 text-muted-foreground">{{ t('admin.settings.smtp.masterDesc') }}</p>
          </div>

          <div class="rounded-lg border border-border bg-muted/15 px-4 py-3">
            <div class="flex items-start justify-between gap-3">
              <div>
                <div class="text-[11px] font-medium text-muted-foreground">{{ t('admin.settings.smtp.routingTitle') }}</div>
                <div class="mt-0.5 text-sm font-semibold" :class="!dualReady ? 'text-muted-foreground' : ''">
                  {{ dualReady ? t('admin.settings.smtp.routingEnabled') : t('admin.settings.smtp.routingUnavailable') }}
                </div>
              </div>
              <Switch
                id="smtp-routing-enabled"
                :model-value="dualReady && form.routing.enabled"
                :disabled="!dualReady"
                @update:model-value="(value) => (form.routing.enabled = Boolean(value))"
              />
            </div>
            <p class="mt-2 text-[11px] leading-4 text-muted-foreground">
              {{ dualReady ? t('admin.settings.smtp.routingHint') : t('admin.settings.smtp.routingDisabledHint') }}
            </p>
          </div>

          <div class="rounded-lg border border-border bg-muted/15 px-4 py-3">
            <div class="text-[11px] font-medium text-muted-foreground">
              {{ singleMode ? t('admin.settings.smtp.defaultChannelSingleLabel') : t('admin.settings.smtp.defaultChannelLabel') }}
            </div>
            <Select v-if="dualReady" v-model="form.routing.default_channel">
              <SelectTrigger class="mt-1.5 h-10 w-full bg-background">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="domestic">{{ t('admin.settings.smtp.channelDomestic') }}</SelectItem>
                <SelectItem value="overseas">{{ t('admin.settings.smtp.channelOverseas') }}</SelectItem>
              </SelectContent>
            </Select>
            <div v-else class="mt-1.5 flex h-10 items-center justify-between rounded-md border border-input bg-background px-3 text-sm">
              <span :class="activeCount === 0 ? 'text-muted-foreground' : ''">
                {{ activeCount === 1 ? singleChannelName : t('admin.settings.smtp.noActiveChannel') }}
              </span>
              <span class="text-[11px] text-muted-foreground">
                {{ activeCount === 1 ? t('admin.settings.smtp.fixed') : '—' }}
              </span>
            </div>
            <p class="mt-2 text-[11px] leading-4 text-muted-foreground">
              {{ singleMode ? t('admin.settings.smtp.defaultChannelSingleHint') : t('admin.settings.smtp.defaultChannelHint') }}
            </p>
          </div>
        </div>

        <div class="flex flex-col gap-2 border-t border-border pt-4 md:flex-row md:items-center md:justify-between">
          <div class="flex items-start gap-2.5">
            <Switch id="smtp-order-notification" v-model="form.order_notification_enabled" class="mt-0.5" />
            <div>
              <Label for="smtp-order-notification" class="text-sm font-medium">{{ t('admin.settings.smtp.orderNotificationEnabled') }}</Label>
              <p class="text-[11px] leading-4 text-muted-foreground">{{ t('admin.settings.smtp.orderNotificationHint') }}</p>
              <p v-if="!form.enabled" class="text-[11px] leading-4 text-[#9a6a16]">{{ t('admin.settings.smtp.orderNotificationDisabledHint') }}</p>
            </div>
          </div>
          <div class="flex flex-wrap gap-2 text-[11px] text-muted-foreground">
            <span v-if="form.legacy_migration?.migrated" class="rounded-full border border-border bg-background px-2 py-0.5">
              {{ t('admin.settings.smtp.migratedBadge') }}
            </span>
            <span class="rounded-full border border-border bg-background px-2 py-0.5">
              {{ t('admin.settings.smtp.policyKeptBadge') }}
            </span>
          </div>
        </div>
      </div>
    </section>

    <!-- 发送通道 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-5 py-4">
        <h2 class="text-base font-semibold">{{ t('admin.settings.smtp.channelsTitle') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ dualReady ? t('admin.settings.smtp.channelsSubtitle') : t('admin.settings.smtp.channelsSingleSubtitle') }}</p>
      </div>
      <div class="grid grid-cols-1 gap-4 p-5 xl:grid-cols-2">
        <template v-for="key in channelKeys" :key="key">
          <div
            v-if="expandedChannels[key] || isChannelFilled(form.channels[key])"
            class="overflow-hidden rounded-xl border border-border bg-muted/10"
          >
            <div class="flex items-start justify-between gap-3 border-b border-border bg-background/60 px-4 py-3.5">
              <div class="flex min-w-0 items-start gap-3">
                <span
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg border"
                  :class="key === 'domestic'
                    ? 'border-primary/20 bg-primary/10 text-primary'
                    : 'border-[#cfd7ee] bg-[#eef1fb] text-[#40518c]'"
                >
                  <Mail v-if="key === 'domestic'" class="size-4" />
                  <Globe2 v-else class="size-4" />
                </span>
                <div class="min-w-0">
                  <div class="text-sm font-semibold">{{ channelName(key) }}</div>
                  <div class="mt-0.5 truncate text-[11px] text-muted-foreground">
                    {{ isLegacyTarget(key) ? legacySubText : channelSub(key) }}
                  </div>
                </div>
              </div>
              <span
                class="inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-medium"
                :class="channelStatus(key).tone === 'ok'
                  ? 'border-primary/20 bg-primary/10 text-primary'
                  : channelStatus(key).tone === 'warn'
                    ? 'border-[#e6c98f] bg-[#fbf4e4] text-[#6b4b12]'
                    : 'border-border bg-background text-muted-foreground'"
              >
                <span
                  class="size-1.5 rounded-full"
                  :class="channelStatus(key).tone === 'ok'
                    ? 'bg-primary'
                    : channelStatus(key).tone === 'warn'
                      ? 'bg-[#b7791f]'
                      : 'bg-muted-foreground/40'"
                />
                {{ channelStatus(key).label }}
              </span>
            </div>

            <div class="space-y-3.5 p-4">
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.host') }}</label>
                  <Input v-model="form.channels[key].host" :placeholder="t('admin.settings.smtp.hostPlaceholder')" />
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.port') }}</label>
                  <Input v-model.number="form.channels[key].port" type="number" :placeholder="t('admin.settings.smtp.portPlaceholder')" />
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.username') }}</label>
                  <Input v-model="form.channels[key].username" :placeholder="t('admin.settings.smtp.usernamePlaceholder')" />
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.password') }}</label>
                  <Input v-model="form.channels[key].password" type="password" :placeholder="t('admin.settings.smtp.passwordPlaceholder')" />
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.from') }}</label>
                  <EmailTypoInput v-model="form.channels[key].from" type="email" :placeholder="t('admin.settings.smtp.fromPlaceholder')" />
                </div>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.fromName') }}</label>
                  <Input v-model="form.channels[key].from_name" :placeholder="t('admin.settings.smtp.fromNamePlaceholder')" />
                </div>
              </div>
              <p class="text-[11px] leading-4 text-muted-foreground">
                {{ form.channels[key].has_password ? t('admin.settings.smtp.passwordHintKeep') : t('admin.settings.smtp.passwordHintEmpty') }}
              </p>

              <div class="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-lg border border-border bg-background/60 px-3 py-2.5">
                <label class="flex items-center gap-2 text-xs font-medium">
                  <Switch
                    :model-value="form.channels[key].enabled"
                    @update:model-value="(value) => (form.channels[key].enabled = Boolean(value))"
                  />
                  {{ t('admin.settings.smtp.channelEnable') }}
                </label>
                <label class="flex items-center gap-2 text-xs font-medium">
                  <Switch
                    :model-value="form.channels[key].use_ssl"
                    @update:model-value="(value) => setChannelSecurity(key, 'ssl', Boolean(value))"
                  />
                  {{ t('admin.settings.smtp.useSSLShort') }}
                </label>
                <label class="flex items-center gap-2 text-xs font-medium">
                  <Switch
                    :model-value="form.channels[key].use_tls"
                    @update:model-value="(value) => setChannelSecurity(key, 'tls', Boolean(value))"
                  />
                  {{ t('admin.settings.smtp.useTLSShort') }}
                </label>
              </div>

              <div class="flex flex-col gap-2 border-t border-border pt-3 sm:flex-row sm:items-center sm:justify-between">
                <span class="text-[11px] text-muted-foreground">
                  {{ t('admin.settings.smtp.channelCovered', { count: coveredCount(key) }) }}
                  <span class="mx-1 opacity-50">·</span>
                  {{ key === 'domestic' ? t('admin.settings.smtp.channelCoveredDomesticHint') : t('admin.settings.smtp.channelCoveredOverseasHint') }}
                </span>
                <button
                  type="button"
                  class="inline-flex shrink-0 items-center gap-1 self-start text-xs font-medium text-primary transition-colors hover:text-primary/80 disabled:cursor-not-allowed disabled:opacity-50 sm:self-auto"
                  :disabled="smtpTesting || !testEmail.trim()"
                  @click="runTest(key)"
                >
                  <Loader2 v-if="testLoading === key" class="size-3.5 animate-spin" />
                  <Send v-else class="size-3.5" />
                  {{ key === 'domestic' ? t('admin.settings.smtp.channelTestDomestic') : t('admin.settings.smtp.channelTestOverseas') }}
                </button>
              </div>
            </div>
          </div>

          <div
            v-else
            class="flex min-h-[260px] flex-col items-center justify-center rounded-xl border border-dashed border-border bg-muted/10 p-6 text-center"
          >
            <span class="flex size-11 items-center justify-center rounded-full border border-border bg-background text-muted-foreground">
              <Mail v-if="key === 'domestic'" class="size-5" />
              <Globe2 v-else class="size-5" />
            </span>
            <div class="mt-3 text-sm font-semibold">
              {{ key === 'domestic' ? t('admin.settings.smtp.emptyDomesticTitle') : t('admin.settings.smtp.emptyOverseasTitle') }}
            </div>
            <p class="mt-1.5 max-w-xs text-xs leading-5 text-muted-foreground">
              {{ key === 'domestic' ? t('admin.settings.smtp.emptyDomesticText') : t('admin.settings.smtp.emptyOverseasText') }}
            </p>
            <Button variant="secondary" size="sm" class="mt-4" @click="expandChannel(key)">
              {{ key === 'domestic' ? t('admin.settings.smtp.configureDomestic') : t('admin.settings.smtp.configureOverseas') }}
            </Button>
          </div>
        </template>
      </div>
    </section>

    <!-- 邮箱后缀分流规则 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card" :class="!dualReady ? 'bg-muted/20' : ''">
      <div class="flex flex-col gap-2 border-b border-border bg-muted/40 px-5 py-4 md:flex-row md:items-start md:justify-between">
        <div>
          <h2 class="text-base font-semibold">{{ t('admin.settings.smtp.rulesTitle') }}</h2>
          <p class="mt-1 text-xs text-muted-foreground">{{ dualReady ? t('admin.settings.smtp.rulesSubtitle') : t('admin.settings.smtp.rulesSingleSubtitle') }}</p>
        </div>
        <div class="flex items-center gap-3">
          <span v-if="!dualReady" class="rounded-full border border-border bg-background px-2 py-0.5 text-[11px] text-muted-foreground">
            {{ t('admin.settings.smtp.rulesLockedBadge') }}
          </span>
          <button
            v-if="dualReady"
            type="button"
            class="inline-flex items-center gap-1 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground"
            @click="restoreDefaultRules"
          >
            <RotateCcw class="size-3.5" />
            {{ t('admin.settings.smtp.restoreDefaults') }}
          </button>
        </div>
      </div>

      <div class="space-y-4 p-5" :class="!dualReady ? 'opacity-70' : ''">
        <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
          <div v-for="key in channelKeys" :key="key" class="space-y-3 rounded-xl border border-border bg-background/60 p-4">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span
                  class="rounded-full border px-2 py-0.5 text-[11px] font-semibold"
                  :class="key === 'domestic'
                    ? 'border-primary/20 bg-primary/10 text-primary'
                    : 'border-[#cfd7ee] bg-[#eef1fb] text-[#40518c]'"
                >
                  {{ channelName(key) }}
                </span>
                <span class="text-xs font-medium">{{ t('admin.settings.smtp.suffixLabel') }}</span>
              </div>
              <span class="text-[11px] text-muted-foreground">
                {{ t('admin.settings.smtp.rulesCount', {
                  total: domainStats(key).total,
                  builtin: domainStats(key).builtin,
                  custom: domainStats(key).custom,
                }) }}
              </span>
            </div>

            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="domain in channelList(key)"
                :key="domain"
                class="inline-flex items-center gap-1 rounded-full border border-border bg-card px-2.5 py-1 text-[11px] font-medium text-foreground/80"
              >
                {{ domain }}
                <button
                  v-if="dualReady"
                  type="button"
                  class="rounded-full p-0.5 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                  :aria-label="`remove ${domain}`"
                  @click="removeDomain(key, domain)"
                >
                  <X class="size-3" />
                </button>
              </span>
              <span v-if="channelList(key).length === 0" class="text-[11px] text-muted-foreground">
                {{ t('admin.settings.smtp.noDomains') }}
              </span>
            </div>

            <div v-if="dualReady" class="flex items-center gap-2 pt-1">
              <Input
                v-model="domainInputs[key]"
                class="h-9 flex-1 text-xs"
                :placeholder="key === 'domestic' ? t('admin.settings.smtp.suffixPlaceholderDomestic') : t('admin.settings.smtp.suffixPlaceholderOverseas')"
                @keyup.enter="addDomain(key)"
              />
              <Button variant="secondary" size="sm" class="h-9 shrink-0" @click="addDomain(key)">
                <Plus class="size-3.5" />
                {{ t('admin.settings.smtp.addSuffix') }}
              </Button>
            </div>
            <p class="text-[11px] leading-4 text-muted-foreground">
              {{ key === 'domestic' ? t('admin.settings.smtp.subdomainExample') : t('admin.settings.smtp.exactMatchHint') }}
            </p>
          </div>
        </div>

        <div class="rounded-lg border border-border bg-muted/20 px-3.5 py-2.5 text-[11px] leading-5 text-muted-foreground">
          {{ dualReady ? t('admin.settings.smtp.rulesCallout') : t('admin.settings.smtp.rulesLockedCallout') }}
        </div>
      </div>
    </section>

    <!-- 验证码重发切换 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card" :class="!dualReady ? 'bg-muted/20' : ''">
      <div class="flex flex-col gap-2 border-b border-border bg-muted/40 px-5 py-4 md:flex-row md:items-center md:justify-between">
        <div>
          <h2 class="flex flex-wrap items-center gap-2 text-base font-semibold">
            {{ t('admin.settings.smtp.retryTitle') }}
            <span
              v-if="dualReady && form.verify_code_retry.enabled"
              class="inline-flex items-center gap-1 rounded-full border border-primary/20 bg-primary/10 px-2 py-0.5 text-[11px] font-medium text-primary"
            >
              <span class="size-1.5 rounded-full bg-primary" />
              {{ t('admin.settings.smtp.statusEnabled') }}
            </span>
          </h2>
          <p class="mt-1 text-xs text-muted-foreground">{{ dualReady ? t('admin.settings.smtp.retrySubtitle') : t('admin.settings.smtp.retrySingleSubtitle') }}</p>
        </div>
        <span v-if="!dualReady" class="self-start rounded-full border border-border bg-background px-2 py-0.5 text-[11px] text-muted-foreground md:self-center">
          {{ t('admin.settings.smtp.retryLockedBadge') }}
        </span>
      </div>

      <div class="grid grid-cols-1 gap-5 p-5 lg:grid-cols-[1.05fr_1fr]" :class="!dualReady ? 'opacity-70' : ''">
        <div class="space-y-3">
          <div class="flex items-center gap-2.5">
            <Switch
              id="smtp-retry-enabled"
              :model-value="dualReady && form.verify_code_retry.enabled"
              :disabled="!dualReady"
              @update:model-value="(value) => (form.verify_code_retry.enabled = Boolean(value))"
            />
            <Label for="smtp-retry-enabled" class="text-sm font-semibold">{{ t('admin.settings.smtp.retryEnabledLabel') }}</Label>
          </div>
          <p class="text-xs leading-5 text-muted-foreground">{{ t('admin.settings.smtp.retryDesc') }}</p>
          <div class="rounded-lg border border-border bg-muted/20 px-3.5 py-2.5 text-xs leading-5 text-muted-foreground">
            {{ t('admin.settings.smtp.retrySummaryBefore', { lastPrimary: retryLastPrimary }) }}
            <strong class="mx-1 text-foreground">{{ retryAt }}</strong>
            {{ t('admin.settings.smtp.retrySummaryAfter') }}
          </div>
        </div>

        <div class="space-y-3">
          <div class="flex flex-wrap items-center gap-2.5">
            <div class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-background px-2 py-1">
              <span class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.switchStepPrefix') }}</span>
              <Input
                v-model.number="form.verify_code_retry.switch_on_attempt"
                type="number"
                min="2"
                max="5"
                class="h-7 w-14 px-1 text-center text-sm font-semibold"
                :disabled="!dualReady"
              />
              <span class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.switchStepSuffix') }}</span>
            </div>
            <span class="text-[11px] text-muted-foreground">{{ t('admin.settings.smtp.switchAtHint') }}</span>
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <template v-for="(step, index) in retrySteps" :key="step.index">
              <span
                class="inline-flex items-center rounded-md border px-2 py-1 text-[11px] font-medium"
                :class="step.switched
                  ? 'border-[#cfd7ee] bg-[#eef1fb] text-[#40518c]'
                  : 'border-border bg-background text-foreground/75'"
              >
                {{ step.index }} · {{ step.label }}
              </span>
              <span v-if="index < retrySteps.length - 1" class="text-[11px] text-muted-foreground">→</span>
            </template>
          </div>

          <p class="text-[11px] leading-4 text-muted-foreground">
            {{ t('admin.settings.smtp.retryExample', {
              last: retryLastPrimary,
              at: retryAt,
              primary: channelName(retryExamplePrimaryKey),
              backup: channelName(retryExampleBackupKey),
            }) }}
          </p>

          <div class="border-t border-border pt-3">
            <div class="flex flex-wrap items-start justify-between gap-2">
              <div class="flex items-start gap-2.5">
                <Switch
                  id="smtp-failover-enabled"
                  :model-value="dualReady && form.verify_code_retry.failover_enabled"
                  :disabled="!dualReady"
                  class="mt-0.5"
                  @update:model-value="(value) => (form.verify_code_retry.failover_enabled = Boolean(value))"
                />
                <div>
                  <Label for="smtp-failover-enabled" class="text-sm font-medium">{{ t('admin.settings.smtp.failoverLabel') }}</Label>
                  <p class="text-[11px] leading-4 text-muted-foreground">{{ t('admin.settings.smtp.failoverHint') }}</p>
                </div>
              </div>
              <span class="rounded-full border border-border bg-background px-2 py-0.5 text-[11px] text-muted-foreground">
                {{ t('admin.settings.smtp.recommended') }}
              </span>
            </div>
            <p v-if="!dualReady" class="mt-2 text-[11px] text-muted-foreground">{{ t('admin.settings.smtp.retryLockedLine') }}</p>
          </div>
        </div>
      </div>
    </section>

    <!-- 验证码策略 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-5 py-4">
        <h2 class="text-base font-semibold">{{ t('admin.settings.smtp.verifyCode.title') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.smtp.verifyCode.subtitle') }}</p>
      </div>
      <div class="grid grid-cols-2 gap-4 p-5 lg:grid-cols-4">
        <div class="space-y-1.5">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.verifyCode.expireMinutes') }}</label>
          <Input v-model.number="form.verify_code.expire_minutes" type="number" min="1" />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.verifyCode.sendIntervalSeconds') }}</label>
          <Input v-model.number="form.verify_code.send_interval_seconds" type="number" min="1" />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.verifyCode.maxAttempts') }}</label>
          <Input v-model.number="form.verify_code.max_attempts" type="number" min="1" />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.smtp.verifyCode.length') }}</label>
          <Input v-model.number="form.verify_code.length" type="number" min="4" max="10" />
        </div>
      </div>
    </section>

    <!-- 测试发送 -->
    <section class="overflow-hidden rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-5 py-4">
        <h2 class="text-base font-semibold">{{ t('admin.settings.smtp.testTitle') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ testSubtitle }}</p>
      </div>
      <div class="space-y-4 p-5">
        <div class="flex flex-col gap-2.5 lg:flex-row lg:items-center">
          <EmailTypoInput
            v-model="testEmail"
            type="email"
            class="min-w-0 flex-1"
            :placeholder="t('admin.settings.smtp.testEmailPlaceholder')"
          />
          <div class="flex flex-wrap gap-2">
            <Button variant="default" :disabled="smtpTesting" @click="runTest('auto')">
              <Loader2 v-if="testLoading === 'auto'" class="size-4 animate-spin" />
              <Send v-else class="size-4" />
              {{ autoTestButtonLabel }}
            </Button>
            <template v-if="dualReady">
              <Button variant="secondary" :disabled="smtpTesting" @click="runTest('domestic')">
                <Loader2 v-if="testLoading === 'domestic'" class="size-4 animate-spin" />
                {{ t('admin.settings.smtp.testButtonDomestic') }}
              </Button>
              <Button variant="secondary" :disabled="smtpTesting" @click="runTest('overseas')">
                <Loader2 v-if="testLoading === 'overseas'" class="size-4 animate-spin" />
                {{ t('admin.settings.smtp.testButtonOverseas') }}
              </Button>
            </template>
          </div>
        </div>
        <p class="text-[11px] text-muted-foreground">{{ t('admin.settings.smtp.testUsesSavedConfigHint') }}</p>

        <div
          v-if="testResult"
          class="flex flex-col gap-3 rounded-lg border px-3.5 py-3 sm:flex-row sm:items-center sm:justify-between"
          :class="testResult.success
            ? 'border-primary/20 bg-primary/5'
            : 'border-danger-border bg-danger-bg'"
        >
          <div class="flex min-w-0 items-start gap-2.5">
            <span
              class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full"
              :class="testResult.success ? 'bg-primary/10 text-primary' : 'bg-danger-bg text-danger-fg'"
            >
              <CheckCircle2 v-if="testResult.success" class="size-4" />
              <AlertTriangle v-else class="size-4" />
            </span>
            <div class="min-w-0">
              <div class="text-sm font-semibold" :class="testResult.success ? '' : 'text-danger-fg'">
                {{ testResult.success ? t('admin.settings.smtp.testResultSuccessTitle') : t('admin.settings.smtp.testResultFailedTitle') }}
              </div>
              <div class="mt-0.5 break-words text-xs leading-5 text-muted-foreground">{{ testResultDetail }}</div>
            </div>
          </div>
          <span
            v-if="testResult.success"
            class="shrink-0 self-start rounded-full border border-primary/20 bg-background px-2 py-0.5 text-[11px] font-medium text-primary sm:self-center"
          >
            {{ testResultDuration }}
          </span>
        </div>
      </div>
    </section>
  </div>
</template>