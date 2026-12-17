<template>
  <span
    class="inline-flex min-h-[22px] max-w-full items-start gap-1 self-start rounded-[7px] px-[7px] py-[2px] text-[11px] leading-[1.4] font-semibold"
    :class="display.free
      ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/40 dark:text-emerald-300'
      : 'bg-warning-soft text-warning'"
  >
    <svg
      v-if="display.free"
      class="mt-px h-3 w-3 shrink-0"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <path d="M12 3.5 19 6v5.2c0 4.3-2.8 7.3-7 9.3-4.2-2-7-5-7-9.3V6l7-2.5Z" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round" />
      <path d="m8.8 12 2.2 2.1 4.2-4.4" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" />
    </svg>
    <svg
      v-else
      class="mt-px h-3 w-3 shrink-0"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle cx="8" cy="8" r="2.3" stroke="currentColor" stroke-width="1.9" />
      <circle cx="16" cy="16" r="2.3" stroke="currentColor" stroke-width="1.9" />
      <path d="M18.5 5.5 5.5 18.5" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" />
    </svg>
    <span class="block min-w-0 [word-break:keep-all]">{{ display.text }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { resolveChannelFeeDisplay } from '@/utils/paymentChannelFee'
import { useLocalized } from '@/composables/useProduct'

const props = defineProps<{
  channel?: { fee_policy?: unknown; fee_rate?: unknown; fixed_fee?: unknown } | null
  currency?: string
}>()

const { t } = useI18n()
const { formatPrice } = useLocalized()

const display = computed(() => {
  const fee = resolveChannelFeeDisplay(props.channel)
  if (fee.free) return { free: true, text: t('payment.feeFree') }

  const rateText = fee.rate ? `${fee.rate}%` : ''
  const fixedText = fee.fixed ? formatPrice(fee.fixed, props.currency) : ''
  if (rateText && fixedText) {
    return { free: false, text: t('payment.feeCombinedText', { rate: rateText, amount: fixedText }) }
  }
  if (rateText) {
    return { free: false, text: t('payment.feeRateText', { rate: rateText }) }
  }
  return { free: false, text: t('payment.feeFixedText', { amount: fixedText }) }
})
</script>