<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, RouterView, RouterLink } from 'vue-router'
import {
  LayoutDashboard,
  LogOut,
  ShoppingBag,
  CreditCard,
  Package,
  Users,
  FileText,
  BadgePercent,
  Settings,
  FolderTree,
  Boxes,
  KeyRound,
  Download,
  ListOrdered,
  WalletCards,
  ReceiptText,
  UserRound,
  Wallet,
  History,
  Images,
  Newspaper,
  Ticket,
  Gift,
  UserPlus,
  SlidersHorizontal,
  ShieldCheck,
  ScrollText,
  ChevronDown,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Home,
  Sun,
  Moon,
  Link,
  Truck,
  ClipboardCheck,
  Lock,
  Bot,
  Wifi,
  Send,
  Crown,
  BadgeDollarSign,
  Bell,
  ImageIcon,
  Palette,
} from 'lucide-vue-next'
import { Menu } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Sheet, SheetContent, SheetTitle } from '@/components/ui/sheet'
import { RefreshCw } from 'lucide-vue-next'
import SystemUpdateDialog from '@/components/SystemUpdateDialog.vue'
import { useAdminAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { applySiteIcon } from '@/utils/favicon'
import { getImageUrl } from '@/utils/image'
import { adminUrl } from '@/utils/adminBase'

interface NavGroupItem {
  label: string
  to: string
  permission?: string
  icon?: any
  featureFlagKey?: 'api_access' | 'reseller_console'
}

interface NavGroup {
  id: string
  label: string
  icon: any
  items: NavGroupItem[]
}

const NAV_GROUP_EXPANDED_STORAGE_KEY = 'admin_nav_group_expanded'
const SIDEBAR_COLLAPSED_STORAGE_KEY = 'admin_sidebar_collapsed'
const SIDEBAR_WIDTH_STORAGE_KEY = 'admin_sidebar_width'
const SIDEBAR_AUTO_COLLAPSE_WIDTH = 1280 // xl breakpoint
const SIDEBAR_DEFAULT_WIDTH = 248
const SIDEBAR_MIN_WIDTH = 240
const SIDEBAR_MAX_WIDTH = 360
const SIDEBAR_COLLAPSED_WIDTH = 64

const clampSidebarWidth = (value: number) => Math.min(SIDEBAR_MAX_WIDTH, Math.max(SIDEBAR_MIN_WIDTH, Math.round(value)))

const readSidebarWidth = () => {
  if (typeof window === 'undefined') {
    return SIDEBAR_DEFAULT_WIDTH
  }
  const raw = Number(localStorage.getItem(SIDEBAR_WIDTH_STORAGE_KEY))
  return Number.isFinite(raw) && raw > 0 ? clampSidebarWidth(raw) : SIDEBAR_DEFAULT_WIDTH
}

const readExpandedGroups = () => {
  if (typeof window === 'undefined') {
    return {}
  }
  const raw = localStorage.getItem(NAV_GROUP_EXPANDED_STORAGE_KEY)
  if (!raw) {
    return {}
  }
  try {
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') {
      return {}
    }
    const result: Record<string, boolean> = {}
    Object.entries(parsed).forEach(([key, value]) => {
      if (typeof value === 'boolean') {
        result[key] = value
      }
    })
    return result
  } catch {
    return {}
  }
}

const { t, locale } = useI18n()
const route = useRoute()
const authStore = useAdminAuthStore()
const isDark = ref(false)
type AccentKey = 'jade' | 'indigo' | 'clay' | 'amber'
const accent = ref<AccentKey>('jade')
const accentOptions: Array<{ value: AccentKey; label: string; swatch: string }> = [
  { value: 'jade', label: '松墨', swatch: '#0f6259' },
  { value: 'indigo', label: '靛青', swatch: '#40518c' },
  { value: 'clay', label: '赤陶', swatch: '#a65438' },
  { value: 'amber', label: '琥珀', swatch: '#87570d' },
]
const brandInitialFallback = computed(() => t('admin.brand').trim().slice(0, 1) || 'D')
const brandName = ref('')
const brandLogo = ref('')
const brandLogoFailed = ref(false)
const brandDisplayName = computed(() => brandName.value.trim() || t('admin.brand'))
const brandInitial = computed(() => brandDisplayName.value.trim().slice(0, 1) || brandInitialFallback.value)
const brandLogoUrl = computed(() => (brandLogo.value ? getImageUrl(brandLogo.value) : ''))
const hasBrandLogo = computed(() => Boolean(brandLogoUrl.value) && !brandLogoFailed.value)
const appVersion = ref('')
const siteUrl = ref('')

// 版本检测与一键升级的完整交互都在 SystemUpdateDialog 内，这里只负责开关
const updateCheckOpen = ref(false)

const navSearch = ref('')
const storefrontFeatureFlags = ref<Record<string, unknown>>({})
const isNavItemFeatureDisabled = (item: NavGroupItem) => (
  !!item.featureFlagKey && storefrontFeatureFlags.value[item.featureFlagKey] !== true
)
const loadStorefrontFeatureFlags = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'storefront_feature_flags' })
    const data = res.data?.data
    storefrontFeatureFlags.value = data && typeof data === 'object' ? data as Record<string, unknown> : {}
  } catch {
    storefrontFeatureFlags.value = {}
  }
}
const expandedGroups = ref<Record<string, boolean>>(readExpandedGroups())
const mobileNavOpen = ref(false)
const appearanceOpen = ref(false)
const sidebarCollapsed = ref(false)
const sidebarUserToggled = ref(false) // tracks if user manually toggled
const sidebarWidth = ref(readSidebarWidth())
const sidebarResizing = ref(false)
const sidebarResizeStartX = ref(0)
const sidebarResizeStartWidth = ref(SIDEBAR_DEFAULT_WIDTH)
const sidebarWidthStyle = computed(() => ({
  width: sidebarCollapsed.value ? `${SIDEBAR_COLLAPSED_WIDTH}px` : `${sidebarWidth.value}px`,
}))

// Close mobile nav on route change
watch(() => route.path, () => {
  mobileNavOpen.value = false
  appearanceOpen.value = false
})

