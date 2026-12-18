<template>
  <div class="prism-scope">
    <!-- 顶部柔和极光氛围光晕 -->
    <div class="prism-aurora" aria-hidden="true"></div>

    <!-- 顶部居中悬浮玻璃岛导航（Floating Island Dock） -->
    <div class="pointer-events-none fixed inset-x-0 top-0 z-50 px-3 pt-3 sm:px-6 sm:pt-3.5">
      <header
        class="prism-dock pointer-events-auto mx-auto flex h-[54px] w-full max-w-[1160px] items-center justify-between gap-3 rounded-full px-3 backdrop-blur-xl backdrop-saturate-150 sm:px-4"
      >
        <!-- 左：棱镜品牌标志 + 站点名 + 主导航 -->
        <div class="flex min-w-0 flex-1 items-center gap-4 lg:gap-5">
          <RouterLink
            to="/"
            class="inline-flex min-w-0 shrink-0 items-center gap-2.5 text-[15px] font-bold tracking-[-0.025em] text-foreground transition-opacity hover:opacity-85"
            :title="brandSiteName"
          >
            <img
              v-if="brandLogo"
              :src="brandLogo"
              :alt="brandSiteName"
              class="h-6 w-6 shrink-0 theme-logo-mark object-cover"
            />
            <span
              v-else
              class="grid h-6 w-6 shrink-0 place-items-center theme-logo-mark bg-gradient-to-br from-indigo-500 to-cyan-400 text-[12px] font-extrabold tracking-tight text-white shadow-xs"
            >
              {{ brandInitial }}
            </span>
            <span class="max-w-[38vw] truncate sm:max-w-[12rem]">{{ brandSiteName }}</span>
          </RouterLink>

          <nav
            ref="navRowRef"
            class="relative hidden min-w-0 flex-1 items-center gap-0.5 overflow-hidden lg:flex"
            :aria-label="t('nav.home')"
          >
            <template v-for="(item, index) in desktopNavItems" :key="item.key">
              <RouterLink
                v-if="item.type === 'route'"
                v-show="index < navVisibleCount"
                data-ov-item
                :to="item.path"
                class="prism-dock-link inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                :class="{ 'prism-dock-link-active': isNavItemActive(item) }"
              >
                {{ item.label }}
              </RouterLink>
              <a
                v-else
                v-show="index < navVisibleCount"
                data-ov-item
                :href="item.path"
                :target="item.target"
                rel="noopener noreferrer"
                class="prism-dock-link inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              >
                {{ item.label }}
              </a>
            </template>

            <!-- 放不下的入口收进「更多」；无溢出时藏起来但仍留在 DOM 里，保证宽度可量 -->
            <Popover v-model:open="navMoreOpen">
              <PopoverTrigger as-child>
                <button
                  ref="navMoreBtnRef"
                  type="button"
                  class="inline-flex h-8 shrink-0 items-center gap-1 whitespace-nowrap rounded-full px-2.5 text-[13px] font-medium transition-colors"
                  :class="navHiddenItems.length === 0
                    ? 'pointer-events-none absolute right-0 top-1/2 -z-10 -translate-y-1/2 opacity-0'
                    : navMoreActive
                      ? 'bg-secondary font-semibold text-foreground'
                      : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
                  :aria-label="t('navbar.more')"
                  :tabindex="navHiddenItems.length === 0 ? -1 : undefined"
                >
                  {{ t('navbar.more') }}
                  <ChevronDown class="h-3.5 w-3.5 shrink-0 opacity-60" />
                </button>
              </PopoverTrigger>
              <PopoverContent align="end" class="w-44 rounded-[14px] border bg-card p-1.5 shadow-[var(--at-shadow-float)]">
                <template v-for="item in navHiddenItems" :key="item.key">
                  <RouterLink
                    v-if="item.type === 'route'"
                    :to="item.path"
                    class="flex h-8 items-center rounded-[9px] px-2.5 text-[13px] outline-none transition-colors hover:bg-secondary focus-visible:bg-secondary"
                    :class="isNavItemActive(item) ? 'bg-secondary font-semibold text-foreground' : 'text-muted-foreground'"
                  >
                    {{ item.label }}
                  </RouterLink>
                  <a
                    v-else
                    :href="item.path"
                    :target="item.target"
                    rel="noopener noreferrer"
                    class="flex h-8 items-center rounded-[9px] px-2.5 text-[13px] text-muted-foreground outline-none transition-colors hover:bg-secondary hover:text-foreground focus-visible:bg-secondary"
                  >
                    {{ item.label }}
                  </a>
                </template>
              </PopoverContent>
            </Popover>
          </nav>
        </div>

        <!-- 右：快捷检索触发器 + 游客查单 + 主题/语言 + 购物车 + 账户入口 -->
        <div class="flex shrink-0 items-center gap-1.5">
          <RouterLink
            v-if="!userAuthStore.isAuthenticated && !topActionsVisible"
            to="/guest/orders"
            class="hidden h-8 items-center gap-1.5 rounded-full px-2.5 text-[12.5px] font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground lg:inline-flex"
          >
            <ClipboardList class="h-3.5 w-3.5 shrink-0" />
            <span>{{ t('navbar.guestOrders') }}</span>
          </RouterLink>

          <!-- 顶栏快捷按钮（后台可配，按「显示设备」范围决定是否展示） -->
          <template v-if="topActionsVisible">
            <template v-for="item in topActionItems" :key="item.key">
            <RouterLink
              v-if="item.type === 'route' && !isTopActionHidden(item.path)"
              :to="item.path"
              :target="item.target"
              class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[12px] font-semibold transition-colors sm:text-[12.5px]"
              :class="isPrimaryAction(item.path)
                ? 'bg-primary text-primary-foreground shadow-xs hover:opacity-90'
                : 'border bg-secondary/70 text-foreground hover:border-primary/40'"
            >
              {{ item.label }}
            </RouterLink>
            <a
              v-else-if="item.type === 'link'"
              :href="item.path"
              :target="item.target"
              rel="noopener noreferrer"
              class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-3 text-[12px] font-semibold transition-colors sm:text-[12.5px]"
              :class="isPrimaryAction(item.path)
                ? 'bg-primary text-primary-foreground shadow-xs hover:opacity-90'
                : 'border bg-secondary/70 text-foreground hover:border-primary/40'"
            >
              {{ item.label }}
            </a>
            </template>
          </template>

          <!-- 手机端个人中心：位置与原登录胶囊一致（主题切换之前），不带图标 -->
          <RouterLink
            v-if="userAuthStore.isAuthenticated"
            to="/me"
            class="inline-flex h-8 items-center justify-center rounded-full bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 lg:hidden"
          >
            {{ t('navbar.personalCenter') }}
          </RouterLink>

          <button
            type="button"
            data-theme-toggle
            class="grid h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :aria-label="t('resellerConsole.common.toggleTheme')"
            @click="toggleTheme"
          >
            <Sun v-if="theme === 'dark'" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>

          <!-- 语言切换（桌面） -->
          <Popover v-model:open="langOpen">
            <PopoverTrigger as-child>
              <button
                type="button"
                class="hidden h-8 items-center gap-1 rounded-full px-2 text-xs font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground lg:inline-flex"
                :aria-label="t('navbar.selectLanguage')"
              >
                <Languages class="h-3.5 w-3.5" />
                <span class="uppercase">{{ currentLocaleLabel }}</span>
              </button>
            </PopoverTrigger>
            <PopoverContent align="end" class="w-40 rounded-[14px] border bg-card p-1.5 shadow-[var(--at-shadow-float)]">
              <div class="border-b px-2.5 pb-1.5 pt-1 text-[12px] font-semibold text-muted-foreground">
                {{ t('navbar.selectLanguage') }}
              </div>
              <div class="mt-1 space-y-0.5">
                <button
                  v-for="lang in languages"
                  :key="lang.code"
                  type="button"
                  class="flex w-full items-center justify-between rounded-[9px] px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-secondary"
                  :class="appStore.locale === lang.code ? 'font-semibold text-primary' : 'text-muted-foreground'"
                  @click="changeLanguage(lang.code)"
                >
                  <span>{{ lang.name }}</span>
                  <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-primary"></span>
                </button>
              </div>
            </PopoverContent>
          </Popover>

          <!-- 购物车胶囊（桌面端显示） -->
          <RouterLink
            to="/cart"
            class="relative hidden h-8 items-center gap-1.5 rounded-full border bg-secondary/70 px-2.5 text-xs font-semibold text-foreground transition-colors hover:border-primary/40 hover:bg-secondary lg:inline-flex"
            :aria-label="t('navbar.cart')"
            :title="t('navbar.cart')"
          >
            <ShoppingCart class="h-3.5 w-3.5" />
            <span
              v-if="cartCount > 0"
              class="inline-grid h-4 min-w-4 place-items-center rounded-full bg-primary px-1 font-mono text-[10px] font-bold leading-none text-primary-foreground"
              :class="{ 'theme-bounce-in': cartBounce }"
            >
              {{ cartCount > 99 ? '99+' : cartCount }}
            </span>
          </RouterLink>

          <!-- 登录 / 个人中心 -->
          <template v-if="userAuthStore.isAuthenticated">
            <RouterLink
              to="/me"
              class="hidden h-8 items-center gap-1.5 rounded-full bg-primary px-3.5 text-xs font-semibold text-primary-foreground transition-opacity hover:opacity-90 lg:inline-flex"
            >
              <User class="h-3.5 w-3.5" />
              <span>{{ t('navbar.personalCenter') }}</span>
            </RouterLink>
            <button
              type="button"
              class="hidden h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive lg:grid"
              :aria-label="t('navbar.logout')"
              :title="t('navbar.logout')"
              @click="userAuthStore.logout()"
            >
              <LogOut class="h-3.5 w-3.5" />
            </button>
          </template>
          <RouterLink
            v-else-if="!topActionsVisible"
            to="/auth/login"
            class="hidden h-8 items-center justify-center rounded-full bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 lg:inline-flex"
          >
            {{ t('navbar.login') }}
          </RouterLink>

          <!-- 移动端更多菜单 -->
          <button
            type="button"
            class="grid h-8 w-8 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground lg:hidden"
            :aria-label="t('navbar.more')"
            @click="showMobileMenu = !showMobileMenu"
          >
            <Menu class="h-4 w-4" />
          </button>
        </div>
      </header>
    </div>

    <!-- 移动端抽屉 -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-250 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="showMobileMenu"
          class="fixed inset-0 z-[60] bg-black/50 backdrop-blur-xs lg:hidden"
          @click="showMobileMenu = false"
        ></div>
      </Transition>

      <Transition
        enter-active-class="transition duration-250 ease-out"
        enter-from-class="translate-x-full"
        enter-to-class="translate-x-0"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="translate-x-0"
        leave-to-class="translate-x-full"
      >
        <div
          v-if="showMobileMenu"
          class="fixed bottom-0 right-0 top-0 z-[70] w-72 max-w-[82vw] overflow-y-auto border-l bg-card p-5 shadow-2xl lg:hidden"
        >
          <div class="mb-4 flex items-center justify-between border-b pb-3">
            <span class="font-mono text-xs font-semibold tracking-wider text-muted-foreground uppercase">{{ t('navbar.more') }}</span>
            <button
              type="button"
              class="grid h-8 w-8 place-items-center rounded-full bg-secondary text-foreground"
              @click="showMobileMenu = false"
            >
              <X class="h-4 w-4" />
            </button>
          </div>

          <div class="space-y-1">
            <template v-for="item in secondaryNavItems" :key="item.key">
              <RouterLink
                v-if="item.type === 'route'"
                :to="item.path"
                class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                active-class="!bg-primary/10 !font-semibold !text-primary"
                @click="showMobileMenu = false"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-75" />
                <span>{{ item.label }}</span>
              </RouterLink>
              <a
                v-else
                :href="item.path"
                :target="item.target"
                rel="noopener noreferrer"
                class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                @click="showMobileMenu = false"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0 opacity-75" />
                <span>{{ item.label }}</span>
              </a>
            </template>

            <RouterLink
              v-if="!userAuthStore.isAuthenticated"
              to="/guest/orders"
              class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
              @click="showMobileMenu = false"
            >
              <ClipboardList class="h-4 w-4 shrink-0 opacity-75" />
              <span>{{ t('navbar.guestOrders') }}</span>
            </RouterLink>

            <button
              v-if="userAuthStore.isAuthenticated"
              type="button"
              class="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left text-sm font-medium text-destructive transition-colors hover:bg-destructive/10"
              @click="userAuthStore.logout(); showMobileMenu = false"
            >
              <LogOut class="h-4 w-4 shrink-0 opacity-75" />
              <span>{{ t('navbar.logout') }}</span>
            </button>
          </div>

          <div class="mt-5 border-t pt-4">
            <span class="px-3 text-xs font-semibold text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
            <div class="mt-2 space-y-1">
              <button
                v-for="lang in languages"
                :key="lang.code"
                type="button"
                class="flex w-full items-center justify-between rounded-xl px-3 py-2 text-sm transition-colors hover:bg-secondary"
                :class="appStore.locale === lang.code ? 'font-semibold text-primary' : 'text-muted-foreground'"
                @click="changeLanguage(lang.code); showMobileMenu = false"
              >
                <span>{{ lang.name }}</span>
                <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-primary"></span>
              </button>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>

    <!-- 主内容区域 -->
    <main class="relative z-10 flex-1 pb-14 lg:pb-0">
      <slot />
    </main>

    <!-- 页脚：手机与桌面同为独立卡片，桌面宽度对齐商品列表 -->
    <footer class="prism-footer relative z-10 text-muted-foreground">
      <div class="at-container-wide mx-auto w-full px-4 pb-3.5 pt-[5px] lg:px-6 lg:pb-5 lg:pt-10">
        <div class="w-full rounded-[18px] bg-card px-4 pb-3 pt-3.5 shadow-[0_1px_2px_rgba(15,23,42,0.06),0_10px_28px_-14px_rgba(15,23,42,0.22)] dark:ring-1 dark:ring-inset dark:ring-white/[0.06] lg:rounded-[20px] lg:px-[30px] lg:pb-4 lg:pt-6 lg:shadow-[0_1px_2px_rgba(15,23,42,0.05),0_18px_44px_-28px_rgba(15,23,42,0.28)]">
          <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between lg:gap-10 lg:border-b lg:border-[rgba(15,23,42,0.075)] lg:pb-5">
          <!-- 品牌简介 -->
          <div class="flex min-w-0 items-center gap-2 lg:gap-3">
            <RouterLink to="/" class="inline-flex shrink-0 items-center gap-2 lg:gap-2.5">
              <img
                v-if="brandLogo"
                :src="brandLogo"
                :alt="brandSiteName"
                class="h-[22px] w-[22px] shrink-0 theme-logo-mark object-cover lg:h-6 lg:w-6"
              />
              <span
                v-else
                class="grid h-[22px] w-[22px] place-items-center theme-logo-mark bg-gradient-to-br from-indigo-500 to-cyan-400 text-[11px] font-extrabold text-white lg:h-6 lg:w-6 lg:text-[12px]"
              >
                {{ brandInitial }}
              </span>
              <span class="text-[14.5px] font-bold tracking-[-0.02em] text-foreground lg:hidden">{{ brandSiteName }}</span>
            </RouterLink>
            <div class="min-w-0">
              <div class="hidden text-[15px] font-bold tracking-[-0.02em] text-foreground lg:block">{{ brandSiteName }}</div>
            </div>
          </div>

          <!-- 快速导航 -->
          <div class="min-w-0">
            <ul class="flex flex-wrap gap-1.5 lg:justify-end lg:gap-2">
              <li v-for="item in quickLinks" :key="item.path">
                <RouterLink
                  :to="item.path"
                  class="inline-flex h-[26px] items-center rounded-full bg-secondary px-2.5 text-[11.5px] font-semibold transition-colors hover:text-foreground lg:h-[30px] lg:px-3.5 lg:text-[12.5px]"
                >
                  {{ t(item.label) }}
                </RouterLink>
              </li>
              <li v-if="!userAuthStore.isAuthenticated">
                <RouterLink
                  to="/guest/orders"
                  class="inline-flex h-[26px] items-center rounded-full bg-secondary px-2.5 text-[11.5px] font-semibold transition-colors hover:text-foreground lg:h-[30px] lg:px-3.5 lg:text-[12.5px]"
                >
                  {{ t('navbar.guestOrders') }}
                </RouterLink>
              </li>
            </ul>
          </div>

          <!-- 联系入口 -->
          <div v-if="hasContact" class="min-w-0 lg:ml-auto">
            <div class="flex flex-wrap gap-2">
              <a
                v-if="contact?.telegram"
                :href="contact.telegram"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Send class="h-3.5 w-3.5 text-primary" />
                <span>Telegram</span>
              </a>
              <a
                v-if="contact?.whatsapp"
                :href="contact.whatsapp"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <MessageCircle class="h-3.5 w-3.5 text-primary" />
                <span>WhatsApp</span>
              </a>
              <a
                v-if="contact?.email"
                :href="`mailto:${contact.email}`"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Mail class="h-3.5 w-3.5 text-primary" />
                <span>{{ t('footer.email') }}</span>
              </a>
              <a
                v-if="contact?.support_url"
                :href="contact.support_url"
                :target="contact.support_url.startsWith('https://') ? '_blank' : undefined"
                rel="noopener noreferrer"
                class="inline-flex h-8.5 items-center gap-2 rounded-[10px] border bg-background px-3 text-[12.5px] font-medium text-foreground/85 transition-colors hover:border-primary/40 hover:bg-secondary hover:text-foreground"
              >
                <Headphones class="h-3.5 w-3.5 text-primary" />
                <span>{{ t('footer.supportUrl') }}</span>
              </a>
            </div>
          </div>
        </div>

        <!-- 底部版权与条款 -->
        <div class="footer-legal mt-3 flex flex-wrap items-center justify-center gap-x-2 gap-y-1 border-t pt-2.5 text-[12px] text-muted-foreground lg:mt-0 lg:justify-between lg:border-t-0 lg:pt-3.5 lg:text-[12.5px]">
          <div class="contents lg:flex lg:items-center lg:gap-x-3">
            <span>&copy; {{ currentYear }} {{ brandSiteName }}<span class="hidden lg:inline">. {{ t('footer.rights') }}</span></span>
            <a
              href="https://github.com/lmx666wgb-max/dujiao-next-custom"
              target="_blank"
              rel="noopener noreferrer"
              :aria-label="`${brandSiteName} on GitHub`"
              class="hidden items-center gap-1 transition-colors hover:text-foreground lg:inline-flex"
            >
              <Github class="h-3.5 w-3.5" />
              <span>{{ brandSiteName }}</span>
            </a>
          </div>

          <div class="contents lg:flex lg:items-center lg:gap-x-5">
            <RouterLink to="/privacy" class="transition-colors hover:text-foreground">
              {{ t('footer.privacy') || 'Privacy Policy' }}
            </RouterLink>
            <RouterLink to="/terms" class="transition-colors hover:text-foreground">
              {{ t('footer.terms') || 'Terms of Service' }}
            </RouterLink>
            <a
              v-for="link in footerLinks"
              :key="link.name"
              :href="link.url || 'javascript:void(0)'"
              :target="link.url ? '_blank' : undefined"
              rel="noopener noreferrer"
              class="transition-colors hover:text-foreground"
            >
              {{ link.name }}
            </a>
          </div>
        </div>
        </div>
      </div>
    </footer>

    <BackToTop />
    <MobileBottomNav v-if="!hideMobileBottomNav" floating :custom-items="visibleBottomActionItems" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  ChevronDown,
  ClipboardList,
  Github,
  Headphones,
  Languages,
  LogOut,
  Mail,
  Menu,
  MessageCircle,
  Moon,
  Send,
  ShoppingCart,
  Sun,
  User,
  X,
} from 'lucide-vue-next'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import BackToTop from '../components/BackToTop.vue'
import MobileBottomNav from '../components/MobileBottomNav.vue'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useNavConfig, type NavItem } from '../../../features/navigation/useNavConfig'
import { useOverflowCollapse } from '../../../composables/useOverflowCollapse'
import { useFooterConfig } from '../../../features/navigation/useFooterConfig'
import { useFeatureFlags } from '../../../features/feature-flags/useFeatureFlags'
import { useTheme } from '../../../utils/theme'
import '../styles/prism.css'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const featureFlags = useFeatureFlags()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems, secondaryNavItems, topActionItems, topActionDisplayMode, bottomActionItems } = useNavConfig()
const {
  currentYear,
  brandSiteName,
  brandInitial,
  brandLogo,
  contact,
  hasContact,
  quickLinks,
  footerLinks,
} = useFooterConfig({ includeNotice: true, includeProducts: false })

