<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExternalLink, FolderOpen, RefreshCw, Search, PackagePlus, ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import ProductEditModal from '@/views/admin/components/ProductEditModal.vue'
import { adminAPI } from '@/api/admin'
import { sourceCollectAPI, type SourceCategory, type SourceGoods, type SourceGoodsDetail, type SourcePrefill, type SourceSite } from '@/api/sourcecollect'
import { notifyError, notifySuccess } from '@/utils/notify'

const { locale } = useI18n()
const L = computed(() => {
  const en = String(locale.value).startsWith('en')
  const tw = String(locale.value).startsWith('zh-TW')
  return {
    title: en ? 'Source picker' : tw ? '貨源選品' : '货源选品',
    hint: en ? 'Browse upstream goods and create local products from them.' : tw ? '瀏覽上游商品，將資訊帶入本地新增商品。' : '浏览上游商品，将信息带入本地新增商品。',
    all: en ? 'All goods' : tw ? '全部商品' : '全部商品',
    site: en ? 'Source site' : tw ? '貨源站點' : '货源站点',
    noSite: en ? 'No source site configured' : tw ? '尚未配置貨源站點' : '尚未配置货源站点',
    noSiteHint: en ? 'Add and sync a site first.' : tw ? '請先新增並同步站點。' : '请先到货源站点新增并同步。',
    search: en ? 'Search goods' : tw ? '搜尋商品' : '搜索商品',
    sync: en ? 'Sync site' : tw ? '同步站點' : '同步站点',
    syncing: en ? 'Syncing...' : tw ? '同步中...' : '同步中...',
    empty: en ? 'No goods found' : tw ? '沒有符合條件的商品' : '没有符合条件的商品',
    goods: en ? 'Goods' : tw ? '商品' : '商品',
    category: en ? 'Category' : tw ? '分類' : '分类',
    price: en ? 'Source price' : tw ? '貨源價' : '货源价',
    stock: en ? 'Stock' : tw ? '庫存' : '库存',
    status: en ? 'Status' : tw ? '狀態' : '状态',
    bound: en ? 'Bound' : tw ? '已綁定' : '已绑定',
    view: en ? 'Details' : tw ? '詳情' : '详情',
    allStatus: en ? 'All status' : tw ? '全部狀態' : '全部状态',
    available: en ? 'Available' : tw ? '有貨' : '有货',
    outOfStock: en ? 'Out of stock' : tw ? '缺貨' : '缺货',
    offShelf: en ? 'Off shelf' : tw ? '已下架' : '已下架',
    error: en ? 'Error' : tw ? '異常' : '异常',
    titleChanged: en ? 'Upstream renamed' : tw ? '上游已改名' : '上游已改名',
    refreshDetail: en ? 'Refresh detail' : tw ? '更新詳情' : '刷新详情',
    createProduct: en ? 'Create local product' : tw ? '建立本地商品' : '创建本地商品',
    openUpstream: en ? 'Open upstream' : tw ? '開啟上游' : '打开上游',
    description: en ? 'Description' : tw ? '商品描述' : '商品描述',
    noDescription: en ? 'No description captured yet.' : tw ? '暫未取得商品描述。' : '暂未获取到商品描述。',
    suggestedPrice: en ? 'Suggested price' : tw ? '建議售價' : '建议售价',
    suggestedStock: en ? 'Suggested stock' : tw ? '建議庫存' : '建议库存',
    unlimited: en ? 'Unlimited' : tw ? '不限' : '不限',
    created: en ? 'Local product created' : tw ? '本地商品已建立' : '本地商品已创建',
    prev: en ? 'Prev' : tw ? '上一頁' : '上一页',
    next: en ? 'Next' : tw ? '下一頁' : '下一页',
  }
})

const sites = ref<SourceSite[]>([])
const siteId = ref<number | null>(null)
const categories = ref<SourceCategory[]>([])
const categoryId = ref<number | null>(null)
const stockState = ref('all')
const keyword = ref('')
const goods = ref<SourceGoods[]>([])
const loading = ref(false)
const syncing = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

const detailOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<SourceGoodsDetail | null>(null)
const editingSourceId = ref(0)
const createOpen = ref(false)
const sourcePrefill = ref<SourcePrefill | null>(null)
const adminCategories = ref<any[]>([])
const siteCurrency = ref('CNY')
const supportedLocales = ref(['zh-CN', 'zh-TW', 'en-US'])

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))

const stateLabel = (state?: string) => {
  if (state === 'available') return L.value.available
  if (state === 'out_of_stock') return L.value.outOfStock
  if (state === 'off_shelf') return L.value.offShelf
  if (state === 'error') return L.value.error
  return state || '-'
}

const stateClass = (state?: string) => {
  if (state === 'available') return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  if (state === 'out_of_stock') return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
  if (state === 'error') return 'border-status-danger-border bg-status-danger-bg text-status-danger-fg'
  return 'border-border bg-muted text-muted-foreground'
}

const formatPrice = (value: unknown) => `¥${Number(value || 0).toFixed(2)}`

const loadGoods = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value }
    if (siteId.value) params.site_id = siteId.value
    if (categoryId.value) params.category_id = categoryId.value
    if (stockState.value !== 'all') params.stock_state = stockState.value
    if (keyword.value.trim()) params.search = keyword.value.trim()
    const result = await sourceCollectAPI.listGoods(params)
    goods.value = result.items
    total.value = Number(result.pagination?.total || 0)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const loadCategories = async () => {
  try {
    const result = await sourceCollectAPI.listCategories(siteId.value || undefined)
    categories.value = Array.isArray(result) ? result : []
  } catch {
    categories.value = []
  }
}

const loadSites = async () => {
  try {
    const result = await sourceCollectAPI.listSites()
    sites.value = Array.isArray(result) ? result : []
    const firstSiteId = sites.value[0]?.id
    if (!siteId.value && firstSiteId) {
      siteId.value = firstSiteId
    }
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  }
}

const selectSite = async () => {
  categoryId.value = null
  page.value = 1
  await Promise.all([loadCategories(), loadGoods()])
}

const selectCategory = (id: number | null) => {
  categoryId.value = id
  page.value = 1
  loadGoods()
}

const applyFilter = () => {
  page.value = 1
  loadGoods()
}

const changePage = (delta: number) => {
  const next = page.value + delta
  if (next < 1 || next > totalPages.value) return
  page.value = next
  loadGoods()
}

const syncCurrentSite = async () => {
  if (!siteId.value) return
  syncing.value = true
  try {
    const result: any = await sourceCollectAPI.syncSite(siteId.value)
    notifySuccess(`已同步 ${Number(result?.goods_count ?? 0)} 件商品`)
    await Promise.all([loadCategories(), loadGoods()])
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '同步失败')
  } finally {
    syncing.value = false
  }
}