const navGroups = computed<NavGroup[]>(() => {
  const groups: NavGroup[] = [
    {
      id: 'products',
      label: t('admin.navGroups.productManagement'),
      icon: Package,
      items: [
        {
          label: t('admin.navItems.productCategories'),
          to: '/categories',
          icon: FolderTree,
          permission: 'GET:/admin/categories',
        },
        {
          label: t('admin.navItems.productList'),
          to: '/products',
          icon: Boxes,
          permission: 'GET:/admin/products',
        },
        {
          label: t('admin.navItems.cardSecrets'),
          to: '/card-secrets',
          icon: KeyRound,
          permission: 'GET:/admin/card-secrets',
        },
        {
          label: t('admin.navItems.cardSecretImports'),
          to: '/card-secret-imports',
          icon: KeyRound,
          permission: 'GET:/admin/card-secrets',
        },
        {
          label: t('admin.navItems.cardSecretExports'),
          to: '/card-secret-exports',
          icon: Download,
          permission: 'GET:/admin/card-secrets',
        },
      ],
    },
    {
      id: 'orders',
      label: t('admin.navGroups.orderManagement'),
      icon: ShoppingBag,
      items: [
        {
          label: t('admin.navItems.orderList'),
          to: '/orders',
          icon: ListOrdered,
          permission: 'GET:/admin/orders',
        },
        {
          label: t('admin.navItems.deliveryTemplates'),
          to: '/delivery-templates',
          icon: FileText,
          permission: 'GET:/admin/delivery-templates',
        },
        {
          label: t('admin.navItems.orderRiskControl'),
          to: '/order-risk-control',
          icon: ShieldCheck,
          permission: 'GET:/admin/settings',
        },
        {
          label: t('admin.navItems.orderRefunds'),
          to: '/order-refunds',
          icon: ReceiptText,
          permission: 'GET:/admin/order-refunds',
        },
      ],
    },
    {
      id: 'payments',
      label: t('admin.navGroups.paymentManagement'),
      icon: CreditCard,
      items: [
        {
          label: t('admin.navItems.paymentChannels'),
          to: '/payment-channels',
          icon: WalletCards,
          permission: 'GET:/admin/payment-channels',
        },
        {
          label: t('admin.navItems.payments'),
          to: '/payments',
          icon: ReceiptText,
          permission: 'GET:/admin/payments',
        },
        {
          label: t('admin.navItems.callbackRoutes'),
          to: '/callback-routes',
          icon: Link,
          permission: 'GET:/admin/settings',
        },
      ],
    },
    {
      id: 'users',
      label: t('admin.navGroups.userManagement'),
      icon: Users,
      items: [
        {
          label: t('admin.navItems.userList'),
          to: '/users',
          icon: UserRound,
          permission: 'GET:/admin/users',
        },
        {
          label: t('admin.navItems.walletManagement'),
          to: '/wallet-recharges',
          icon: Wallet,
          permission: 'GET:/admin/wallet/recharges',
        },
        {
          label: t('admin.navItems.walletConfig'),
          to: '/wallet-config',
          icon: Wallet,
          permission: 'GET:/admin/settings',
        },
        {
          label: t('admin.navItems.userLoginLogs'),
          to: '/user-login-logs',
          icon: History,
          permission: 'GET:/admin/user-login-logs',
        },
        {
          label: t('admin.navItems.memberLevels'),
          to: '/member-levels',
          icon: Crown,
          permission: 'GET:/admin/member-levels',
        },
        {
          label: t('admin.navItems.userPrices'),
          to: '/user-prices',
          icon: BadgeDollarSign,
          permission: 'GET:/admin/member-user-prices',
        },
      ],
    },
    {
      id: 'articles',
      label: t('admin.navGroups.articleManagement'),
      icon: Newspaper,
      items: [
        {
          label: t('admin.navItems.articleList'),
          to: '/posts/blog',
          icon: FileText,
          permission: 'GET:/admin/posts',
        },
        {
          label: t('admin.navItems.postCategories'),
          to: '/posts/categories',
          icon: FolderTree,
          permission: 'GET:/admin/post-categories',
        },
      ],
    },
    {
      id: 'content',
      label: t('admin.navGroups.contentManagement'),
      icon: FileText,
      items: [
        {
          label: t('admin.navItems.banners'),
          to: '/banners',
          icon: Images,
          permission: 'GET:/admin/banners',
        },
        {
          label: t('admin.navItems.media'),
          to: '/media',
          icon: ImageIcon,
          permission: 'GET:/admin/media',
        },
        {
          label: t('admin.navItems.announcementList'),
          to: '/posts/notice',
          icon: Bell,
          permission: 'GET:/admin/posts',
        },
      ],
    },
    {
      id: 'marketing',
      label: t('admin.navGroups.marketingManagement'),
      icon: BadgePercent,
      items: [
        {
          label: t('admin.navItems.coupons'),
          to: '/coupons',
          icon: Ticket,
          permission: 'GET:/admin/coupons',
        },
        {
          label: t('admin.navItems.promotions'),
          to: '/promotions',
          icon: BadgePercent,
          permission: 'GET:/admin/promotions',
        },
        {
          label: t('admin.navItems.wholesalePrices'),
          to: '/wholesale-prices',
          icon: BadgePercent,
          permission: 'GET:/admin/products',
        },
        {
          label: t('admin.navItems.giftCards'),
          to: '/gift-cards',
          icon: Gift,
          permission: 'GET:/admin/gift-cards',
        },
        {
          label: t('admin.navItems.inviteCodes'),
          to: '/invite-codes',
          icon: UserPlus,
          permission: 'GET:/admin/invite-codes',
        },
      ],
    },
    {
      id: 'affiliate',
      label: t('admin.navGroups.affiliateManagement'),
      icon: BadgePercent,
      items: [
        {
          label: t('admin.navItems.affiliatesOverview'),
          to: '/affiliates/overview',
          icon: LayoutDashboard,
          permission: 'GET:/admin/affiliates/overview',
        },
        {
          label: t('admin.navItems.affiliatesSettings'),
          to: '/affiliates/settings',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/settings/affiliate',
        },
        {
          label: t('admin.navItems.affiliatesUsers'),
          to: '/affiliates/users',
          icon: Users,
          permission: 'GET:/admin/affiliates/users',
        },
        {
          label: t('admin.navItems.affiliatesCommissions'),
          to: '/affiliates/commissions',
          icon: ReceiptText,
          permission: 'GET:/admin/affiliates/commissions',
        },
        {
          label: t('admin.navItems.affiliatesWithdraws'),
          to: '/affiliates/withdraws',
          icon: WalletCards,
          permission: 'GET:/admin/affiliates/withdraws',
        },
      ],
    },
    {
      id: 'reseller',
      label: t('admin.navGroups.resellerManagement'),
      icon: Users,
      items: [
        {
          label: t('admin.navItems.resellerOperations'),
          to: '/resellers/operations',
          icon: LayoutDashboard,
          permission: 'GET:/admin/resellers/operations/overview',
          featureFlagKey: 'reseller_console',
        },
        {
          label: t('admin.navItems.resellerProfiles'),
          to: '/resellers/profiles',
          icon: Users,
          permission: 'GET:/admin/resellers/profiles',
        },
        {
          label: t('admin.navItems.resellerDomains'),
          to: '/resellers/domains',
          icon: Link,
          permission: 'GET:/admin/resellers/domains',
        },
        {
          label: t('admin.navItems.resellerSiteConfigs'),
          to: '/resellers/site-configs',
          icon: Settings,
          permission: 'GET:/admin/resellers/site-configs',
        },
        {
          label: t('admin.navItems.resellerProductSettings'),
          to: '/resellers/product-settings',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/resellers/product-settings',
        },
        {
          label: t('admin.navItems.resellerLedgerEntries'),
          to: '/resellers/ledger-entries',
          icon: ReceiptText,
          permission: 'GET:/admin/resellers/ledger-entries',
        },
        {
          label: t('admin.navItems.resellerBalanceAccounts'),
          to: '/resellers/balance-accounts',
          icon: Wallet,
          permission: 'GET:/admin/resellers/balance-accounts',
        },
        {
          label: t('admin.navItems.resellerWithdraws'),
          to: '/resellers/withdraws',
          icon: WalletCards,
          permission: 'GET:/admin/resellers/withdraws',
        },
      ],
    },
    {
      id: 'integration',
      label: t('admin.navGroups.integrationManagement'),
      icon: Link,
      items: [
        {
          label: t('admin.navItems.siteConnections'),
          to: '/site-connections',
          icon: Link,
          permission: 'GET:/admin/site-connections',
        },
        {
          label: t('admin.navItems.productMappings'),
          to: '/product-mappings',
          icon: Boxes,
          permission: 'GET:/admin/product-mappings',
        },
        {
          label: t('admin.navItems.procurementOrders'),
          to: '/procurement-orders',
          icon: Truck,
          permission: 'GET:/admin/procurement-orders',
        },
        {
          label: t('admin.navItems.reconciliation'),
          to: '/reconciliation',
          icon: ClipboardCheck,
          permission: 'GET:/admin/reconciliation/jobs',
        },
        {
          label: t('admin.navItems.apiCredentials'),
          to: '/api-credentials',
          icon: KeyRound,
          permission: 'GET:/admin/api-credentials',
          featureFlagKey: 'api_access',
        },
      ],
    },
    {
      id: 'telegramBot',
      label: t('admin.navGroups.telegramBot'),
      icon: Bot,
      items: [
        {
          label: t('admin.navItems.telegramBotOverview'),
          to: '/telegram-bot',
          icon: Bot,
          permission: 'GET:/admin/settings/telegram-bot',
        },
        {
          label: t('admin.navItems.telegramBotSettings'),
          to: '/telegram-bot/settings',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/settings/telegram-bot',
        },
        {
          label: t('admin.navItems.telegramBotHelpCenter'),
          to: '/telegram-bot/help-center',
          icon: ScrollText,
          permission: 'GET:/admin/settings/telegram-bot',
        },
        {
          label: t('admin.navItems.telegramBotMenuSettings'),
          to: '/telegram-bot/menu',
          icon: ListOrdered,
          permission: 'GET:/admin/settings/telegram-bot',
        },
        {
          label: t('admin.navItems.telegramBotStatus'),
          to: '/telegram-bot/status',
          icon: Wifi,
          permission: 'GET:/admin/settings/telegram-bot',
        },
        {
          label: t('admin.navItems.telegramBotChannelClients'),
          to: '/telegram-bot/channel-clients',
          icon: KeyRound,
          permission: 'GET:/admin/channel-clients',
        },
        {
          label: t('admin.navItems.telegramBotBroadcasts'),
          to: '/telegram-bot/broadcasts',
          icon: Send,
          permission: 'GET:/admin/telegram-bot/broadcasts',
        },
      ],
    },
    {
      id: 'sourceCollect',
      label: t('admin.navGroups.sourceCollectManagement'),
      icon: Package,
      items: [
        {
          label: t('admin.navItems.sourcePicker'),
          to: '/source-picker',
          icon: Package,
          permission: 'GET:/admin/source-goods',
        },
        {
          label: t('admin.navItems.sourceBindings'),
          to: '/source-bindings',
          icon: Link,
          permission: 'GET:/admin/source-bindings/products',
        },
        {
          label: t('admin.navItems.sourceImportSettings'),
          to: '/source-import-settings',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/source-import-settings',
        },
        {
          label: t('admin.navItems.sourceSites'),
          to: '/source-sites',
          icon: Wifi,
          permission: 'GET:/admin/source-sites',
        },
      ],
    },
    {
      id: 'system',
      label: t('admin.navGroups.systemSettings'),
      icon: Settings,
      items: [
        {
          label: t('admin.navItems.siteSettings'),
          to: '/settings',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/settings',
        },
        {
          label: t('admin.navItems.entryConfig'),
          to: '/entry-config',
          icon: SlidersHorizontal,
          permission: 'GET:/admin/settings',
        },
        {
          label: t('admin.navItems.notificationCenter'),
          to: '/settings/notifications',
          icon: Bell,
          permission: 'GET:/admin/settings/notification-center',
        },
        {
          label: t('admin.navItems.authz'),
          to: '/authz',
          icon: ShieldCheck,
          permission: 'GET:/admin/authz/roles',
        },
        {
          label: t('admin.navItems.authzAudit'),
          to: '/authz-audit-logs',
          icon: ScrollText,
          permission: 'GET:/admin/authz/audit-logs',
        },
        {
          label: t('admin.navItems.security'),
          to: '/security',
          icon: Lock,
        },
      ],
    },
  ]

  return groups
    .map((group) => ({
      ...group,
      items: group.items.filter((item) => authStore.hasPermission(item.permission)),
    }))
    .filter((group) => group.items.length > 0)
})

