<template>
  <Home v-if="iconKey === 'home'" :class="iconClasses" />
  <LayoutGrid v-else-if="iconKey === 'products'" :class="iconClasses" />
  <template v-else-if="iconKey === 'cart'">
    <div class="relative">
      <Check v-if="landed" :class="iconClasses" />
      <ShoppingCart v-else :class="iconClasses" />
      <span v-if="cartCount > 0 && !useFloating" :class="badgeClasses">
        {{ cartCount > 99 ? '99+' : cartCount }}
      </span>
    </div>
    <span v-if="cartCount > 0 && useFloating && !flying" :key="badgeKey" :class="badgeClasses">
      {{ cartCount > 99 ? '99+' : cartCount }}
    </span>
    <span
      v-if="landed && useFloating"
      :key="'ripple' + badgeKey"
      class="cart-land-ripple pointer-events-none absolute inset-0 rounded-full"
      aria-hidden="true"
    />
  </template>
  <User v-else-if="iconKey === 'me'" :class="iconClasses" />
  <MessageCircle v-else-if="iconKey === 'support'" :class="iconClasses" />
  <component :is="icon" v-else-if="icon" :class="iconClasses" />
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { Check, Home, LayoutGrid, MessageCircle, ShoppingCart, User } from 'lucide-vue-next'

type IconKey = 'home' | 'products' | 'cart' | 'me' | 'support'

const props = withDefaults(defineProps<{
  iconKey?: IconKey
  icon?: Component
  useFloating: boolean
  cartCount: number
  landed: boolean
  flying: boolean
  badgeKey: number
}>(), {
  iconKey: undefined,
  icon: undefined,
  cartCount: 0,
  landed: false,
  flying: false,
  badgeKey: 0,
})

const iconClasses = computed(() =>
  props.useFloating && props.iconKey === 'cart' ? 'w-6 h-6' : 'w-5 h-5',
)

const badgeClasses = computed(() =>
  props.useFloating
    ? 'cart-badge-pop absolute -top-1 -right-1 z-10 min-w-[20px] h-5 px-1.5 rounded-full bg-[linear-gradient(145deg,#ff7b72,#f43f5e)] text-white text-[11px] font-extrabold leading-5 text-center tabular-nums ring-[2.5px] ring-background shadow-[0_6px_12px_-4px_rgba(244,63,94,0.5)]'
    : 'absolute -top-1.5 -right-2.5 bg-foreground text-background font-bold text-[10px] min-w-[16px] h-4 flex items-center justify-center rounded-full px-1',
)
</script>

<style scoped>
@keyframes cartBadgePop {
  0% {
    transform: scale(0.2);
    opacity: 0;
  }
  55% {
    transform: scale(1.18);
    opacity: 1;
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

.cart-badge-pop {
  animation: cartBadgePop 0.46s cubic-bezier(0.34, 1.56, 0.64, 1) both;
}

/* 飞入落地：一圈绿光从按钮边缘扩散开，做出「融入」的感觉 */
@keyframes cartLandRipple {
  0% {
    transform: scale(0.86);
    opacity: 0.9;
  }
  100% {
    transform: scale(1.75);
    opacity: 0;
  }
}

.cart-land-ripple {
  border: 2px solid rgba(52, 211, 153, 0.85);
  animation: cartLandRipple 0.62s ease-out forwards;
}

@media (prefers-reduced-motion: reduce) {
  .cart-land-ripple,
  .cart-badge-pop {
    animation: none;
  }
}
</style>
