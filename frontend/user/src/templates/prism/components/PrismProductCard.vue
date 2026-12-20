<template>
  <!-- 精密规格横表行模式（与 PrismCatalog 表头共用 prismRowColsClass 保证严格对齐） -->
  <article
    v-if="row"
    class="prism-row group relative cursor-pointer items-center gap-x-4 border-b px-4 py-3 transition-colors last:border-b-0 hover:bg-secondary/65 max-md:flex max-md:gap-3 md:px-5"
    :class="[prismRowColsClass, soldOut && 'is-sold-out']"
    :style="{ '--h': hue }"
    :data-list-anchor="product.slug"
  >
    <RouterLink
      :to="`/products/${product.slug}`"
      class="absolute inset-0 z-10 rounded-[10px] focus-visible:outline-2 focus-visible:outline-primary"
      :aria-label="title"
    />
    <div class="flex min-w-0 items-center gap-3 max-md:flex-1">
      <div
        class="prism-stage relative grid h-10 w-10 shrink-0 place-items-center overflow-hidden rounded-[10px]"
        :class="!hasImage && 'ring-1 ring-inset ring-border/70'"
      >
        <img
          v-if="hasImage"
          :src="displayImageSrc"
          :alt="title"
          loading="lazy"
          decoding="async"
          class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
          @error="handleImageError"
        />
        <span
          v-else
          aria-hidden="true"
          class="text-sm font-extrabold tracking-tight text-[hsl(var(--h)_48%_var(--at-glyph-l))]"
        >
          {{ monogram }}
        </span>
      </div>

      <div class="min-w-0 flex-1">
        <h3 class="flex items-center gap-2 text-sm font-semibold leading-snug text-foreground">
          <span class="line-clamp-2 md:line-clamp-1">{{ title }}</span>
          <span
            v-if="flag"
            class="inline-flex h-5 shrink-0 items-center rounded-[5px] border px-1.5 text-[12px] font-semibold max-md:hidden"
            :class="flag.chipClass"
          >
            {{ flag.label }}
          </span>
        </h3>
        <p v-if="description" class="mt-0.5 truncate text-xs text-muted-foreground max-md:hidden">
          {{ description }}
        </p>
        <!-- 小屏将发货方式与库存并入标题下方 -->
        <p class="mt-1 flex items-center gap-2 truncate text-xs text-muted-foreground md:hidden">
          <span class="inline-flex items-center gap-1">
            <span
              class="h-1.5 w-1.5 shrink-0 rounded-full"
              :class="deliveryTone.dot"
              aria-hidden="true"
            ></span>
            {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
          </span>
          <span class="stock-chip" :class="soldOut && 'stock-chip--out'">
            <span class="stock-chip-dot" aria-hidden="true"></span>
            <span>{{ getStockStatusLabel(product) }}</span>
          </span>
        </p>
      </div>
    </div>

    <!-- 发货方式 -->
    <div class="max-md:hidden">
      <span
        class="inline-flex h-6 items-center gap-1.5 rounded-[6px] border px-2 text-[11.5px] font-semibold"
        :class="deliveryTone.chip"
      >
        <span
          class="h-1.5 w-1.5 shrink-0 rounded-full"
          :class="deliveryTone.dot"
          aria-hidden="true"
        ></span>
        <span class="truncate">{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
      </span>
    </div>

    <!-- 库存状态 -->
    <span class="flex min-w-0 items-center font-mono text-xs max-md:hidden">
      <span class="stock-chip" :class="soldOut && 'stock-chip--out'">
        <span class="stock-chip-dot" aria-hidden="true"></span>
        <span class="truncate">{{ getStockStatusLabel(product) }}</span>
      </span>
    </span>

    <!-- 价格 -->
    <div class="soldout-price flex shrink-0 flex-col items-end tabular-nums">
      <span
        v-if="price.discounted"
        class="theme-price-original text-[12px] leading-tight"
        :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
      >
        {{ formatPrice(product.price_amount, siteCurrency) }}
      </span>
      <span class="flex items-baseline whitespace-nowrap font-mono" :class="price.class" :aria-label="price.aria">
        <span v-if="priceParts.prefix" class="mr-1 font-sans text-[12px] font-semibold text-muted-foreground">{{ priceParts.prefix }}</span>
        <b class="text-[16px] font-bold leading-none tracking-tight">{{ priceParts.amount }}</b>
        <span v-if="priceParts.suffix" class="ml-1 font-sans text-[12px] font-semibold text-muted-foreground">{{ priceParts.suffix }}</span>
      </span>
      <!-- 手机端行模式：主标签放在价格列下方，不占标题宽度；只显示一个互斥主标签 -->
      <span
        v-if="flag"
        class="mt-[3px] inline-flex h-[17px] items-center justify-center whitespace-nowrap rounded-[4px] border px-1.5 text-[9.5px] font-extrabold leading-none md:hidden"
        :class="flag.chipClass"
      >
        {{ flag.compactLabel }}
      </span>
    </div>

    <!-- 操作按钮：售罄为铃铛，有货为购物车；32px 视觉 + 44px 热区 -->
    <button
      v-if="!soldOut || arrivalReminderEnabled"
      type="button"
      class="stock-action relative z-20 inline-flex h-11 w-11 shrink-0 items-center justify-center justify-self-end rounded-full bg-transparent p-0 transition-opacity disabled:opacity-50"
      :aria-label="soldOut ? (isSubscribed(product.id) ? t('arrivalReminder.disableAria') : t('arrivalReminder.enableAria')) : t('products.quickBuyAria')"
      :disabled="isToggling(product.id)"
      @click.stop="soldOut ? toggleArrival(product) : $emit('quickBuy', product)"
      @keydown.enter.stop
    >
      <span class="stock-action-disc" :class="soldOut && 'stock-action-disc--out'">
        <Bell v-if="soldOut" class="h-[15px] w-[15px]" aria-hidden="true" />
        <ShoppingCart v-else class="h-[15px] w-[15px]" aria-hidden="true" />
      </span>
    </button>
  </article>

  <!-- 方案 B 精密科技卡片模式：横向头像头区 + 真实简介 + 技术规格芯片 + 底部虚线价格与配置选购 -->
  <article
    v-else
    class="prism-pcard prism-card group relative flex h-full cursor-pointer flex-col rounded-[16px] bg-card p-4.5 text-card-foreground"
    :class="soldOut && 'is-sold-out'"
    :style="{ '--h': hue }"
    :data-list-anchor="product.slug"
  >
    <RouterLink
      :to="`/products/${product.slug}`"
      class="absolute inset-0 z-10 rounded-[16px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
      :aria-label="title"
    />
    <!-- 顶部横向信息头：左侧 48px 精密展位 + 右侧分类/徽标/标题 -->
    <div class="flex items-start gap-3.5">
      <div
        class="prism-stage relative grid h-12 w-12 shrink-0 place-items-center overflow-hidden rounded-[12px]"
        :class="!hasImage && 'ring-1 ring-inset ring-border/70'"
      >
        <img
          v-if="hasImage"
          :src="displayImageSrc"
          :alt="title"
          loading="lazy"
          decoding="async"
          class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
          @error="handleImageError"
        />
        <span
          v-else
          role="img"
          :aria-label="title"
          class="select-none text-lg font-extrabold tracking-tight text-[hsl(var(--h)_48%_var(--at-glyph-l))]"
        >
          {{ monogram }}
        </span>
      </div>

      <div class="min-w-0 flex-1">
        <div class="flex items-center justify-between gap-2">
          <span v-if="categoryLabel" class="truncate text-[12px] font-semibold text-muted-foreground">
            {{ categoryLabel }}
          </span>
          <span v-else class="text-[12px] font-semibold text-muted-foreground">
            {{ product.fulfillment_type === 'auto' ? t('prism.autoShort') : t('prism.manualShort') }}
          </span>
          <span
            v-if="flag"
            class="inline-flex h-5 shrink-0 items-center rounded-[6px] border px-1.5 text-[12px] font-semibold"
            :class="flag.chipClass"
          >
            {{ flag.label }}
          </span>
        </div>

        <h3 class="mt-1 line-clamp-2 text-[15px] font-bold leading-snug tracking-[-0.015em] text-foreground transition-colors group-hover:text-primary">
          {{ title }}
        </h3>
      </div>
    </div>

    <!-- 中段：真实商品简介 -->
    <p v-if="description" class="mt-3 line-clamp-2 text-[12.5px] leading-relaxed text-muted-foreground">
      {{ description }}
    </p>

    <!-- 真实属性芯片：发货方式 + 实时库存状态 + 商品标签 -->
    <div class="mb-4 mt-3 flex flex-wrap items-center gap-1.5">
      <span
        class="inline-flex h-[22px] items-center gap-1.5 rounded-[6px] border px-2 text-[12px] font-semibold"
        :class="deliveryTone.chip"
      >
        <span
          class="h-1.5 w-1.5 shrink-0 rounded-full"
          :class="deliveryTone.dot"
          aria-hidden="true"
        ></span>
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
      </span>

      <span
        class="stock-chip"
        :class="soldOut && 'stock-chip--out'"
      >
        <span class="stock-chip-dot" aria-hidden="true"></span>
        <span>{{ getStockStatusLabel(product) }}</span>
      </span>

      <span
        v-for="(tag, tagIndex) in (product.tags ?? []).slice(0, 2)"
        :key="tagIndex"
        class="inline-flex h-[22px] max-w-[9rem] items-center truncate rounded-[6px] border bg-secondary/50 px-2 text-[12px] font-medium text-muted-foreground"
      >
        {{ tag }}
      </span>
    </div>

    <!-- 底部：精密分隔线 + 等宽分级价格 + 快捷选购按钮 -->
    <div class="mt-auto flex items-end justify-between gap-2 border-t pt-3.5">
      <div class="soldout-price flex min-w-0 flex-col tabular-nums">
        <span
          v-if="price.discounted"
          class="theme-price-original truncate text-[12px] leading-tight"
          :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
        >
          {{ formatPrice(product.price_amount, siteCurrency) }}
        </span>
        <span class="flex items-baseline whitespace-nowrap font-mono" :class="price.class" :aria-label="price.aria">
          <span v-if="priceParts.prefix" class="mr-1 font-sans text-[12px] font-semibold text-muted-foreground">
            {{ priceParts.prefix }}
          </span>
          <b class="text-[21px] font-extrabold leading-none tracking-[-0.03em]">{{ priceParts.amount }}</b>
          <span v-if="priceParts.suffix" class="ml-1 font-sans text-[12px] font-semibold text-muted-foreground">{{ priceParts.suffix }}</span>
        </span>
      </div>

      <button
        v-if="!soldOut || arrivalReminderEnabled"
        type="button"
        class="stock-action relative z-20 inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-transparent p-0 transition-opacity disabled:opacity-50"
        :aria-label="soldOut ? (isSubscribed(product.id) ? t('arrivalReminder.disableAria') : t('arrivalReminder.enableAria')) : t('products.quickBuyAria')"
        :disabled="isToggling(product.id)"
        @click.stop="soldOut ? toggleArrival(product) : $emit('quickBuy', product)"
        @keydown.enter.stop
      >
        <span class="stock-action-disc" :class="soldOut && 'stock-action-disc--out'">
          <Bell v-if="soldOut" class="h-[15px] w-[15px]" aria-hidden="true" />
          <ShoppingCart v-else class="h-[15px] w-[15px]" aria-hidden="true" />
        </span>
      </button>
    </div>
  </article>
</template>

<script lang="ts">
/** 规格横表列宽：商品 | 发货方式 | 库存 | 单价 | 操作。表头与行共用保证严格对齐 */
export const prismRowColsClass = 'md:grid md:grid-cols-[minmax(0,1.9fr)_7.25rem_7.5rem_8.25rem_5.5rem]'
</script>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Bell, ShoppingCart } from 'lucide-vue-next'
import { getFirstImageThumbUrl, getFirstImageUrl, getImageUrl, placeholderHue } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'
import { useArrivalReminder } from '../../../features/arrival-reminder/useArrivalReminder'
import { useFeatureFlags } from '../../../features/feature-flags/useFeatureFlags'
import { isFeatureFlagEnabled } from '../../../features/feature-flags/featureFlags'
import { useAppStore } from '../../../stores/app'
import { formatCurrencyParts } from '../../../utils/currency'
import { pickPromotionRuleForProduct, resolvePromotionLabel } from '../../../utils/promotionLabel'

const props = withDefaults(defineProps<{
  product: any
  /** 规格横表行模式 */
  row?: boolean
  /** 可选分类名（从分组上下文传入，若未传则读取 product.category.name） */
  categoryName?: string
}>(), {
  row: false,
  categoryName: '',
})

defineEmits<{
  quickBuy: [product: any]
}>()

const { t } = useI18n()
const appStore = useAppStore()
const featureFlags = useFeatureFlags()
const arrivalReminderEnabled = computed(() => featureFlags.enabled('arrival_reminder'))
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { isSubscribed, isToggling, ensureStatus, toggle: toggleArrival } = useArrivalReminder()
const {
  getFulfillmentTypeLabel,
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasPromotionRules,
  hasWholesalePrices,
  getCardExclusivePrice,
} = useProductLabels()

const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const title = computed(() => getLocalizedText(props.product.title))
const soldOut = computed(() => isSoldOut(props.product))
const description = computed(() => getLocalizedText(props.product.description))

const categoryLabel = computed(() => {
  if (props.categoryName) return props.categoryName
  const cat = props.product?.category
  return cat?.name ? getLocalizedText(cat.name) : ''
})

const hasMultipleSkus = computed(() => {
  const skus = Array.isArray(props.product?.skus) ? props.product.skus : []
  return skus.filter((s: any) => s?.is_active !== false).length > 1
})

const price = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return {
      amount: exclusivePrice.value,
      // 多规格商品的会员展示价取各生效 SKU 最低价，与商品主价可能不是同一规格，避免跨规格划线误导
      discounted: !hasMultipleSkus.value,
      class: 'text-warning',
      aria: undefined,
    }
  }
  if (hasPromotionPrice(p)) {
    const amount = getPromotionPriceAmount(p)
    return {
      amount,
      discounted: true,
      class: 'theme-price-promotion',
      aria: t('products.promotionPriceAria', { price: formatPrice(amount, siteCurrency.value) }),
    }
  }
  return {
    amount: p.price_amount,
    discounted: false,
    class: 'text-foreground',
    aria: t('products.priceAria', { price: formatPrice(p.price_amount, siteCurrency.value) }),
  }
})

