<template>
  <Card class="group relative overflow-hidden transition-shadow hover:shadow-md">
    <div class="flex items-start justify-between gap-3 p-4 sm:p-5">
      <div class="min-w-0">
        <p class="truncate text-[11px] font-semibold text-muted-foreground">{{ label }}</p>
        <div
          class="mt-2 font-bold leading-tight text-foreground"
          :class="[
            wrapValue ? 'break-words' : 'truncate',
            compactValue ? 'text-[15px] sm:text-base' : compactMobile ? 'text-lg max-[360px]:text-[15px] sm:text-2xl' : 'text-xl sm:text-2xl',
            { 'tabular-nums': mono },
          ]"
        >
          <slot name="value">{{ value }}</slot>
        </div>
        <p v-if="hint" class="mt-1 truncate text-xs text-muted-foreground">{{ hint }}</p>
      </div>
      <span
        v-if="icon"
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl transition-transform group-hover:scale-105"
        :class="toneClass"
      >
        <component :is="icon" class="h-5 w-5" />
      </span>
    </div>
  </Card>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Card } from '@/components/ui/card'

const props = withDefaults(
  defineProps<{
    label: string
    value?: string | number
    hint?: string
    icon?: Component
    tone?: 'accent' | 'success' | 'warning' | 'info' | 'neutral'
    mono?: boolean
    /** 值允许换行（等级名等文本），不再省略号截断 */
    wrapValue?: boolean
    /** 值使用正文级字号，避免长等级名占满卡片 */
    compactValue?: boolean
    /** 仅在 360px 以下缩小字号，桌面保持大数值 */
    compactMobile?: boolean
  }>(),
  { tone: 'accent', mono: false, wrapValue: false, compactValue: false, compactMobile: false },
)

const toneClass = computed(
  () =>
    ({
      success: 'bg-success/10 text-success',
      warning: 'bg-warning/10 text-warning',
      info: 'bg-info/10 text-info',
      neutral: 'bg-muted text-muted-foreground',
      accent: 'bg-primary/10 text-primary',
    })[props.tone],
)
</script>