watch(
  navGroups,
  (groups) => {
    const next: Record<string, boolean> = {}
    groups.forEach((group) => {
      next[group.id] = expandedGroups.value[group.id] ?? true
    })
    expandedGroups.value = next
  },
  { immediate: true }
)

watch(
  expandedGroups,
  (value) => {
    if (typeof window === 'undefined') {
      return
    }
    localStorage.setItem(NAV_GROUP_EXPANDED_STORAGE_KEY, JSON.stringify(value))
  },
  { deep: true }
)

const normalizedSearch = computed(() => navSearch.value.trim().toLowerCase())
const dashboardNavLabel = computed(() => t('admin.navItems.dashboard'))

const mobileTabs = computed(() => {
  const tabs: Array<{ to: string; label: string; icon: any; permission?: string }> = [
    { to: '/', label: dashboardNavLabel.value, icon: LayoutDashboard },
    { to: '/orders', label: t('admin.navItems.orderList'), icon: ListOrdered, permission: 'GET:/admin/orders' },
    { to: '/products', label: t('admin.navItems.productList'), icon: Boxes, permission: 'GET:/admin/products' },
    { to: '/settings', label: t('admin.navItems.siteSettings'), icon: SlidersHorizontal, permission: 'GET:/admin/settings' },
  ]
  return tabs.filter((tab) => !tab.permission || authStore.hasPermission(tab.permission))
})

