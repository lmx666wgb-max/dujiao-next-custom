<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RefreshCw, ShieldCheck, WalletCards } from 'lucide-vue-next'
import { adminAPI, type AdminWithdrawalConfig, type AdminWithdrawalRate } from '@/api/admin'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

const { locale } = useI18n()
const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })
const loading = ref(true)
const ready = ref(false)
const refreshing = ref(false)
const rate = ref<AdminWithdrawalRate | null>(null)

const form = reactive({
  alipayEnabled: true,
  alipayMin: 10,
  alipayFeePercent: 6,
  usdtEnabled: true,
  usdtMin: 2,
  usdtFee: 1,
  autoRate: true,
  manualRate: 7.2,
  markupPercent: 6,
  manualFallbackRate: 7.2,
  refreshSeconds: 300,
  maxStaleSeconds: 1800,
  maxDeviationPercent: 10,
  usdPerUsdt: 1,
})

const copy = computed(() => {
  if (locale.value === 'en-US') {
    return {
      title: 'Withdrawal settings',
      subtitle: 'Alipay and USDT-TRC20 are the only channels. Every number below is editable and only affects new requests.',
      lockedTitle: 'Locked channels',
      lockedHint: 'Channels cannot be added or removed here. Historical records keep their original channel label.',
      alipay: 'Alipay',
      usdt: 'USDT-TRC20',
      alipayEnabled: 'Enable Alipay',
      alipayMin: 'Minimum amount (CNY)',
      alipayFee: 'Fee rate (%)',
      integerHint: 'Whole numbers only; decimals cannot be saved.',
      integerRequired: 'Minimum withdrawal amounts must be whole numbers.',
      usdtEnabled: 'Enable USDT-TRC20',
      usdtMin: 'Minimum amount (USDT)',
      usdtFee: 'Fixed fee (USDT)',
      rateMode: 'Rate mode',
      autoRate: 'Auto fetch market rate',
      manualUserRate: 'Manual user rate (CNY per USDT)',
      manualHint: 'Manual mode uses this rate directly; markup is not applied.',
      fallbackRate: 'API failure fallback market rate',
      markup: 'Rate markup (%)',
      refresh: 'Refresh interval (seconds)',
      maxStale: 'Max stale (seconds)',
      deviation: 'Abnormal deviation limit (%)',
      usdPerUsdt: 'USD per USDT',
      rateTitle: 'Live rate snapshot',
      marketRate: 'Market rate',
      userRate: 'User-facing rate',
      rateSource: 'Source',
      rateStatus: 'Status',
      rateUpdated: 'Updated at',
      rateError: 'Last error',
      refreshNow: 'Refresh now',
      save: 'Save settings',
      saved: 'Saved',
      loadFailed: 'Failed to load withdrawal settings',
      saveFailed: 'Failed to save withdrawal settings',
      refreshFailed: 'Failed to refresh rate',
      refreshed: 'Rate refreshed',
      note: 'Auto mode: user rate = market rate × (1 + markup). Manual mode: use the manual user rate directly. The storefront only shows the user-facing rate.',
    }
  }
  if (locale.value === 'zh-TW') {
    return {
      title: '提現設置',
      subtitle: '渠道鎖定為支付寶與 USDT-TRC20。以下數字全部可在後台修改，只影響新申請。',
      lockedTitle: '渠道鎖定',
      lockedHint: '此處不能新增或刪除渠道；歷史記錄保留原渠道標識。',
      alipay: '支付寶',
      usdt: 'USDT-TRC20',
      alipayEnabled: '啟用支付寶',
      alipayMin: '最低提現額（CNY）',
      alipayFee: '手續費率（%）',
      integerHint: '只允許整數，填寫小數無法保存。',
      integerRequired: '最低提現額必須為整數。',
      usdtEnabled: '啟用 USDT-TRC20',
      usdtMin: '最低提現額（USDT）',
      usdtFee: '固定手續費（USDT）',
      rateMode: '匯率模式',
      autoRate: '自動取得市場匯率',
      manualUserRate: '手工對用戶匯率（1 USDT = CNY）',
      manualHint: '手工模式直接使用此匯率，不再疊加加點。',
      fallbackRate: 'API 失敗兜底市場匯率',
      markup: '匯率加點（%）',
      refresh: '匯率刷新間隔（秒）',
      maxStale: '最大 stale（秒）',
      deviation: '異常偏離閾值（%）',
      usdPerUsdt: '1 USDT 折合 USD',
      rateTitle: '實時匯率快照',
      marketRate: '市場匯率',
      userRate: '對用戶匯率',
      rateSource: '來源',
      rateStatus: '狀態',
      rateUpdated: '更新時間',
      rateError: '最近錯誤',
      refreshNow: '立即刷新',
      save: '保存設置',
      saved: '已保存',
      loadFailed: '加載提現設置失敗',
      saveFailed: '保存提現設置失敗',
      refreshFailed: '刷新匯率失敗',
      refreshed: '匯率已刷新',
      note: '自動模式：對用戶匯率 = 市場匯率 × (1 + 加點)。手工模式：直接使用手工匯率。前台只展示對用戶匯率。',
    }
  }
  return {
    title: '提现设置',
    subtitle: '渠道锁定为支付宝与 USDT-TRC20。以下数字全部可在后台修改，只影响新申请。',
    lockedTitle: '渠道锁定',
    lockedHint: '此处不能新增或删除渠道；历史记录保留原渠道标识。',
    alipay: '支付宝',
    usdt: 'USDT-TRC20',
    alipayEnabled: '启用支付宝',
    alipayMin: '最低提现额（CNY）',
    alipayFee: '手续费率（%）',
    integerHint: '只允许整数，填写小数无法保存。',
    integerRequired: '最低提现额必须为整数。',
    usdtEnabled: '启用 USDT-TRC20',
    usdtMin: '最低提现额（USDT）',
    usdtFee: '固定手续费（USDT）',
    rateMode: '汇率模式',
    autoRate: '自动获取市场汇率',
    manualUserRate: '手工用户汇率（1 USDT = CNY）',
    manualHint: '手工模式直接使用此汇率，不再叠加加点。',
    fallbackRate: 'API 失败兜底市场汇率',
    markup: '汇率加点（%）',
    refresh: '汇率刷新间隔（秒）',
    maxStale: '最大 stale（秒）',
    deviation: '异常偏离阈值（%）',
    usdPerUsdt: '1 USDT 折合 USD',
    rateTitle: '实时汇率快照',
    marketRate: '市场汇率',
    userRate: '对用户汇率',
    rateSource: '来源',
    rateStatus: '状态',
    rateUpdated: '更新时间',
    rateError: '最近错误',
    refreshNow: '立即刷新',
    save: '保存设置',
    saved: '已保存',
    loadFailed: '加载提现设置失败',
    saveFailed: '保存提现设置失败',
    refreshFailed: '刷新汇率失败',
    refreshed: '汇率已刷新',
    note: '加点加在市场汇率上：对用户汇率 = 市场汇率 × (1 + 加点)。前台只展示对用户汇率。',
  }
})

