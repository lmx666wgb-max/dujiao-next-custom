<template>
  <div class="prism-stack">
    <div class="rounded-2xl border bg-card p-7 shadow-sm">
      <PanelHeading :title="t('personalCenter.affiliate.title')" :description="t('personalCenter.affiliate.subtitle')" :icon="Megaphone">
        <template #actions>
          <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.affiliate') }}</Badge>
        </template>
      </PanelHeading>

      <Alert v-if="panelAlert" class="mb-3 md:mb-4" :variant="pageAlertVariant(panelAlert.level)" :class="pageAlertToneClass(panelAlert.level)">
        <AlertDescription>{{ panelAlert.message }}</AlertDescription>
      </Alert>

      <div v-if="loading" class="space-y-3">
        <div v-for="idx in 3" :key="idx" class="h-16 animate-pulse rounded-xl border bg-muted"></div>
      </div>

      <div v-else-if="isPaused" class="rounded-xl border border-dashed p-6 text-center">
        <PauseCircle class="mx-auto h-8 w-8 text-muted-foreground" />
        <h3 class="mt-3 text-base font-bold text-foreground">{{ t('personalCenter.affiliate.pausedTitle') }}</h3>
        <p class="mx-auto mt-2 max-w-xl text-sm text-muted-foreground">{{ t('personalCenter.affiliate.pausedNotice') }}</p>
      </div>

      <template v-else-if="dashboard?.opened">
        <Alert v-if="dashboard.status === 'disabled'" class="mb-3 md:mb-4" :class="pageAlertToneClass('warning')">
          <AlertDescription>{{ t('personalCenter.affiliate.disabledNotice') }}</AlertDescription>
        </Alert>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.pendingCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ formatAmount(dashboard.pending_commission) }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.availableCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ formatAmount(dashboard.available_commission) }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.withdrawnCommission') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ formatAmount(dashboard.withdrawn_commission) }}</div>
          </div>
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.conversionRate') }}</div>
            <div class="mt-2 text-lg font-bold text-foreground">{{ conversionRateText }}</div>
            <div class="mt-2 text-xs text-muted-foreground">
              {{ t('personalCenter.affiliate.conversionDetail', { clicks: dashboard.click_count || 0, orders: dashboard.valid_order_count || 0 }) }}
            </div>
          </div>
        </div>
        <p v-if="formatUpdatedAt" class="mt-2 text-right text-xs text-muted-foreground">
          {{ t('personalCenter.affiliate.updatedAt', { time: formatUpdatedAt }) }}
        </p>
      </template>

      <div v-else class="rounded-xl border border-dashed p-5">
        <p class="text-sm text-muted-foreground">{{ t('personalCenter.affiliate.notOpened') }}</p>
        <Button type="button" :disabled="opening" class="mt-4 font-bold" @click="openAffiliate">
          {{ opening ? t('personalCenter.affiliate.opening') : t('personalCenter.affiliate.openButton') }}
        </Button>
      </div>
    </div>

    <template v-if="!isPaused && dashboard?.opened">
      <div class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.promotionToolsTitle') }}</h3>
            <p class="mt-1 text-sm text-muted-foreground">{{ t('personalCenter.affiliate.promotionToolsSubtitle') }}</p>
          </div>
          <Button type="button" variant="outline" size="sm" :disabled="qrLoading" @click="openQrCode">
            <QrCode class="mr-1 h-4 w-4" />
            {{ qrLoading ? t('personalCenter.affiliate.qrLoading') : t('personalCenter.affiliate.showQrCode') }}
          </Button>
        </div>

        <div class="mt-5 grid grid-cols-1 gap-4 xl:grid-cols-[minmax(0,1fr)_auto]">
          <div class="rounded-xl border p-4">
            <div class="text-xs text-muted-foreground">{{ t('personalCenter.affiliate.affiliateCode') }}</div>
            <div class="mt-2 flex flex-wrap items-center gap-2">
              <span class="rounded-lg border border-border bg-muted/30 px-2 py-1 font-mono text-sm text-foreground">{{ dashboard.affiliate_code || '-' }}</span>
              <Button type="button" variant="outline" size="sm" @click="copyAffiliateCode">
                <Copy class="mr-1 h-3.5 w-3.5" />
                {{ t('personalCenter.affiliate.copyAffiliateCode') }}
              </Button>
            </div>
            <div class="mt-4 text-xs text-muted-foreground">{{ t('personalCenter.affiliate.promotionUrl') }}</div>
            <div class="mt-1 break-all text-xs text-foreground">{{ promotionUrl }}</div>
          </div>

          <div class="flex flex-wrap items-start gap-2 xl:max-w-[18rem] xl:justify-end">
            <Button type="button" variant="outline" size="sm" @click="copyPromotionUrl">
              <Link2 class="mr-1 h-3.5 w-3.5" />
              {{ t('personalCenter.affiliate.copyPromotionUrl') }}
            </Button>
            <Button type="button" variant="outline" size="sm" @click="copyPromotionText">
              <Copy class="mr-1 h-3.5 w-3.5" />
              {{ t('personalCenter.affiliate.copyPromotionText') }}
            </Button>
          </div>
        </div>
      </div>

      <div v-if="!isProfileDisabled" class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawTitle') }}</h3>
            <p class="mt-1 text-sm text-muted-foreground">{{ t('personalCenter.affiliate.withdrawSubtitle') }}</p>
          </div>
          <div class="flex flex-wrap items-center gap-2 text-xs">
            <span class="rounded-full bg-muted px-2.5 py-1 text-muted-foreground">
              {{ t('personalCenter.affiliate.withdrawAvailable') }} <strong class="text-foreground">{{ formatAmount(dashboard.available_commission) }}</strong>
            </span>
            <span class="rounded-full bg-muted px-2.5 py-1 text-muted-foreground">
              {{ t('personalCenter.affiliate.withdrawPending') }} <strong class="text-foreground">{{ formatAmount(dashboard.pending_commission) }}</strong>
            </span>
            <span class="rounded-full bg-muted px-2.5 py-1 text-muted-foreground">
              {{ t('personalCenter.affiliate.withdrawMin') }} <strong class="text-foreground">{{ formatAmount(minWithdrawAmount) }}</strong>
            </span>
          </div>
        </div>

        <p class="mt-4 rounded-lg border border-border bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
          {{ t('personalCenter.affiliate.withdrawPolicyNotice') }}
        </p>

        <div
          v-if="isWithdrawRestricted"
          class="mt-5 rounded-xl border border-dashed border-destructive/40 bg-destructive/5 px-4 py-4 text-sm text-destructive"
        >
          {{ t('personalCenter.affiliate.withdrawRestricted') }}
        </div>

        <form v-else class="mt-5 grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-[1.1fr_1fr_1.2fr_auto]" @submit.prevent="handleApplyWithdraw">
          <div>
            <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAmountLabel') }}</Label>
            <div class="flex gap-2">
              <Input
                v-model="withdrawForm.amount"
                type="text"
                inputmode="numeric"
                class="h-11"
                :class="withdrawAmountError ? 'border-destructive ring-1 ring-destructive' : ''"
                :placeholder="t('personalCenter.affiliate.withdrawAmountPlaceholder')"
                @blur="withdrawTouched = true"
              />
              <Button type="button" variant="outline" class="h-11 shrink-0" :disabled="maxWithdrawable <= 0" @click="fillAllWithdraw">
                {{ t('personalCenter.affiliate.withdrawAll') }}
              </Button>
            </div>
            <p v-if="withdrawAmountError" class="mt-1 text-xs text-destructive">{{ withdrawAmountError }}</p>
            <p v-else class="mt-1 text-xs text-muted-foreground">
              {{ t('personalCenter.affiliate.withdrawAmountHint', { min: formatAmount(minWithdrawAmount), max: formatAmount(maxWithdrawable) }) }}
            </p>
          </div>
          <div>
            <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawChannelLabel') }}</Label>
            <Select v-if="withdrawChannels.length > 0" v-model="withdrawForm.channel">
              <SelectTrigger class="h-11 w-full"><SelectValue :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="channel in withdrawChannels" :key="channel" :value="channel">{{ channelLabel(channel) }}</SelectItem>
              </SelectContent>
            </Select>
            <Input v-else v-model="withdrawForm.channel" type="text" class="h-11" :placeholder="t('personalCenter.affiliate.withdrawChannelPlaceholder')" />
          </div>
          <div>
            <Label class="mb-2 block">{{ t('personalCenter.affiliate.withdrawAccountLabel') }}</Label>
            <Input v-model="withdrawForm.account" type="text" class="h-11" :placeholder="accountPlaceholder" />
          </div>
          <div class="flex items-end">
            <Button type="submit" :disabled="submittingWithdraw" class="h-11 w-full px-5 font-bold">
              {{ submittingWithdraw ? t('personalCenter.affiliate.withdrawing') : t('personalCenter.affiliate.withdrawSubmit') }}
            </Button>
          </div>
        </form>
        <div v-if="policyHint" class="mt-3 rounded-xl border border-border bg-muted/30 px-4 py-3 text-xs text-muted-foreground">
          <div>{{ policyHint }}</div>
          <div class="mt-1">当前可提现：<span class="font-mono text-foreground">¥{{ availableAmount.toFixed(2) }}</span><span v-if="isUSDTChannel"> · 最多 {{ maxWithdrawable.toFixed(2) }} USDT</span></div>
          <div v-if="withdrawEstimate" class="mt-2 grid grid-cols-2 gap-x-6 gap-y-1 sm:grid-cols-4">
            <div>提现金额：<span class="font-mono text-foreground">{{ withdrawEstimate.gross }}</span></div>
            <div v-if="withdrawEstimate.cny">折合人民币：<span class="font-mono text-foreground">{{ withdrawEstimate.cny }}</span></div>
            <div>手续费：<span class="font-mono text-foreground">{{ withdrawEstimate.fee }}</span></div>
            <div>实际到账：<span class="font-mono font-semibold text-primary">{{ withdrawEstimate.net }}</span></div>
          </div>
        </div>
      </div>

      <div class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.commissionTitle') }}</h3>
          <div class="flex flex-wrap items-center gap-2">
            <Select :key="`commission-${locale}`" v-model="commissionStatus" @update:modelValue="handleCommissionStatusChange">
              <SelectTrigger class="h-9 w-[9.5rem]"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__all__">{{ t('personalCenter.affiliate.commissionFilterAll') }}</SelectItem>
                <SelectItem :value="AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM">{{ t('personalCenter.affiliate.commissionStatus.pendingConfirm') }}</SelectItem>
                <SelectItem :value="AFFILIATE_COMMISSION_STATUS_AVAILABLE">{{ t('personalCenter.affiliate.commissionStatus.available') }}</SelectItem>
                <SelectItem :value="AFFILIATE_COMMISSION_STATUS_WITHDRAWN">{{ t('personalCenter.affiliate.commissionStatus.withdrawn') }}</SelectItem>
                <SelectItem :value="AFFILIATE_COMMISSION_STATUS_REJECTED">{{ t('personalCenter.affiliate.commissionStatus.rejected') }}</SelectItem>
              </SelectContent>
            </Select>
            <Button type="button" variant="outline" size="sm" @click="loadCommissions(commissionsPagination.page)">
              <RefreshCw class="mr-1 h-3.5 w-3.5" />
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>

        <div v-if="commissionsLoading" class="space-y-3">
          <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
        </div>
        <div v-else-if="commissionsError" class="rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-5 text-sm text-destructive">
          <p>{{ commissionsError }}</p>
          <Button type="button" variant="outline" size="sm" class="mt-3" @click="loadCommissions(1)">{{ t('personalCenter.affiliate.retry') }}</Button>
        </div>
        <div v-else-if="commissions.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
          {{ commissionStatus === '__all__' ? t('personalCenter.affiliate.commissionEmpty') : t('personalCenter.affiliate.commissionEmptyFiltered') }}
        </div>

        <template v-else>
          <div class="hidden overflow-x-auto rounded-xl border lg:block">
            <Table>
              <TableHeader>
                <TableRow class="bg-muted/50">
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.table.orderNo') }}</TableHead>
                  <TableHead class="px-4 text-right">{{ t('personalCenter.affiliate.table.baseAmount') }}</TableHead>
                  <TableHead class="px-4 text-right">{{ t('personalCenter.affiliate.table.rate') }}</TableHead>
                  <TableHead class="px-4 text-right">{{ t('personalCenter.affiliate.table.amount') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.table.status') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.table.availableAt') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.table.createdAt') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="item in commissions" :key="item.id">
                  <TableCell class="px-4 font-mono text-xs text-foreground">{{ item.order_no || '-' }}</TableCell>
                  <TableCell class="px-4 text-right tabular-nums text-xs text-foreground">{{ formatAmount(item.base_amount) }}</TableCell>
                  <TableCell class="px-4 text-right tabular-nums text-xs text-foreground">{{ formatRate(item.rate_percent) }}</TableCell>
                  <TableCell class="px-4 text-right tabular-nums text-xs font-bold text-foreground">{{ formatAmount(item.commission_amount) }}</TableCell>
                  <TableCell class="px-4">
                    <Badge :variant="commissionStatusVariant(item.status)" size="sm">{{ commissionStatusLabel(item.status) }}</Badge>
                    <span v-if="item.invalid_reason" class="mt-1 block max-w-[14rem] break-all text-xs text-destructive">{{ invalidReasonLabel(item.invalid_reason) }}</span>
                  </TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.available_at || item.confirm_at) }}</TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <div class="space-y-3 lg:hidden">
            <div v-for="item in commissions" :key="item.id" class="rounded-xl border p-4">
              <div class="flex flex-wrap items-start justify-between gap-2">
                <div class="min-w-0">
                  <div class="break-all font-mono text-xs text-foreground">{{ item.order_no || '-' }}</div>
                  <div class="mt-1 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</div>
                </div>
                <div class="text-right">
                  <div class="tabular-nums text-base font-bold text-foreground">{{ formatAmount(item.commission_amount) }}</div>
                  <Badge :variant="commissionStatusVariant(item.status)" size="sm" class="mt-1">{{ commissionStatusLabel(item.status) }}</Badge>
                </div>
              </div>
              <div class="mt-3 grid grid-cols-2 gap-2 text-xs">
                <div>
                  <span class="text-muted-foreground">{{ t('personalCenter.affiliate.table.baseAmount') }}</span>
                  <span class="ml-1 tabular-nums text-foreground">{{ formatAmount(item.base_amount) }}</span>
                </div>
                <div>
                  <span class="text-muted-foreground">{{ t('personalCenter.affiliate.table.rate') }}</span>
                  <span class="ml-1 tabular-nums text-foreground">{{ formatRate(item.rate_percent) }}</span>
                </div>
              </div>
              <p v-if="item.invalid_reason" class="mt-2 break-all text-xs text-destructive">{{ invalidReasonLabel(item.invalid_reason) }}</p>
            </div>
          </div>

          <PaginationNav
            :current-page="commissionsPagination.page"
            :total-pages="commissionsPagination.total_page"
            :loading="commissionsLoading"
            :scroll-top="false"
            @change-page="loadCommissions"
          />
        </template>
      </div>

      <div class="rounded-2xl border bg-card p-7 shadow-sm">
        <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
          <h3 class="text-lg font-bold text-foreground">{{ t('personalCenter.affiliate.withdrawRecordTitle') }}</h3>
          <div class="flex flex-wrap items-center gap-2">
            <Select :key="`withdraw-${locale}`" v-model="withdrawStatus" @update:modelValue="handleWithdrawStatusChange">
              <SelectTrigger class="h-9 w-[9.5rem]"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__all__">{{ t('personalCenter.affiliate.withdrawFilterAll') }}</SelectItem>
                <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW">{{ t('personalCenter.affiliate.withdrawStatus.pendingReview') }}</SelectItem>
                <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_REJECTED">{{ t('personalCenter.affiliate.withdrawStatus.rejected') }}</SelectItem>
                <SelectItem :value="AFFILIATE_WITHDRAW_STATUS_PAID">{{ t('personalCenter.affiliate.withdrawStatus.paid') }}</SelectItem>
              </SelectContent>
            </Select>
            <Button type="button" variant="outline" size="sm" @click="loadWithdraws(withdrawsPagination.page)">
              <RefreshCw class="mr-1 h-3.5 w-3.5" />
              {{ t('orders.filters.refresh') }}
            </Button>
          </div>
        </div>

        <div v-if="withdrawsLoading" class="space-y-3">
          <div v-for="idx in 3" :key="idx" class="h-14 animate-pulse rounded-xl border bg-muted"></div>
        </div>
        <div v-else-if="withdrawsError" class="rounded-xl border border-destructive/30 bg-destructive/5 px-4 py-5 text-sm text-destructive">
          <p>{{ withdrawsError }}</p>
          <Button type="button" variant="outline" size="sm" class="mt-3" @click="loadWithdraws(1)">{{ t('personalCenter.affiliate.retry') }}</Button>
        </div>
        <div v-else-if="withdraws.length === 0" class="rounded-xl border border-dashed px-4 py-6 text-sm text-muted-foreground">
          {{ withdrawStatus === '__all__' ? t('personalCenter.affiliate.withdrawEmpty') : t('personalCenter.affiliate.withdrawEmptyFiltered') }}
        </div>

        <template v-else>
          <div class="hidden overflow-x-auto rounded-xl border lg:block">
            <Table>
              <TableHeader>
                <TableRow class="bg-muted/50">
                  <TableHead class="px-4 text-right">{{ t('personalCenter.affiliate.withdrawTable.amount') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.channel') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.account') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.status') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.rejectReason') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.processedAt') }}</TableHead>
                  <TableHead class="px-4">{{ t('personalCenter.affiliate.withdrawTable.createdAt') }}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="item in withdraws" :key="item.id">
                  <TableCell class="px-4 text-right tabular-nums text-xs font-bold text-foreground">{{ formatAmount(item.amount) }}</TableCell>
                  <TableCell class="px-4 text-xs text-foreground">{{ item.channel }}</TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground">{{ item.account }}</TableCell>
                  <TableCell class="px-4">
                    <Badge :variant="withdrawStatusVariant(item.status)" size="sm">{{ withdrawStatusLabel(item.status) }}</Badge>
                  </TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground break-all">{{ item.reject_reason || '-' }}</TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.processed_at) }}</TableCell>
                  <TableCell class="px-4 text-xs text-muted-foreground">{{ formatDate(item.created_at) }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>

          <div class="space-y-3 lg:hidden">
            <div v-for="item in withdraws" :key="item.id" class="rounded-xl border p-4">
              <div class="flex flex-wrap items-start justify-between gap-2">
                <div>
                  <div class="tabular-nums text-base font-bold text-foreground">{{ formatAmount(item.amount) }}</div>
                  <div class="mt-1 text-xs text-muted-foreground">{{ item.channel }} · {{ item.account }}</div>
                </div>
                <Badge :variant="withdrawStatusVariant(item.status)" size="sm">{{ withdrawStatusLabel(item.status) }}</Badge>
              </div>
              <p v-if="item.reject_reason" class="mt-3 break-all text-xs text-destructive">
                {{ t('personalCenter.affiliate.withdrawTable.rejectReason') }}：{{ item.reject_reason }}
              </p>
              <div class="mt-3 flex flex-wrap justify-between gap-2 text-xs text-muted-foreground">
                <span>{{ t('personalCenter.affiliate.withdrawTable.processedAt') }}：{{ formatDate(item.processed_at) }}</span>
                <span>{{ t('personalCenter.affiliate.withdrawTable.createdAt') }}：{{ formatDate(item.created_at) }}</span>
              </div>
            </div>
          </div>

          <PaginationNav
            :current-page="withdrawsPagination.page"
            :total-pages="withdrawsPagination.total_page"
            :loading="withdrawsLoading"
            :scroll-top="false"
            @change-page="loadWithdraws"
          />
        </template>
      </div>
    </template>

    <div v-if="qrDialogOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4" @click.self="qrDialogOpen = false">
      <div class="w-full max-w-sm rounded-2xl border bg-card p-5 shadow-xl">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h3 class="text-base font-bold text-foreground">{{ t('personalCenter.affiliate.qrCodeTitle') }}</h3>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('personalCenter.affiliate.qrCodeHint') }}</p>
          </div>
          <Button type="button" variant="ghost" size="sm" @click="qrDialogOpen = false">×</Button>
        </div>
        <div class="mt-4 flex justify-center rounded-xl border bg-white p-4">
          <img v-if="qrDataUrl" :src="qrDataUrl" :alt="t('personalCenter.affiliate.qrCodeTitle')" class="h-56 w-56" />
        </div>
        <div class="mt-4 break-all rounded-lg bg-muted px-3 py-2 text-xs text-muted-foreground">{{ promotionUrl }}</div>
        <Button type="button" class="mt-4 w-full" @click="qrDialogOpen = false">{{ t('personalCenter.affiliate.close') }}</Button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { Copy, Link2, Megaphone, PauseCircle, QrCode, RefreshCw } from 'lucide-vue-next'