const showDashboardNav = computed(() => {
  const keyword = normalizedSearch.value
  if (!keyword) {
    return true
  }
  const label = dashboardNavLabel.value.toLowerCase()
  const groupLabel = t('admin.navGroups.dashboard').toLowerCase()
  return label.includes(keyword) || groupLabel.includes(keyword)
})

const filteredNavGroups = computed<NavGroup[]>(() => {
  const keyword = normalizedSearch.value
  if (!keyword) {
    return navGroups.value
  }
  const result: NavGroup[] = []
  navGroups.value.forEach((group) => {
    const groupMatched = group.label.toLowerCase().includes(keyword)
    const matchedItems = groupMatched
      ? group.items
      : group.items.filter((item) => item.label.toLowerCase().includes(keyword))
    if (matchedItems.length > 0) {
      result.push({
        ...group,
        items: matchedItems,
      })
    }
  })
  return result
})

const isGroupExpanded = (groupID: string) => {
  if (normalizedSearch.value) {
    return true
  }
  return expandedGroups.value[groupID] !== false
}

const toggleGroup = (groupID: string) => {
  expandedGroups.value[groupID] = !isGroupExpanded(groupID)
}

const splitNavTarget = (to: string) => {
  const [path, query = ''] = to.split('?')
  return { path, query }
}

const navQueryMatches = (query: string) => {
  if (!query) return true
  const params = new URLSearchParams(query)
  for (const [key, value] of params.entries()) {
    const routeValue = route.query[key]
    const normalized = Array.isArray(routeValue) ? routeValue[0] : routeValue
    if (String(normalized ?? '') !== value) return false
  }
  return true
}

const isItemActive = (to: string) => {
  const target = splitNavTarget(to)
  if (target.path === '/') {
    return route.path === '/'
  }
  if (target.query) {
    return route.path === target.path && navQueryMatches(target.query)
  }
  // 精确匹配优先：如果当前路由被其他更具体的导航项精确匹配，则前缀匹配项不应高亮
  if (route.path === target.path) {
    for (const group of navGroups.value) {
      for (const item of group.items) {
        const other = splitNavTarget(item.to)
        if (item.to !== to && other.path === route.path && other.query && navQueryMatches(other.query)) {
          return false
        }
      }
    }
    return true
  }
  if (!route.path.startsWith(`${target.path}/`)) return false
  // 前缀匹配时，检查是否有其他导航项精确匹配当前路由
  for (const group of navGroups.value) {
    for (const item of group.items) {
      const other = splitNavTarget(item.to)
      if (item.to !== to && route.path === other.path && (!other.query || navQueryMatches(other.query))) return false
    }
  }
  return true
}

const applyTheme = (theme: 'light' | 'dark') => {
  isDark.value = theme === 'dark'
  const root = document.documentElement
  root.dataset.mode = theme
  if (theme === 'dark') {
    root.classList.add('dark')
  } else {
    root.classList.remove('dark')
  }
  localStorage.setItem('admin_theme', theme)
}

const applyAccent = (value: AccentKey) => {
  accent.value = value
  document.documentElement.dataset.accent = value
  localStorage.setItem('admin_accent', value)
}

const applyLocale = (value: string) => {
  locale.value = value
  localStorage.setItem('admin_locale', value)
}

const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
  sidebarUserToggled.value = true
  localStorage.setItem(SIDEBAR_COLLAPSED_STORAGE_KEY, String(sidebarCollapsed.value))
}

const persistSidebarWidth = () => {
  if (typeof window !== 'undefined') {
    localStorage.setItem(SIDEBAR_WIDTH_STORAGE_KEY, String(sidebarWidth.value))
  }
}

const applySidebarWidth = (value: number) => {
  sidebarWidth.value = clampSidebarWidth(value)
}

const stopSidebarResize = () => {
  if (!sidebarResizing.value) return
  sidebarResizing.value = false
  persistSidebarWidth()
  document.body.classList.remove('sidebar-resizing')
  window.removeEventListener('pointermove', handleSidebarResize)
  window.removeEventListener('pointerup', stopSidebarResize)
  window.removeEventListener('pointercancel', stopSidebarResize)
}

const handleSidebarResize = (event: PointerEvent) => {
  if (!sidebarResizing.value) return
  applySidebarWidth(sidebarResizeStartWidth.value + event.clientX - sidebarResizeStartX.value)
}

const startSidebarResize = (event: PointerEvent) => {
  if (event.button !== 0 || sidebarCollapsed.value) return
  event.preventDefault()
  sidebarResizing.value = true
  sidebarResizeStartX.value = event.clientX
  sidebarResizeStartWidth.value = sidebarWidth.value
  document.body.classList.add('sidebar-resizing')
  window.addEventListener('pointermove', handleSidebarResize)
  window.addEventListener('pointerup', stopSidebarResize)
  window.addEventListener('pointercancel', stopSidebarResize)
}

