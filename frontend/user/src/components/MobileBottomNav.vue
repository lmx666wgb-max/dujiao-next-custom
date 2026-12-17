<template>
  <nav class="lg:hidden fixed bottom-0 left-0 right-0 z-40 bg-card/90 backdrop-blur-xl border-t theme-safe-bottom">
    <div class="flex items-stretch h-14">
      <component
        :is="item.to ? RouterLink : 'button'"
        v-for="item in navItems"
        :key="item.key"
        :to="item.to"
        :type="item.to ? undefined : 'button'"
        class="flex-1 flex flex-col items-center justify-center gap-0.5 text-xs transition-colors min-h-[44px]"
        :class="item.active ? 'text-foreground font-semibold' : 'text-muted-foreground'"
        @click="item.onClick?.()"
      >
        <!-- Home -->
        <Home v-if="item.icon === 'home'" class="w-5 h-5" />
        <!-- Products -->
        <LayoutGrid v-else-if="item.icon === 'products'" class="w-5 h-5" />
        <!-- Cart -->
        <div v-else-if="item.icon === 'cart'" class="relative">
          <ShoppingCart class="w-5 h-5" />
          <span v-if="cartCount > 0"
            class="absolute -top-1.5 -right-2.5 bg-foreground text-background font-bold text-[10px] min-w-[16px] h-4 flex items-center justify-center rounded-full px-1">
            {{ cartCount > 99 ? '99+' : cartCount }}
          </span>
        </div>
        <!-- Support -->
        <MessageCircle v-else-if="item.icon === 'support'" class="w-5 h-5" />
        <!-- Me -->
        <User v-else-if="item.icon === 'me'" class="w-5 h-5" />
        <span>{{ t(item.label) }}</span>
      </component>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Home, LayoutGrid, MessageCircle, ShoppingCart, User } from 'lucide-vue-next'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'

const route = useRoute()
const { t } = useI18n()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const cartCount = computed(() => cartStore.totalItems)
const isListMode = computed(() => appStore.config?.template_mode === 'list')

interface NavItem {
  key: string
  to?: string
  icon: string
  label: string
  active?: boolean
  onClick?: () => void
}

const isActive = (path: string) => {
  if (path === '/') return route.path === '/'
  return route.path.startsWith(path)
}

const navItems = computed<NavItem[]>(() => {
  return [
    { key: 'home', to: '/', icon: 'home', label: 'bottomNav.home', active: isActive('/') },
    ...(!isListMode.value
      ? [{ key: 'products', to: '/products', icon: 'products', label: 'bottomNav.products', active: isActive('/products') }]
      : []),
    { key: 'cart', to: '/cart', icon: 'cart', label: 'bottomNav.cart', active: isActive('/cart') },
    {
      key: 'me',
      to: userAuthStore.isAuthenticated ? '/me' : '/auth/login',
      icon: 'me',
      label: 'bottomNav.me',
      active: isActive(userAuthStore.isAuthenticated ? '/me' : '/auth/login'),
    },
  ]
})
</script>