const showMobileMenu = ref(false)
const langOpen = ref(false)
const cartBounce = ref(false)

/* 桌面端导航：空间够就全show，不够就把末尾几项收进「更多」 */
/* Prism 桌面端不单独露出「商品中心」，首页本身就是目录入口；手机端抽屉/其他模板不受影响 */
const desktopNavItems = computed(() => primaryNavItems.value.filter((item) => item.key !== 'products'))
const navRowRef = ref<HTMLElement | null>(null)
const navMoreBtnRef = ref<HTMLElement | null>(null)
const navMoreOpen = ref(false)
const { visibleCount: navVisibleCount, remeasure: remeasureNav } = useOverflowCollapse({
  rowRef: navRowRef,
  count: computed(() => desktopNavItems.value.length),
  moreRef: navMoreBtnRef,
  fallbackReserve: 74,
})
const navHiddenItems = computed(() => desktopNavItems.value.slice(navVisibleCount.value))
const isHomePath = (path: string) =>
  path === '/' || path === '/categories' || path.startsWith('/categories/') || path === '/products' || path.startsWith('/products/')
const isNavItemActive = (item: NavItem) =>
  item.type === 'route'
  && (item.path === '/' ? isHomePath(route.path) : route.path === item.path || route.path.startsWith(`${item.path}/`))