const nudgeSidebarWidth = (delta: number) => {
  if (sidebarCollapsed.value) return
  applySidebarWidth(sidebarWidth.value + delta)
  persistSidebarWidth()
}

const resetSidebarWidth = () => {
  if (sidebarCollapsed.value) return
  sidebarWidth.value = SIDEBAR_DEFAULT_WIDTH
  persistSidebarWidth()
}

const handleResize = () => {
  if (sidebarUserToggled.value) return
  sidebarCollapsed.value = window.innerWidth < SIDEBAR_AUTO_COLLAPSE_WIDTH
}

const handleLogout = () => {
  authStore.logout()
  // 必须走 adminUrl()：后台可被挂到运行时任意 web.admin_path 前缀下，
  // 硬编码 '/login' 会跳出后台落到用户前台 SPA 的兜底路由上。
  window.location.href = adminUrl('/login')
}

onMounted(() => {
  const savedTheme = localStorage.getItem('admin_theme')
  if (savedTheme === 'light' || savedTheme === 'dark') {
    applyTheme(savedTheme)
  } else {
    const prefersDark = window.matchMedia?.('(prefers-color-scheme: dark)').matches
    applyTheme(prefersDark ? 'dark' : 'light')
  }

  const savedAccent = localStorage.getItem('admin_accent')
  if (savedAccent && accentOptions.some((item) => item.value === savedAccent)) {
    applyAccent(savedAccent as AccentKey)
  }

  const savedLocale = localStorage.getItem('admin_locale')
  if (savedLocale) {
    applyLocale(savedLocale)
  }

  // Initialize sidebar collapse state
  const savedCollapsed = localStorage.getItem(SIDEBAR_COLLAPSED_STORAGE_KEY)
  if (savedCollapsed !== null) {
    sidebarCollapsed.value = savedCollapsed === 'true'
    sidebarUserToggled.value = true
  } else {
    // Auto-collapse on medium screens
    sidebarCollapsed.value = window.innerWidth < SIDEBAR_AUTO_COLLAPSE_WIDTH
  }
  window.addEventListener('resize', handleResize)

  // Fetch app version and site URL
  adminAPI.getPublicConfig().then((res) => {
    const payload = res.data?.data
    applySiteIcon(payload?.brand?.site_icon)
    brandName.value = String(payload?.brand?.site_name || '').trim()
    brandLogo.value = String(payload?.brand?.site_logo || '').trim()
    brandLogoFailed.value = false
    const ver = payload?.app_version
    if (typeof ver === 'string') {
      appVersion.value = ver
    }
    const url = payload?.brand?.site_url
    if (typeof url === 'string' && url) {
      siteUrl.value = url
    }
  }).catch(() => {})

  void loadStorefrontFeatureFlags()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  stopSidebarResize()
})
</script>

