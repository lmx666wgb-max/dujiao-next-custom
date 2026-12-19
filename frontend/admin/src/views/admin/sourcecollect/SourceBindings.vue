<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronDown, ChevronRight, Link2, RefreshCw, Search, Trash2, ExternalLink, Plus } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { confirmAction } from '@/utils/confirm'
import { notifyError, notifySuccess } from '@/utils/notify'
import { sourceCollectAPI, type SourceBinding, type SourceBindingProduct, type SourceGoods, type SourceSite, type SourceSKUBinding } from '@/api/sourcecollect'

const { locale } = useI18n()
const L = computed(() => {
  const en = String(locale.value).startsWith('en')
  const tw = String(locale.value).startsWith('zh-TW')
  return {
    title: en ? 'Source bindings' : tw ? '貨源綁定' : '货源绑定',
    hint: en ? 'Bind manual SKUs to upstream goods; stock updates follow upstream.' : tw ? '將人工發貨規格綁定上游商品，庫存跟隨上游自動更新。' : '将人工发货规格绑定上游商品，库存跟随上游自动更新。',
    search: en ? 'Search local products' : tw ? '搜尋本地商品' : '搜索本地商品',
    allSites: en ? 'All sites' : tw ? '全部站點' : '全部站点',
    allStatus: en ? 'All status' : tw ? '全部狀態' : '全部状态',
    all: en ? 'All products' : tw ? '全部商品' : '全部商品',
    boundOnly: en ? 'Bound only' : tw ? '僅看已綁定' : '仅看已绑定',
    unboundOnly: en ? 'Unbound only' : tw ? '僅看未綁定' : '仅看未绑定',
    titleChanged: en ? 'Renamed upstream' : tw ? '上游已改名' : '上游已改名',
    product: en ? 'Local product' : tw ? '本地商品' : '本地商品',
    sku: en ? 'SKU coverage' : tw ? '規格綁定' : '规格绑定',
    state: en ? 'Stock state' : tw ? '庫存狀態' : '库存状态',
    action: en ? 'Actions' : tw ? '操作' : '操作',
    sync: en ? 'Sync' : tw ? '同步' : '同步',
    bind: en ? 'Bind source' : tw ? '綁定上游' : '绑定上游',
    bindTitle: en ? 'Select upstream goods' : tw ? '選擇上游商品' : '选择上游商品',
    append: en ? 'Append bindings' : tw ? '追加綁定' : '追加绑定',
    replace: en ? 'Replace existing bindings' : tw ? '替換現有綁定' : '替换现有绑定',
    site: en ? 'Source site' : tw ? '貨源站點' : '货源站点',
    confirmBind: en ? 'Confirm binding' : tw ? '確認綁定' : '确认绑定',
    cancel: en ? 'Cancel' : tw ? '取消' : '取消',
    empty: en ? 'No manual products' : tw ? '尚無人工發貨商品' : '暂无人工发货商品',
    noBindings: en ? 'Not bound' : tw ? '未綁定' : '未绑定',
    paused: en ? 'Paused' : tw ? '已暫停' : '已暂停',
    enable: en ? 'Enable' : tw ? '啟用' : '启用',
    pause: en ? 'Pause' : tw ? '暫停' : '暂停',
    localStock: en ? 'Stock' : tw ? '庫存' : '库存',
    boundCount: (n: number) => en ? `${n} bound` : tw ? `已綁定 ${n} 條` : `已绑定 ${n} 条`,
    available: en ? 'Available' : tw ? '有貨' : '有货',
    outOfStock: en ? 'Out of stock' : tw ? '缺貨' : '缺货',
    error: en ? 'Error' : tw ? '異常' : '异常',
    none: en ? 'No source' : tw ? '無綁定' : '无绑定',
    skuCount: (b: number, t: number) => en ? `${b}/${t} SKUs bound` : `${b}/${t} 个规格已绑定`,
    upstream: en ? 'Open upstream' : tw ? '查看上游' : '查看上游',
    applyTitle: en ? 'Use upstream name (zh-CN)' : tw ? '採用上游名稱（zh-CN）' : '采用上游名称（zh-CN）',
    replaceConfirm: en ? 'Replace current bindings for the selected SKUs?' : tw ? '將替換所選規格現有的綁定，是否繼續？' : '将替换所选规格现有的绑定，是否继续？',
    synced: en ? 'Synced' : tw ? '已同步' : '已同步',
  }
})

