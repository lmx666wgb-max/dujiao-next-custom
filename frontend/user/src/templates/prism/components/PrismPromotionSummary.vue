<template>
  <div v-if="visible" :class="rootClass">
    <div
      v-if="active"
      data-promotion-summary="active"
      class="flex h-[38px] w-full items-center gap-1.5 overflow-hidden whitespace-nowrap rounded-[12px] border border-warning/30 bg-warning-soft px-3 text-warning"
    >
      <Tag class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      <span class="min-w-0 flex-1 truncate text-left text-xs font-bold">{{ summary }}</span>
    </div>
    <div
      v-else
      data-promotion-summary="inactive"
      class="flex h-[38px] w-full items-center gap-1.5 overflow-hidden whitespace-nowrap rounded-[12px] border border-border bg-secondary/60 px-3 text-muted-foreground"
    >
      <Tag class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      <span class="min-w-0 truncate text-xs font-semibold">{{ t('products.promotionNoRuleForSku') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Tag } from 'lucide-vue-next'

withDefaults(defineProps<{
  /** 整个商品是否存在任意活动规则；为 false 时整块不渲染 */
  visible: boolean
  /** 当前所选规格是否命中活动规则；不可变高度：有活动 / 无活动均为 38px */
  active: boolean
  /** 有活动时的单行摘要 */
  summary: string
  rootClass?: string
}>(), {
  rootClass: 'mt-3',
})

const { t } = useI18n()
</script>