import PanelHeading from '../components/shared/PanelHeading.vue'
import { affiliateAPI, type AffiliateCommissionData, type AffiliateDashboardData, type AffiliateWithdrawData } from '@/api'
import {
  AFFILIATE_COMMISSION_STATUS_AVAILABLE,
  AFFILIATE_COMMISSION_STATUS_PENDING_CONFIRM,
  AFFILIATE_COMMISSION_STATUS_REJECTED,
  AFFILIATE_COMMISSION_STATUS_WITHDRAWN,
  AFFILIATE_WITHDRAW_STATUS_PAID,
  AFFILIATE_WITHDRAW_STATUS_PENDING_REVIEW,
  AFFILIATE_WITHDRAW_STATUS_REJECTED,
} from '@/constants/affiliate'
import { useAppStore } from '@/stores/app'
import { useUserAuthStore } from '@/stores/userAuth'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '@/utils/alerts'
import type { BadgeTone } from '@/utils/status'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Label } from '@/components/ui/label'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import PaginationNav from '../components/PaginationNav.vue'

const { t, locale } = useI18n()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()

const AFFILIATE_CACHE_VERSION = 'v2'
const AFFILIATE_CACHE_TTL = 5 * 60 * 1000
const cacheUpdatedAt = ref<Date | null>(null)

