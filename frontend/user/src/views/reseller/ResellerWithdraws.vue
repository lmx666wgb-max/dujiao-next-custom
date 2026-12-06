<template>
  <div class="space-y-5">
    <ResellerSectionHeader :title="t('resellerConsole.withdraws.title')" :description="t('resellerConsole.withdraws.description')" />

    <Alert
      v-if="alert"
      :variant="alert.level === 'error' ? 'destructive' : 'default'"
      :class="alert.level === 'success' ? 'border-success/40 text-success' : ''"
    >
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <Card class="p-4 sm:p-5">
      <Alert v-if="!withdrawEnabled" class="mb-4 border-warning/40 text-warning">
        <AlertDescription>{{ withdrawDisabledReasonText }}</AlertDescription>
      </Alert>

      <div v-if="selectedAvailable !== null" class="mb-4 flex items-center justify-between gap-3 rounded-xl bg-muted px-4 py-3">
        <span class="text-xs text-muted-foreground">{{ t('resellerConsole.withdraws.available') }}</span>
        <span class="tabular-nums text-sm font-bold text-foreground">{{ formatResellerConsoleAmount(selectedAvailable, form.currency) }}</span>
      </div>

      <form class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-5" @submit.prevent="onSubmit">
        <div class="flex flex-col gap-1">
          <Input
            v-model.trim="form.amount"
            inputmode="decimal"
            :class="amountError ? 'border-destructive ring-1 ring-destructive' : ''"
            :placeholder="t('personalCenter.reseller.withdrawAmountPlaceholder')"
            :disabled="!withdrawEnabled || submittingWithdraw"
          />
          <span v-if="amountError" class="text-xs text-destructive">{{ amountError }}</span>
        </div>
        <Select v-if="balanceCurrencies.length > 0" v-model="form.currency" :disabled="!withdrawEnabled || submittingWithdraw">
          <SelectTrigger>
            <SelectValue :placeholder="t('personalCenter.reseller.withdrawCurrencyPlaceholder')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="currency in balanceCurrencies" :key="currency" :value="currency">{{ currency }}</SelectItem>
          </SelectContent>
        </Select>
        <Input v-else model-value="" readonly disabled :placeholder="t('resellerConsole.withdraws.noCurrency')" />
        <Select v-if="channelOptions.length > 0" v-model="form.channel" :disabled="!withdrawEnabled || submittingWithdraw">
          <SelectTrigger>
            <SelectValue :placeholder="t('personalCenter.reseller.withdrawChannelPlaceholder')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="channel in channelOptions" :key="channel" :value="channel">{{ channelLabel(channel) }}</SelectItem>
          </SelectContent>
        </Select>
        <Input v-else model-value="" readonly disabled :placeholder="t('personalCenter.reseller.withdrawChannelPlaceholder')" />
        <Input v-model.trim="form.account" :placeholder="accountPlaceholder" :disabled="!withdrawEnabled || submittingWithdraw" />
        <Button type="submit" :disabled="submittingWithdraw || !withdrawEnabled || !!amountError || balanceCurrencies.length === 0">
          {{ submittingWithdraw ? t('personalCenter.reseller.withdrawing') : t('personalCenter.reseller.withdrawSubmit') }}
        </Button>
      </form>

      <div v-if="policyHint" class="mt-4 rounded-xl border border-border bg-muted/30 px-4 py-3 text-xs text-muted-foreground">
        <div>{{ policyHint }}</div>
        <div v-if="selectedAvailable !== null" class="mt-1">
          当前余额：<span class="font-mono text-foreground">{{ formatResellerConsoleAmount(selectedAvailable, form.currency) }}</span>
          <span v-if="isUSDTChannel && form.currency === 'CNY'"> · 最多 {{ maxWithdrawable?.toFixed(2) }} USDT</span>
        </div>
        <div v-if="estimate" class="mt-2 grid grid-cols-2 gap-x-6 gap-y-1 sm:grid-cols-4">
          <div>提现金额：<span class="font-mono text-foreground">{{ estimate.gross }}</span></div>
          <div v-if="estimate.cny">折合人民币：<span class="font-mono text-foreground">{{ estimate.cny }}</span></div>
          <div>手续费：<span class="font-mono text-foreground">{{ estimate.fee }}</span></div>
          <div>实际到账：<span class="font-mono font-semibold text-primary">{{ estimate.net }}</span></div>
        </div>
      </div>
    </Card>

    <ResellerPageState v-if="withdrawsLoading" loading :title="t('resellerConsole.common.loading')" />
    <ResellerPageState v-else-if="withdraws.length === 0" :title="t('personalCenter.reseller.withdrawEmpty')" :icon="Upload" />

    <template v-else>
      <!-- 桌面表 -->
      <ResellerDataTable class="hidden lg:block">
        <TableHeader>
          <TableRow class="bg-muted/50">
            <TableHead class="px-4 text-right">{{ t('personalCenter.reseller.withdrawTable.amount') }}</TableHead>
            <TableHead class="px-4">手续费</TableHead>
            <TableHead class="px-4">实际到账</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.channel') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.status') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.createdAt') }}</TableHead>
            <TableHead class="px-4">{{ t('personalCenter.reseller.withdrawTable.processedAt') }}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="item in withdraws" :key="item.id">
            <TableCell class="px-4 py-3 text-right tabular-nums text-xs text-foreground">{{ item.gross_amount || item.amount }} {{ item.gross_currency || item.currency }}</TableCell>
            <TableCell class="px-4 py-3 tabular-nums text-xs text-muted-foreground">{{ Number(item.fee_amount || 0) > 0 ? `${item.fee_amount} ${item.fee_currency || item.currency}` : '-' }}</TableCell>
            <TableCell class="px-4 py-3 tabular-nums text-xs font-semibold text-foreground">{{ item.net_amount || item.amount }} {{ item.net_currency || item.currency }}</TableCell>
            <TableCell class="px-4 py-3 text-xs text-foreground">{{ channelLabel(item.channel) }}</TableCell>
            <TableCell class="px-4 py-3">
              <ResellerStatusBadge :label="withdrawStatusLabel(item.status)" :tone="withdrawTone(item.status)" />
              <span
                v-if="item.status === RESELLER_WITHDRAW_STATUS_REJECTED && item.reject_reason"
                class="mt-1 block max-w-[16rem] break-all text-xs text-destructive"
              >
                {{ t('personalCenter.reseller.withdrawTable.rejectReason') }}：{{ item.reject_reason }}
              </span>
            </TableCell>
            <TableCell class="px-4 py-3 text-xs text-muted-foreground">{{ formatResellerConsoleDate(item.created_at) }}</TableCell>
            <TableCell class="px-4 py-3 text-xs text-muted-foreground">{{ formatResellerConsoleDate(item.processed_at) }}</TableCell>
          </TableRow>
        </TableBody>
      </ResellerDataTable>

      <!-- 移动卡片 -->
      <div class="space-y-3 lg:hidden">
        <ResellerRecordCard v-for="item in withdraws" :key="item.id">
          <template #header>
            <span class="tabular-nums text-sm font-bold text-foreground">{{ item.gross_amount || item.amount }} {{ item.gross_currency || item.currency }}</span>
            <ResellerStatusBadge :label="withdrawStatusLabel(item.status)" :tone="withdrawTone(item.status)" />
          </template>
          <div>
            <dt class="text-muted-foreground">手续费</dt>
            <dd class="mt-0.5 tabular-nums text-foreground">{{ Number(item.fee_amount || 0) > 0 ? `${item.fee_amount} ${item.fee_currency || item.currency}` : '-' }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">实际到账</dt>
            <dd class="mt-0.5 tabular-nums font-semibold text-foreground">{{ item.net_amount || item.amount }} {{ item.net_currency || item.currency }}</dd>
          </div>
          <div class="col-span-2">
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.channel') }}</dt>
            <dd class="mt-0.5 break-all text-foreground">{{ channelLabel(item.channel) }}</dd>
          </div>
          <div v-if="item.status === RESELLER_WITHDRAW_STATUS_REJECTED && item.reject_reason" class="col-span-2">
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.rejectReason') }}</dt>
            <dd class="mt-0.5 break-all text-destructive">{{ item.reject_reason }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.createdAt') }}</dt>
            <dd class="mt-0.5 text-foreground">{{ formatResellerConsoleDate(item.created_at) }}</dd>
          </div>
          <div>
            <dt class="text-muted-foreground">{{ t('personalCenter.reseller.withdrawTable.processedAt') }}</dt>
            <dd class="mt-0.5 text-foreground">{{ formatResellerConsoleDate(item.processed_at) }}</dd>
          </div>
        </ResellerRecordCard>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Upload } from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import ResellerDataTable from '../../components/reseller-console/ResellerDataTable.vue'
import ResellerPageState from '../../components/reseller-console/ResellerPageState.vue'
import ResellerRecordCard from '../../components/reseller-console/ResellerRecordCard.vue'
import ResellerSectionHeader from '../../components/reseller-console/ResellerSectionHeader.vue'
import ResellerStatusBadge, { type ResellerBadgeTone } from '../../components/reseller-console/ResellerStatusBadge.vue'
import { useResellerFinance } from '../../composables/reseller/useResellerFinance'
import { useConfirmDialog } from '../../composables/useConfirmDialog'
import { RESELLER_WITHDRAW_STATUS_PAID, RESELLER_WITHDRAW_STATUS_PENDING, RESELLER_WITHDRAW_STATUS_REJECTED } from '../../constants/reseller'
import { type PageAlert } from '../../utils/alerts'
import { formatResellerConsoleAmount, formatResellerConsoleDate } from '../../utils/resellerConsole'
import { getResellerWithdrawDisabledReasonKey, isResellerWithdrawEnabled } from '../../utils/resellerFinance'

const { t } = useI18n()
const { confirm } = useConfirmDialog()
const finance = useResellerFinance()
const { dashboard, balances, withdraws, withdrawsLoading, submittingWithdraw, loadDashboard, loadBalances, loadWithdraws, applyWithdraw } = finance
const alert = ref<PageAlert | null>(null)
const form = reactive({ amount: '', currency: '', channel: '', account: '' })

const balanceCurrencies = computed(() => Array.from(new Set(balances.value.map((item) => item.currency).filter(Boolean))))
const channelOptions = computed(() => {
  const channels = dashboard.value?.withdrawal_policy?.channels
  if (Array.isArray(channels)) return channels.map((item) => String(item || '').trim()).filter(Boolean)
  return ['alipay', 'usdt_trc20']
})
const channelLabel = (channel?: string) => {
  if (channel === 'usdt_trc20') return 'USDT-TRC20'
  if (channel === 'alipay') return '支付宝'
  return channel || '-'
}
const isUSDTChannel = computed(() => form.channel === 'usdt_trc20')
const selectedPolicy = computed(() => {
  const policy = dashboard.value?.withdrawal_policy
  if (!policy) return null
  return isUSDTChannel.value ? policy.usdt : policy.alipay
})
const minAmount = computed(() => Number(selectedPolicy.value?.min_amount || 0))
const effectiveRate = computed(() => {
  const value = Number(dashboard.value?.withdrawal_policy?.usdt?.display_rate || 0)
  return Number.isFinite(value) && value > 0 ? value : 0
})
const accountPlaceholder = computed(() =>
  isUSDTChannel.value ? 'TRC20 地址，T 开头 34 位' : '支付宝账号（手机号或邮箱）',
)
const policyHint = computed(() => {
  const policy = dashboard.value?.withdrawal_policy
  if (!policy) return ''
  if (isUSDTChannel.value) {
    if (!policy.usdt.enabled) return 'USDT-TRC20 提现暂不可用'
    if (policy.usdt.rate_status === 'unavailable') return policy.usdt.unavailable_reason || '汇率暂不可用，请稍后再试'
    return `最低 ${policy.usdt.min_amount} USDT · 固定手续费 ${policy.usdt.fee_amount} USDT · 1 USDT ≈ ¥${Number(policy.usdt.display_rate || 0).toFixed(4)}`
  }
  if (!policy.alipay.enabled) return '支付宝提现暂不可用'
  return `最低 ${policy.alipay.min_amount} CNY · 手续费率 ${(Number(policy.alipay.fee_rate || 0) * 100).toFixed(2)}%`
})
const withdrawEnabled = computed(() => isResellerWithdrawEnabled(dashboard.value))
const withdrawDisabledReasonText = computed(() => {
  const key = getResellerWithdrawDisabledReasonKey(dashboard.value?.withdraw_disabled_reason)
  return t(`personalCenter.reseller.withdrawDisabledReason.${key}`)
})

const selectedAvailable = computed<number | null>(() => {
  if (!form.currency) return null
  const match = balances.value.find((b) => b.currency === form.currency)
  return match ? Number(match.available_amount) || 0 : null
})

const maxWithdrawable = computed<number | null>(() => {
  if (selectedAvailable.value === null) return null
  if (!isUSDTChannel.value) return selectedAvailable.value
  if (form.currency === 'CNY') {
    if (effectiveRate.value <= 0) return 0
    return Math.floor((selectedAvailable.value / effectiveRate.value) * 100) / 100
  }
  return selectedAvailable.value
})

const amountError = computed(() => {
  const amount = Number(form.amount)
  if (!form.amount || !Number.isFinite(amount)) return ''
  if (!form.channel) return '请选择提现渠道'
  if (isUSDTChannel.value && !['CNY', 'USDT', 'USD'].includes(form.currency)) {
    return 'USDT 提现仅支持 CNY / USDT / USD 余额'
  }
  if (!isUSDTChannel.value && form.currency !== 'CNY') {
    return '支付宝提现仅支持 CNY 余额'
  }
  if (minAmount.value > 0 && amount < minAmount.value) {
    return `最低提现金额为 ${minAmount.value} ${isUSDTChannel.value ? 'USDT' : 'CNY'}`
  }
  if (maxWithdrawable.value !== null && amount > maxWithdrawable.value) {
    return `最多可提 ${maxWithdrawable.value.toFixed(2)} ${isUSDTChannel.value ? 'USDT' : 'CNY'}`
  }
  return ''
})

const estimate = computed(() => {
  const amount = Number(form.amount)
  const policy = dashboard.value?.withdrawal_policy
  if (!policy || !Number.isFinite(amount) || amount <= 0) return null
  if (isUSDTChannel.value) {
    const fee = Number(policy.usdt.fee_amount || 0)
    const rate = Number(policy.usdt.display_rate || 0)
    return {
      gross: `${amount.toFixed(2)} USDT`,
      cny: `≈ ¥${(amount * rate).toFixed(2)}`,
      fee: `${fee.toFixed(2)} USDT`,
      net: `${Math.max(amount - fee, 0).toFixed(2)} USDT`,
    }
  }
  const feeRate = Number(policy.alipay.fee_rate || 0)
  const fee = amount * feeRate
  return {
    gross: `${amount.toFixed(2)} CNY`,
    cny: '',
    fee: `${fee.toFixed(2)} CNY`,
    net: `${(amount - fee).toFixed(2)} CNY`,
  }
})

watch(
  channelOptions,
  (options) => {
    if (options.length > 0 && !options.includes(form.channel)) form.channel = options[0] || ''
    if (options.length === 0) form.channel = ''
  },
  { immediate: true },
)

watch(
  () => form.channel,
  (channel) => {
    if (channel === 'alipay' && balanceCurrencies.value.includes('CNY')) form.currency = 'CNY'
    if (channel === 'usdt_trc20' && !['CNY', 'USDT', 'USD'].includes(form.currency)) {
      form.currency = balanceCurrencies.value.find((item) => ['CNY', 'USDT', 'USD'].includes(item)) || balanceCurrencies.value[0] || ''
    }
  },
  { immediate: true },
)

watch(
  balanceCurrencies,
  (values) => {
    if (values.length === 0) return
    if (!form.currency || !values.includes(form.currency)) form.currency = values[0] || ''
    if (form.channel === 'alipay' && values.includes('CNY')) form.currency = 'CNY'
    if (form.channel === 'usdt_trc20' && !['CNY', 'USDT', 'USD'].includes(form.currency)) {
      form.currency = values.find((item) => ['CNY', 'USDT', 'USD'].includes(item)) || values[0] || ''
    }
  },
  { immediate: true },
)

const onSubmit = async () => {
  if (amountError.value) return
  const ok = await confirm({
    title: t('resellerConsole.withdraws.confirmTitle'),
    message: t('resellerConsole.withdraws.confirmMessage', { amount: form.amount, currency: form.currency }),
    variant: 'default',
  })
  if (!ok) return
  alert.value = null
  try {
    await applyWithdraw({ ...form })
    form.amount = ''
    form.account = ''
    alert.value = { level: 'success', message: t('personalCenter.common.saveSuccess') }
  } catch (err) {
    // 透传后端细分错误（余额不足/币种不可用/账户冻结等），失败兜底通用文案。
    const message = err instanceof Error && err.message ? err.message : t('personalCenter.common.saveFailed')
    alert.value = { level: 'error', message }
  }
}

const withdrawStatusLabel = (status?: string) => {
  if (status === RESELLER_WITHDRAW_STATUS_PENDING) return t('personalCenter.reseller.withdrawStatus.pending')
  if (status === RESELLER_WITHDRAW_STATUS_REJECTED) return t('personalCenter.reseller.withdrawStatus.rejected')
  if (status === RESELLER_WITHDRAW_STATUS_PAID) return t('personalCenter.reseller.withdrawStatus.paid')
  return status || '-'
}

const withdrawTone = (status?: string): ResellerBadgeTone => {
  if (status === RESELLER_WITHDRAW_STATUS_PAID) return 'success'
  if (status === RESELLER_WITHDRAW_STATUS_PENDING) return 'warning'
  return 'neutral'
}

onMounted(() => {
  void Promise.all([loadDashboard(), loadBalances(), loadWithdraws({ page: 1 })])
})
</script>
