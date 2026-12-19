import { api } from '@/api/client'

const unwrap = <T = any>(res: any): T => (res?.data?.data ?? res?.data ?? res) as T

export interface SourceSite {
  id: number
  name: string
  base_url: string
  goods_link_template: string
  is_active: boolean
  has_token?: boolean
  last_check_at?: string | null
  last_check_ok?: boolean
  last_check_error?: string
  last_goods_count?: number
  last_synced_at?: string | null
  goods_count?: number
  created_at?: string
  updated_at?: string
}

export interface SourceSitePayload {
  name: string
  base_url: string
  api_token?: string
  goods_link_template?: string
  is_active?: boolean
}

export interface SourceSiteTestResult {
  ok: boolean
  message?: string
  username?: string
  email?: string
}

export interface SourceCategory {
  id: number
  site_id: number
  external_id: string
  name: string
  sort_order?: number
  goods_count?: number
}

export interface SourceGoods {
  id: number
  site_id: number
  site_name?: string
  external_goods_id: string
  name: string
  previous_name?: string
  title_changed?: boolean
  price_amount: number
  stock: number
  buy_limit: number
  wholesale_prices?: unknown
  stock_state: 'available' | 'out_of_stock' | 'off_shelf' | 'error'
  category_id?: number | null
  category_name?: string
  source_url?: string
  last_seen_at?: string | null
  last_synced_at?: string | null
  last_error?: string
  bound_count?: number
}

export interface SourceGoodsDetail extends SourceGoods {
  description: string
  description_html: string
  suggested_price: number
  suggested_stock: number
  default_inactive: boolean
  default_bind_on_create: boolean
}

export interface SourceImportSettings {
  default_inactive: boolean
  price_multiplier: number
  price_rounding: 'none' | 'round_tenth' | 'ceil_int'
  default_bind_on_create: boolean
  auto_sync_enabled: boolean
  sync_interval_minutes: number
}

export interface SourceBinding {
  id: number
  local_sku_id: number
  source_site_id: number
  site_name: string
  source_goods_id: number
  external_goods_id: string
  source_title: string
  previous_name?: string
  title_changed: boolean
  price_amount: number
  source_stock: number
  stock_state: string
  enabled: boolean
  last_checked_at?: string | null
  last_error?: string
  upstream_url?: string
}

export interface SourceSKUBinding {
  local_sku_id: number
  sku_code: string
  spec_values?: Record<string, any>
  price_amount: number
  manual_stock_total: number
  is_active: boolean
  state: 'none' | 'paused' | 'available' | 'out_of_stock' | 'error'
  bound_count: number
  enabled_count: number
  last_checked_at?: string | null
  bindings: SourceBinding[]
}

export interface SourceBindingProduct {
  product_id: number
  product_title: string
  category_name?: string
  is_active: boolean
  sku_count: number
  bound_sku_count: number
  binding_count: number
  state: 'none' | 'paused' | 'available' | 'out_of_stock' | 'error'
  title_changed: boolean
  last_checked_at?: string | null
  skus: SourceSKUBinding[]
}

export interface SourceSKUUpstreamLinks {
  sku_id: number
  links: Array<{ url: string; price_amount: number }>
}

export interface SourcePrefill {
  goods_id: number
  site_id: number
  site_name: string
  name: string
  description_html?: string
  description?: string
  source_price: number
  suggested_price: number
  suggested_stock: number
  default_inactive: boolean
  default_bind_on_create: boolean
}

