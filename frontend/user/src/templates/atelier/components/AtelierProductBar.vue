<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="translate-y-4 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-y-0 opacity-100"
      leave-to-class="translate-y-4 opacity-0"
    >
      <div
        v-if="visible"
        class="product-desktop-bar fixed bottom-4 left-1/2 z-[44] hidden w-[min(880px,calc(100vw-48px))] -translate-x-1/2 items-center gap-4 rounded-[16px] border border-border/70 bg-card/95 px-4 py-3 backdrop-blur-xl lg:flex"
        role="region"
        :aria-label="t('atelier.receiptTitle')"
      >
        <div class="min-w-0">
          <div class="flex items-baseline gap-2">
            <AtelierPrice
              :amount="amount"
              :currency="currency"
              class="text-[22px] leading-none"
              :class="priceTone || 'text-foreground'"
            />
            <span class="inline-flex items-center gap-1 text-[11px] font-semibold text-muted-foreground">
              <span class="h-1.5 w-1.5 rounded-full" :class="stockDotClass" aria-hidden="true"></span>
              {{ stockLabel }}
            </span>
          </div>
          <p class="mt-1 max-w-[360px] truncate text-[11px] text-muted-foreground">{{ productTitle }}</p>
        </div>

        <div class="ml-auto flex shrink-0 items-center gap-2">
          <Button
            v-if="requiresLogin"
            class="h-10 rounded-[10px] px-5 font-semibold"
            @click="$emit('goLogin')"
          >
            {{ t('productDetail.loginToBuy') }}
          </Button>
          <template v-else>
            <Button
              variant="secondary"
              class="h-10 rounded-[10px] border px-4 font-semibold"
              :disabled="!canPurchase"
              @click="$emit('addToCart')"
            >
              <ShoppingCart class="h-4 w-4" aria-hidden="true" />
              {{ t('productDetail.addToCart') }}
            </Button>
            <Button
              class="h-10 rounded-[10px] px-4 font-semibold"
              :disabled="!canPurchase"
              @click="$emit('buyNow')"
            >
              {{ t('productDetail.buyNow') }}
              <ArrowRight class="h-4 w-4" aria-hidden="true" />
            </Button>
          </template>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowRight, ShoppingCart } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import AtelierPrice from './AtelierPrice.vue'

defineProps<{
  visible: boolean
  requiresLogin: boolean
  canPurchase: boolean
  productTitle: string
  amount?: unknown
  currency?: string | null
  priceTone?: string
  stockLabel: string
  stockDotClass: string
}>()

defineEmits<{
  addToCart: []
  buyNow: []
  goLogin: []
}>()

const { t } = useI18n()
</script>

<style scoped>
.product-desktop-bar {
  box-shadow: 0 18px 48px rgba(30, 25, 55, 0.16), 0 2px 8px rgba(30, 25, 55, 0.06);
}
</style>
