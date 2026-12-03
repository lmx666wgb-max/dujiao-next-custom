<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ChevronsUpDown,
  ExternalLink,
  Home,
  Image as ImageIcon,
  Link2,
  Plus,
  ShoppingCart,
  Trash2,
  User,
} from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'
import { getImageUrl } from '@/utils/image'
import MediaPicker from '@/components/admin/MediaPicker.vue'
import { actionIconPresets } from './components/actionIcons'

type SupportedLanguage = 'zh-CN' | 'zh-TW' | 'en-US'
type LinkType = 'internal' | 'external'
type DisplayMode = 'mobile' | 'desktop' | 'all'

interface TopActionItem {
  id: number
  title: Record<SupportedLanguage, string>
  link_type: LinkType
  url: string
  target: '_self' | '_blank'
  enabled: boolean
}

interface BottomActionItem extends TopActionItem {
  icon: string
}

interface ProductCenterCardConfig {
  enabled: boolean
  title: Record<SupportedLanguage, string>
  description: Record<SupportedLanguage, string>
  image: string
  link_type: LinkType
  url: string
  target: '_self' | '_blank'
  display_mode: DisplayMode
}

const { t, locale } = useI18n()
const supportedLanguages: SupportedLanguage[] = ['zh-CN', 'zh-TW', 'en-US']
const currentLang = computed<SupportedLanguage>(() =>
  supportedLanguages.includes(locale.value as SupportedLanguage)
    ? (locale.value as SupportedLanguage)
    : 'zh-CN',
)

const MAX_TOP_ITEMS = 3
const MAX_BOTTOM_ITEMS = 2
const TITLE_MAX = 12
const DESC_MAX = 24

const internalTargets = [
  { value: '/guest/orders', label: '游客查单 / 我的订单' },
  { value: '/auth/login', label: '登录 / 注册' },
  { value: '/notice', label: '公告列表' },
  { value: '/products', label: '商品中心' },
  { value: '/blog', label: '博客' },
  { value: '/about', label: '关于我们' },
  { value: '/me', label: '会员中心' },
  { value: '/cart', label: '购物车' },
]

const displayOptions: Array<{ value: DisplayMode; label: string }> = [
  { value: 'mobile', label: '仅手机' },
  { value: 'desktop', label: '仅电脑' },
  { value: 'all', label: '手机 + 电脑' },
]

const emptyTitle = (): Record<SupportedLanguage, string> => ({ 'zh-CN': '', 'zh-TW': '', 'en-US': '' })

const loaded = ref(false)
const saving = ref(false)
const siteName = ref('喵喵小店')
const siteLogo = ref('')
const cardImagePickerRef = ref<InstanceType<typeof MediaPicker>>()

const top = reactive<{ display_mode: DisplayMode; items: TopActionItem[] }>({
  display_mode: 'mobile',
  items: [],
})

const bottom = reactive<{ items: BottomActionItem[] }>({ items: [] })

const defaultCard = (): ProductCenterCardConfig => ({
  enabled: true,
  title: { 'zh-CN': '今日推荐', 'zh-TW': '', 'en-US': '' },
  description: { 'zh-CN': '今天上新 6 款', 'zh-TW': '', 'en-US': '' },
  image: '',
  link_type: 'internal',
  url: '/products',
  target: '_self',
  display_mode: 'all',
})

const card = reactive<ProductCenterCardConfig>(defaultCard())

const makeTopItem = (index = top.items.length): TopActionItem => ({
  id: Date.now() + index,
  title: emptyTitle(),
  link_type: 'internal',
  url: '/notice',
  target: '_self',
  enabled: true,
})

const makeBottomItem = (index = bottom.items.length): BottomActionItem => ({
  ...makeTopItem(index),
  icon: 'link',
  url: '/products',
})

const tr = (value?: Record<string, string>) =>
  String(value?.[currentLang.value] || value?.['zh-CN'] || '').trim()

const setCardDisplay = (value: string) => {
  card.display_mode = value === 'mobile' || value === 'desktop' ? value : 'all'
}

const normalizeTitle = (raw: unknown): Record<SupportedLanguage, string> => {
  const source = (raw || {}) as Record<string, string>
  return {
    'zh-CN': String(source['zh-CN'] || ''),
    'zh-TW': String(source['zh-TW'] || ''),
    'en-US': String(source['en-US'] || ''),
  }
}