export const sourceCollectAPI = {
  // 货源站点
  listSites: async () => unwrap<SourceSite[]>(await api.get('/admin/source-sites')),
  createSite: async (payload: SourceSitePayload) => unwrap<SourceSite>(await api.post('/admin/source-sites', payload)),
  updateSite: async (id: number, payload: SourceSitePayload) => unwrap<SourceSite>(await api.put(`/admin/source-sites/${id}`, payload)),
  testSite: async (payload: { base_url: string; api_token: string; id?: number }) =>
    unwrap<SourceSiteTestResult>(await api.post('/admin/source-sites/test', payload)),
  testSavedSite: async (id: number) => unwrap<SourceSiteTestResult>(await api.post(`/admin/source-sites/${id}/test`)),
  syncSite: async (id: number) => unwrap<any>(await api.post(`/admin/source-sites/${id}/sync`)),

  // 货源选品
  listCategories: async (siteId?: number) => {
    const res = unwrap<{ items?: SourceCategory[] } | SourceCategory[]>(
      await api.get('/admin/source-goods/categories', { params: siteId ? { site_id: siteId } : {} })
    );
    return Array.isArray(res) ? res : res?.items || [];
  },
  listGoods: async (params: Record<string, any>) => {
    const res = await api.get('/admin/source-goods', { params })
    const body = res?.data ?? {}
    return {
      items: (body.data ?? []) as SourceGoods[],
      pagination: body.pagination ?? { page: 1, page_size: 20, total: (body.data ?? []).length },
    }
  },
  getGoods: async (id: number, refresh = false) =>
    unwrap<SourceGoodsDetail>(await api.get(`/admin/source-goods/${id}`, { params: refresh ? { refresh: 1 } : {} })),

  // 采集默认设置
  getImportSettings: async () => unwrap<SourceImportSettings>(await api.get('/admin/source-import-settings')),
  saveImportSettings: async (payload: SourceImportSettings) =>
    unwrap<SourceImportSettings>(await api.put('/admin/source-import-settings', payload)),
  resetImportSettings: async () => unwrap<SourceImportSettings>(await api.post('/admin/source-import-settings/reset')),

  // 货源绑定
  listBindingProducts: async (params: Record<string, any>) => {
    const res = await api.get('/admin/source-bindings/products', { params })
    const body = res?.data ?? {}
    return {
      items: (body.data ?? []) as SourceBindingProduct[],
      pagination: body.pagination ?? { page: 1, page_size: 20, total: (body.data ?? []).length },
    }
  },
  getProductBindings: async (productId: number) =>
    unwrap<SourceBindingProduct>(await api.get(`/admin/source-bindings/product/${productId}`)),
  getUpstreamLinks: async (skuIds: number[]) => {
    const ids = Array.from(new Set(skuIds.filter((id) => Number.isFinite(id) && id > 0)))
    if (!ids.length) return [] as SourceSKUUpstreamLinks[]
    return unwrap<SourceSKUUpstreamLinks[]>(
      await api.get('/admin/source-bindings/upstream-links', { params: { sku_ids: ids.join(',') } })
    )
  },
  createBinding: async (payload: { local_sku_id: number; source_goods_id: number }) =>
    unwrap<SourceBinding>(await api.post('/admin/source-bindings', payload)),
  batchBind: async (payload: { local_sku_ids: number[]; source_goods_ids: number[]; mode: 'append' | 'replace' }) =>
    unwrap<{ created: number; sku_count: number }>(await api.post('/admin/source-bindings/batch', payload)),
  setBindingEnabled: async (id: number, enabled: boolean) =>
    unwrap<any>(await api.put(`/admin/source-bindings/${id}/enabled`, { enabled })),
  setSkuEnabledAll: async (skuId: number, enabled: boolean) =>
    unwrap<any>(await api.post(`/admin/source-bindings/sku/${skuId}/enabled-all`, { enabled })),
  deleteBinding: async (id: number) => unwrap<any>(await api.delete(`/admin/source-bindings/${id}`)),
  syncBinding: async (id: number) => unwrap<any>(await api.post(`/admin/source-bindings/${id}/sync`)),
  syncSku: async (skuId: number) => unwrap<any>(await api.post(`/admin/source-bindings/sku/${skuId}/sync`)),
  syncProduct: async (productId: number) => unwrap<any>(await api.post(`/admin/source-bindings/product/${productId}/sync`)),
  applyUpstreamTitle: async (bindingId: number, locale: string) =>
    unwrap<any>(await api.post(`/admin/source-bindings/${bindingId}/apply-title`, { locale })),
}