<template>
  <div class="paper-shell text-foreground">
    <div class="flex min-h-screen">
      <!-- Desktop sidebar -->
      <aside
        class="paper-sidebar relative hidden shrink-0 flex-col md:flex sticky top-0 h-screen"
        :class="sidebarResizing ? '' : 'transition-[width] duration-200 ease-out'"
        :style="sidebarWidthStyle"
      >
        <div class="py-5" :class="sidebarCollapsed ? 'px-2' : 'px-4'">
          <div v-if="!sidebarCollapsed" class="flex items-center gap-3">
            <div class="paper-brand-mark overflow-hidden" :class="{ 'paper-brand-mark--logo': hasBrandLogo }" :title="brandDisplayName">
              <img v-if="hasBrandLogo" :src="brandLogoUrl" alt="" class="h-full w-full object-contain" @error="brandLogoFailed = true" />
              <span v-else>{{ brandInitial }}</span>
            </div>
            <div class="min-w-0">
              <div class="paper-brand-name truncate" :title="brandDisplayName">{{ brandDisplayName }}</div>
              <div class="paper-brand-sub truncate" :title="t('admin.layout.controlRoom')">{{ t('admin.layout.controlRoom') }}</div>
            </div>
          </div>
          <div v-else class="paper-brand-mark mx-auto overflow-hidden" :class="{ 'paper-brand-mark--logo': hasBrandLogo }" :title="brandDisplayName">
            <img v-if="hasBrandLogo" :src="brandLogoUrl" alt="" class="h-full w-full object-contain" @error="brandLogoFailed = true" />
            <span v-else>{{ brandInitial }}</span>
          </div>
        </div>
        <div v-if="!sidebarCollapsed" class="px-3 pb-3">
          <Input
            v-model="navSearch"
            class="paper-input h-8 text-xs"
            :placeholder="t('admin.navSearch.placeholder')"
          />
        </div>
        <nav class="pb-3 space-y-2 flex-1 overflow-y-auto" :class="sidebarCollapsed ? 'px-1.5' : 'px-3'">
          <!-- Expanded mode -->
          <template v-if="!sidebarCollapsed">
            <RouterLink
              v-if="showDashboardNav"
              to="/"
              class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors"
              :class="isItemActive('/') ? 'paper-nav-active' : 'text-muted-foreground hover:text-foreground hover:bg-secondary/70'"
            >
              <LayoutDashboard class="h-4 w-4 shrink-0" />
              <span>{{ dashboardNavLabel }}</span>
            </RouterLink>
            <div
              v-if="!showDashboardNav && filteredNavGroups.length === 0"
              class="rounded-lg border border-dashed border-border px-3 py-4 text-xs text-muted-foreground"
            >
              {{ t('admin.navSearch.empty') }}
            </div>
            <div v-for="group in filteredNavGroups" :key="group.id" class="space-y-1">
              <button
                type="button"
                class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-sm transition-colors hover:bg-secondary/70"
                :class="isGroupExpanded(group.id) ? 'bg-secondary/40 text-foreground' : 'text-foreground'"
                @click="toggleGroup(group.id)"
              >
                <div class="flex min-w-0 items-center gap-3">
                  <component :is="group.icon" class="h-4 w-4 shrink-0" />
                  <span class="truncate">{{ group.label }}</span>
                </div>
                <component
                  :is="isGroupExpanded(group.id) ? ChevronDown : ChevronRight"
                  class="h-4 w-4 shrink-0 text-muted-foreground"
                />
              </button>
              <div v-show="isGroupExpanded(group.id)" class="space-y-1 pl-9">
                <RouterLink
                  v-for="item in group.items"
                  :key="`${group.id}-${item.to}`"
                  :to="item.to"
                  class="flex items-center gap-2 rounded-lg px-3 py-2 text-sm transition-colors"
                  :class="isItemActive(item.to) ? 'paper-nav-active' : 'text-muted-foreground hover:bg-secondary/70 hover:text-foreground'"
                >
                  <component v-if="item.icon" :is="item.icon" class="h-3.5 w-3.5 shrink-0" />
                  <span class="truncate">{{ item.label }}</span>
                  <span
                    v-if="isNavItemFeatureDisabled(item)"
                    class="ml-auto shrink-0 rounded-full border border-border bg-muted/50 px-1.5 py-0.5 text-[10px] leading-none text-muted-foreground"
                  >
                    {{ t('admin.featureFlags.disabledTag') }}
                  </span>
                </RouterLink>
              </div>
            </div>
          </template>
          <!-- Collapsed mode: icon-only -->
          <template v-else>
            <RouterLink
              to="/"
              class="flex items-center justify-center rounded-lg p-2 transition-colors"
              :class="isItemActive('/') ? 'paper-nav-active' : 'text-muted-foreground hover:text-foreground hover:bg-secondary/70'"
              :title="dashboardNavLabel"
            >
              <LayoutDashboard class="h-4 w-4 shrink-0" />
            </RouterLink>
            <template v-for="group in navGroups" :key="`collapsed-${group.id}`">
              <div class="my-1 border-t border-border/50" />
              <RouterLink
                v-for="item in group.items"
                :key="`collapsed-${group.id}-${item.to}`"
                :to="item.to"
                class="flex items-center justify-center rounded-lg p-2 transition-colors"
                :class="isItemActive(item.to) ? 'paper-nav-active' : 'text-muted-foreground hover:text-foreground hover:bg-secondary/70'"
                :title="item.label"
              >
                <component v-if="item.icon" :is="item.icon" class="h-4 w-4 shrink-0" />
              </RouterLink>
            </template>
          </template>
        </nav>
        <!-- Collapse toggle button -->
        <div class="border-t border-border">
          <div v-if="!sidebarCollapsed" class="px-6 py-3 text-ui-xs text-muted-foreground space-y-1">
            <p>© {{ new Date().getFullYear() }} 喵喵小店 <span v-if="appVersion" class="text-muted-foreground">{{ appVersion }}</span></p>
            <a
              href="https://github.com/lmx666wgb-max/dujiao-next-custom"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center gap-1 underline-offset-2 hover:underline"
            >
              <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                <path d="M12 .5C5.648.5.5 5.648.5 12c0 5.084 3.292 9.4 7.86 10.922.575.106.784-.25.784-.556 0-.273-.01-1-.016-1.962-3.197.694-3.872-1.54-3.872-1.54-.522-1.326-1.274-1.678-1.274-1.678-1.042-.713.079-.699.079-.699 1.152.081 1.758 1.183 1.758 1.183 1.024 1.755 2.688 1.248 3.343.954.104-.742.401-1.248.73-1.535-2.552-.29-5.236-1.276-5.236-5.678 0-1.254.448-2.28 1.182-3.084-.118-.29-.512-1.457.112-3.04 0 0 .964-.308 3.158 1.178a10.98 10.98 0 0 1 2.876-.387c.976.004 1.96.132 2.878.387 2.192-1.486 3.154-1.178 3.154-1.178.626 1.583.232 2.75.114 3.04.736.804 1.18 1.83 1.18 3.084 0 4.413-2.688 5.384-5.248 5.668.412.354.78 1.052.78 2.12 0 1.53-.014 2.764-.014 3.14 0 .31.206.668.79.554C20.212 21.396 23.5 17.083 23.5 12 23.5 5.648 18.352.5 12 .5Z" />
              </svg>
              <span>GitHub</span>
            </a>
          </div>
          <button
            type="button"
            class="flex w-full items-center justify-center py-3 text-muted-foreground hover:text-foreground hover:bg-secondary/70 transition-colors"
            @click="toggleSidebar"
            :title="sidebarCollapsed ? t('admin.layout.expandSidebar') : t('admin.layout.collapseSidebar')"
          >
            <ChevronsLeft v-if="!sidebarCollapsed" class="h-4 w-4" />
            <ChevronsRight v-else class="h-4 w-4" />
          </button>
        </div>
        <button
          v-if="!sidebarCollapsed"
          type="button"
          class="group absolute -right-1 top-0 z-20 flex h-full w-2 cursor-col-resize touch-none items-center justify-center bg-transparent focus:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          role="separator"
          aria-orientation="vertical"
          :aria-label="t('admin.layout.resizeSidebar')"
          :aria-valuemin="SIDEBAR_MIN_WIDTH"
          :aria-valuemax="SIDEBAR_MAX_WIDTH"
          :aria-valuenow="sidebarWidth"
          :title="t('admin.layout.resizeSidebar')"
          @pointerdown="startSidebarResize"
          @keydown.left.prevent="nudgeSidebarWidth(-8)"
          @keydown.right.prevent="nudgeSidebarWidth(8)"
          @keydown.home.prevent="applySidebarWidth(SIDEBAR_MIN_WIDTH); persistSidebarWidth()"
          @keydown.end.prevent="applySidebarWidth(SIDEBAR_MAX_WIDTH); persistSidebarWidth()"
          @dblclick="resetSidebarWidth"
        >
          <span class="h-full w-px bg-border transition-colors group-hover:bg-[var(--paper-accent)] group-focus-visible:bg-[var(--paper-accent)]"></span>
        </button>
      </aside>

      <!-- Mobile sidebar (Sheet) -->
      <Sheet v-model:open="mobileNavOpen">
        <SheetContent side="left" class="w-72 p-0 flex flex-col">
          <SheetTitle class="sr-only">{{ t('admin.layout.navigation') }}</SheetTitle>
          <div class="px-4 py-5">
            <div class="flex items-center gap-3">
              <div class="paper-brand-mark overflow-hidden" :class="{ 'paper-brand-mark--logo': hasBrandLogo }" :title="brandDisplayName">
                <img v-if="hasBrandLogo" :src="brandLogoUrl" alt="" class="h-full w-full object-contain" @error="brandLogoFailed = true" />
                <span v-else>{{ brandInitial }}</span>
              </div>
              <div class="min-w-0">
                <div class="paper-brand-name truncate" :title="brandDisplayName">{{ brandDisplayName }}</div>
                <div class="paper-brand-sub truncate">{{ t('admin.layout.controlRoom') }}</div>
              </div>
            </div>
          </div>
          <div class="px-3 pb-3">
            <Input
              v-model="navSearch"
              class="paper-input h-8 text-xs"
              :placeholder="t('admin.navSearch.placeholder')"
            />
          </div>
          <nav class="px-3 pb-3 space-y-2 flex-1 overflow-y-auto">
            <RouterLink
              v-if="showDashboardNav"
              to="/"
              class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors"
              :class="isItemActive('/') ? 'paper-nav-active' : 'text-muted-foreground hover:text-foreground hover:bg-secondary/70'"
            >
              <LayoutDashboard class="h-4 w-4 shrink-0" />
              <span>{{ dashboardNavLabel }}</span>
            </RouterLink>
            <div
              v-if="!showDashboardNav && filteredNavGroups.length === 0"
              class="rounded-lg border border-dashed border-border px-3 py-4 text-xs text-muted-foreground"
            >
              {{ t('admin.navSearch.empty') }}
            </div>
            <div v-for="group in filteredNavGroups" :key="`mobile-${group.id}`" class="space-y-1">
              <button
                type="button"
                class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-sm transition-colors hover:bg-secondary/70"
                :class="isGroupExpanded(group.id) ? 'bg-secondary/40 text-foreground' : 'text-foreground'"
                @click="toggleGroup(group.id)"
              >
                <div class="flex min-w-0 items-center gap-3">
                  <component :is="group.icon" class="h-4 w-4 shrink-0" />
                  <span class="truncate">{{ group.label }}</span>
                </div>
                <component
                  :is="isGroupExpanded(group.id) ? ChevronDown : ChevronRight"
                  class="h-4 w-4 shrink-0 text-muted-foreground"
                />
              </button>
              <div v-show="isGroupExpanded(group.id)" class="space-y-1 pl-9">
                <RouterLink
                  v-for="item in group.items"
                  :key="`mobile-${group.id}-${item.to}`"
                  :to="item.to"
                  class="flex items-center gap-2 rounded-lg px-3 py-2 text-sm transition-colors"
                  :class="isItemActive(item.to) ? 'paper-nav-active' : 'text-muted-foreground hover:bg-secondary/70 hover:text-foreground'"
                >
                  <component v-if="item.icon" :is="item.icon" class="h-3.5 w-3.5 shrink-0" />
                  <span class="truncate">{{ item.label }}</span>
                  <span
                    v-if="isNavItemFeatureDisabled(item)"
                    class="ml-auto shrink-0 rounded-full border border-border bg-muted/50 px-1.5 py-0.5 text-[10px] leading-none text-muted-foreground"
                  >
                    {{ t('admin.featureFlags.disabledTag') }}
                  </span>
                </RouterLink>
              </div>
            </div>
          </nav>
          <div class="mx-4 mb-3 rounded-xl border border-border bg-card/60 px-3 py-3">
            <div class="paper-overline mb-2">外观</div>
            <div class="flex items-center justify-between gap-3">
              <div class="paper-theme-seg" role="group" :aria-label="t('admin.layout.appearance')">
                <button
                  type="button"
                  class="paper-theme-btn"
                  :class="{ on: !isDark }"
                  :aria-pressed="!isDark"
                  @click="applyTheme('light')"
                >
                  <Sun class="h-3 w-3" aria-hidden="true" />
                  <span>{{ t('admin.layout.themePaper') }}</span>
                </button>
                <button
                  type="button"
                  class="paper-theme-btn"
                  :class="{ on: isDark }"
                  :aria-pressed="isDark"
                  @click="applyTheme('dark')"
                >
                  <Moon class="h-3 w-3" aria-hidden="true" />
                  <span>{{ t('admin.layout.themeInk') }}</span>
                </button>
              </div>
              <div class="paper-accent-dots" role="group" :aria-label="t('admin.layout.accent')">
                <button
                  v-for="option in accentOptions"
                  :key="`mobile-${option.value}`"
                  type="button"
                  class="paper-accent-dot"
                  :class="{ on: accent === option.value }"
                  :data-accent-set="option.value"
                  :style="{ background: option.swatch }"
                  :title="option.label"
                  :aria-label="option.label"
                  :aria-pressed="accent === option.value"
                  @click="applyAccent(option.value)"
                />
              </div>
            </div>
          </div>
          <div class="px-6 py-4 border-t border-border text-ui-xs text-muted-foreground space-y-1">
            <p>© {{ new Date().getFullYear() }} 喵喵小店 <span v-if="appVersion" class="text-muted-foreground">{{ appVersion }}</span></p>
          </div>
        </SheetContent>
      </Sheet>

      <div class="flex-1 flex flex-col min-w-0">
        <header class="paper-topbar sticky top-0 z-30 flex h-16 items-center justify-between px-4 md:px-8 gap-2">
          <div class="flex items-center gap-3">
            <Button size="icon-sm" variant="ghost" class="md:hidden" :title="t('admin.layout.openMenu')" :aria-label="t('admin.layout.openMenu')" @click="mobileNavOpen = true">
              <Menu class="h-5 w-5" aria-hidden="true" />
            </Button>
            <div class="flex items-center gap-2 md:hidden">
              <div class="paper-brand-mark overflow-hidden" :class="{ 'paper-brand-mark--logo': hasBrandLogo }" :title="brandDisplayName">
                <img v-if="hasBrandLogo" :src="brandLogoUrl" alt="" class="h-full w-full object-contain" @error="brandLogoFailed = true" />
                <span v-else>{{ brandInitial }}</span>
              </div>
              <span class="hidden truncate text-sm font-semibold text-foreground min-[430px]:inline" :title="brandDisplayName">{{ brandDisplayName }}</span>
            </div>
            <Button
              size="icon-sm"
              variant="ghost"
              class="hidden md:inline-flex"
              @click="toggleSidebar"
              :title="sidebarCollapsed ? t('admin.layout.expandSidebar') : t('admin.layout.collapseSidebar')"
            >
              <ChevronsRight v-if="sidebarCollapsed" class="h-4 w-4" />
              <ChevronsLeft v-else class="h-4 w-4" />
            </Button>
            <div class="text-sm text-muted-foreground hidden sm:block">{{ t('admin.layout.workspace') }}</div>
          </div>
          <div class="flex items-center gap-1.5 md:gap-2">
            <Button
              size="icon-sm"
              variant="ghost"
              class="md:hidden"
              :title="t('admin.layout.appearance')"
              :aria-label="t('admin.layout.appearance')"
              @click="appearanceOpen = true"
            >
              <Palette class="h-4 w-4" />
            </Button>
            <Select
              :model-value="locale"
              @update:modelValue="(value) => { if (value) applyLocale(String(value)) }"
            >
              <SelectTrigger class="h-8 w-[100px] md:w-[140px] text-xs" :aria-label="t('admin.layout.language')">
                <SelectValue :placeholder="t('admin.common.lang.zhCN')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="zh-CN">{{ t('admin.common.lang.zhCN') }}</SelectItem>
                <SelectItem value="zh-TW">{{ t('admin.common.lang.zhTW') }}</SelectItem>
                <SelectItem value="en-US">{{ t('admin.common.lang.enUS') }}</SelectItem>
              </SelectContent>
            </Select>
            <div class="paper-appearance">
              <div class="paper-theme-seg" role="group" :aria-label="t('admin.layout.appearance')">
                <button
                  type="button"
                  class="paper-theme-btn"
                  :class="{ on: !isDark }"
                  :aria-pressed="!isDark"
                  :title="t('admin.layout.switchToLight')"
                  @click="applyTheme('light')"
                >
                  <Sun class="h-3 w-3" aria-hidden="true" />
                  <span>{{ t('admin.layout.themePaper') }}</span>
                </button>
                <button
                  type="button"
                  class="paper-theme-btn"
                  :class="{ on: isDark }"
                  :aria-pressed="isDark"
                  :title="t('admin.layout.switchToDark')"
                  @click="applyTheme('dark')"
                >
                  <Moon class="h-3 w-3" aria-hidden="true" />
                  <span>{{ t('admin.layout.themeInk') }}</span>
                </button>
              </div>
              <div class="paper-accent-dots" role="group" :aria-label="t('admin.layout.accent')">
                <button
                  v-for="option in accentOptions"
                  :key="option.value"
                  type="button"
                  class="paper-accent-dot"
                  :class="{ on: accent === option.value }"
                  :data-accent-set="option.value"
                  :style="{ background: option.swatch }"
                  :title="option.label"
                  :aria-label="option.label"
                  :aria-pressed="accent === option.value"
                  @click="applyAccent(option.value)"
                />
              </div>
            </div>
            <Button
              size="icon-sm"
              variant="outline"
              class="hidden md:inline-flex"
              :title="t('admin.updateCheck.button')"
              @click="updateCheckOpen = true"
            >
              <RefreshCw class="h-4 w-4" />
            </Button>
            <a v-if="siteUrl" :href="siteUrl" target="_blank" rel="noopener noreferrer" class="hidden md:inline-flex">
              <Button size="icon-sm" variant="outline" :title="t('admin.layout.homePage')">
                <Home class="h-4 w-4" />
              </Button>
            </a>
            <Button variant="outline" size="sm" class="gap-2" @click="handleLogout">
              <LogOut class="h-4 w-4" />
              <span class="hidden sm:inline">{{ t('admin.common.logout') }}</span>
            </Button>
          </div>
        </header>
        <main class="paper-main min-w-0 flex-1 overflow-x-hidden px-4 py-5 md:px-8 md:py-7">
          <div class="min-w-0">
            <RouterView />
          </div>
        </main>
      </div>
    </div>

    <nav class="paper-tabbar md:hidden" :aria-label="t('admin.layout.navigation')">
      <RouterLink
        v-for="tab in mobileTabs"
        :key="`mobile-tab-${tab.to}`"
        :to="tab.to"
        class="paper-tab"
        :class="{ on: isItemActive(tab.to) }"
      >
        <span class="paper-tab-icon">
          <component :is="tab.icon" class="h-4 w-4" />
        </span>
        <span class="truncate">{{ tab.label }}</span>
      </RouterLink>
    </nav>

    <Sheet v-model:open="appearanceOpen">
      <SheetContent side="bottom" class="paper-appearance-sheet p-0">
        <SheetTitle class="sr-only">{{ t('admin.layout.appearance') }}</SheetTitle>
        <div class="paper-sheet-handle" />
        <div class="px-5 pb-5 pt-3">
          <div>
            <div class="text-base font-semibold text-foreground">{{ t('admin.layout.appearance') }}</div>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.layout.appearanceHint') }}</p>
          </div>
          <div class="mt-4 grid grid-cols-2 gap-2.5">
            <button
              type="button"
              class="paper-theme-preview"
              :class="{ on: !isDark }"
              :aria-pressed="!isDark"
              @click="applyTheme('light')"
            >
              <span class="paper-theme-mini light">
                <span /><span /><span />
              </span>
              <span class="text-xs font-medium">纸质</span>
            </button>
            <button
              type="button"
              class="paper-theme-preview"
              :class="{ on: isDark }"
              :aria-pressed="isDark"
              @click="applyTheme('dark')"
            >
              <span class="paper-theme-mini dark">
                <span /><span /><span />
              </span>
              <span class="text-xs font-medium">曜黑</span>
            </button>
          </div>
          <div class="mt-4">
            <div class="paper-overline mb-2">{{ t('admin.layout.accent') }}</div>
            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="option in accentOptions"
                :key="`appearance-accent-${option.value}`"
                type="button"
                class="paper-accent-option"
                :class="{ on: accent === option.value }"
                :aria-pressed="accent === option.value"
                @click="applyAccent(option.value)"
              >
                <span class="paper-accent-dot" :style="{ background: option.swatch }" />
                <span class="text-xs font-medium">{{ option.label }}</span>
              </button>
            </div>
          </div>
          <Button class="mt-5 h-10 w-full" @click="appearanceOpen = false">{{ t('admin.layout.done') }}</Button>
        </div>
      </SheetContent>
    </Sheet>

    <SystemUpdateDialog v-model:open="updateCheckOpen" />
  </div>
</template>
