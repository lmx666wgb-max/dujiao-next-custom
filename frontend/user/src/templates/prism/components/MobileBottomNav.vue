<template>
  <nav :class="rootClasses">
    <div :class="barClasses">
      <template v-for="item in navItems" :key="item.key">
        <router-link
          v-if="item.type === 'route'"
          :to="item.path"
          :id="floatingCart(item) ? 'cart-fab' : undefined"
          :aria-label="displayLabel(item)"
          :class="itemClasses(item)"
        >
          <MobileBottomNavIcon
            :icon-key="item.iconKey"
            :icon="item.icon"
            :use-floating="useFloating"
            :cart-count="cartCount"
            :landed="landed"
            :flying="flying"
            :badge-key="badgeKey"
          />
          <span :class="labelClasses(item)">{{ displayLabel(item) }}</span>
        </router-link>
        <a
          v-else-if="item.type === 'link'"
          :href="item.path"
          :target="item.target"
          rel="noopener noreferrer"
          :aria-label="displayLabel(item)"
          :class="itemClasses(item)"
        >
          <MobileBottomNavIcon
            :icon-key="item.iconKey"
            :icon="item.icon"
            :use-floating="useFloating"
            :cart-count="cartCount"
            :landed="landed"
            :flying="flying"
            :badge-key="badgeKey"
          />
          <span :class="labelClasses(item)">{{ displayLabel(item) }}</span>
        </a>
        <button
          v-else
          type="button"
          :aria-label="displayLabel(item)"
          :class="itemClasses(item)"
          @click="item.onClick?.()"
        >
          <MobileBottomNavIcon
            :icon-key="item.iconKey"
            :icon="item.icon"
            :use-floating="useFloating"
            :cart-count="cartCount"
            :landed="landed"
            :flying="flying"
            :badge-key="badgeKey"
          />
          <span :class="labelClasses(item)">{{ displayLabel(item) }}</span>
        </button>
      </template>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useCartStore } from '@/stores/cart'
import { useUserAuthStore } from '@/stores/userAuth'
import { useAppStore } from '@/stores/app'
import { trackFlySource } from '@/features/fly-to-cart/useFlyToCart'
import { requestOpenSupport } from '@/features/support/supportBus'
import { resolveSupportWidgetConfig } from '@/features/support/supportConfig'
import type { NavItem } from '@/features/navigation/useNavConfig'
import MobileBottomNavIcon from './MobileBottomNavIcon.vue'

type IconKey = 'home' | 'products' | 'cart' | 'me' | 'support'

interface BottomNavItem {
  key: string
  path: string
  label: string
  labelKey?: string
  iconKey?: IconKey
  icon?: Component
  type: 'route' | 'link' | 'action'
  target: string
  onClick?: () => void
}

const props = withDefaults(defineProps<{
  floating?: boolean
  /** Prism 手机端自定义底部按钮，最多 2 个；其他模板不传，保持原样 */
  customItems?: NavItem[]
}>(), {
  floating: false,
  customItems: () => [],
})

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const cartCount = computed(() => cartStore.totalItems)
const isListMode = computed(() => appStore.config?.template_mode === 'list')
// 手机端关闭悬浮球后，用底部导航承接客服入口
const mobileSupportHidden = computed(
  () => !resolveSupportWidgetConfig(appStore.config?.support_widget_config).mobile.enabled,
)

const navItems = computed<BottomNavItem[]>(() => {
  const items: BottomNavItem[] = [
    { key: 'home', path: '/', label: '', labelKey: 'bottomNav.home', iconKey: 'home', type: 'route', target: '_self' },
    ...(!isListMode.value && !props.floating
      ? [{ key: 'products', path: '/products', label: '', labelKey: 'bottomNav.products', iconKey: 'products' as const, type: 'route' as const, target: '_self' }]
      : []),
    { key: 'cart', path: '/cart', label: '', labelKey: 'bottomNav.cart', iconKey: 'cart', type: 'route', target: '_self' },
    {
      key: 'me',
      path: userAuthStore.isAuthenticated ? '/me' : '/auth/login',
      label: '',
      labelKey: 'bottomNav.me',
      iconKey: 'me',
      type: 'route',
      target: '_self',
    },
  ]

  const supportItem: BottomNavItem = {
    key: 'support',
    path: '',
    label: '',
    labelKey: 'bottomNav.support',
    iconKey: 'support',
    type: 'action',
    target: '_self',
    onClick: requestOpenSupport,
  }

  if (!props.floating) {
    if (mobileSupportHidden.value) items.splice(items.length - 1, 0, supportItem)
    return items
  }

  const customItems = props.customItems.slice(0, 2).map((item) => ({
    key: item.key,
    path: item.path,
    label: item.label,
    icon: item.icon,
    type: item.type,
    target: item.target,
  }))
  if (customItems[0]) items.splice(1, 0, customItems[0])
  if (customItems[1]) items.splice(items.length - 1, 0, customItems[1])
  if (mobileSupportHidden.value) {
    // 悬浮卡最多 5 个入口：客服占位时先让出多余的自定义按钮，保持悬浮形态
    while (items.length >= 5) items.splice(items.length - 2, 1)
    items.splice(items.length - 1, 0, supportItem)
  }
  return items
})

// Prism 悬浮卡支持 3～5 个入口；无论数量多少都保持同一张悬浮卡片，不回落贴边栏。
const useFloating = computed(() => props.floating && navItems.value.length >= 3 && navItems.value.length <= 5)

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

const isActive = (item: BottomNavItem) => {
  if (item.type === 'link') return false
  if (item.path === '/') return route.path === '/'
  return route.path.startsWith(item.path)
}

const floatingCart = (item: { iconKey?: IconKey }) => useFloating.value && item.iconKey === 'cart'

function itemClasses(item: BottomNavItem) {
  if (!useFloating.value) {
    return [
      'flex-1 flex flex-col items-center justify-center gap-0.5 text-xs transition-colors min-h-[44px]',
      isActive(item) ? 'text-foreground font-semibold' : 'text-muted-foreground',
    ]
  }
  if (item.iconKey === 'cart') {
    return [
      'relative flex-none w-16 h-16 -mt-7 rounded-full text-white flex flex-col items-center justify-center',
      landed.value
        ? 'bg-[linear-gradient(160deg,#12b981,#059669)] ring-4 ring-background shadow-[0_18px_30px_-12px_rgba(16,185,129,0.85)] cart-fab-land'
        : 'bg-[linear-gradient(160deg,#6366f1,#4f46e5)] ring-4 ring-background shadow-[0_18px_30px_-12px_rgba(79,70,229,0.9)]',
      'transition-transform active:scale-95',
    ]
  }
  return [
    'flex-1 min-w-0 flex flex-col items-center justify-center gap-0.5 h-[46px] rounded-2xl text-[11px] transition-colors min-h-[44px]',
    isActive(item) ? 'text-primary font-semibold' : 'text-muted-foreground',
  ]
}

const displayLabel = (item: BottomNavItem) => item.labelKey ? t(item.labelKey) : item.label

const labelClasses = (item: BottomNavItem) =>
  item.iconKey === 'cart' ? 'sr-only' : 'w-full truncate text-center leading-none'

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

@media (prefers-reduced-motion: reduce) {
  .cart-fab-land {
    animation: none;
  }
}
</style>