const normalizeDisplayMode = (raw: unknown): DisplayMode => {
  const value = String(raw || '')
  return value === 'desktop' || value === 'all' ? value : 'mobile'
}

async function fetchAll() {
  const [topResult, bottomResult, cardResult, siteResult] = await Promise.allSettled([
    adminAPI.getSettings({ key: 'top_action_config' }),
    adminAPI.getSettings({ key: 'bottom_action_config' }),
    adminAPI.getSettings({ key: 'product_center_card_config' }),
    adminAPI.getSettings({ key: 'site_config' }),
  ])

  if (topResult.status === 'fulfilled') {
    const data = topResult.value.data?.data as Record<string, unknown> | undefined
    if (data && typeof data === 'object') {
      top.display_mode = normalizeDisplayMode(data.display_mode)
      const items = data.items
      if (Array.isArray(items)) {
        top.items = items.map((raw, index) => {
          const item = raw as Record<string, unknown>
          return {
            id: Number(item.id) || Date.now() + index,
            title: normalizeTitle(item.title),
            link_type: item.link_type === 'external' ? 'external' : 'internal',
            url: String(item.url || ''),
            target: item.target === '_blank' ? '_blank' : '_self',
            enabled: item.enabled !== false,
          }
        })
      }
    }
  }

  if (top.items.length === 0) {
    top.items = [
      { ...makeTopItem(0), id: 1, title: { 'zh-CN': '查订单', 'zh-TW': '', 'en-US': '' }, url: '/guest/orders' },
      { ...makeTopItem(1), id: 2, title: { 'zh-CN': '登录', 'zh-TW': '', 'en-US': '' }, url: '/auth/login' },
    ]
  }

  if (bottomResult.status === 'fulfilled') {
    const data = bottomResult.value.data?.data as Record<string, unknown> | undefined
    const items = data?.items
    if (Array.isArray(items)) {
      bottom.items = items.slice(0, MAX_BOTTOM_ITEMS).map((raw, index) => {
        const item = raw as Record<string, unknown>
        return {
          id: Number(item.id) || Date.now() + index,
          title: normalizeTitle(item.title),
          icon: String(item.icon || 'link'),
          link_type: item.link_type === 'external' ? 'external' : 'internal',
          url: String(item.url || ''),
          target: item.target === '_blank' ? '_blank' : '_self',
          enabled: item.enabled !== false,
        }
      })
    }
  }

  if (cardResult.status === 'fulfilled') {
    const data = cardResult.value.data?.data as Record<string, unknown> | undefined
    // 新键尚未保存时接口会返回空对象，保留页面默认值，避免首屏表单为空。
    if (data && Object.keys(data).length > 0) {
      Object.assign(card, {
        enabled: data.enabled !== false,
        title: normalizeTitle(data.title),
        description: normalizeTitle(data.description),
        image: String(data.image || ''),
        link_type: data.link_type === 'external' ? 'external' : 'internal',
        url: String(data.url || '/products'),
        target: data.target === '_blank' ? '_blank' : '_self',
        display_mode: normalizeDisplayMode(data.display_mode || 'all'),
      })
    }
  }

  if (siteResult.status === 'fulfilled') {
    const site = siteResult.value.data?.data as Record<string, unknown> | undefined
    const brand = (site?.brand || {}) as Record<string, unknown>
    siteName.value = String(brand.site_name || '喵喵小店')
    siteLogo.value = String(brand.site_logo || '')
  }

  loaded.value = true
}

const addTop = () => {
  if (top.items.length >= MAX_TOP_ITEMS) return
  top.items.push(makeTopItem())
}

const removeTop = (index: number) => top.items.splice(index, 1)
const addBottom = () => {
  if (bottom.items.length >= MAX_BOTTOM_ITEMS) return
  bottom.items.push(makeBottomItem())
}
const removeBottom = (index: number) => bottom.items.splice(index, 1)

const topPreviewItems = computed(() => top.items.filter((item) => item.enabled && tr(item.title)).slice(0, MAX_TOP_ITEMS))
const bottomPreviewItems = computed(() => bottom.items.filter((item) => item.enabled && tr(item.title)).slice(0, MAX_BOTTOM_ITEMS))