const toNumber = (value: unknown, fallback: number) => {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : fallback
}

const applyConfig = (config: AdminWithdrawalConfig) => {
  form.alipayEnabled = Boolean(config.alipay.enabled)
  form.alipayMin = toNumber(config.alipay.min_amount, 10)
  form.alipayFeePercent = toNumber(config.alipay.fee_rate, 0.06) * 100
  form.usdtEnabled = Boolean(config.usdt.enabled)
  form.usdtMin = toNumber(config.usdt.min_amount, 2)
  form.usdtFee = toNumber(config.usdt.fee_amount, 1)
  form.autoRate = (config.usdt.rate_mode || 'auto') !== 'manual'
  form.manualRate = toNumber(config.usdt.manual_rate, 7.2)
  form.markupPercent = toNumber(config.usdt.markup_rate, 0.06) * 100
  form.manualFallbackRate = toNumber(config.usdt.manual_fallback_rate, 7.2)
  form.refreshSeconds = toNumber(config.usdt.refresh_seconds, 300)
  form.maxStaleSeconds = toNumber(config.usdt.max_stale_seconds, 1800)
  form.maxDeviationPercent = toNumber(config.usdt.max_deviation_rate, 0.1) * 100
  form.usdPerUsdt = toNumber(config.usdt.usd_per_usdt, 1)
}