const sites = ref<SourceSite[]>([])
const products = ref<SourceBindingProduct[]>([])
const loading = ref(false)
const keyword = ref('')
const siteId = ref<number | 'all'>('all')
const status = ref<'all' | 'bound' | 'unbound' | 'title_changed'>('all')
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const expanded = ref<Set<number>>(new Set())
const busy = reactive<Record<string, boolean>>({})

const totalPages = computed(() => Math.max(1, Math.ceil(total.value / pageSize.value)))

const bindOpen = ref(false)
const bindTarget = reactive<{ productId: number; skuIds: number[]; label: string }>({ productId: 0, skuIds: [], label: '' })
const bindMode = ref<'append' | 'replace'>('append')
const bindSiteId = ref<number | null>(null)
const bindGoods = ref<SourceGoods[]>([])
const bindGoodsLoading = ref(false)
const bindSearch = ref('')
const bindSelected = ref<number[]>([])
const bindSubmitting = ref(false)

const stateLabel = (state?: string) => {
  if (state === 'available') return L.value.available
  if (state === 'out_of_stock') return L.value.outOfStock
  if (state === 'paused') return L.value.paused
  if (state === 'error') return L.value.error
  if (state === 'none') return L.value.none
  return state || '-'
}

const stateClass = (state?: string) => {
  if (state === 'available') return 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
  if (state === 'out_of_stock') return 'border-status-warn-border bg-status-warn-bg text-status-warn-fg'
  if (state === 'error') return 'border-status-danger-border bg-status-danger-bg text-status-danger-fg'
  if (state === 'paused') return 'border-border bg-muted text-muted-foreground'
  return 'border-border bg-muted/50 text-muted-foreground'
}

const formatPrice = (value: unknown) => `¥${Number(value || 0).toFixed(2)}`
const stockText = (value: number) => (Number(value) === -1 ? '∞' : String(value ?? 0))

const loadSites = async () => {
  try {
    const result = await sourceCollectAPI.listSites()
    sites.value = Array.isArray(result) ? result : []
    const firstSiteId = sites.value[0]?.id
    if (!bindSiteId.value && firstSiteId) bindSiteId.value = firstSiteId
  } catch { sites.value = [] }
}

const loadProducts = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = { page: page.value, page_size: pageSize.value }
    if (keyword.value.trim()) params.search = keyword.value.trim()
    if (siteId.value !== 'all') params.site_id = siteId.value
    if (status.value === 'bound') params.status = 'bound'
    else if (status.value === 'unbound') params.status = 'unbound'
    else if (status.value === 'title_changed') params.title_changed = 1
    const result = await sourceCollectAPI.listBindingProducts(params)
    products.value = result.items
    total.value = Number(result.pagination?.total || 0)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const applyFilter = () => {
  page.value = 1
  loadProducts()
}

const changePage = (delta: number) => {
  const next = page.value + delta
  if (next < 1 || next > totalPages.value) return
  page.value = next
  loadProducts()
}

const toggleExpand = (id: number) => {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expanded.value = next
}

const reloadKeepExpand = async (productId?: number) => {
  const keep = new Set(expanded.value)
  await loadProducts()
  if (productId) keep.add(productId)
  expanded.value = keep
}

const syncProduct = async (row: SourceBindingProduct) => {
  busy[`p-${row.product_id}`] = true
  try {
    await sourceCollectAPI.syncProduct(row.product_id)
    notifySuccess(L.value.synced)
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '同步失败')
  } finally {
    busy[`p-${row.product_id}`] = false
  }
}

const syncSku = async (row: SourceBindingProduct, sku: SourceSKUBinding) => {
  busy[`sku-${sku.local_sku_id}`] = true
  try {
    await sourceCollectAPI.syncSku(sku.local_sku_id)
    notifySuccess(L.value.synced)
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '同步失败')
  } finally {
    busy[`sku-${sku.local_sku_id}`] = false
  }
}

