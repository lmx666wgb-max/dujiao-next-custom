<template>
  <div class="space-y-6">
    <div class="rounded-2xl border bg-card p-7 shadow-sm">
      <PanelHeading :title="t('personalCenter.affiliate.title')" :description="t('personalCenter.affiliate.subtitle')" :icon="Megaphone">
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.affiliate') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-5" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <div v-if="loading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-16 animate-pulse rounded-xl border bg-muted"></div>
      </div>

      <template v-else-if="dashboard?.opened">
        <Alert v-if="dashboard.status === 'disabled'" class="mb-5" :class="pageAlertToneClass('warning')">
          <AlertDescription>{{ t('personalCenter.affiliate.disabledNotice') }}</AlertDescription>
        </Alert>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <div class="rounded-xl border p-4 md:col-span-2">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.affiliateCode') }}</div>
            <div class="mt-2 flex flex-wrap items-center gap-2">
              <span class="rounded-lg border border-border bg-muted/30 px-2 py-1 font-mono text-sm text-foreground">{{ dashboard?.affiliate_code || '-' }}</span>
              <Button type="button" variant="outline" size="sm" @click="copyPromotionUrl">
                {{ t('personalCenter.affiliate.copyPromotionUrl') }}
              </Button>
            </div>
            <div class="mt-3 text-xs text-muted-foreground break-all">{{ promotionUrl }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.conversionRate') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ conversionRateText }}</div>
            <div class="mt-2 text-xs text-muted-foreground">
              {{ t('personalCenter.affiliate.conversionDetail', { clicks: dashboard?.click_count || 0, orders: dashboard?.valid_order_count || 0 }) }}
            </div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.pendingCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.pending_commission || '0.00' }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.availableCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.available_commission || '0.00' }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.withdrawnCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ dashboard?.withdrawn_commission || '0.00' }}</div>
          </div>
        </div>
      </template>

      <div v-else class="rounded-xl border border-dashed p-5">
        <p class="text-sm text-muted-foreground">{{ t('personalCenter.affiliate.notOpened') }}</p>
        <Button type="button" :disabled="opening" class="mt-4 font-bold" @click="openAffiliate">
          {{ opening ? t('personalCenter.affiliate.opening') : t('personalCenter.affiliate.openButton') }}
        </Button>
      </div>
    </div>

    <div v-if="dashboard?.opened" class="rounded-2xl border bg-card p-7 shadow-sm">
      <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawTitle') }}</h3>
      <p class="mt-1 text-sm text-muted-foreground">{{ t('personalCenter.affiliate.withdrawSubtitle') }}</p>
      <form class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-4" @submit.prevent="handleApplyWithdraw">
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAmountLabel') }}</Label>
          <Input
            v-model="withdrawForm.amount"
            type="text"
            inputmode="decimal"
            class="h-11"
            :placeholder="t('personalCenter.affiliate.withdrawAmountPlaceholder')"
          />
        </div>
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawChannelLabel') }}</Label>
          <Select v-if="channelOptions.length > 0" v-model="withdrawForm.channel">
            <SelectTrigger class="h-11 w-full"><SelectValue :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')" /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="channel in channelOptions" :key="channel" :value="channel">{{ channelLabel(channel) }}</SelectItem>
            </SelectContent>
          </Select>
          <Input
            v-else
            v-model="withdrawForm.channel"
            type="text"
            class="h-11"
            :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')"
          />
        </div>
        <div>
          <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAccountLabel') }}</Label>
          <Input
            v-model="withdrawForm.account"
            type="text"
            class="h-11"
            :placeholder="accountPlaceholder"
          />
        </div>
        <div class="flex items-end">
          <Button type="submit" :disabled="submittingWithdraw || dashboard?.status === 'disabled'" class="h-11 w-full px-5 font-bold">
            {{ submittingWithdraw ? t('personalCenter.affiliate.withdrawing') : t('personalCenter.affiliate.withdrawSubmit') }}
          </Button>
        </div>
      </form>
      <div v-if="policyHint" class="mt-3 rounded-xl border border-border bg-muted/30 px-4 py-3 text-xs text-muted-foreground">
        <div>{{ policyHint }}</div>
        <div class="mt-1">当前可提现：<span class="font-mono text-foreground">¥{{ availableAmount.toFixed(2) }}</span><span v-if="isUSDTChannel"> · 最多 {{ maxWithdrawable.toFixed(2) }} USDT</span></div>
        <div v-if="estimate" class="mt-2 grid grid-cols-2 gap-x-6 gap-y-1 sm:grid-cols-4">
          <div>提现金额：<span class="font-mono text-foreground">{{ estimate.gross }}</span></div>
          <div v-if="estimate.cny">折合人民币：<span class="font-mono text-foreground">{{ estimate.cny }}</span></div>
          <div>手续费：<span class="font-mono text-foreground">{{ estimate.fee }}</span></div>
          <div>实际到账：<span class="font-mono font-semibold text-primary">{{ estimate.net }}</span></div>
        </div>
      </div>
    </div>

    <div v-if="dashboard?.opened" class="rounded-2xl border bg-card p-7 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.commissionTitle') }}</h3>
        <Button type="button" variant="outline" size="sm" @click="loadCommissions(commissionsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="commissionsLoading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
      </div>
      <div v-else-if="commissions.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
        {{ t('personalCenter.affiliate.commissionEmpty') }}
      </div>
      <div v-else class="overflow-x-auto rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow class="bg-muted/50">
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.orderNo') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.amount') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.status') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.table.createdAt') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in commissions" :key="item.id">
              <TableCell class="px-4 tabular-nums text-xs text-foreground">-</TableCell>
              <TableCell class="px-4 tabular-nums text-xs text-foreground">{{ item.commission_amount }}</TableCell>
              <TableCell class="px-4">
                <Badge :variant="commissionStatusVariant(item.status)" size="sm">
                  {{ commissionStatusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <PaginationNav
        :current-page="commissionsPagination.page"
        :total-pages="commissionsPagination.total_page"
        :loading="commissionsLoading"
        :scroll-top="false"
        @change-page="loadCommissions"
      />
    </div>

    <div v-if="dashboard?.opened" class="rounded-2xl border bg-card p-7 shadow-sm">
      <div class="mb-4 flex items-center justify-between">
        <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawRecordTitle') }}</h3>
        <Button type="button" variant="outline" size="sm" @click="loadWithdraws(withdrawsPagination.page)">
          {{ t('orders.filters.refresh') }}
        </Button>
      </div>

      <div v-if="withdrawsLoading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
      </div>
      <div v-else-if="withdraws.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
        {{ t('personalCenter.affiliate.withdrawEmpty') }}
      </div>
      <div v-else class="overflow-x-auto rounded-xl border">
        <Table>
          <TableHeader>
            <TableRow class="bg-muted/50">
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.amount') }}</TableHead>
              <TableHead class="px-4">手续费</TableHead>
              <TableHead class="px-4">实际到账</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.channel') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.status') }}</TableHead>
              <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.createdAt') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in withdraws" :key="item.id">
              <TableCell class="px-4 tabular-nums text-xs text-foreground">{{ item.gross_amount || item.amount }} {{ item.gross_currency || 'CNY' }}</TableCell>
              <TableCell class="px-4 tabular-nums text-xs text-muted-foreground">
                {{ Number(item.fee_amount || 0) > 0 ? `${item.fee_amount} ${item.fee_currency || 'CNY'}` : '-' }}
              </TableCell>
              <TableCell class="px-4 tabular-nums text-xs font-semibold text-foreground">{{ item.net_amount || item.amount }} {{ item.net_currency || 'CNY' }}</TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">{{ channelLabel(item.channel) }}</TableCell>
              <TableCell class="px-4">
                <Badge :variant="withdrawStatusVariant(item.status)" size="sm">
                  {{ withdrawStatusLabel(item.status) }}
                </Badge>
              </TableCell>
              <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>

      <PaginationNav
        :current-page="withdrawsPagination.page"
        :total-pages="withdrawsPagination.total_page"
        :loading="withdrawsLoading"
        :scroll-top="false"
        @change-page="loadWithdraws"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Megaphone } from 'lucide-vue-next'
