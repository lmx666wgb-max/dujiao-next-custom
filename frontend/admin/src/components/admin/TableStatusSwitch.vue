<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import Switch from "@/components/ui/switch/Switch.vue"
import { cn } from "@/lib/utils"

const props = withDefaults(defineProps<{
  modelValue: boolean
  loading?: boolean
  disabled?: boolean
  onLabel?: string
  offLabel?: string
  ariaLabel?: string
  class?: HTMLAttributes["class"]
}>(), {
  loading: false,
  disabled: false,
  onLabel: "启用",
  offLabel: "停用",
})

const emit = defineEmits<{
  "update:modelValue": [value: boolean]
}>()
</script>

<template>
  <span :class="cn('inline-flex items-center justify-end gap-2', props.class)">
    <span
      class="whitespace-nowrap text-ui-xs"
      :class="modelValue ? 'text-status-ok-fg' : 'text-muted-foreground'"
    >
      {{ modelValue ? onLabel : offLabel }}
    </span>
    <Switch
      :model-value="modelValue"
      size="sm"
      :loading="loading"
      :disabled="disabled || loading"
      :aria-label="ariaLabel || (modelValue ? onLabel : offLabel)"
      @update:model-value="emit('update:modelValue', $event)"
    />
  </span>
</template>