const navMoreActive = computed(() => navHiddenItems.value.some(isNavItemActive))

// 当前页高亮会加粗、宽度会变，切换路由后重新量一次
watch(() => route.fullPath, () => {
  void remeasureNav()
})

const mobileMediaQuery = typeof window !== 'undefined' ? window.matchMedia('(max-width: 1023px)') : null
const isMobileViewport = ref(mobileMediaQuery ? mobileMediaQuery.matches : true)

/** 快捷按钮显示范围：默认仅手机端；桌面端继续用原导航，避免重复入口 */
const topActionsVisible = computed(() => {
  if (!featureFlags.enabled('prism_top_actions')) return false
  if (topActionItems.value.length === 0) return false
  const mode = topActionDisplayMode.value
  if (mode === 'all') return true
  return mode === 'mobile' ? isMobileViewport.value : !isMobileViewport.value
})

const visibleBottomActionItems = computed(() =>
  featureFlags.enabled('prism_bottom_actions') ? bottomActionItems.value : [],
)

const hideMobileBottomNav = computed(() =>
  route.name === 'product-detail' || route.name === 'order-pickup' || route.name === 'guest-order-pickup',
)

const onMobileViewportChange = (event: MediaQueryListEvent) => {
  isMobileViewport.value = event.matches
}

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const currentLocaleLabel = computed(() => {
  if (appStore.locale === 'en-US') return 'EN'
  return appStore.locale === 'zh-TW' ? '繁' : '简'
})

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const cartCount = computed(() => cartStore.totalItems)