/** 价格统一拆分为币种前缀/金额/币种后缀，中文站显示 ¥ 前缀，英文站显示 CNY 后缀 */
const priceParts = computed(() => formatCurrencyParts(price.value.amount, siteCurrency.value, appStore.locale, isFeatureFlagEnabled(appStore.config, 'currency_format')))

const deal = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return {
      label: t('products.memberPriceTag'),
      compactLabel: t('products.memberPriceTag'),
      chipClass: 'border-warning/35 bg-warning-soft text-warning',
    }
  }
  if (hasPromotionPrice(p)) {
    const label = resolvePromotionLabel(pickPromotionRuleForProduct(p), t)
    return {
      label,
      compactLabel: label,
      chipClass: 'border-danger/35 bg-danger-soft text-danger',
    }
  }
  if (hasWholesalePrices(p)) {
    return {
      label: t('products.wholesaleTag'),
      compactLabel: t('products.wholesaleTag'),
      chipClass: 'border-success/35 bg-success-soft text-success',
    }
  }
  if (hasPromotionRules(p)) {
    return {
      label: t('products.promotionBadge'),
      compactLabel: t('products.promotionShortTag'),
      chipClass: 'border-primary/35 bg-primary/10 text-primary',
    }
  }
  return null
})

const flag = computed(() => deal.value)