import PanelHeading from '../../components/shared/PanelHeading.vue'
import { affiliateAPI, type AffiliateCommissionData, type AffiliateDashboardData, type AffiliateWithdrawData } from '../../api'
import {
  AFFILIATE_COMMISSION_STATUS_AVAILABLE,
  AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM,
  AFFILIATE_COMMISSION_STATUS_REJECTED,
  AFFILIATE_COMMISSION_STATUS_WITHDRAWN,
  AFFILIATE_WITHDRAW_STATUS_PAID,
  AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW,
  AFFILIATE_WITHDRAW_STATUS_REJECTED,
} from '../../constants/affiliate'
import { useAppStore } from '../../stores/app'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '../../utils/alerts'
import type { BadgeTone } from '../../utils/status'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import PaginationNav from '../../components/PaginationNav.vue'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const opening = ref(false)
const submittingWithdraw = ref(false)
const commissionsLoading = ref(false)
const withdrawsLoading = ref(false)
const dashboard = ref<AffiliateDashboardData | null>(null)
const panelAlert = ref<PageAlert | null>(null)

const commissions = ref<AffiliateCommissionData[]>([])
const withdraws = ref<AffiliateWithdrawData[]>([])

const commissionsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawsPagination = reactive({
  page: 1,
  page_size: 20,
  total: 0,
  total_page: 1,
})

