<template>
  <span class="inline-flex items-baseline gap-0 tabular-nums" :aria-label="parts.text">
    <span v-if="parts.prefix" class="text-[0.72em] font-semibold text-muted-foreground">
      {{ parts.prefix }}
    </span>
    <span class="font-bold">{{ parts.amount }}</span>
    <span v-if="parts.suffix" class="text-[0.72em] font-medium text-muted-foreground">
      {{ parts.suffix }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../../stores/app'
import { isFeatureFlagEnabled } from '../../../features/feature-flags/featureFlags'
import { formatCurrencyParts } from '../../../utils/currency'

const props = defineProps<{
  amount?: unknown
  currency?: string | null
}>()

const appStore = useAppStore()

const parts = computed(() =>
  formatCurrencyParts(
    props.amount,
    props.currency || appStore.config?.currency,
    appStore.locale,
    isFeatureFlagEnabled(appStore.config, 'currency_format'),
  ),
)
</script>
