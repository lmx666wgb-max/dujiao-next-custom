<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RotateCcw, Save, SlidersHorizontal } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { notifyError, notifySuccess } from '@/utils/notify'
import { sourceCollectAPI, type SourceImportSettings } from '@/api/sourcecollect'

const { locale } = useI18n()
const L = computed(() => {
  const en = String(locale.value).startsWith('en')
  const tw = String(locale.value).startsWith('zh-TW')
  return {
    title: en ? 'Import defaults' : tw ? '採集預設設定' : '采集默认设置',
    hint: en ? 'Applied when creating products from source goods.' : tw ? '從貨源建立商品時套用的全域預設值。' : '从货源创建商品时套用的全局默认值。',
    defaultInactive: en ? 'Create as inactive' : tw ? '預設下架' : '默认下架',
    defaultInactiveHint: en ? 'New products stay hidden until you publish them.' : tw ? '建立後先不下架販售，確認後再上架。' : '创建后先不上架，确认后再发布。',
    multiplier: en ? 'Price multiplier' : tw ? '售價倍率' : '售价倍率',
    multiplierHint: en ? 'Suggested price = source price × multiplier' : tw ? '建議售價 = 貨源價 × 倍率' : '建议售价 = 货源价 × 倍率',
    rounding: en ? 'Price rounding' : tw ? '價格取整' : '价格取整',
    roundNone: en ? 'No rounding' : tw ? '不取整' : '不取整',
    roundTenth: en ? 'Round to 0.1' : tw ? '保留一位小數' : '保留一位小数',
    roundCeil: en ? 'Round up to integer' : tw ? '向上取整' : '向上取整',
    defaultBind: en ? 'Bind source after saving' : tw ? '儲存後綁定貨源' : '保存后绑定货源',
    defaultBindHint: en ? 'Can be changed per product in the create dialog.' : tw ? '新增商品時仍可單獨開關。' : '新增商品时仍可单独开关。',
    autoSync: en ? 'Scheduled sync' : tw ? '定時同步' : '定时同步',
    autoSyncHint: en ? 'Sync source sites and bound stock automatically.' : tw ? '自動同步站點商品與綁定庫存。' : '自动同步站点商品并更新绑定库存。',
    interval: en ? 'Sync interval (minutes)' : tw ? '同步間隔（分鐘）' : '同步间隔（分钟）',
    save: en ? 'Save settings' : tw ? '儲存設定' : '保存设置',
    reset: en ? 'Restore defaults' : tw ? '恢復預設' : '恢复默认',
    invalid: en ? 'Enter a valid multiplier and interval' : tw ? '請輸入有效的倍率與間隔' : '请填写有效的倍率和间隔',
  }
})

const loading = ref(false)
const saving = ref(false)
const form = reactive<SourceImportSettings>({
  default_inactive: true,
  price_multiplier: 1.15,
  price_rounding: 'round_tenth',
  default_bind_on_create: true,
  auto_sync_enabled: true,
  sync_interval_minutes: 30,
})

const apply = (data: SourceImportSettings) => {
  form.default_inactive = Boolean(data.default_inactive)
  form.price_multiplier = Number(data.price_multiplier ?? 1)
  form.price_rounding = data.price_rounding || 'round_tenth'
  form.default_bind_on_create = Boolean(data.default_bind_on_create)
  form.auto_sync_enabled = Boolean(data.auto_sync_enabled)
  form.sync_interval_minutes = Number(data.sync_interval_minutes ?? 30)
}

const load = async () => {
  loading.value = true
  try {
    apply(await sourceCollectAPI.getImportSettings())
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

const save = async () => {
  const multiplier = Number(form.price_multiplier)
  const interval = Number(form.sync_interval_minutes)
  if (!Number.isFinite(multiplier) || multiplier <= 0 || !Number.isFinite(interval) || interval < 1) {
    notifyError(L.value.invalid)
    return
  }
  saving.value = true
  try {
    const saved = await sourceCollectAPI.saveImportSettings({
      ...form,
      price_multiplier: multiplier,
      sync_interval_minutes: Math.floor(interval),
    })
    apply(saved)
    notifySuccess()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

const reset = async () => {
  saving.value = true
  try {
    apply(await sourceCollectAPI.resetImportSettings())
    notifySuccess()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message || '恢复失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div>
      <h1 class="text-ui-xl font-semibold text-foreground">{{ L.title }}</h1>
      <p class="mt-0.5 text-ui-xs text-muted-foreground">{{ L.hint }}</p>
    </div>

    <div class="max-w-3xl rounded-xl border border-border bg-background">
      <div class="flex items-center gap-2 border-b border-border px-4 py-3 text-sm font-medium text-foreground">
        <SlidersHorizontal class="h-4 w-4 text-muted-foreground" />
        {{ L.title }}
      </div>
      <div class="space-y-1 divide-y divide-border px-4">
        <div class="flex flex-wrap items-center justify-between gap-3 py-3.5">
          <div>
            <div class="text-sm text-foreground">{{ L.defaultInactive }}</div>
            <div class="mt-0.5 text-[11px] text-muted-foreground">{{ L.defaultInactiveHint }}</div>
          </div>
          <Switch v-model="form.default_inactive" />
        </div>
        <div class="flex flex-wrap items-center justify-between gap-3 py-3.5">
          <div>
            <div class="text-sm text-foreground">{{ L.defaultBind }}</div>
            <div class="mt-0.5 text-[11px] text-muted-foreground">{{ L.defaultBindHint }}</div>
          </div>
          <Switch v-model="form.default_bind_on_create" />
        </div>
        <div class="grid grid-cols-1 gap-4 py-3.5 md:grid-cols-2">
          <div class="space-y-1.5">
            <div class="text-sm text-foreground">{{ L.multiplier }}</div>
            <Input v-model.number="form.price_multiplier" type="number" min="0.01" step="0.01" class="w-40" />
            <p class="text-[11px] text-muted-foreground">{{ L.multiplierHint }}</p>
          </div>
          <div class="space-y-1.5">
            <div class="text-sm text-foreground">{{ L.rounding }}</div>
            <Select v-model="form.price_rounding">
              <SelectTrigger class="w-48 bg-background"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="none">{{ L.roundNone }}</SelectItem>
                <SelectItem value="round_tenth">{{ L.roundTenth }}</SelectItem>
                <SelectItem value="ceil_int">{{ L.roundCeil }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
        <div class="flex flex-wrap items-center justify-between gap-3 py-3.5">
          <div>
            <div class="text-sm text-foreground">{{ L.autoSync }}</div>
            <div class="mt-0.5 text-[11px] text-muted-foreground">{{ L.autoSyncHint }}</div>
          </div>
          <Switch v-model="form.auto_sync_enabled" />
        </div>
        <div class="flex flex-wrap items-center justify-between gap-3 py-3.5">
          <div class="text-sm text-foreground">{{ L.interval }}</div>
          <Input v-model.number="form.sync_interval_minutes" type="number" min="1" max="1440" class="w-32" />
        </div>
      </div>
      <div class="flex flex-wrap justify-end gap-2 border-t border-border px-4 py-3">
        <Button type="button" variant="outline" :disabled="saving" @click="reset">
          <RotateCcw class="mr-1.5 h-4 w-4" />{{ L.reset }}
        </Button>
        <Button type="button" :disabled="saving || loading" @click="save">
          <Save class="mr-1.5 h-4 w-4" />{{ L.save }}
        </Button>
      </div>
    </div>
  </div>
</template>