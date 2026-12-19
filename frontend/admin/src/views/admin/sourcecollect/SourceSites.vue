<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, RefreshCw, Pencil, Wifi, Globe2 } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { notifyError, notifySuccess } from '@/utils/notify'
import { sourceCollectAPI, type SourceSite } from '@/api/sourcecollect'

const { locale } = useI18n()
const L = computed(() => {
  const en = String(locale.value).startsWith('en')
  const tw = String(locale.value).startsWith('zh-TW')
  return {
    title: en ? 'Source sites' : tw ? '貨源站點' : '货源站点',
    hint: en ? 'Upstream sites used only for admin collection.' : tw ? '僅用於後台採集的站點，不會對外展示。' : '仅用于后台采集的站点，不会对外展示。',
    add: en ? 'Add site' : tw ? '新增站點' : '新增站点',
    name: en ? 'Site name' : tw ? '站點名稱' : '站点名称',
    baseUrl: en ? 'Site URL' : tw ? '站點地址' : '站点地址',
    token: en ? 'API token' : tw ? 'API 密鑰' : 'API 密钥',
    tokenKeep: en ? 'Leave blank to keep the current token' : tw ? '留空則保持原密鑰不變' : '留空则保持原密钥不变',
    linkTpl: en ? 'Goods link template' : tw ? '商品連結模板' : '商品链接模板',
    linkTplHint: '{id} ' + (en ? 'is replaced by upstream goods ID' : tw ? '會被替換為上游商品 ID' : '会被替换为上游商品 ID'),
    active: en ? 'Enabled' : tw ? '啟用' : '启用',
    test: en ? 'Test' : tw ? '測試' : '测试',
    sync: en ? 'Sync goods' : tw ? '同步商品' : '同步商品',
    edit: en ? 'Edit' : tw ? '編輯' : '编辑',
    empty: en ? 'No source sites yet' : tw ? '尚未新增貨源站點' : '还没有货源站点',
    emptyHint: en ? 'Add a site to start collecting goods.' : tw ? '新增站點後即可同步並選品。' : '新增站点后即可同步并选品。',
    goods: en ? 'items' : tw ? '件' : '件',
    goodsCol: en ? 'Goods' : tw ? '商品數量' : '商品数量',
    lastSync: en ? 'Last sync' : tw ? '最近同步' : '最近同步',
    actions: en ? 'Actions' : tw ? '操作' : '操作',
    connected: en ? 'Connected' : tw ? '連線正常' : '连接正常',
    checkFailed: en ? 'Check failed' : tw ? '檢測失敗' : '检测失败',
    checkedAt: en ? 'last checked' : tw ? '最近檢測' : '最近检测',
    neverSynced: en ? 'Not synced yet' : tw ? '暂未同步' : '暂未同步',
    save: en ? 'Save' : tw ? '儲存' : '保存',
    cancel: en ? 'Cancel' : tw ? '取消' : '取消',
    testing: en ? 'Testing...' : tw ? '測試中...' : '测试中...',
    syncing: en ? 'Syncing...' : tw ? '同步中...' : '同步中...',
    testOk: (name: string) => en ? `Connected: ${name}` : tw ? `連線成功：${name}` : `连接成功：${name}`,
    testFail: en ? 'Connection failed' : tw ? '連線失敗' : '连接失败',
    syncOk: (g: number) => en ? `Synced ${g} goods` : tw ? `已同步 ${g} 件商品` : `已同步 ${g} 件商品`,
    required: en ? 'Please fill in site name, URL and API token' : tw ? '請填寫站點名稱、站點地址和 API 密鑰' : '请填写站点名称、站点地址和 API 密钥',
  }
})

const loading = ref(false)
const sites = ref<SourceSite[]>([])
const busyMap = reactive<Record<string, boolean>>({})
const dialogOpen = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const form = reactive({
  name: '',
  base_url: '',
  api_token: '',
  goods_link_template: '/buy/{id}',
  is_active: true,
})
const tokenPlaceholder = computed(() => (editingId.value ? L.value.tokenKeep : ''))