const withdrawForm = reactive({
  amount: '',
  channel: '',
  account: '',
})

const channelOptions = computed(() => {
  const policyChannels = dashboard.value?.withdrawal_policy?.channels
  if (Array.isArray(policyChannels) && policyChannels.length > 0) {
    return policyChannels.map((item) => String(item || '').trim()).filter(Boolean)
  }
  const channels = appStore.config?.affiliate?.withdraw_channels
  if (!Array.isArray(channels)) return []
  return channels.map((item: any) => String(item || '').trim()).filter(Boolean)
})

watch(
  channelOptions,
  (options) => {
    if (options.length > 0 && !options.includes(withdrawForm.channel)) {
      withdrawForm.channel = options[0] || ''
    }
  },
  { immediate: true },
)

const isUSDTChannel = computed(() => withdrawForm.channel === 'usdt_trc20')
const channelLabel = (channel?: string) => {
  if (channel === 'usdt_trc20') return 'USDT-TRC20'
  if (channel === 'alipay') return '支付宝'
  return channel || '-'
}
const selectedPolicy = computed(() => {
  const policy = dashboard.value?.withdrawal_policy
  if (!policy) return null
  return isUSDTChannel.value ? policy.usdt : policy.alipay
})
const minAmount = computed(() => Number(selectedPolicy.value?.min_amount || 0))
const availableAmount = computed(() => {
  const value = Number(dashboard.value?.available_commission || 0)
  return Number.isFinite(value) ? value : 0
})
const effectiveRate = computed(() => {
  const value = Number(dashboard.value?.withdrawal_policy?.usdt?.display_rate || 0)
  return Number.isFinite(value) && value > 0 ? value : 0
})
const maxWithdrawable = computed(() => {
  if (!isUSDTChannel.value) return availableAmount.value
  if (effectiveRate.value <= 0) return 0
  return Math.floor((availableAmount.value / effectiveRate.value) * 100) / 100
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
const estimate = computed(() => {
  const amount = Number(withdrawForm.amount)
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

const promotionUrl = computed(() => {
  if (!dashboard.value?.affiliate_code) return '-'
  const path = dashboard.value.promotion_path || `/?aff=${dashboard.value.affiliate_code}`
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  return `${origin}${path}`
})

const conversionRateText = computed(() => {
  const value = Number(dashboard.value?.conversion_rate || 0)
  if (!Number.isFinite(value)) return '0.00%'
  return `${value.toFixed(2)}%`
})

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const loadDashboard = async () => {
  try {
    const response = await affiliateAPI.dashboard()
    dashboard.value = response.data.data || null
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.loadFailed'),
    }
  }
}

const loadCommissions = async (page = 1) => {
  commissionsLoading.value = true
  try {
    const response = await affiliateAPI.commissions({
      page,
      page_size: commissionsPagination.page_size,
    })
    commissions.value = response.data.data || []
    Object.assign(commissionsPagination, response.data.pagination || commissionsPagination)
  } catch {
    commissions.value = []
  } finally {
    commissionsLoading.value = false
  }
}

const loadWithdraws = async (page = 1) => {
  withdrawsLoading.value = true
  try {
    const response = await affiliateAPI.withdraws({
      page,
      page_size: withdrawsPagination.page_size,
    })
    withdraws.value = response.data.data || []
    Object.assign(withdrawsPagination, response.data.pagination || withdrawsPagination)
  } catch {
    withdraws.value = []
  } finally {
    withdrawsLoading.value = false
  }
}

const reloadOpenedData = async () => {
  if (!dashboard.value?.opened) return
  await Promise.all([loadCommissions(1), loadWithdraws(1)])
}

const initialize = async () => {
  loading.value = true
  panelAlert.value = null
  await appStore.loadConfig()
  await loadDashboard()
  await reloadOpenedData()
  loading.value = false
}

const openAffiliate = async () => {
  opening.value = true
  panelAlert.value = null
  try {
    await affiliateAPI.open()
    await loadDashboard()
    await reloadOpenedData()
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.openSuccess'),
    }
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.openFailed'),
    }
  } finally {
    opening.value = false
  }
}

const handleApplyWithdraw = async () => {
  panelAlert.value = null
  if (!withdrawForm.amount.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAmountRequired'),
    }
    return
  }
  if (!withdrawForm.channel.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawChannelRequired'),
    }
    return
  }
  if (!Number.isFinite(Number(withdrawForm.amount)) || Number(withdrawForm.amount) <= 0) {
    panelAlert.value = { level: 'warning', message: '请输入有效的提现金额' }
    return
  }
  if (minAmount.value > 0 && Number(withdrawForm.amount) < minAmount.value) {
    panelAlert.value = { level: 'warning', message: `最低提现金额为 ${minAmount.value} ${isUSDTChannel.value ? 'USDT' : 'CNY'}` }
    return
  }
  if (Number(withdrawForm.amount) > maxWithdrawable.value) {
    panelAlert.value = {
      level: 'warning',
      message: `可提现上限为 ${maxWithdrawable.value.toFixed(2)} ${isUSDTChannel.value ? 'USDT' : 'CNY'}`,
    }
    return
  }
  if (!withdrawForm.account.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawAccountRequired'),
    }
    return
  }
  if (isUSDTChannel.value && !/^T[1-9A-HJ-NP-Za-km-z]{33}$/.test(withdrawForm.account.trim())) {
    panelAlert.value = { level: 'warning', message: '请输入有效的 TRC20 地址（T 开头 34 位）' }
    return
  }

  submittingWithdraw.value = true
  try {
    await affiliateAPI.applyWithdraw({
      amount: withdrawForm.amount.trim(),
      channel: withdrawForm.channel.trim(),
      account: withdrawForm.account.trim(),
    })
    withdrawForm.amount = ''
    withdrawForm.account = ''
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.withdrawSuccess'),
    }
    await Promise.all([loadDashboard(), loadWithdraws(1)])
  } catch (err: any) {
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.withdrawFailed'),
    }
  } finally {
    submittingWithdraw.value = false
  }
}