/** 登录类入口用实心主按钮，其余快捷按钮用描边胶囊 */
const isPrimaryAction = (path: string) => /\/auth\/login/.test(path)

/** 已登录后隐藏登录快捷按钮 */
const isTopActionHidden = (path: string) => userAuthStore.isAuthenticated && path === '/auth/login'

const isEditableElement = (target: EventTarget | null): boolean => {
  if (!(target instanceof HTMLElement)) return false
  if (target.isContentEditable) return true
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT'
}

/** 聚焦目录搜索中枢；若当前不在目录页则通过 history.state 携带意图，待目录挂载完成后再聚焦 */
const triggerQuickSearch = async () => {
  const catalogRouteNames = new Set(['home', 'products', 'category-products'])
  if (!catalogRouteNames.has(String(route.name || ''))) {
    await router.push({
      path: '/',
      state: { focusSearch: true },
    })
    return
  }
  window.dispatchEvent(new CustomEvent('prism:focus-search'))
}

const onGlobalKeydown = (e: KeyboardEvent) => {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    // 结算/支付页或正在表单内输入时不劫持快捷键，避免误跳导致已填表单丢失
    const routeName = String(route.name || '')
    if (routeName === 'checkout' || routeName === 'payment' || isEditableElement(e.target)) {
      return
    }
    e.preventDefault()
    void triggerQuickSearch()
  }
}

watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    window.setTimeout(() => { cartBounce.value = false }, 400)
  }
})

onMounted(() => {
  // Teleport 到 body 的浮层（弹窗/Toast/Select）依靠 body.prism-tokens 继承 Prism 令牌
  document.body.classList.add('prism-tokens')
  window.addEventListener('keydown', onGlobalKeydown)
  mobileMediaQuery?.addEventListener('change', onMobileViewportChange)
})

onUnmounted(() => {
  document.body.classList.remove('prism-tokens')
  window.removeEventListener('keydown', onGlobalKeydown)
  mobileMediaQuery?.removeEventListener('change', onMobileViewportChange)
})
</script>

<style scoped>
.scrollbar-hide {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
.scrollbar-hide::-webkit-scrollbar {
  display: none;
}

/* 手机端版权行：所有条目在同一行，靠中点分隔 */
@media (max-width: 1023px) {
  .footer-legal > div > * + *::before,
  .footer-legal > div + div > *:first-child::before {
    content: '·';
    margin-right: 6px;
    opacity: 0.45;
  }
}

/* 极窄屏（320）放不下一行：版权与政策拆成两行居中 */
@media (max-width: 359px) {
  .footer-legal {
    flex-direction: column;
    gap: 2px;
  }

  .footer-legal > div {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .footer-legal > div + div > *:first-child::before {
    content: none;
  }
}
</style>
