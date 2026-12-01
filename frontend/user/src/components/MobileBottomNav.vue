<template>
  <nav :class="rootClasses">
    <div :class="barClasses">
      <router-link
        v-for="item in navItems"
        :key="item.path"
        :to="item.path"
        :id="floatingCart(item) ? 'cart-fab' : undefined"
        :aria-label="t(item.label)"
        :class="itemClasses(item)"
      >
        <!-- Home -->
        <Home v-if="item.icon === 'home'" :class="iconClasses(item)" />
        <!-- Products -->
        <LayoutGrid v-else-if="item.icon === 'products'" :class="iconClasses(item)" />
        <!-- Cart -->
        <template v-else-if="item.icon === 'cart'">
          <div class="relative">
            <Check v-if="landed" :class="iconClasses(item)" />
            <ShoppingCart v-else :class="iconClasses(item)" />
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
        <!-- Me -->
        <User v-else-if="item.icon === 'me'" :class="iconClasses(item)" />
        <span :class="floatingCart(item) ? 'sr-only' : ''">{{ t(item.label) }}</span>
      </router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Check, Home, LayoutGrid, ShoppingCart, User } from 'lucide-vue-next'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'
import { trackFlySource } from '../composables/useFlyToCart'

const props = withDefaults(defineProps<{ floating?: boolean }>(), { floating: false })

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const cartCount = computed(() => cartStore.totalItems)
const isListMode = computed(() => appStore.config?.template_mode === 'list')

const navItems = computed(() => {
  const items = [
    { path: '/', icon: 'home', label: 'bottomNav.home' },
    ...(!isListMode.value ? [{ path: '/products', icon: 'products', label: 'bottomNav.products' }] : []),
    { path: '/cart', icon: 'cart', label: 'bottomNav.cart' },
    { path: userAuthStore.isAuthenticated ? '/me' : '/auth/login', icon: 'me', label: 'bottomNav.me' },
  ]
  return items
})

// 悬浮卡片形态只适用于 3 个入口（首页 / 购物车 / 我的）：购物车才能正好居中。
// 开启「商品」tab 变 4 项时自动回落到原版贴边导航，避免凸起按钮偏心。
const useFloating = computed(() => props.floating && navItems.value.length === 3)

const rootClasses = computed(() =>
  useFloating.value
    ? 'lg:hidden fixed inset-x-0 bottom-0 z-40 pointer-events-none'
    : 'lg:hidden fixed bottom-0 left-0 right-0 z-40 bg-card/90 backdrop-blur-xl border-t theme-safe-bottom',
)

const barClasses = computed(() =>
  useFloating.value
    ? 'pointer-events-auto mx-3 mb-[calc(12px+env(safe-area-inset-bottom,0px))] flex items-center rounded-[26px] border bg-card/95 px-2 py-1.5 shadow-[0_20px_34px_-18px_rgba(15,23,42,0.35)] backdrop-blur-xl'
    : 'flex items-stretch h-14',
)

const isActive = (path: string) => {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

const floatingCart = (item: { icon: string }) => useFloating.value && item.icon === 'cart'

function itemClasses(item: { path: string; icon: string }) {
  if (!useFloating.value) {
    return [
      'flex-1 flex flex-col items-center justify-center gap-0.5 text-xs transition-colors min-h-[44px]',
      isActive(item.path) ? 'text-foreground font-semibold' : 'text-muted-foreground',
    ]
  }
  if (item.icon === 'cart') {
    return [
      'relative flex-none w-16 h-16 -mt-7 rounded-full text-white flex flex-col items-center justify-center',
      landed.value
        ? 'bg-[linear-gradient(160deg,#12b981,#059669)] ring-4 ring-background shadow-[0_18px_30px_-12px_rgba(16,185,129,0.85)] cart-fab-land'
        : 'bg-[linear-gradient(160deg,#6366f1,#4f46e5)] ring-4 ring-background shadow-[0_18px_30px_-12px_rgba(79,70,229,0.9)]',
      'transition-transform active:scale-95',
    ]
  }
  return [
    'flex-1 flex flex-col items-center justify-center gap-0.5 h-[46px] rounded-2xl text-[11px] transition-colors min-h-[44px]',
    isActive(item.path) ? 'text-primary font-semibold' : 'text-muted-foreground',
  ]
}

function iconClasses(item: { icon: string }) {
  return floatingCart(item) ? 'w-6 h-6' : 'w-5 h-5'
}

const badgeClasses = computed(() =>
  useFloating.value
    ? 'cart-badge-pop absolute -top-1 -right-1 z-10 min-w-[20px] h-5 px-1.5 rounded-full bg-[linear-gradient(145deg,#ff7b72,#f43f5e)] text-white text-[11px] font-extrabold leading-5 text-center tabular-nums ring-[2.5px] ring-background shadow-[0_6px_12px_-4px_rgba(244,63,94,0.5)]'
    : 'absolute -top-1.5 -right-2.5 bg-foreground text-background font-bold text-[10px] min-w-[16px] h-4 flex items-center justify-center rounded-full px-1',
)

// 加购成功落地反馈：按钮变绿打勾 1.2s，角标弹一下
const landed = ref(false)
const flying = ref(false)
const badgeKey = ref(0)
let landedTimer: number | undefined

const handleCartFlyStart = () => {
  flying.value = true
}

const handleCartLanded = () => {
  flying.value = false
  landed.value = true
  badgeKey.value += 1
  if (landedTimer) window.clearTimeout(landedTimer)
  landedTimer = window.setTimeout(() => {
    landed.value = false
  }, 1200)
}

watch(
  () => cartCount.value,
  (next, prev) => {
    // 飞行中不重放角标动画，等落地那一帧再让数字长出来
    if (next > prev && !flying.value) badgeKey.value += 1
  },
)

onMounted(() => {
  trackFlySource()
  window.addEventListener('dujiao:cart-fly-start', handleCartFlyStart)
  window.addEventListener('dujiao:cart-landed', handleCartLanded)
})

onBeforeUnmount(() => {
  window.removeEventListener('dujiao:cart-fly-start', handleCartFlyStart)
  window.removeEventListener('dujiao:cart-landed', handleCartLanded)
  if (landedTimer) window.clearTimeout(landedTimer)
})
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

@keyframes cartFabLand {
  0% {
    transform: scale(1);
  }
  28% {
    transform: scale(0.9);
  }
  62% {
    transform: scale(1.06);
  }
  100% {
    transform: scale(1);
  }
}

.cart-fab-land {
  animation: cartFabLand 0.5s ease-out;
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
  .cart-badge-pop,
  .cart-fab-land {
    animation: none;
  }
}
</style>