const loadSites = async () => {
  loading.value = true
  try {
    const result = await sourceCollectAPI.listSites()
    sites.value = Array.isArray(result) ? result : []
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const openCreate = () => {
  editingId.value = null
  Object.assign(form, { name: '', base_url: '', api_token: '', goods_link_template: '/buy/{id}', is_active: true })
  dialogOpen.value = true
}

const openEdit = (site: SourceSite) => {
  editingId.value = site.id
  Object.assign(form, {
    name: site.name || '',
    base_url: site.base_url || '',
    api_token: '',
    goods_link_template: site.goods_link_template || '/buy/{id}',
    is_active: site.is_active !== false,
  })
  dialogOpen.value = true
}

const saveSite = async () => {
  if (!form.name.trim() || !form.base_url.trim() || (!editingId.value && !form.api_token.trim())) {
    notifyError(L.value.required)
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      base_url: form.base_url.trim(),
      goods_link_template: form.goods_link_template.trim() || '/buy/{id}',
      is_active: form.is_active,
      ...(form.api_token.trim() ? { api_token: form.api_token.trim() } : {}),
    }
    if (editingId.value) {
      await sourceCollectAPI.updateSite(editingId.value, payload)
    } else {
      await sourceCollectAPI.createSite(payload)
    }
    dialogOpen.value = false
    notifySuccess()
    await loadSites()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const testSite = async (site: SourceSite) => {
  busyMap[`test-${site.id}`] = true
  try {
    const result = await sourceCollectAPI.testSavedSite(site.id)
    if (result?.ok) notifySuccess(L.value.testOk(result.username || site.name))
    else notifyError(result?.message || L.value.testFail)
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || L.value.testFail)
  } finally {
    busyMap[`test-${site.id}`] = false
  }
}

const syncSite = async (site: SourceSite) => {
  busyMap[`sync-${site.id}`] = true
  try {
    const result: any = await sourceCollectAPI.syncSite(site.id)
    notifySuccess(L.value.syncOk(Number(result?.goods_count ?? result?.GoodsCount ?? 0)))
    await loadSites()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '同步失败')
  } finally {
    busyMap[`sync-${site.id}`] = false
  }
}

const formatTime = (value?: string | null) => {
  if (!value) return L.value.neverSynced
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return '-'
  return date.toLocaleString()
}

onMounted(loadSites)
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-ui-xl font-semibold text-foreground">{{ L.title }}</h1>
        <p class="mt-0.5 text-ui-xs text-muted-foreground">{{ L.hint }}</p>
      </div>
      <Button size="sm" @click="openCreate">
        <Plus class="mr-1.5 h-4 w-4" />
        {{ L.add }}
      </Button>
    </div>

    <div v-if="!loading && !sites.length" class="rounded-xl border border-dashed border-border bg-background px-6 py-12 text-center">
      <Globe2 class="mx-auto h-8 w-8 text-muted-foreground/60" />
      <div class="mt-3 text-sm font-medium text-foreground">{{ L.empty }}</div>
      <p class="mt-1 text-ui-xs text-muted-foreground">{{ L.emptyHint }}</p>
    </div>

    <div v-else class="overflow-hidden rounded-xl border border-border bg-background">
      <div class="hidden grid-cols-[minmax(0,1.5fr)_minmax(0,1.3fr)_120px_180px_260px] gap-4 border-b border-border bg-muted/30 px-4 py-2.5 text-[11px] font-medium text-muted-foreground md:grid">
        <span>{{ L.name }}</span>
        <span>{{ L.baseUrl }}</span>
        <span>{{ L.goodsCol }}</span>
        <span>{{ L.lastSync }}</span>
        <span class="text-right">{{ L.actions }}</span>
      </div>
      <div v-if="loading" class="px-4 py-10 text-center text-sm text-muted-foreground">...</div>
      <div v-else>
        <div
          v-for="site in sites"
          :key="site.id"
          class="grid grid-cols-1 gap-3 border-b border-border px-4 py-3.5 last:border-b-0 md:grid-cols-[minmax(0,1.5fr)_minmax(0,1.3fr)_120px_180px_260px] md:items-center md:gap-4"
        >
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="truncate text-sm font-medium text-foreground">{{ site.name }}</span>
              <span
                class="inline-flex rounded-full border px-2 py-0.5 text-[10px]"
                :class="site.is_active ? 'border-status-ok-border bg-status-ok-bg text-status-ok-fg' : 'border-border bg-muted text-muted-foreground'"
              >{{ L.active }} · {{ site.is_active ? 'ON' : 'OFF' }}</span>
            </div>
            <div v-if="site.last_check_at" class="mt-0.5 text-[11px]" :class="site.last_check_ok ? 'text-status-ok-fg' : 'text-status-danger-fg'">
              {{ site.last_check_ok ? L.connected : L.checkFailed }} · {{ L.checkedAt }} {{ formatTime(site.last_check_at) }}
            </div>
          </div>
          <div class="min-w-0 truncate font-mono text-xs text-muted-foreground" :title="site.base_url">{{ site.base_url }}</div>
          <div class="whitespace-nowrap text-xs tabular-nums text-foreground">
            {{ site.goods_count ?? site.last_goods_count ?? 0 }} {{ L.goods }}
          </div>
          <div class="whitespace-nowrap text-xs tabular-nums text-muted-foreground">{{ formatTime(site.last_synced_at) }}</div>
          <div class="flex flex-wrap items-center gap-2 md:justify-end">
            <Button size="xs" variant="outline" :disabled="busyMap[`test-${site.id}`]" @click="testSite(site)">
              <Wifi class="mr-1 h-3.5 w-3.5" />{{ busyMap[`test-${site.id}`] ? L.testing : L.test }}
            </Button>
            <Button size="xs" variant="outline" :disabled="busyMap[`sync-${site.id}`]" @click="syncSite(site)">
              <RefreshCw class="mr-1 h-3.5 w-3.5" :class="{ 'animate-spin': busyMap[`sync-${site.id}`] }" />
              {{ busyMap[`sync-${site.id}`] ? L.syncing : L.sync }}
            </Button>
            <Button size="xs" variant="ghost" @click="openEdit(site)">
              <Pencil class="mr-1 h-3.5 w-3.5" />{{ L.edit }}
            </Button>
          </div>
        </div>
      </div>
    </div>

    <Dialog :open="dialogOpen" @update:open="dialogOpen = $event">
      <DialogContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ editingId ? L.edit : L.add }}</DialogTitle>
        </DialogHeader>
        <form class="mt-3 space-y-4" @submit.prevent="saveSite">
          <div class="space-y-1.5">
            <Label>{{ L.name }}</Label>
            <Input v-model="form.name" :placeholder="L.name" />
          </div>
          <div class="space-y-1.5">
            <Label>{{ L.baseUrl }}</Label>
            <Input v-model="form.base_url" placeholder="https://source.example.com" />
          </div>
          <div class="space-y-1.5">
            <Label>{{ L.token }}</Label>
            <Input v-model="form.api_token" type="password" autocomplete="new-password" :placeholder="tokenPlaceholder" />
          </div>
          <div class="space-y-1.5">
            <Label>{{ L.linkTpl }}</Label>
            <Input v-model="form.goods_link_template" placeholder="/buy/{id}" />
            <p class="text-[11px] text-muted-foreground">{{ L.linkTplHint }}</p>
          </div>
          <div class="flex items-center justify-between rounded-lg border border-border px-3 py-2">
            <span class="text-sm text-foreground">{{ L.active }}</span>
            <Switch v-model="form.is_active" />
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <Button type="button" variant="outline" @click="dialogOpen = false">{{ L.cancel }}</Button>
            <Button type="submit" :disabled="saving">{{ L.save }}</Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>