const copyPromotionUrl = async () => {
  if (!dashboard.value?.affiliate_code || !promotionUrl.value || promotionUrl.value === '-') return
  try {
    await navigator.clipboard.writeText(promotionUrl.value)
    panelAlert.value = {
      level: 'success',
      message: t('personalCenter.affiliate.copySuccess'),
    }
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.affiliate.errors.copyFailed'),
    }
  }
}

const commissionStatusLabel = (status?: string) => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return t('personalCenter.affiliate.commissionStatus.pendingConfirm')
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return t('personalCenter.affiliate.commissionStatus.available')
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return t('personalCenter.affiliate.commissionStatus.rejected')
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return t('personalCenter.affiliate.commissionStatus.withdrawn')
  return status || '-'
}

const commissionStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM) return 'warning'
  if (status === AFFILIATE_COMMISSION_STATUS_AVAILABLE) return 'success'
  if (status === AFFILIATE_COMMISSION_STATUS_WITHDRAWN) return 'info'
  return 'neutral'
}

const withdrawStatusLabel = (status?: string) => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return t('personalCenter.affiliate.withdrawStatus.pendingReview')
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return t('personalCenter.affiliate.withdrawStatus.rejected')
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return t('personalCenter.affiliate.withdrawStatus.paid')
  return status || '-'
}

const withdrawStatusVariant = (status?: string): BadgeTone => {
  if (status === AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW) return 'warning'
  if (status === AFFILIATE_WITHDRAW_STATUS_PAID) return 'success'
  return 'neutral'
}

onMounted(() => {
  initialize()
})
</script>