const syncBinding = async (row: SourceBindingProduct, binding: SourceBinding) => {
  busy[`b-${binding.id}`] = true
  try {
    await sourceCollectAPI.syncBinding(binding.id)
    notifySuccess(L.value.synced)
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '同步失败')
  } finally {
    busy[`b-${binding.id}`] = false
  }
}

const toggleBinding = async (row: SourceBindingProduct, binding: SourceBinding) => {
  busy[`t-${binding.id}`] = true
  try {
    await sourceCollectAPI.setBindingEnabled(binding.id, !binding.enabled)
    notifySuccess()
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '操作失败')
  } finally {
    busy[`t-${binding.id}`] = false
  }
}

const toggleSkuAll = async (row: SourceBindingProduct, sku: SourceSKUBinding) => {
  const next = !(sku.enabled_count > 0)
  busy[`sa-${sku.local_sku_id}`] = true
  try {
    await sourceCollectAPI.setSkuEnabledAll(sku.local_sku_id, next)
    notifySuccess()
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '操作失败')
  } finally {
    busy[`sa-${sku.local_sku_id}`] = false
  }
}

const removeBinding = async (row: SourceBindingProduct, binding: SourceBinding) => {
  const ok = await confirmAction({
    title: L.value.title,
    description: `${binding.source_title} · ${binding.site_name}`,
    confirmText: L.value.confirmBind,
    cancelText: L.value.cancel,
    variant: 'destructive',
  })
  if (!ok) return
  busy[`d-${binding.id}`] = true
  try {
    await sourceCollectAPI.deleteBinding(binding.id)
    notifySuccess()
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '操作失败')
  } finally {
    busy[`d-${binding.id}`] = false
  }
}

const applyTitle = async (row: SourceBindingProduct, binding: SourceBinding) => {
  busy[`at-${binding.id}`] = true
  try {
    await sourceCollectAPI.applyUpstreamTitle(binding.id, 'zh-CN')
    notifySuccess()
    await reloadKeepExpand(row.product_id)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '操作失败')
  } finally {
    busy[`at-${binding.id}`] = false
  }
}

const openBind = (row: SourceBindingProduct, skuIds: number[], label: string) => {
  bindTarget.productId = row.product_id
  bindTarget.skuIds = skuIds
  bindTarget.label = label
  bindSelected.value = []
  bindSearch.value = ''
  bindMode.value = 'append'
  bindOpen.value = true
  loadBindGoods()
}

const loadBindGoods = async () => {
  bindGoodsLoading.value = true
  try {
    const params: Record<string, any> = { page: 1, page_size: 50 }
    if (bindSiteId.value) params.site_id = bindSiteId.value
    if (bindSearch.value.trim()) params.search = bindSearch.value.trim()
    const result = await sourceCollectAPI.listGoods(params)
    bindGoods.value = result.items
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  } finally {
    bindGoodsLoading.value = false
  }
}

const toggleBindGoods = (id: number) => {
  const idx = bindSelected.value.indexOf(id)
  if (idx >= 0) bindSelected.value.splice(idx, 1)
  else bindSelected.value.push(id)
}

const submitBind = async () => {
  if (!bindSelected.value.length || !bindTarget.skuIds.length) return
  if (bindMode.value === 'replace') {
    const ok = await confirmAction({
      title: L.value.bindTitle,
      description: L.value.replaceConfirm,
      confirmText: L.value.confirmBind,
      cancelText: L.value.cancel,
      variant: 'destructive',
    })
    if (!ok) return
  }
  bindSubmitting.value = true
  try {
    await sourceCollectAPI.batchBind({
      local_sku_ids: bindTarget.skuIds,
      source_goods_ids: [...bindSelected.value],
      mode: bindMode.value,
    })
    bindOpen.value = false
    notifySuccess()
    await reloadKeepExpand(bindTarget.productId)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '绑定失败')
  } finally {
    bindSubmitting.value = false
  }
}

const specText = (sku: SourceSKUBinding) => {
  const values = sku.spec_values || {}
  const text = Object.values(values).filter((v) => String(v || '').trim()).join(' / ')
  return text || sku.sku_code || `#${sku.local_sku_id}`
}

onMounted(async () => {
  await loadSites()
  await loadProducts()
})
</script>