const cardTitle = computed(() => tr(card.title))
const cardDescription = computed(() => tr(card.description))
const cardImage = computed(() => (card.image ? getImageUrl(card.image) : ''))
const cardTitleCount = computed(() => `${Array.from(card.title[currentLang.value] || '').length} / ${TITLE_MAX}`)
const cardDescCount = computed(() => `${Array.from(card.description[currentLang.value] || '').length} / ${DESC_MAX}`)

const bottomIcon = (key: string) => actionIconPresets.find((item) => item.key === key)?.icon || Link2
const bottomIconLabel = (key: string) => actionIconPresets.find((item) => item.key === key)?.label || '链接'
const iconPickerOpen = ref<number | null>(null)

const selectBottomIcon = (item: BottomActionItem, key: string) => {
  item.icon = key
  iconPickerOpen.value = null
}

const openStorefront = () => {
  window.open('/', '_blank', 'noopener')
}

async function saveAll() {
  if (saving.value) return
  saving.value = true
  try {
    const topPayload = {
      display_mode: top.display_mode,
      items: top.items.map((item, index) => ({
        id: item.id,
        title: { ...item.title },
        link_type: item.link_type,
        url: item.url.trim(),
        target: item.target,
        sort_order: index,
        enabled: item.enabled,
      })),
    }
    const bottomPayload = {
      items: bottom.items.map((item, index) => ({
        id: item.id,
        title: { ...item.title },
        icon: item.icon,
        link_type: item.link_type,
        url: item.url.trim(),
        target: item.target,
        sort_order: index,
        enabled: item.enabled,
      })),
    }
    const cardPayload = {
      enabled: card.enabled,
      title: { ...card.title },
      description: { ...card.description },
      image: card.image,
      link_type: card.link_type,
      url: card.url.trim(),
      target: card.target,
      display_mode: card.display_mode,
    }
    await Promise.all([
      adminAPI.updateSettings({ key: 'top_action_config', value: topPayload }),
      adminAPI.updateSettings({ key: 'bottom_action_config', value: bottomPayload }),
      adminAPI.updateSettings({ key: 'product_center_card_config', value: cardPayload }),
    ])
    notifySuccess('入口配置已保存')
  } catch {
    notifyError(t('admin.settings.alerts.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(fetchAll)
</script>

<template>
  <div v-if="loaded" class="space-y-6">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <h1 class="text-2xl font-bold tracking-tight">入口配置</h1>
        <p class="mt-1.5 text-sm text-muted-foreground">
          顶栏按钮、底部按钮和商品中心小卡片，在同一页编辑；预览实时同步。
        </p>
        <p class="mt-2 inline-flex items-center gap-2 text-xs text-muted-foreground">
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
          3 个模块 · 实时预览
        </p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <Button variant="outline" size="sm" @click="openStorefront">
          <ExternalLink class="mr-1.5 h-3.5 w-3.5" />
          前台预览
        </Button>
        <Button size="sm" :disabled="saving" @click="saveAll">
          <span v-if="saving" class="mr-1.5 h-3.5 w-3.5 animate-spin rounded-full border-2 border-primary-foreground/30 border-t-primary-foreground"></span>
          {{ saving ? '保存中…' : '保存更改' }}
        </Button>
      </div>
    </div>

    <div class="grid gap-4 xl:grid-cols-2">
      <section class="overflow-hidden rounded-xl border border-border bg-card">
        <div class="flex items-start justify-between gap-3 border-b border-border px-5 py-4">
          <div>
            <h2 class="text-base font-semibold">顶栏按钮</h2>
            <p class="mt-1 text-xs text-muted-foreground">直接改名称和跳转，预览会实时同步。</p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <span class="rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-medium text-emerald-700">
              {{ topPreviewItems.length }} 个
            </span>
            <Select v-model="top.display_mode">
              <SelectTrigger class="h-7 w-[88px] text-[11px]">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="mobile">手机端</SelectItem>
                <SelectItem value="desktop">电脑端</SelectItem>
                <SelectItem value="all">手机 + 电脑</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <div class="p-4">
          <div class="relative overflow-hidden rounded-lg border border-border bg-muted/20 px-3 pb-3 pt-6">
            <span class="absolute left-3 top-2 inline-flex items-center gap-1.5 text-[10px] text-muted-foreground">
              <span class="h-1 w-1 rounded-full bg-emerald-500"></span>实时预览
            </span>
            <div class="mx-auto flex max-w-[520px] items-center justify-between gap-2 rounded-full border border-border bg-card px-3 py-2 shadow-sm">
              <div class="flex min-w-0 items-center gap-2">
                <img v-if="siteLogo" :src="getImageUrl(siteLogo)" alt="" class="h-6 w-6 rounded-md object-cover" />
                <span v-else class="grid h-6 w-6 place-items-center rounded-md bg-muted text-[10px] font-bold">喵</span>
                <span class="truncate text-xs font-semibold">{{ siteName }}</span>
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <span
                  v-for="(item, index) in topPreviewItems"
                  :key="item.id"
                  class="max-w-[82px] truncate rounded-full border px-2.5 py-1 text-[10px] font-medium"
                  :class="item.url.includes('/auth/login') || index === 1 ? 'border-primary bg-primary text-primary-foreground' : 'border-border bg-background text-muted-foreground'"
                >
                  {{ tr(item.title) }}
                </span>
                <span class="grid h-6 w-6 place-items-center rounded-full text-muted-foreground">
                  <span class="text-[10px]">◐</span>
                </span>
                <span class="grid h-6 w-6 place-items-center rounded-full text-muted-foreground">
                  <span class="text-[10px]">☰</span>
                </span>
              </div>
            </div>
          </div>

          <div class="mt-3 space-y-2">
            <div v-for="(item, index) in top.items" :key="item.id" class="rounded-lg border border-border p-3">
              <div class="flex items-center justify-between gap-2">
                <span class="text-[11px] font-medium text-muted-foreground">按钮 {{ index + 1 }}</span>
                <div class="flex items-center gap-2">
                  <Switch v-model="item.enabled" />
                  <button class="text-muted-foreground transition-colors hover:text-destructive" @click="removeTop(index)">
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
              <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-3">
                <Input v-model="item.title[currentLang]" maxlength="6" placeholder="按钮名称" class="h-8 text-xs" />
                <Select v-model="item.link_type">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="internal">内置页面</SelectItem>
                    <SelectItem value="external">自定义链接</SelectItem>
                  </SelectContent>
                </Select>
                <Select v-model="item.target">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="_self">当前窗口</SelectItem>
                    <SelectItem value="_blank">新窗口</SelectItem>
                  </SelectContent>
                </Select>
                <Select v-if="item.link_type === 'internal'" v-model="item.url" class="col-span-2 sm:col-span-3">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="target in internalTargets" :key="target.value" :value="target.value">
                      {{ target.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <Input v-else v-model="item.url" placeholder="https://example.com" class="col-span-2 h-8 text-xs sm:col-span-3" />
              </div>
            </div>
          </div>

          <button
            class="mt-2 flex h-8 w-full items-center justify-between rounded-md border border-dashed border-border px-2.5 text-[11px] text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground disabled:opacity-50"
            :disabled="top.items.length >= MAX_TOP_ITEMS"
            @click="addTop"
          >
            <span class="inline-flex items-center gap-1"><Plus class="h-3 w-3" />添加顶栏按钮</span>
            <span class="text-[10px] text-muted-foreground/70">还可添加 {{ Math.max(0, MAX_TOP_ITEMS - top.items.length) }} 个</span>
          </button>
          <p class="mt-2 text-[10px] text-muted-foreground">显示设备在右上角切换；登录 / 注册按钮自动使用实心主色。</p>
        </div>
      </section>

      <section class="overflow-hidden rounded-xl border border-border bg-card">
        <div class="flex items-start justify-between gap-3 border-b border-border px-5 py-4">
          <div>
            <h2 class="text-base font-semibold">底部按钮</h2>
            <p class="mt-1 text-xs text-muted-foreground">和前台一致的悬浮底栏，改名称会同步变化。</p>
          </div>
          <span class="shrink-0 rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-medium text-emerald-700">
            5 个入口
          </span>
        </div>

        <div class="p-4">
          <div class="relative overflow-hidden rounded-lg border border-border bg-muted/20 px-3 pb-3 pt-7">
            <span class="absolute left-3 top-2 inline-flex items-center gap-1.5 text-[10px] text-muted-foreground">
              <span class="h-1 w-1 rounded-full bg-emerald-500"></span>实时预览
            </span>
            <div class="mx-auto flex w-full max-w-[370px] items-center rounded-[26px] border border-border bg-card/95 px-1.5 py-1.5 shadow-[0_20px_34px_-18px_rgba(15,23,42,0.35)]">
              <div class="flex h-[46px] flex-1 flex-col items-center justify-center gap-0.5 text-[9px] text-muted-foreground">
                <Home class="h-4 w-4" :stroke-width="1.7" />
                <span>首页</span>
              </div>
              <div v-for="item in bottomPreviewItems.slice(0, 1)" :key="item.id" class="flex h-[46px] flex-1 flex-col items-center justify-center gap-0.5 text-[9px] text-muted-foreground">
                <component :is="bottomIcon(item.icon)" class="h-4 w-4" :stroke-width="1.7" />
                <span class="truncate">{{ tr(item.title) }}</span>
              </div>
              <div class="relative -mt-7 flex h-16 w-16 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-indigo-500 to-indigo-600 text-white ring-4 ring-background shadow-[0_18px_30px_-12px_rgba(79,70,229,0.9)]">
                <ShoppingCart class="h-5 w-5" :stroke-width="1.9" />
                <span class="absolute -right-0.5 -top-0.5 grid h-4 w-4 place-items-center rounded-full border-2 border-background bg-zinc-900 text-[8px] font-bold text-white">2</span>
              </div>
              <div v-for="item in bottomPreviewItems.slice(1, 2)" :key="item.id" class="flex h-[46px] flex-1 flex-col items-center justify-center gap-0.5 text-[9px] text-muted-foreground">
                <component :is="bottomIcon(item.icon)" class="h-4 w-4" :stroke-width="1.7" />
                <span class="truncate">{{ tr(item.title) }}</span>
              </div>
              <div class="flex h-[46px] flex-1 flex-col items-center justify-center gap-0.5 text-[9px] text-muted-foreground">
                <User class="h-4 w-4" :stroke-width="1.7" />
                <span>我的</span>
              </div>
            </div>
          </div>

          <div class="mt-3 space-y-2">
            <div v-for="(item, index) in bottom.items" :key="item.id" class="rounded-lg border border-border p-3">
              <div class="flex items-center justify-between gap-2">
                <span class="text-[11px] font-medium text-muted-foreground">自定义入口 {{ index + 1 }}</span>
                <div class="flex items-center gap-2">
                  <Switch v-model="item.enabled" />
                  <button class="text-muted-foreground transition-colors hover:text-destructive" @click="removeBottom(index)">
                    <Trash2 class="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
              <div class="mt-2 grid grid-cols-2 gap-2 sm:grid-cols-4">
                <Popover
                  :open="iconPickerOpen === item.id"
                  @update:open="(open: boolean) => (iconPickerOpen = open ? item.id : null)"
                >
                  <PopoverTrigger as-child>
                    <button
                      type="button"
                      class="flex h-8 w-full items-center justify-between gap-1.5 rounded-md border border-input bg-background px-2 text-xs transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                      aria-label="选择图标"
                    >
                      <span class="flex min-w-0 items-center gap-1.5">
                        <component :is="bottomIcon(item.icon)" class="h-3.5 w-3.5 shrink-0" :stroke-width="1.8" />
                        <span class="truncate">{{ bottomIconLabel(item.icon) }}</span>
                      </span>
                      <ChevronsUpDown class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    </button>
                  </PopoverTrigger>
                  <PopoverContent class="w-[316px] p-2" align="start">
                    <div class="grid grid-cols-8 gap-1">
                      <button
                        v-for="preset in actionIconPresets"
                        :key="preset.key"
                        type="button"
                        class="group relative flex h-8 w-8 items-center justify-center rounded-md border transition-colors"
                        :class="item.icon === preset.key
                          ? 'border-primary bg-primary/10 text-primary'
                          : 'border-transparent text-muted-foreground hover:border-primary/30 hover:bg-accent hover:text-accent-foreground'"
                        :aria-label="preset.label"
                        :title="preset.label"
                        @click="selectBottomIcon(item, preset.key)"
                      >
                        <component :is="preset.icon" class="h-4 w-4" :stroke-width="1.75" />
                        <span class="pointer-events-none absolute -top-7 left-1/2 z-20 -translate-x-1/2 whitespace-nowrap rounded bg-zinc-900 px-1.5 py-0.5 text-[10px] font-medium text-white opacity-0 shadow-sm transition-opacity group-hover:opacity-100">
                          {{ preset.label }}
                        </span>
                      </button>
                    </div>
                  </PopoverContent>
                </Popover>
                <Input v-model="item.title[currentLang]" maxlength="4" placeholder="名称" class="h-8 text-xs" />
                <Select v-model="item.link_type">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="internal">内置</SelectItem>
                    <SelectItem value="external">外链</SelectItem>
                  </SelectContent>
                </Select>
                <Select v-model="item.target">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem value="_self">当前窗口</SelectItem>
                    <SelectItem value="_blank">新窗口</SelectItem>
                  </SelectContent>
                </Select>
                <Select v-if="item.link_type === 'internal'" v-model="item.url" class="col-span-2 sm:col-span-4">
                  <SelectTrigger class="h-8 text-xs"><SelectValue /></SelectTrigger>
                  <SelectContent>
                    <SelectItem v-for="target in internalTargets" :key="target.value" :value="target.value">
                      {{ target.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
                <Input v-else v-model="item.url" placeholder="https://example.com" class="col-span-2 h-8 text-xs sm:col-span-4" />
              </div>
            </div>
          </div>

          <div class="mt-2 flex items-center gap-2 text-[10px] text-muted-foreground">
            <span class="rounded bg-muted px-1.5 py-0.5">固定</span>
            <span>首页</span><span>购物车</span><span>我的</span>
          </div>
          <button
            class="mt-2 flex h-8 w-full items-center justify-between rounded-md border border-dashed border-border px-2.5 text-[11px] text-muted-foreground transition-colors hover:border-primary/40 hover:text-foreground disabled:opacity-50"
            :disabled="bottom.items.length >= MAX_BOTTOM_ITEMS"
            @click="addBottom"
          >
            <span class="inline-flex items-center gap-1"><Plus class="h-3 w-3" />添加底部按钮</span>
            <span class="text-[10px] text-muted-foreground/70">还可添加 {{ Math.max(0, MAX_BOTTOM_ITEMS - bottom.items.length) }} 个</span>
          </button>
          <p class="mt-2 text-[10px] text-muted-foreground">购物车为主色悬浮按钮，不显示文字；4 个入口时第 1 个在首页旁，5 个入口时左右对称。</p>
        </div>
      </section>

      <section class="overflow-hidden rounded-xl border border-border bg-card xl:col-span-2">
        <div class="flex items-start justify-between gap-3 border-b border-border px-5 py-4">
          <div>
            <h2 class="text-base font-semibold">商品中心小卡片</h2>
            <p class="mt-1 text-xs text-muted-foreground">直接改图、标题、描述和跳转；左侧就是编辑后的真实效果。</p>
          </div>
          <span class="shrink-0 rounded-full border border-emerald-200 bg-emerald-50 px-2 py-0.5 text-[10px] font-medium text-emerald-700">
            {{ card.enabled ? '已启用 · 双端' : '已关闭' }}
          </span>
        </div>

        <div class="grid gap-4 p-4 lg:grid-cols-[1.05fr_0.95fr]">
          <div class="min-w-0">
            <div class="relative overflow-hidden rounded-lg border border-border bg-muted/20 px-3 pb-3 pt-7">
              <span class="absolute left-3 top-2 inline-flex items-center gap-1.5 text-[10px] text-muted-foreground">
                <span class="h-1 w-1 rounded-full bg-emerald-500"></span>实时预览 · 标题右侧
              </span>
              <div class="absolute right-3 top-2 flex gap-1">
                <span class="rounded border border-border bg-card px-1.5 py-0.5 text-[9px] text-muted-foreground">手机</span>
                <span class="rounded border border-border bg-card px-1.5 py-0.5 text-[9px] text-muted-foreground">电脑</span>
              </div>

              <div class="mx-auto max-w-[560px] rounded-xl bg-slate-100 p-4">
                <div class="flex items-start justify-between gap-3">
                  <div class="min-w-0">
                    <h3 class="text-2xl font-bold tracking-tight text-slate-900">商品中心</h3>
                    <p class="mt-1 text-[10px] text-slate-500">82 件数字商品 · 即买即用</p>
                  </div>
                  <div v-if="card.enabled" class="flex min-w-0 max-w-[150px] shrink-0 items-center gap-2 rounded-xl border border-border bg-card px-2 py-1.5 shadow-sm">
                    <img v-if="cardImage" :src="cardImage" alt="" class="h-9 w-9 shrink-0 rounded-lg object-cover" />
                    <span v-else class="grid h-9 w-9 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground"><ImageIcon class="h-4 w-4" /></span>
                    <div class="min-w-0">
                      <p class="truncate text-[11px] font-bold text-foreground">{{ cardTitle || '卡片标题' }}</p>
                      <p class="mt-0.5 truncate text-[9px] text-muted-foreground">{{ cardDescription || '卡片描述' }}</p>
                    </div>
                  </div>
                  <div v-else class="flex h-[52px] min-w-[124px] shrink-0 items-center justify-center rounded-xl border border-dashed border-border bg-card text-[10px] text-muted-foreground">
                    卡片已关闭
                  </div>
                </div>

                <div class="mt-3 flex h-9 items-center gap-2 rounded-lg border border-border bg-card px-3 text-[10px] text-muted-foreground shadow-[0_0_0_3px_rgba(79,70,229,0.06)]">
                  <span class="text-[12px]">⌕</span>
                  搜索商品名称
                </div>
                <div class="mt-2 flex flex-wrap gap-1.5">
                  <span class="rounded-full bg-indigo-600 px-2 py-1 text-[9px] text-white">全部 82</span>
                  <span class="rounded-full border border-border bg-card px-2 py-1 text-[9px] text-muted-foreground">云服务</span>
                  <span class="rounded-full border border-border bg-card px-2 py-1 text-[9px] text-muted-foreground">会员专区</span>
                  <span class="rounded-full border border-border bg-card px-2 py-1 text-[9px] text-muted-foreground">工具软件</span>
                </div>
                <div class="mt-3 overflow-hidden rounded-lg border border-border bg-card">
                  <div v-for="i in 2" :key="i" class="flex items-center gap-2 border-b border-border/60 px-2 py-2 last:border-b-0">
                    <span class="h-7 w-7 rounded-md bg-muted"></span>
                    <span class="flex flex-1 flex-col gap-1"><i class="block h-1.5 w-3/4 rounded bg-muted"></i><i class="block h-1.5 w-2/5 rounded bg-muted"></i></span>
                    <span class="h-3 w-9 rounded bg-indigo-50"></span>
                  </div>
                </div>
              </div>
            </div>
            <p class="mt-2 flex items-center gap-1.5 text-[10px] text-muted-foreground">
              <span class="h-1 w-1 rounded-full bg-emerald-500"></span>
              标题、描述超出上限时，前台会省略，不会撑破卡片。
            </p>
          </div>

          <div class="min-w-0 rounded-lg border border-border p-3">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-xs font-semibold">卡片内容</h3>
              <span class="inline-flex items-center gap-1.5 text-[10px] text-emerald-600">
                <span class="h-1 w-1 rounded-full bg-current"></span>输入即同步
              </span>
            </div>

            <div class="mt-3 space-y-3">
              <div class="flex items-start gap-3">
                <span class="w-12 shrink-0 pt-1 text-[11px] text-muted-foreground">图片</span>
                <div class="min-w-0">
                  <div class="flex items-center gap-2">
                    <div class="h-11 w-11 shrink-0 overflow-hidden rounded-md border border-border bg-muted">
                      <img v-if="cardImage" :src="cardImage" alt="" class="h-full w-full object-cover" />
                      <span v-else class="grid h-full w-full place-items-center text-muted-foreground"><ImageIcon class="h-4 w-4" /></span>
                    </div>
                    <Button variant="outline" size="sm" class="h-7 px-2 text-[11px]" @click="cardImagePickerRef?.openPicker()">更换图片</Button>
                    <button v-if="card.image" class="text-[10px] text-muted-foreground hover:text-foreground" @click="card.image = ''">移除</button>
                  </div>
                  <p class="mt-1 text-[9px] text-muted-foreground">建议 1:1，JPG / PNG / WebP，≤2MB</p>
                </div>
              </div>

              <div class="flex items-start gap-3">
                <span class="w-12 shrink-0 pt-2 text-[11px] text-muted-foreground">标题<span class="text-destructive">*</span></span>
                <div class="min-w-0 flex-1">
                  <div class="flex h-8 items-center rounded-md border border-input bg-background px-2">
                    <input v-model="card.title[currentLang]" maxlength="12" class="min-w-0 flex-1 border-0 bg-transparent text-xs outline-none" placeholder="例如：今日推荐" />
                    <span class="shrink-0 font-mono text-[9px] text-muted-foreground">{{ cardTitleCount }}</span>
                  </div>
                  <p class="mt-1 text-[9px] text-muted-foreground">最多 12 个字，超出会在卡片中省略。</p>
                </div>
              </div>

              <div class="flex items-start gap-3">
                <span class="w-12 shrink-0 pt-2 text-[11px] text-muted-foreground">描述</span>
                <div class="min-w-0 flex-1">
                  <div class="flex h-8 items-center rounded-md border border-input bg-background px-2">
                    <input v-model="card.description[currentLang]" maxlength="24" class="min-w-0 flex-1 border-0 bg-transparent text-xs outline-none" placeholder="例如：今天上新 6 款" />
                    <span class="shrink-0 font-mono text-[9px] text-muted-foreground">{{ cardDescCount }}</span>
                  </div>
                  <p class="mt-1 text-[9px] text-muted-foreground">最多 24 个字，建议一行。</p>
                </div>
              </div>

              <div class="flex items-start gap-3">
                <span class="w-12 shrink-0 pt-2 text-[11px] text-muted-foreground">显示设备</span>
                <div class="min-w-0">
                  <div class="inline-flex rounded-md border border-border bg-muted/40 p-0.5">
                    <button
                      v-for="option in displayOptions"
                      :key="option.value"
                      type="button"
                      class="h-7 rounded px-2 text-[10px] transition-colors"
                      :class="card.display_mode === option.value ? 'bg-background font-medium text-foreground shadow-sm' : 'text-muted-foreground'"
                      @click="setCardDisplay(option.value)"
                    >
                      {{ option.label }}
                    </button>
                  </div>
                  <p class="mt-1 text-[9px] text-muted-foreground">默认双端显示；只隐藏一端时，另一端布局不变。</p>
                </div>
              </div>

              <div class="flex items-start gap-3">
                <span class="w-12 shrink-0 pt-2 text-[11px] text-muted-foreground">跳转目标</span>
                <div class="min-w-0 flex-1">
                  <div class="inline-flex rounded-md border border-border bg-muted/40 p-0.5">
                    <button type="button" class="h-7 rounded px-2 text-[10px]" :class="card.link_type === 'internal' ? 'bg-background font-medium text-foreground shadow-sm' : 'text-muted-foreground'" @click="card.link_type = 'internal'">内置页面</button>
                    <button type="button" class="h-7 rounded px-2 text-[10px]" :class="card.link_type === 'external' ? 'bg-background font-medium text-foreground shadow-sm' : 'text-muted-foreground'" @click="card.link_type = 'external'">自定义链接</button>
                  </div>
                  <div class="mt-1.5 flex gap-1.5">
                    <Select v-if="card.link_type === 'internal'" v-model="card.url">
                      <SelectTrigger class="h-8 flex-1 text-xs"><SelectValue /></SelectTrigger>
                      <SelectContent>
                        <SelectItem v-for="target in internalTargets" :key="target.value" :value="target.value">{{ target.label }}</SelectItem>
                      </SelectContent>
                    </Select>
                    <Input v-else v-model="card.url" placeholder="https://example.com" class="h-8 flex-1 text-xs" />
                    <Select v-model="card.target">
                      <SelectTrigger class="h-8 w-[84px] text-xs"><SelectValue /></SelectTrigger>
                      <SelectContent>
                        <SelectItem value="_self">当前窗口</SelectItem>
                        <SelectItem value="_blank">新窗口</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </div>

              <div class="flex items-center justify-between gap-3 border-t border-border pt-3">
                <div>
                  <p class="text-[11px] font-medium">在商品中心显示</p>
                  <p class="mt-1 text-[9px] text-muted-foreground">关闭后不展示，配置保留。</p>
                </div>
                <Switch v-model="card.enabled" />
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>

    <div class="flex flex-col gap-2 border-t border-border pt-3 text-[10px] text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
      <span class="inline-flex items-center gap-1.5"><span class="h-1 w-1 rounded-full bg-emerald-500"></span>所有修改都会在预览中实时同步；点击右上角“保存更改”后正式生效。</span>
      <span>Prism · 入口配置</span>
    </div>

    <MediaPicker ref="cardImagePickerRef" v-model="card.image" scene="common" dialog-only />
  </div>
</template>