/** 发货方式用中性芯片，只让圆点跟随库存语义色，避免和库存胶囊抢视觉 */
const deliveryTone = computed(() => ({
  chip: 'border-border bg-secondary text-muted-foreground',
  dot: soldOut.value ? 'bg-[var(--stock-out-fg)]' : 'bg-[var(--stock-in-fg)]',
}))

const monogram = computed(() => Array.from(title.value.trim())[0] ?? '')
const hue = computed(() => placeholderHue(props.product?.id))

const imageErrored = ref(false)
const attemptIdx = ref(0)

const imageCandidates = computed<string[]>(() => {
  const arr: string[] = []
  const thumb = getFirstImageThumbUrl(props.product?.images)
  if (thumb) arr.push(thumb)
  const primary = getFirstImageUrl(props.product?.images)
  if (primary && primary !== thumb) arr.push(primary)
  const categoryIcon = props.product?.category?.icon
  if (categoryIcon) {
    const resolved = getImageUrl(categoryIcon)
    if (resolved && !arr.includes(resolved)) arr.push(resolved)
  }
  return arr
})

const displayImageSrc = computed(() => imageCandidates.value[attemptIdx.value] ?? '')
const hasImage = computed(() => Boolean(displayImageSrc.value) && !imageErrored.value)

watch(imageCandidates, () => {
  attemptIdx.value = 0
  imageErrored.value = false
}, { deep: true })

const handleImageError = () => {
  if (attemptIdx.value < imageCandidates.value.length - 1) {
    attemptIdx.value++
  } else {
    imageErrored.value = true
  }
}

onMounted(() => {
  if (arrivalReminderEnabled.value) void ensureStatus(props.product?.id)
})
</script>

<style scoped>
.prism-pcard {
  transition: transform 200ms var(--ui-ease-out), border-color 180ms ease, box-shadow 220ms ease;
}

@media (hover: hover) {
  .prism-pcard:hover {
    transform: translateY(-2px);
    border-color: var(--at-line-hi);
    box-shadow: var(--at-shadow-card-hover);
  }
  .prism-pcard:hover .prism-buy-btn:not(:disabled) {
    border-color: var(--at-brand);
    background-color: var(--at-brand);
    color: #ffffff;
  }
}

@media (prefers-reduced-motion: reduce) {
  .prism-pcard {
    transition: none;
  }
}
</style>