const dashboardCacheKey = computed(() => {
  const userID = Number(userAuthStore.user?.id || 0)
  return userID > 0 ? `affiliate_dashboard:${AFFILIATE_CACHE_VERSION}:${userID}` : ''
})

const loading = ref(true)
const opening = ref(false)
const submittingWithdraw = ref(false)
const commissionsLoading = ref(false)
const withdrawsLoading = ref(false)
const dashboard = ref<AffiliateDashboardData | null>(null)
const panelAlert = ref<PageAlert | null>(null)
const commissionsError = ref('')
const withdrawsError = ref('')
const withdrawTouched = ref(false)
const commissionStatus = ref('__all__')
const withdrawStatus = ref('__all__')
const qrDialogOpen = ref(false)
const qrDataUrl = ref('')
const qrLoading = ref(false)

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

const isPaused = computed(() => dashboard.value?.enabled === false)
const isProfileDisabled = computed(() => dashboard.value?.status === 'disabled')
const isWithdrawRestricted = computed(() => dashboard.value?.withdraw_disabled === true)

const appConfigChannels = computed(() => {
  const channels = appStore.config?.affiliate?.withdraw_channels
  if (!Array.isArray(channels)) return []
  return channels.map((item: any) => String(item || '').trim()).filter(Boolean)
})

