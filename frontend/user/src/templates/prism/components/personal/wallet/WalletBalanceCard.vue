<template>
  <div>
    <PanelHeading :title="t('personalCenter.wallet.title')" :description="t('personalCenter.wallet.subtitle')" :icon="Wallet">
      <template #actions>
        <Badge variant="accent" size="sm">{{ t('personalCenter.tabs.wallet') }}</Badge>
      </template>
    </PanelHeading>

    <Alert v-if="alert" class="mb-3 md:mb-4" :variant="pageAlertVariant(alert.level)" :class="pageAlertToneClass(alert.level)">
      <AlertDescription>{{ alert.message }}</AlertDescription>
    </Alert>

    <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
      <StatCard :label="t('personalCenter.wallet.balanceLabel')" :value="balanceDisplay" :icon="Banknote" tone="accent" mono />
      <StatCard :label="t('personalCenter.wallet.totalRechargedLabel')" :value="totalRechargedDisplay" :icon="ReceiptText" tone="info" mono />
      <StatCard :label="t('personalCenter.wallet.pendingRechargeLabel')" :value="pendingRechargeDisplay" :icon="Clock" tone="warning" mono />
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Wallet, Banknote, ReceiptText, Clock } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass, type PageAlert } from '@/utils/alerts'
import PanelHeading from '../../shared/PanelHeading.vue'
import StatCard from '../../shared/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'

defineProps<{
  alert: PageAlert | null
  balanceDisplay: string
  totalRechargedDisplay: string
  pendingRechargeDisplay: string
}>()

const { t } = useI18n()
</script>