const openDetail = async (row: SourceGoods) => {
  detailOpen.value = true
  detailLoading.value = true
  detail.value = null
  editingSourceId.value = row.id
  try {
    detail.value = await sourceCollectAPI.getGoods(row.id, false)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
    detailOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

const refreshDetail = async () => {
  if (!editingSourceId.value) return
  detailLoading.value = true
  try {
    detail.value = await sourceCollectAPI.getGoods(editingSourceId.value, true)
    notifySuccess()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '刷新失败')
  } finally {
    detailLoading.value = false
  }
}

const startCreate = () => {
  if (!detail.value) return
  sourcePrefill.value = {
    goods_id: detail.value.id,
    site_id: detail.value.site_id,
    site_name: detail.value.site_name || '',
    name: detail.value.name,
    description_html: detail.value.description_html,
    description: detail.value.description,
    source_price: Number(detail.value.price_amount || 0),
    suggested_price: Number(detail.value.suggested_price || 0),
    suggested_stock: Number(detail.value.suggested_stock ?? 0),
    default_inactive: Boolean(detail.value.default_inactive),
    default_bind_on_create: Boolean(detail.value.default_bind_on_create),
  }
  createOpen.value = true
  detailOpen.value = false
}

const onProductCreated = () => {
  detailOpen.value = false
  notifySuccess(L.value.created)
  loadGoods()
}

const loadMeta = async () => {
  try {
    const res: any = await adminAPI.getCategories({ type: 'product' })
    adminCategories.value = res?.data?.data || []
  } catch { adminCategories.value = [] }
  try {
    const res: any = await adminAPI.getSettings({ key: 'site_config' })
    const cfg = res?.data?.data || {}
    const currency = typeof cfg === 'string' ? cfg : cfg.currency
    if (currency && /^[A-Z]{3}$/.test(String(currency).toUpperCase())) siteCurrency.value = String(currency).toUpperCase()
    if (Array.isArray(cfg.supported_locales) && cfg.supported_locales.length) supportedLocales.value = cfg.supported_locales
  } catch { /* 使用默认站点币种 */ }
}

onMounted(async () => {
  await loadSites()
  await Promise.all([loadCategories(), loadGoods(), loadMeta()])
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-ui-xl font-semibold text-foreground">{{ L.title }}</h1>
        <p class="mt-0.5 text-ui-xs text-muted-foreground">{{ L.hint }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Select v-model="siteId" @update:model-value="selectSite">
          <SelectTrigger class="h-9 w-48 bg-background">
            <SelectValue :placeholder="L.site" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="site in sites" :key="site.id" :value="site.id">{{ site.name }}</SelectItem>
          </SelectContent>
        </Select>
        <Button size="sm" variant="outline" :disabled="!siteId || syncing" @click="syncCurrentSite">
          <RefreshCw class="mr-1.5 h-4 w-4" :class="{ 'animate-spin': syncing }" />
          {{ syncing ? L.syncing : L.sync }}
        </Button>
      </div>
    </div>

    <div v-if="!sites.length" class="rounded-xl border border-dashed border-border bg-background px-6 py-12 text-center">
      <PackagePlus class="mx-auto h-8 w-8 text-muted-foreground/60" />
      <div class="mt-3 text-sm font-medium text-foreground">{{ L.noSite }}</div>
      <p class="mt-1 text-ui-xs text-muted-foreground">{{ L.noSiteHint }}</p>
    </div>

    <div v-else class="grid grid-cols-1 gap-4 lg:grid-cols-[220px_minmax(0,1fr)]">
      <aside class="h-fit overflow-hidden rounded-xl border border-border bg-background">
        <button
          type="button"
          class="flex w-full items-center justify-between border-b border-border px-3 py-2.5 text-left text-sm transition-colors"
          :class="categoryId === null ? 'bg-primary/10 font-medium text-primary' : 'text-foreground hover:bg-muted/50'"
          @click="selectCategory(null)"
        >
          <span class="flex items-center gap-2"><FolderOpen class="h-4 w-4" />{{ L.all }}</span>
          <span class="text-[11px] text-muted-foreground">{{ total }}</span>
        </button>
        <div class="max-h-[calc(100dvh-260px)] overflow-y-auto p-1.5">
          <button
            v-for="cat in categories"
            :key="cat.id"
            type="button"
            class="flex w-full items-center justify-between rounded-lg px-2.5 py-2 text-left text-xs transition-colors"
            :class="categoryId === cat.id ? 'bg-primary/10 font-medium text-primary' : 'text-foreground hover:bg-muted/50'"
            @click="selectCategory(cat.id)"
          >
            <span class="truncate">{{ cat.name }}</span>
            <span class="ml-2 shrink-0 text-[11px] text-muted-foreground">{{ cat.goods_count ?? 0 }}</span>
          </button>
        </div>
      </aside>

      <section class="min-w-0 space-y-3">
        <div class="flex flex-wrap items-center gap-2 rounded-xl border border-border bg-background p-2.5">
          <div class="relative min-w-[200px] flex-1">
            <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input v-model="keyword" class="h-9 pl-8" :placeholder="L.search" @keyup.enter="applyFilter" />
          </div>
          <Select v-model="stockState" @update:model-value="applyFilter">
            <SelectTrigger class="h-9 w-36 bg-background"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{{ L.allStatus }}</SelectItem>
              <SelectItem value="available">{{ L.available }}</SelectItem>
              <SelectItem value="out_of_stock">{{ L.outOfStock }}</SelectItem>
              <SelectItem value="off_shelf">{{ L.offShelf }}</SelectItem>
              <SelectItem value="error">{{ L.error }}</SelectItem>
            </SelectContent>
          </Select>
          <Button size="sm" variant="secondary" @click="applyFilter">{{ L.search }}</Button>
        </div>

        <div class="overflow-hidden rounded-xl border border-border bg-background">
          <div class="hidden grid-cols-[minmax(0,1fr)_130px_90px_90px_120px_72px] gap-3 border-b border-border bg-muted/30 px-4 py-2 text-[11px] font-medium text-muted-foreground md:grid">
            <span>{{ L.goods }}</span>
            <span>{{ L.category }}</span>
            <span>{{ L.price }}</span>
            <span>{{ L.stock }}</span>
            <span>{{ L.status }}</span>
            <span class="text-right">~</span>
          </div>
          <div v-if="loading" class="px-4 py-12 text-center text-sm text-muted-foreground">...</div>
          <div v-else-if="!goods.length" class="px-4 py-12 text-center text-sm text-muted-foreground">{{ L.empty }}</div>
          <div v-else>
            <button
              v-for="row in goods"
              :key="row.id"
              type="button"
              class="grid w-full grid-cols-1 gap-2 border-b border-border px-4 py-3 text-left transition-colors last:border-b-0 hover:bg-muted/30 md:grid-cols-[minmax(0,1fr)_130px_90px_90px_120px_72px] md:items-center md:gap-3"
              @click="openDetail(row)"
            >
              <div class="min-w-0">
                <div class="truncate text-sm font-medium text-foreground">{{ row.name }}</div>
                <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                  <span>{{ row.site_name || L.site }}</span>
                  <span v-if="row.title_changed" class="rounded-full border border-status-warn-border bg-status-warn-bg px-1.5 py-0.5 text-[10px] text-status-warn-fg">{{ L.titleChanged }}</span>
                  <span v-if="row.bound_count" class="text-primary">{{ L.bound }} {{ row.bound_count }}</span>
                </div>
              </div>
              <div class="truncate text-xs text-muted-foreground">{{ row.category_name || '-' }}</div>
              <div class="font-mono text-xs text-foreground">{{ formatPrice(row.price_amount) }}</div>
              <div class="font-mono text-xs" :class="row.stock > 0 ? 'text-foreground' : 'text-status-danger-fg'">{{ row.stock }}</div>
              <div>
                <span class="inline-flex rounded-full border px-2 py-0.5 text-[11px]" :class="stateClass(row.stock_state)">{{ stateLabel(row.stock_state) }}</span>
              </div>
              <div class="text-xs text-primary md:text-right">{{ L.view }}</div>
            </button>
          </div>
          <div class="flex items-center justify-between border-t border-border px-4 py-2.5 text-xs text-muted-foreground">
            <span>{{ total }} {{ L.goods }}</span>
            <div class="flex items-center gap-1.5">
              <Button size="xs" variant="outline" :disabled="page <= 1 || loading" @click="changePage(-1)">
                <ChevronLeft class="h-3.5 w-3.5" />{{ L.prev }}
              </Button>
              <span class="px-1 font-mono">{{ page }}/{{ totalPages }}</span>
              <Button size="xs" variant="outline" :disabled="page >= totalPages || loading" @click="changePage(1)">
                {{ L.next }}<ChevronRight class="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        </div>
      </section>
    </div>

    <Dialog :open="detailOpen" @update:open="detailOpen = $event">
      <DialogContent class="max-h-[88dvh] max-w-3xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle class="pr-8 text-left">{{ detail?.name || L.goods }}</DialogTitle>
        </DialogHeader>
        <div v-if="detailLoading" class="py-10 text-center text-sm text-muted-foreground">...</div>
        <div v-else-if="detail" class="space-y-4">
          <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <span>{{ detail.site_name }}</span>
            <span>· {{ detail.category_name || '-' }}</span>
            <span>· #{{ detail.external_goods_id }}</span>
            <span class="inline-flex rounded-full border px-2 py-0.5 text-[11px]" :class="stateClass(detail.stock_state)">{{ stateLabel(detail.stock_state) }}</span>
            <span v-if="detail.title_changed" class="rounded-full border border-status-warn-border bg-status-warn-bg px-2 py-0.5 text-[11px] text-status-warn-fg">{{ L.titleChanged }}</span>
          </div>
          <div class="grid grid-cols-2 gap-2.5 md:grid-cols-4">
            <div class="rounded-lg border border-border bg-muted/20 px-3 py-2">
              <div class="text-[11px] text-muted-foreground">{{ L.price }}</div>
              <div class="mt-0.5 font-mono text-sm text-foreground">{{ formatPrice(detail.price_amount) }}</div>
            </div>
            <div class="rounded-lg border border-border bg-muted/20 px-3 py-2">
              <div class="text-[11px] text-muted-foreground">{{ L.stock }}</div>
              <div class="mt-0.5 font-mono text-sm text-foreground">{{ detail.stock }}</div>
            </div>
            <div class="rounded-lg border border-border bg-muted/20 px-3 py-2">
              <div class="text-[11px] text-muted-foreground">{{ L.suggestedPrice }}</div>
              <div class="mt-0.5 font-mono text-sm text-primary">{{ formatPrice(detail.suggested_price) }}</div>
            </div>
            <div class="rounded-lg border border-border bg-muted/20 px-3 py-2">
              <div class="text-[11px] text-muted-foreground">{{ L.suggestedStock }}</div>
              <div class="mt-0.5 text-sm text-foreground">{{ detail.suggested_stock === -1 ? L.unlimited : detail.suggested_stock }}</div>
            </div>
          </div>

          <div>
            <div class="mb-1.5 text-xs font-medium text-muted-foreground">{{ L.description }}</div>
            <div v-if="detail.description_html" class="max-h-72 overflow-y-auto rounded-lg border border-border bg-muted/20 p-3 text-sm leading-6 text-foreground" v-html="detail.description_html"></div>
            <div v-else class="rounded-lg border border-dashed border-border px-3 py-6 text-center text-xs text-muted-foreground">{{ L.noDescription }}</div>
          </div>

          <div class="flex flex-wrap items-center justify-end gap-2 border-t border-border pt-3">
            <Button type="button" size="sm" variant="outline" :disabled="detailLoading" @click="refreshDetail">
              <RefreshCw class="mr-1.5 h-3.5 w-3.5" />{{ L.refreshDetail }}
            </Button>
            <a v-if="detail.source_url" :href="detail.source_url" target="_blank" rel="noopener noreferrer">
              <Button type="button" size="sm" variant="outline">
                <ExternalLink class="mr-1.5 h-3.5 w-3.5" />{{ L.openUpstream }}
              </Button>
            </a>
            <Button type="button" size="sm" @click="startCreate">
              <PackagePlus class="mr-1.5 h-4 w-4" />{{ L.createProduct }}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>

    <ProductEditModal
      v-model="createOpen"
      :product-id="null"
      :categories="adminCategories"
      :site-currency="siteCurrency"
      :supported-locales="supportedLocales"
      :source-context="sourcePrefill"
      @success="onProductCreated"
    />
  </div>
</template>