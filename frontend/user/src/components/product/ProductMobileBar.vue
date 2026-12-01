<template>
  <!-- 挂到 body：避免被 AtelierLayout 的 main.z-10 堆叠上下文困住，滚动到底时页脚会盖住购买条 -->
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="translate-y-full opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-full opacity-0">
      <div v-if="visible"
        class="product-purchase-card lg:hidden fixed left-2 right-2 z-[45] overflow-hidden border border-border/70 bg-card/95 backdrop-blur-xl">
        <div class="flex items-center gap-2 px-4 py-3">
          <!-- Price -->
          <div class="flex-1 min-w-0">
            <span v-if="showMemberPrice" class="theme-price-sm text-amber-600 dark:text-amber-300 truncate block">
              {{ memberPriceDisplay }}
            </span>
            <span v-else-if="showSkuPromotionPrice" class="theme-price-sm text-rose-600 dark:text-rose-300 truncate block">
              {{ skuPromotionPriceDisplay }}
            </span>
            <span v-else-if="showSkuPrice" class="theme-price-sm text-primary truncate block">
              {{ skuPriceDisplay }}
            </span>
            <span v-else-if="showProductPromotionPrice" class="theme-price-sm text-rose-600 dark:text-rose-300 truncate block">
              {{ productPromotionPriceDisplay }}
            </span>
            <span v-else class="theme-price-sm text-primary truncate block">
              {{ productPriceDisplay }}
            </span>
          </div>
          <!-- Actions -->
          <Button v-if="requiresLogin" size="lg" class="rounded-xl font-bold" @click="$emit('goLogin')">
            {{ t('productDetail.loginToBuy') }}
          </Button>
          <template v-else>
            <Button variant="secondary" size="lg" class="h-10 w-[106px] min-w-[106px] flex-none rounded-xl px-4 font-bold" :disabled="!canPurchase" @click="$emit('addToCart')">
              {{ t('productDetail.addToCart') }}
            </Button>
            <Button size="lg" class="h-10 w-[106px] min-w-[106px] flex-none rounded-xl px-4 font-bold" :disabled="!canPurchase" @click="$emit('buyNow')">
              {{ t('productDetail.buyNow') }}
            </Button>
          </template>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button } from '@/components/ui/button'

const { t } = useI18n()

const props = defineProps<{
  visible: boolean
  requiresLogin: boolean
  canPurchase: boolean
  showMemberPrice: boolean
  memberPriceDisplay: string
  showSkuPromotionPrice: boolean
  skuPromotionPriceDisplay: string
  showSkuPrice: boolean
  skuPriceDisplay: string
  showProductPromotionPrice: boolean
  productPromotionPriceDisplay: string
  productPriceDisplay: string
}>()

defineEmits<{
  addToCart: []
  buyNow: []
  goLogin: []
}>()

// 移动端详情页有购买卡时隐藏回顶，避免和卡片、页脚争右下角
const syncPageBarState = (visible: boolean) => {
  if (typeof document === 'undefined') return
  document.body.classList.toggle('has-product-mobile-bar', visible)
}

watch(() => props.visible, syncPageBarState, { immediate: true })
onUnmounted(() => syncPageBarState(false))
</script>

<style scoped>
.product-purchase-card {
  bottom: calc(8px + env(safe-area-inset-bottom, 0px));
  border-radius: 20px;
  box-shadow: var(--product-purchase-card-shadow);
}
</style>