const loadSettings = async () => {
  loading.value = true
  try {
    const response = await adminAPI.getWithdrawalSettings()
    const data = response.data?.data
    if (data?.config) applyConfig(data.config)
    rate.value = data?.rate || null
    if (form.autoRate && (!rate.value || rate.value.status === 'unavailable')) {
      void refreshRate(true)
    }
  } catch (err: any) {
    notifyError(err?.response?.data?.message || copy.value.loadFailed)
  } finally {
    loading.value = false
    ready.value = true
  }
}

const buildPayload = (): AdminWithdrawalConfig => ({
  version: 2,
  alipay: {
    enabled: form.alipayEnabled,
    min_amount: Math.max(form.alipayMin, 0),
    fee_rate: Math.max(form.alipayFeePercent, 0) / 100,
  },
  usdt: {
    enabled: form.usdtEnabled,
    network: 'TRC20',
    min_amount: Math.max(form.usdtMin, 0),
    fee_amount: Math.max(form.usdtFee, 0),
    rate_mode: form.autoRate ? 'auto' : 'manual',
    manual_rate: Math.max(form.manualRate, 0.0001),
    markup_rate: Math.max(form.markupPercent, 0) / 100,
    manual_fallback_rate: Math.max(form.manualFallbackRate, 0.0001),
    refresh_seconds: Math.max(Math.round(form.refreshSeconds), 60),
    max_stale_seconds: Math.max(Math.round(form.maxStaleSeconds), 60),
    max_deviation_rate: Math.min(Math.max(form.maxDeviationPercent, 0.01), 100) / 100,
    usd_per_usdt: Math.max(form.usdPerUsdt, 0.0001),
  },
})

const saveSettings = async (): Promise<boolean> => {
  if (loading.value || !ready.value) return false
  if (!Number.isInteger(form.alipayMin) || !Number.isInteger(form.usdtMin)) {
    notifyError(copy.value.integerRequired)
    return false
  }
  loading.value = true
  try {
    const response = await adminAPI.updateWithdrawalSettings(buildPayload())
    const data = response.data?.data
    if (data?.config) applyConfig(data.config)
    rate.value = data?.rate || rate.value
    if (!props.embedded) notifySuccess(copy.value.saved)
    if (form.autoRate) void refreshRate(true)
    return true
  } catch (err: any) {
    notifyError(err?.response?.data?.message || copy.value.saveFailed)
    return false
  } finally {
    loading.value = false
  }
}

const refreshRate = async (silent = false) => {
  refreshing.value = true
  try {
    const response = await adminAPI.refreshWithdrawalRate()
    rate.value = response.data?.data || rate.value
    if (!silent) notifySuccess(copy.value.refreshed)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || copy.value.refreshFailed)
  } finally {
    refreshing.value = false
  }
}

const formatRate = (value: unknown) => {
  const parsed = Number(value)
  if (!Number.isFinite(parsed) || parsed <= 0) return '-'
  return parsed.toFixed(4)
}

const formatTime = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  return Number.isNaN(date.getTime()) ? raw : date.toLocaleString()
}

const statusText = computed(() => {
  const status = rate.value?.status || 'unavailable'
  if (status === 'manual' && rate.value?.mode === 'manual') return '手工汇率'
  const map: Record<string, string> = {
    fresh: '正常',
    fallback: '备源',
    stale: '缓存',
    manual: '兜底汇率',
    unavailable: '不可用',
  }
  return map[status] || status
})