<template>
  <div class="space-y-4">
    <div>
      <h1 class="text-ui-xl font-semibold text-foreground">{{ L.title }}</h1>
      <p class="mt-0.5 text-ui-xs text-muted-foreground">{{ L.hint }}</p>
    </div>

    <div class="flex flex-wrap items-center gap-2 rounded-xl border border-border bg-background p-2.5">
      <div class="relative min-w-[200px] flex-1">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="keyword" class="h-9 pl-8" :placeholder="L.search" @keyup.enter="applyFilter" />
      </div>
      <Select v-model="siteId" @update:model-value="applyFilter">
        <SelectTrigger class="h-9 w-40 bg-background"><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="all">{{ L.allSites }}</SelectItem>
          <SelectItem v-for="site in sites" :key="site.id" :value="site.id">{{ site.name }}</SelectItem>
        </SelectContent>
      </Select>
      <Select v-model="status" @update:model-value="applyFilter">
        <SelectTrigger class="h-9 w-40 bg-background"><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="all">{{ L.all }}</SelectItem>
          <SelectItem value="bound">{{ L.boundOnly }}</SelectItem>
          <SelectItem value="unbound">{{ L.unboundOnly }}</SelectItem>
          <SelectItem value="title_changed">{{ L.titleChanged }}</SelectItem>
        </SelectContent>
      </Select>
      <Button size="sm" variant="secondary" @click="applyFilter">{{ L.search }}</Button>
    </div>

    <div class="overflow-hidden rounded-xl border border-border bg-background">
      <div class="hidden grid-cols-[minmax(0,1fr)_170px_130px_130px] gap-3 border-b border-border bg-muted/30 px-4 py-2 text-[11px] font-medium text-muted-foreground md:grid">
        <span>{{ L.product }}</span>
        <span>{{ L.sku }}</span>
        <span>{{ L.state }}</span>
        <span class="text-right">{{ L.action }}</span>
      </div>
      <div v-if="loading" class="px-4 py-12 text-center text-sm text-muted-foreground">...</div>
      <div v-else-if="!products.length" class="px-4 py-12 text-center text-sm text-muted-foreground">{{ L.empty }}</div>
      <div v-else>
        <div v-for="row in products" :key="row.product_id" class="border-b border-border last:border-b-0">
          <div class="grid grid-cols-1 gap-2 px-4 py-3 md:grid-cols-[minmax(0,1fr)_170px_130px_130px] md:items-center md:gap-3">
            <button type="button" class="flex min-w-0 items-start gap-2 text-left" @click="toggleExpand(row.product_id)">
              <ChevronDown v-if="expanded.has(row.product_id)" class="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
              <ChevronRight v-else class="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
              <div class="min-w-0">
                <div class="truncate text-sm font-medium text-foreground">{{ row.product_title || `#${row.product_id}` }}</div>
                <div class="mt-0.5 flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                  <span>{{ row.category_name || '-' }}</span>
                  <span v-if="!row.is_active" class="rounded-full border border-border bg-muted px-1.5 py-0.5">{{ L.paused }}</span>
                  <span v-if="row.title_changed" class="rounded-full border border-status-warn-border bg-status-warn-bg px-1.5 py-0.5 text-status-warn-fg">{{ L.titleChanged }}</span>
                </div>
              </div>
            </button>
            <div class="text-xs text-muted-foreground">{{ L.skuCount(row.bound_sku_count, row.sku_count) }}</div>
            <div>
              <span class="inline-flex rounded-full border px-2 py-0.5 text-[11px]" :class="stateClass(row.state === 'none' ? 'none' : row.state)">{{ stateLabel(row.state) }}</span>
            </div>
            <div class="flex flex-wrap gap-1.5 md:justify-end">
              <Button size="xs" variant="outline" :disabled="busy[`p-${row.product_id}`]" @click="syncProduct(row)">
                <RefreshCw class="mr-1 h-3.5 w-3.5" :class="{ 'animate-spin': busy[`p-${row.product_id}`] }" />{{ L.sync }}
              </Button>
              <Button size="xs" variant="outline" @click="openBind(row, row.skus.filter((s) => s.is_active).map((s) => s.local_sku_id), row.product_title)">
                <Link2 class="mr-1 h-3.5 w-3.5" />{{ L.bind }}
              </Button>
            </div>
          </div>

          <div v-if="expanded.has(row.product_id)" class="border-t border-border bg-muted/20 px-4 py-3">
            <div v-if="!row.skus?.length" class="text-xs text-muted-foreground">{{ L.empty }}</div>
            <div v-for="sku in row.skus" :key="sku.local_sku_id" class="mb-3 space-y-2 rounded-lg border border-border bg-background p-3 last:mb-0">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="min-w-0">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="truncate text-sm font-medium text-foreground">{{ specText(sku) }}</span>
                    <span class="rounded-full border px-2 py-0.5 text-[10px]" :class="stateClass(sku.state)">{{ stateLabel(sku.state) }}</span>
                  </div>
                  <div class="mt-0.5 flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground">
                    <span class="font-mono">{{ formatPrice(sku.price_amount) }}</span>
                    <span>{{ L.boundCount(sku.bound_count) }}</span>
                    <span>{{ L.localStock }}: <span class="font-mono text-foreground">{{ stockText(sku.manual_stock_total) }}</span></span>
                  </div>
                </div>
                <div class="flex flex-wrap items-center gap-1.5">
                  <Button size="xs" variant="outline" :disabled="busy[`sku-${sku.local_sku_id}`]" @click="syncSku(row, sku)">
                    <RefreshCw class="mr-1 h-3.5 w-3.5" :class="{ 'animate-spin': busy[`sku-${sku.local_sku_id}`] }" />{{ L.sync }}
                  </Button>
                  <Button size="xs" variant="outline" @click="openBind(row, [sku.local_sku_id], specText(sku))">
                    <Plus class="mr-1 h-3.5 w-3.5" />{{ L.bind }}
                  </Button>
                  <Button v-if="sku.bound_count > 0" size="xs" variant="ghost" :disabled="busy[`sa-${sku.local_sku_id}`]" @click="toggleSkuAll(row, sku)">
                    {{ sku.enabled_count > 0 ? L.pause : L.enable }}
                  </Button>
                </div>
              </div>

              <div v-if="!sku.bindings?.length" class="rounded-lg border border-dashed border-border px-3 py-3 text-center text-xs text-muted-foreground">{{ L.noBindings }}</div>
              <div v-else class="space-y-1.5">
                <div v-for="binding in sku.bindings" :key="binding.id" class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/20 px-3 py-2">
                  <div class="min-w-0 flex-1">
                    <div class="flex flex-wrap items-center gap-2">
                      <span class="truncate text-xs font-medium text-foreground">{{ binding.source_title }}</span>
                      <span class="rounded-full border px-1.5 py-0.5 text-[10px]" :class="stateClass(binding.stock_state)">{{ stateLabel(binding.stock_state) }}</span>
                      <span v-if="!binding.enabled" class="rounded-full border border-border bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">{{ L.paused }}</span>
                      <span v-if="binding.title_changed" class="rounded-full border border-status-warn-border bg-status-warn-bg px-1.5 py-0.5 text-[10px] text-status-warn-fg">{{ L.titleChanged }}</span>
                    </div>
                    <div class="mt-0.5 flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                      <span>{{ binding.site_name }}</span>
                      <span>· {{ formatPrice(binding.price_amount) }}</span>
                      <span class="font-mono text-foreground">{{ L.localStock }} {{ stockText(binding.source_stock) }}</span>
                      <a v-if="binding.upstream_url" :href="binding.upstream_url" target="_blank" rel="noopener noreferrer" class="inline-flex items-center gap-1 text-primary hover:underline">
                        {{ L.upstream }}<ExternalLink class="h-3 w-3" />
                      </a>
                    </div>
                    <div v-if="binding.title_changed && binding.previous_name" class="mt-1 text-[11px] text-status-warn-fg">
                      {{ binding.previous_name }} → {{ binding.source_title }}
                    </div>
                  </div>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Button v-if="binding.title_changed" size="xs" variant="outline" :disabled="busy[`at-${binding.id}`]" @click="applyTitle(row, binding)">
                      {{ L.applyTitle }}
                    </Button>
                    <Button size="xs" variant="ghost" :disabled="busy[`t-${binding.id}`]" @click="toggleBinding(row, binding)">
                      {{ binding.enabled ? L.pause : L.enable }}
                    </Button>
                    <Button size="xs" variant="ghost" :disabled="busy[`b-${binding.id}`]" @click="syncBinding(row, binding)">
                      <RefreshCw class="h-3.5 w-3.5" :class="{ 'animate-spin': busy[`b-${binding.id}`] }" />
                    </Button>
                    <Button size="xs" variant="ghost" class="text-status-danger-fg" :disabled="busy[`d-${binding.id}`]" @click="removeBinding(row, binding)">
                      <Trash2 class="h-3.5 w-3.5" />
                    </Button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="flex items-center justify-between border-t border-border px-4 py-2.5 text-xs text-muted-foreground">
        <span>{{ total }}</span>
        <div class="flex items-center gap-1.5">
          <Button size="xs" variant="outline" :disabled="page <= 1 || loading" @click="changePage(-1)">‹</Button>
          <span class="px-1 font-mono">{{ page }}/{{ totalPages }}</span>
          <Button size="xs" variant="outline" :disabled="page >= totalPages || loading" @click="changePage(1)">›</Button>
        </div>
      </div>
    </div>

    <Dialog :open="bindOpen" @update:open="bindOpen = $event">
      <DialogContent class="max-h-[86dvh] max-w-2xl overflow-y-auto">
        <DialogHeader>
          <DialogTitle class="pr-8 text-left">{{ L.bindTitle }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-3">
          <div class="text-xs text-muted-foreground">{{ bindTarget.label }}</div>
          <div class="flex flex-wrap items-center gap-2">
            <Select v-model="bindSiteId" @update:model-value="loadBindGoods">
              <SelectTrigger class="h-9 w-44 bg-background"><SelectValue :placeholder="L.site" /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="site in sites" :key="site.id" :value="site.id">{{ site.name }}</SelectItem>
              </SelectContent>
            </Select>
            <div class="relative min-w-[180px] flex-1">
              <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input v-model="bindSearch" class="h-9 pl-8" :placeholder="L.search" @keyup.enter="loadBindGoods" />
            </div>
            <Button size="sm" variant="secondary" @click="loadBindGoods">{{ L.search }}</Button>
          </div>
          <div class="flex flex-wrap items-center gap-3 text-xs">
            <label class="flex cursor-pointer items-center gap-1.5">
              <input type="radio" value="append" v-model="bindMode" /> {{ L.append }}
            </label>
            <label class="flex cursor-pointer items-center gap-1.5">
              <input type="radio" value="replace" v-model="bindMode" /> {{ L.replace }}
            </label>
            <span class="ml-auto text-muted-foreground">{{ bindSelected.length }}</span>
          </div>
          <div class="max-h-72 overflow-y-auto rounded-lg border border-border">
            <div v-if="bindGoodsLoading" class="px-3 py-8 text-center text-xs text-muted-foreground">...</div>
            <div v-else-if="!bindGoods.length" class="px-3 py-8 text-center text-xs text-muted-foreground">{{ L.empty }}</div>
            <label
              v-for="item in bindGoods"
              :key="item.id"
              class="flex cursor-pointer items-center gap-3 border-b border-border px-3 py-2 text-xs last:border-b-0 hover:bg-muted/30"
            >
              <input type="checkbox" :checked="bindSelected.includes(item.id)" @change="toggleBindGoods(item.id)" />
              <div class="min-w-0 flex-1">
                <div class="truncate text-foreground">{{ item.name }}</div>
                <div class="mt-0.5 text-[11px] text-muted-foreground">{{ item.site_name }} · {{ item.category_name || '-' }}</div>
              </div>
              <div class="text-right">
                <div class="font-mono text-foreground">{{ formatPrice(item.price_amount) }}</div>
                <div class="text-[11px] text-muted-foreground">{{ L.localStock }} {{ item.stock }}</div>
              </div>
              <span class="rounded-full border px-1.5 py-0.5 text-[10px]" :class="stateClass(item.stock_state)">{{ stateLabel(item.stock_state) }}</span>
            </label>
          </div>
          <div class="flex justify-end gap-2 border-t border-border pt-3">
            <Button type="button" variant="outline" @click="bindOpen = false">{{ L.cancel }}</Button>
            <Button type="button" :disabled="bindSubmitting || !bindSelected.length" @click="submitBind">{{ L.confirmBind }}</Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>