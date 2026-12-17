<template>
  <div v-if="props.channels.length > 0" class="grid auto-rows-fr grid-cols-2 gap-2 md:gap-2.5">
    <button
      v-for="channel in props.channels"
      :key="channel.id"
      type="button"
      :disabled="isDisabled(channel)"
      :title="isDisabled(channel) ? channelHint(channel) : ''"
      :aria-pressed="isSelected(channel)"
      class="relative flex min-h-[80px] min-w-0 flex-col justify-between gap-2 rounded-[14px] border-[1.5px] px-2.5 pb-2 pt-2.5 text-left transition-all focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-50 md:min-h-[86px] md:gap-2.5 md:px-3 md:pb-2.5 md:pt-3"
      :class="channelClass(isSelected(channel))"
      @click="handleSelect(channel)"
    >
      <span
        v-if="isSelected(channel)"
        class="absolute right-1.5 top-1.5 grid h-4 w-4 place-items-center rounded-full md:right-2 md:top-2"
        :class="props.ink ? 'bg-foreground text-background' : 'bg-primary text-primary-foreground'"
        aria-hidden="true"
      >
        <Check class="h-2.5 w-2.5" :stroke-width="3" />
      </span>
      <span class="flex min-w-0 items-center gap-2 pr-4">
        <img v-if="channel.icon" :src="getImageUrl(channel.icon)" alt="" loading="lazy" class="h-5 w-5 shrink-0 rounded object-contain md:h-[22px] md:w-[22px]" />
        <span class="block min-w-0 truncate text-[13px] font-semibold leading-tight">{{ channel.name }}</span>
      </span>
      <span class="flex min-w-0 flex-col gap-1.5">
        <PaymentChannelFeeBadge :channel="channel" :currency="props.currency" />
        <span v-if="isDisabled(channel)" class="block text-[10.5px] font-medium leading-snug text-warning">
          {{ channelHint(channel) }}
        </span>
      </span>
    </button>
  </div>
  <div v-else-if="props.showBalanceOption" class="text-sm text-muted-foreground">
    {{ t('payment.channelEmptyUseBalance') }}
  </div>
  <div v-else class="text-sm text-muted-foreground">
    {{ t('payment.channelEmpty') }}
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'
import { getImageUrl } from '@/utils/image'
import PaymentChannelFeeBadge from '@/components/payment/PaymentChannelFeeBadge.vue'

const emit = defineEmits<{
  'update:modelValue': [value: number]
}>()

const { t } = useI18n()

const props = defineProps<{
  channels: any[]
  modelValue: number | null
  showBalanceOption: boolean
  currency?: string
  // 默认模板用：选中态为墨色描边而非主题色
  ink?: boolean
  isChannelDisabledForAmount?: (channel?: any) => boolean
  channelAmountLimitHint?: (channel?: any) => string
}>()

const isDisabled = (channel?: any) => {
  if (!props.isChannelDisabledForAmount) return false
  return Boolean(props.isChannelDisabledForAmount(channel))
}

const isSelected = (channel?: any) => !isDisabled(channel) && props.modelValue === channel?.id

const channelClass = (selected: boolean) => {
  if (props.ink) return selected ? 'border-foreground bg-card' : 'border-border bg-card hover:border-hairline-strong'
  return selected ? 'border-primary bg-primary/10 shadow-xs' : 'border-border bg-card hover:border-hairline-strong'
}

const channelHint = (channel?: any) => {
  if (!props.channelAmountLimitHint) return ''
  return String(props.channelAmountLimitHint(channel) || '')
}

const handleSelect = (channel?: any) => {
  if (!channel || isDisabled(channel)) return
  const id = Number(channel.id)
  if (!Number.isFinite(id) || id <= 0) return
  emit('update:modelValue', id)
}
</script>