onMounted(loadSettings)

defineExpose({
  load: loadSettings,
  save: saveSettings,
  loading,
  ready,
})
</script>

<template>
  <div class="space-y-6">
    <div v-if="!props.embedded" class="flex flex-col gap-2">
      <h1 class="text-2xl font-semibold">{{ copy.title }}</h1>
      <p class="text-sm text-muted-foreground">{{ copy.subtitle }}</p>
    </div>

    <div class="rounded-2xl border border-border bg-card">
      <div class="flex flex-col gap-3 border-b border-border bg-muted/40 px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex items-center gap-2">
          <ShieldCheck class="h-5 w-5 text-primary" />
          <div>
            <p class="text-sm font-semibold">{{ copy.lockedTitle }}</p>
            <p class="text-xs text-muted-foreground">{{ copy.lockedHint }}</p>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <Badge variant="outline">支付宝 · CNY</Badge>
          <Badge variant="outline">USDT · TRC20</Badge>
        </div>
      </div>
    </div>

    <div class="grid grid-cols-1 items-start gap-6 xl:grid-cols-2">
      <div class="rounded-2xl border border-border bg-card p-6">
        <div class="mb-5 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <WalletCards class="h-5 w-5 text-primary" />
            <h2 class="text-base font-semibold">{{ copy.alipay }}</h2>
          </div>
          <Switch v-model="form.alipayEnabled" />
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <Label>{{ copy.alipayMin }}</Label>
            <Input v-model.number="form.alipayMin" type="number" min="0" step="1" />
            <p class="text-xs text-muted-foreground">{{ copy.integerHint }}</p>
          </div>
          <div class="space-y-2">
            <Label>{{ copy.alipayFee }}</Label>
            <Input v-model.number="form.alipayFeePercent" type="number" min="0" max="100" step="0.01" />
          </div>
        </div>
        <p class="mt-4 rounded-xl bg-muted/40 px-4 py-3 text-xs text-muted-foreground">
          {{ (Number(form.alipayMin) || 0).toFixed(2) }} CNY → 手续费 {{ ((Number(form.alipayMin) || 0) * form.alipayFeePercent / 100).toFixed(2) }} CNY，到账
          {{ ((Number(form.alipayMin) || 0) - (Number(form.alipayMin) || 0) * form.alipayFeePercent / 100).toFixed(2) }} CNY
        </p>
      </div>

      <div class="rounded-2xl border border-border bg-card p-6">
        <div class="mb-5 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <WalletCards class="h-5 w-5 text-primary" />
            <h2 class="text-base font-semibold">{{ copy.usdt }}</h2>
          </div>
          <Switch v-model="form.usdtEnabled" />
        </div>
        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <Label>{{ copy.usdtMin }}</Label>
            <Input v-model.number="form.usdtMin" type="number" min="0" step="1" />
            <p class="text-xs text-muted-foreground">{{ copy.integerHint }}</p>
          </div>
          <div class="space-y-2">
            <Label>{{ copy.usdtFee }}</Label>
            <Input v-model.number="form.usdtFee" type="number" min="0" step="0.01" />
          </div>
          <div class="flex items-center justify-between gap-3 rounded-xl border border-border bg-muted/30 px-4 py-3 sm:col-span-2">
            <div>
              <Label>{{ copy.rateMode }}</Label>
              <p class="mt-1 text-xs text-muted-foreground">{{ copy.autoRate }}</p>
            </div>
            <Switch v-model="form.autoRate" />
          </div>
          <div v-if="!form.autoRate" class="space-y-2 sm:col-span-2">
            <Label>{{ copy.manualUserRate }}</Label>
            <Input v-model.number="form.manualRate" type="number" min="0.0001" step="0.0001" />
            <p class="text-xs text-muted-foreground">{{ copy.manualHint }}</p>
          </div>
          <div class="space-y-2">
            <Label>{{ copy.markup }}</Label>
            <Input v-model.number="form.markupPercent" type="number" min="0" max="100" step="0.01" :disabled="!form.autoRate" />
          </div>
          <div class="space-y-2">
            <Label>{{ copy.fallbackRate }}</Label>
            <Input v-model.number="form.manualFallbackRate" type="number" min="0.0001" step="0.0001" />
          </div>
          <div class="space-y-2">
            <Label>{{ copy.refresh }}</Label>
            <Input v-model.number="form.refreshSeconds" type="number" min="60" step="1" :disabled="!form.autoRate" />
          </div>
          <div class="space-y-2">
            <Label>{{ copy.maxStale }}</Label>
            <Input v-model.number="form.maxStaleSeconds" type="number" min="60" step="1" :disabled="!form.autoRate" />
          </div>
          <div class="space-y-2">
            <Label>{{ copy.deviation }}</Label>
            <Input v-model.number="form.maxDeviationPercent" type="number" min="0.01" max="100" step="0.01" :disabled="!form.autoRate" />
          </div>
          <div class="space-y-2">
            <Label>{{ copy.usdPerUsdt }}</Label>
            <Input v-model.number="form.usdPerUsdt" type="number" min="0.0001" step="0.0001" />
          </div>
        </div>
      </div>
    </div>

    <div class="rounded-2xl border border-border bg-card p-6">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <h2 class="text-base font-semibold">{{ copy.rateTitle }}</h2>
        <Button variant="outline" :disabled="refreshing" @click="refreshRate">
          <RefreshCw class="mr-2 h-4 w-4" :class="refreshing ? 'animate-spin' : ''" />
          {{ copy.refreshNow }}
        </Button>
      </div>
      <div class="mt-5 grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-xl border border-border bg-muted/30 p-4">
          <p class="text-xs text-muted-foreground">{{ rate?.mode === 'manual' ? copy.manualUserRate : copy.marketRate }}</p>
          <p class="mt-2 text-xl font-bold tabular-nums">¥{{ formatRate(rate?.market_rate) }}</p>
        </div>
        <div class="rounded-xl border border-border bg-muted/30 p-4">
          <p class="text-xs text-muted-foreground">{{ copy.userRate }}</p>
          <p class="mt-2 text-xl font-bold tabular-nums text-primary">¥{{ formatRate(rate?.effective_rate) }}</p>
        </div>
        <div class="rounded-xl border border-border bg-muted/30 p-4">
          <p class="text-xs text-muted-foreground">{{ copy.rateSource }}</p>
          <p class="mt-2 text-sm font-semibold">{{ rate?.source || '-' }}</p>
        </div>
        <div class="rounded-xl border border-border bg-muted/30 p-4">
          <p class="text-xs text-muted-foreground">{{ copy.rateStatus }}</p>
          <div class="mt-2 flex items-center gap-2">
            <Badge :variant="rate?.status === 'fresh' ? 'success' : rate?.status === 'unavailable' ? 'destructive' : 'warning'">
              {{ statusText }}
            </Badge>
            <span class="text-xs text-muted-foreground">{{ formatTime(rate?.fetched_at) }}</span>
          </div>
        </div>
      </div>
      <p v-if="rate?.error" class="mt-4 rounded-xl border border-warning/40 bg-warning/10 px-4 py-3 text-xs text-warning">
        {{ copy.rateError }}：{{ rate.error }}
      </p>
      <p class="mt-4 text-xs text-muted-foreground">{{ rate?.mode === 'manual' ? copy.manualHint : copy.note }}</p>
    </div>

    <div v-if="!props.embedded" class="flex justify-end">
      <Button class="w-full sm:w-auto" :disabled="loading" @click="saveSettings">{{ copy.save }}</Button>
    </div>
  </div>
</template>