const withdrawChannels = computed(() => {
  const fromPolicy = dashboard.value?.withdrawal_policy?.channels
  const fromDashboard = dashboard.value?.withdraw_channels
  const source =
    Array.isArray(fromPolicy) && fromPolicy.length > 0
      ? fromPolicy
      : Array.isArray(fromDashboard) && fromDashboard.length > 0
        ? fromDashboard
        : appConfigChannels.value
  return Array.from(new Set(source.map((item) => String(item || '').trim()).filter(Boolean)))
})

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
const minWithdrawAmount = computed(() => {
  const fromPolicy = Number(selectedPolicy.value?.min_amount ?? NaN)
  if (Number.isFinite(fromPolicy)) return Math.ceil(fromPolicy)
  const raw = dashboard.value?.min_withdraw_amount ?? appStore.config?.affiliate?.min_withdraw_amount ?? 0
  const value = Number(raw)
  return Number.isFinite(value) ? Math.ceil(value) : 0
})

const availableAmount = computed(() => {
  const value = Number(dashboard.value?.available_commission || 0)
  return Number.isFinite(value) ? value : 0
})

const effectiveRate = computed(() => {
  const value = Number(dashboard.value?.withdrawal_policy?.usdt?.display_rate || 0)
  return Number.isFinite(value) && value > 0 ? value : 0
})

