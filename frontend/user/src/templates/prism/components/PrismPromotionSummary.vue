<template>
  <div v-if="visible" :class="rootClass">
    <button
      v-if="active"
      ref="triggerRef"
      type="button"
      data-promotion-summary="active"
      class="flex h-[38px] w-full items-center gap-1.5 overflow-hidden whitespace-nowrap rounded-[12px] border border-warning/30 bg-warning-soft px-3 text-warning transition-colors hover:bg-warning-soft/80 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
      aria-haspopup="dialog"
      :aria-expanded="sheetOpen"
      :aria-label="`${t('products.promotionRulesTitle')} ${summary}`"
      @click="openSheet"
    >
      <Tag class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      <span class="min-w-0 flex-1 truncate text-left text-xs font-bold">{{ summary }}</span>
      <ChevronRight class="h-3.5 w-3.5 shrink-0 opacity-55" aria-hidden="true" />
    </button>
    <div
      v-else
      data-promotion-summary="inactive"
      class="flex h-[38px] w-full items-center gap-1.5 overflow-hidden whitespace-nowrap rounded-[12px] border border-border bg-secondary/60 px-3 text-muted-foreground"
    >
      <Tag class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      <span class="min-w-0 truncate text-xs font-semibold">{{ t('products.promotionNoRuleForSku') }}</span>
    </div>
  </div>

  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div v-if="sheetOpen" class="fixed inset-0 z-[9800] flex items-end justify-center sm:items-center sm:p-4">
        <div class="absolute inset-0 bg-black/40 backdrop-blur-[2px]" aria-hidden="true" @click="closeSheet"></div>
        <div
          ref="sheetRef"
          role="dialog"
          aria-modal="true"
          :aria-label="t('products.promotionRulesTitle')"
          tabindex="-1"
          class="relative z-10 max-h-[75vh] w-full overflow-y-auto overscroll-contain rounded-t-2xl border-t bg-card p-4 text-card-foreground shadow-2xl outline-none sm:max-w-md sm:rounded-2xl sm:border"
        >
          <div class="mb-3 flex items-center justify-between gap-3">
            <h2 class="flex items-center gap-1.5 text-sm font-bold tracking-[-0.015em] text-foreground">
              <Tag class="h-4 w-4 text-warning" aria-hidden="true" />
              <span>{{ t('products.promotionRulesTitle') }}</span>
            </h2>
            <button
              type="button"
              class="grid h-9 w-9 shrink-0 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
              :aria-label="t('common.close')"
              @click="closeSheet"
            >
              <X class="h-4 w-4" aria-hidden="true" />
            </button>
          </div>
          <p v-if="summary" class="mb-3 text-xs font-semibold text-warning">{{ summary }}</p>
          <ul class="space-y-2">
            <li
              v-for="(text, index) in rules"
              :key="`${index}-${text}`"
              class="flex items-start gap-2 rounded-[10px] border border-warning/25 bg-warning-soft px-3 py-2.5 text-xs leading-relaxed text-warning"
            >
              <span class="mt-1.5 h-1 w-1 shrink-0 rounded-full bg-warning" aria-hidden="true"></span>
              <span>{{ text }}</span>
            </li>
          </ul>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Tag, X } from 'lucide-vue-next'

const props = withDefaults(defineProps<{
  /** 整个商品是否存在任意活动规则；为 false 时整块不渲染 */
  visible: boolean
  /** 当前所选规格是否命中活动规则；不可变高度：有活动 / 无活动均为 38px */
  active: boolean
  /** 有活动时的单行摘要 */
  summary: string
  /** 当前规格适用的全部活动规则文本，在底部弹层内展示 */
  rules: string[]
  rootClass?: string
}>(), {
  rootClass: 'mt-3',
})

const { t } = useI18n()
const sheetOpen = ref(false)
const triggerRef = ref<HTMLButtonElement | null>(null)
const sheetRef = ref<HTMLElement | null>(null)

const openSheet = () => {
  if (!props.active || !props.rules.length) return
  sheetOpen.value = true
  nextTick(() => sheetRef.value?.focus())
}

const closeSheet = () => {
  if (!sheetOpen.value) return
  sheetOpen.value = false
  nextTick(() => triggerRef.value?.focus())
}

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && sheetOpen.value) {
    event.preventDefault()
    closeSheet()
  }
}

onMounted(() => window.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', handleKeydown))
</script>