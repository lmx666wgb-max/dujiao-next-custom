<template>
  <div class="space-y-2.5">
    <div v-for="dim in dimensions" :key="dim.key" :data-combo-dim="dim.key">
      <div class="mb-1.5 flex items-center justify-between gap-2">
        <span class="text-[11.5px] font-bold text-muted-foreground sm:text-[13px]">
          {{ resolveComboLabel(dim.label, locale, dim.key) }}
        </span>
        <button
          v-if="dim.values.length > MAX_VISIBLE_VALUES"
          type="button"
          class="text-[11px] font-semibold text-primary hover:underline"
          :aria-expanded="Boolean(expandedDims[dim.key])"
          @click="expandedDims[dim.key] = !expandedDims[dim.key]"
        >
          {{ expandedDims[dim.key]
            ? t('productDetail.skuCollapse')
            : t('productDetail.skuExpandAll', { n: dim.values.length }) }}
        </button>
      </div>
      <div class="flex flex-wrap gap-1.5 sm:gap-2">
        <button
          v-for="value in visibleValues(dim)"
          :key="value.key"
          type="button"
          :data-combo-value="`${dim.key}:${value.key}`"
          :title="resolveComboLabel(value.label, locale, value.key)"
          class="inline-flex min-h-[36px] max-w-full items-center gap-1 rounded-[9px] border-[1.5px] px-3 text-[12.5px] font-bold transition-all focus-visible:outline-2 focus-visible:outline-primary sm:min-h-[40px] sm:rounded-[10px] sm:px-4 sm:text-[13.5px]"
          :class="[
            selection[dim.key] === value.key
              ? 'border-primary bg-primary/10 text-primary shadow-xs'
              : isOptionSelectable(dim.key, value.key)
                ? 'border-border bg-secondary/40 text-foreground hover:border-primary/40 hover:bg-secondary/70'
                : 'border-dashed border-border bg-background text-muted-foreground opacity-45',
          ]"
          :disabled="!isOptionSelectable(dim.key, value.key)"
          :aria-pressed="selection[dim.key] === value.key"
          @click="handleSelect(dim.key, value.key)"
        >
          <span :class="selection[dim.key] === value.key ? '' : isOptionSelectable(dim.key, value.key) ? '' : 'line-through'">
            {{ resolveComboLabel(value.label, locale, value.key) }}
          </span>
          <span v-if="!isOptionSelectable(dim.key, value.key)" class="text-[9.5px] font-semibold no-underline">
            {{ t('productDetail.skuStockOutShort') }}
          </span>
        </button>
      </div>
    </div>

    <div
      data-combo-summary
      class="flex h-[54px] items-center justify-between gap-3 overflow-hidden rounded-[12px] border border-primary/20 bg-primary/[0.06] px-3 sm:h-[58px] sm:px-4"
    >
      <div class="min-w-0">
        <span class="block text-[10px] leading-none text-muted-foreground">{{ t('productDetail.skuSelected') }}</span>
        <b class="mt-1 block truncate text-[12.5px] font-bold leading-tight text-foreground sm:text-[14px]">
          {{ selectionLabel || t('productDetail.skuFallback') }}
        </b>
        <span class="mt-0.5 block text-[10px] leading-none text-muted-foreground">
          {{ selectedSku ? stockText(selectedSku) : t('productDetail.skuStockOut') }}
        </span>
      </div>
      <span v-if="priceText" class="shrink-0 font-mono text-[19px] font-extrabold tracking-[-0.03em] text-danger sm:text-[22px]">
        {{ priceText }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { normalizeSkuId } from '@/utils/sku'
import {
  comboSelectionLabel,
  isComboValueSelectable,
  resolveComboDimensionsForSkus,
  resolveComboLabel,
  resolveSelectionForComboValue,
  selectionFromComboSku,
  type ComboSpecDimension,
} from '@/utils/skuCombo'

const MAX_VISIBLE_VALUES = 6

const props = defineProps<{
  dimensionsSource: unknown
  skus: any[]
  modelValue: number
  isSkuPurchasable: (sku: any) => boolean
  stockText: (sku: any) => string
  priceText?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: number]
}>()

const { t, locale } = useI18n()
const expandedDims = reactive<Record<string, boolean>>({})

const dimensions = computed<ComboSpecDimension[]>(() =>
  resolveComboDimensionsForSkus(props.dimensionsSource, props.skus)
)

const selectedSku = computed(() => {
  const id = normalizeSkuId(props.modelValue)
  if (!id) return null
  return props.skus.find((sku) => normalizeSkuId(sku?.id) === id) || null
})

const selection = computed<Record<string, string>>(() =>
  selectionFromComboSku(selectedSku.value, dimensions.value)
)

const selectionLabel = computed(() =>
  comboSelectionLabel(dimensions.value, selection.value, locale.value)
)

const isOptionSelectable = (dimKey: string, valueKey: string) =>
  isComboValueSelectable(props.skus, dimKey, valueKey, props.isSkuPurchasable)

const visibleValues = (dim: ComboSpecDimension) => {
  if (expandedDims[dim.key] || dim.values.length <= MAX_VISIBLE_VALUES) return dim.values
  const selectedKey = selection.value[dim.key]
  const first = dim.values.slice(0, MAX_VISIBLE_VALUES)
  if (selectedKey && !first.some((item) => item.key === selectedKey)) {
    const selected = dim.values.find((item) => item.key === selectedKey)
    if (selected) return [...first.slice(0, MAX_VISIBLE_VALUES - 1), selected]
  }
  return first
}

const handleSelect = (dimKey: string, valueKey: string) => {
  if (!isOptionSelectable(dimKey, valueKey)) return
  const resolved = resolveSelectionForComboValue(
    dimensions.value,
    props.skus,
    selection.value,
    dimKey,
    valueKey,
    props.isSkuPurchasable,
  )
  if (!resolved?.sku) return
  const nextId = normalizeSkuId(resolved.sku.id)
  if (nextId && nextId !== normalizeSkuId(props.modelValue)) {
    emit('update:modelValue', nextId)
  }
}
</script>