const maxWithdrawable = computed(() => {
  if (!isUSDTChannel.value) return Math.floor(availableAmount.value)
  if (effectiveRate.value <= 0) return 0
  return Math.floor(availableAmount.value / effectiveRate.value)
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

const withdrawEstimate = computed(() => {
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

const promotionText = computed(() => {
  const siteName = String(appStore.config?.brand?.site_name || '').trim() || t('common.thisSite')
  return t('personalCenter.affiliate.promotionTextTemplate', { site: siteName, url: promotionUrl.value })
})

const conversionRateText = computed(() => {
  const value = Number(dashboard.value?.conversion_rate || 0)
  if (!Number.isFinite(value)) return '0.00%'
  return `${value.toFixed(2)}%`
})

const withdrawAmountError = computed(() => {
  if (!withdrawTouched.value || !withdrawForm.amount.trim()) return ''
  const raw = withdrawForm.amount.trim()
  if (!/^\d+$/.test(raw)) return t('personalCenter.affiliate.errors.withdrawAmountInteger')
  const value = Number(raw)
  if (!Number.isFinite(value) || value <= 0 || !Number.isInteger(value)) return t('personalCenter.affiliate.errors.withdrawAmountInteger')
  if (minWithdrawAmount.value > 0 && value < minWithdrawAmount.value) {
    return t('personalCenter.affiliate.errors.withdrawAmountTooLow', { min: formatAmount(minWithdrawAmount.value) })
  }
  if (value > maxWithdrawable.value) {
    return `可提现上限为 ${formatAmount(maxWithdrawable.value)} ${isUSDTChannel.value ? 'USDT' : 'CNY'}`
  }
  return ''
})

watch(
  withdrawChannels,
  (channels) => {
    if (channels.length > 0 && !channels.includes(withdrawForm.channel)) {
      withdrawForm.channel = channels[0] || ''
    }
  },
  { immediate: true },
)

watch(isUSDTChannel, () => {
  withdrawTouched.value = false
  withdrawForm.account = ''
})

const formatAmount = (raw?: string | number) => {
  const value = Number(raw ?? 0)
  if (!Number.isFinite(value)) return String(raw ?? '0.00')
  return value.toFixed(2)
}

const formatRate = (raw?: string | number) => {
  const value = Number(raw ?? 0)
  if (!Number.isFinite(value)) return `${raw ?? '0'}%`
  return `${Number.isInteger(value) ? value : value.toFixed(2)}%`
}

const formatDate = (raw?: string) => {
  if (!raw) return '-'
  const date = new Date(raw)
  if (Number.isNaN(date.getTime())) return raw
  return date.toLocaleString()
}

const commissionStatusValue = () => (commissionStatus.value === '__all__' ? '' : commissionStatus.value)
const withdrawStatusValue = () => (withdrawStatus.value === '__all__' ? '' : withdrawStatus.value)

const readCachedDashboard = (): AffiliateDashboardData | null => {
  const key = dashboardCacheKey.value
  if (!key || typeof window === 'undefined') return null
  try {
    const raw = window.localStorage.getItem(key)
    if (!raw) return null
    const parsed = JSON.parse(raw) as { saved_at?: number; data?: AffiliateDashboardData }
    if (!parsed?.data || !parsed.saved_at || Date.now() - parsed.saved_at > AFFILIATE_CACHE_TTL) {
      window.localStorage.removeItem(key)
      return null
    }
    cacheUpdatedAt.value = new Date(parsed.saved_at)
    return parsed.data
  } catch {
    window.localStorage.removeItem(key)
    return null
  }
}

const writeCachedDashboard = (data: AffiliateDashboardData) => {
  const key = dashboardCacheKey.value
  if (!key || typeof window === 'undefined') return
  try {
    window.localStorage.setItem(key, JSON.stringify({ saved_at: Date.now(), data }))
  } catch {
    // localStorage 配额不足时不影响页面使用。
  }
}

const formatUpdatedAt = computed(() => {
  if (!cacheUpdatedAt.value) return ''
  const localeTag = locale.value === 'en-US' ? 'en-US' : locale.value === 'zh-TW' ? 'zh-TW' : 'zh-CN'
  return cacheUpdatedAt.value.toLocaleTimeString(localeTag, { hour: '2-digit', minute: '2-digit' })
})

const loadDashboard = async () => {
  try {
    const response = await affiliateAPI.dashboard()
    dashboard.value = response.data.data || null
    if (dashboard.value) {
      cacheUpdatedAt.value = new Date()
      writeCachedDashboard(dashboard.value)
    }
    return true
  } catch (err: any) {
    if (!dashboard.value) {
      dashboard.value = null
    }
    panelAlert.value = {
      level: 'error',
      message: err?.message || t('personalCenter.affiliate.errors.loadFailed'),
    }
    return false
  }
}

const loadCommissions = async (page = 1) => {
  commissionsLoading.value = true
  commissionsError.value = ''
  try {
    const response = await affiliateAPI.commissions({
      page,
      page_size: commissionsPagination.page_size,
      status: commissionStatusValue() || undefined,
    })
    commissions.value = response.data.data || []
    Object.assign(commissionsPagination, response.data.pagination || commissionsPagination)
  } catch (err: any) {
    commissions.value = []
    commissionsPagination.total = 0
    commissionsPagination.total_page = 1
    commissionsError.value = err?.message || t('personalCenter.affiliate.errors.commissionLoadFailed')
  } finally {
    commissionsLoading.value = false
  }
}

const loadWithdraws = async (page = 1) => {
  withdrawsLoading.value = true
  withdrawsError.value = ''
  try {
    const response = await affiliateAPI.withdraws({
      page,
      page_size: withdrawsPagination.page_size,
      status: withdrawStatusValue() || undefined,
    })
    withdraws.value = response.data.data || []
    Object.assign(withdrawsPagination, response.data.pagination || withdrawsPagination)
  } catch (err: any) {
    withdraws.value = []
    withdrawsPagination.total = 0
    withdrawsPagination.total_page = 1
    withdrawsError.value = err?.message || t('personalCenter.affiliate.errors.withdrawLoadFailed')
  } finally {
    withdrawsLoading.value = false
  }
}

const handleCommissionStatusChange = () => {
  commissionsPagination.page = 1
  loadCommissions(1)
}

const handleWithdrawStatusChange = () => {
  withdrawsPagination.page = 1
  loadWithdraws(1)
}

const reloadOpenedData = async () => {
  if (!dashboard.value?.opened || isPaused.value) return
  await Promise.all([loadCommissions(1), loadWithdraws(1)])
}

const initialize = async () => {
  const cached = readCachedDashboard()
  if (cached) {
    dashboard.value = cached
    loading.value = false
  } else {
    loading.value = true
  }
  panelAlert.value = null
  const configPromise = appStore.loadConfig()
  const dashboardPromise = loadDashboard()
  const listPromise = Promise.allSettled([loadCommissions(1), loadWithdraws(1)])
  await Promise.allSettled([configPromise, dashboardPromise])
  loading.value = false
  await listPromise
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

const fillAllWithdraw = () => {
  withdrawTouched.value = true
  withdrawForm.amount = String(Math.floor(maxWithdrawable.value))
}

const handleApplyWithdraw = async () => {
  panelAlert.value = null
  withdrawTouched.value = true
  if (withdrawAmountError.value) {
    panelAlert.value = { level: 'warning', message: withdrawAmountError.value }
    return
  }
  if (!withdrawForm.channel.trim()) {
    panelAlert.value = {
      level: 'warning',
      message: t('personalCenter.affiliate.errors.withdrawChannelRequired'),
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

  submittingWithdraw.value = true
  try {
    await affiliateAPI.applyWithdraw({
      amount: withdrawForm.amount.trim(),
      channel: withdrawForm.channel.trim(),
      account: withdrawForm.account.trim(),
    })
    withdrawForm.amount = ''
    withdrawTouched.value = false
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

const copyText = async (text: string, successMessage: string) => {
  if (!text || text === '-') return
  try {
    await navigator.clipboard.writeText(text)
    panelAlert.value = { level: 'success', message: successMessage }
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.affiliate.errors.copyFailed'),
    }
  }
}

const copyAffiliateCode = () => copyText(dashboard.value?.affiliate_code || '', t('personalCenter.affiliate.affiliateCodeCopied'))
const copyPromotionUrl = () => copyText(promotionUrl.value, t('personalCenter.affiliate.copySuccess'))
const copyPromotionText = () => copyText(promotionText.value, t('personalCenter.affiliate.promotionTextCopied'))

const openQrCode = async () => {
  if (!promotionUrl.value || promotionUrl.value === '-') return
  qrLoading.value = true
  panelAlert.value = null
  try {
    qrDataUrl.value = await QRCode.toDataURL(promotionUrl.value, {
      width: 280,
      margin: 2,
      color: { dark: '#111827', light: '#ffffff' },
    })
    qrDialogOpen.value = true
  } catch {
    panelAlert.value = {
      level: 'error',
      message: t('personalCenter.affiliate.errors.qrFailed'),
    }
  } finally {
    qrLoading.value = false
  }
}

const invalidReasonLabel = (reason?: string) => {
  if (!reason) return '-'
  const key = `personalCenter.affiliate.invalidReasons.${reason}`
  const translated = t(key)
  return translated === key ? reason : translated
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
  if (status === AFFILIATE_COMMISSION_STATUS_REJECTED) return 'danger'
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
  if (status === AFFILIATE_WITHDRAW_STATUS_REJECTED) return 'danger'
  return 'neutral'
}

onMounted(() => {
  initialize()
})
</script>
