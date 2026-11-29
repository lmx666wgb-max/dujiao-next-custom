<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

const { t } = useI18n()

const MAX_ITEMS = 3
const supportedLanguages = ['zh-CN', 'zh-TW', 'en-US'] as const
type SupportedLanguage = (typeof supportedLanguages)[number]

/** 内置跳转目标：与前台路由保持一致 */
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

interface TopActionItem {
  id: number
  title: Record<SupportedLanguage, string>
  link_type: 'internal' | 'external'
  url: string
  target: '_self' | '_blank'
  sort_order: number
  enabled: boolean
}

const props = defineProps<{
  currentLang: SupportedLanguage
}>()

const emit = defineEmits<{
  saved: []
}>()

const submitting = ref(false)
const loaded = ref(false)

const form = reactive({
  items: [] as TopActionItem[],
  display_mode: 'mobile' as 'mobile' | 'desktop' | 'all',
})

const createEmptyItem = (): TopActionItem => ({
  id: Date.now(),
  title: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
  link_type: 'internal',
  url: '/guest/orders',
  target: '_self',
  sort_order: form.items.length,
  enabled: true,
})

const addItem = () => {
  if (form.items.length >= MAX_ITEMS) return
  form.items.push(createEmptyItem())
}

/** 首次进入且从未保存过时，给出「查订单 + 登录」两个默认按钮 */
const defaultItems = (): TopActionItem[] => [
  {
    ...createEmptyItem(),
    id: 1,
    title: { 'zh-CN': '查订单', 'zh-TW': '', 'en-US': '' },
    link_type: 'internal',
    url: '/guest/orders',
    sort_order: 0,
  },
  {
    ...createEmptyItem(),
    id: 2,
    title: { 'zh-CN': '登录', 'zh-TW': '', 'en-US': '' },
    link_type: 'internal',
    url: '/auth/login',
    sort_order: 1,
  },
]

const removeItem = (index: number) => {
  form.items.splice(index, 1)
}

const fetchConfig = async () => {
  let hasSavedItems = false
  try {
    const res = await adminAPI.getSettings({ key: 'top_action_config' })
    const data = res.data?.data
    if (data && typeof data === 'object') {
      const actions = (data as Record<string, unknown>).items
      if (Array.isArray(actions)) {
        hasSavedItems = true
        form.items = (actions as Array<Record<string, unknown>>).map((item, index) => ({
          id: (item.id as number) || Date.now() + index,
          title: {
            'zh-CN': ((item.title as Record<string, string>)?.['zh-CN']) || '',
            'zh-TW': ((item.title as Record<string, string>)?.['zh-TW']) || '',
            'en-US': ((item.title as Record<string, string>)?.['en-US']) || '',
          },
          link_type: item.link_type === 'external' ? 'external' : 'internal',
          url: (item.url as string) || '',
          target: item.target === '_blank' ? '_blank' : '_self',
          sort_order: typeof item.sort_order === 'number' ? item.sort_order : index,
          enabled: item.enabled !== false,
        }))
      }
      const mode = String((data as Record<string, unknown>).display_mode || '')
      form.display_mode = mode === 'all' || mode === 'desktop' ? mode : 'mobile'
    }
  } catch {
    // 首次使用无 top_action_config
  } finally {
    if (!hasSavedItems) form.items = defaultItems()
    loaded.value = true
  }
}

const save = async () => {
  submitting.value = true
  try {
    const payload = {
      display_mode: form.display_mode,
      items: form.items.map((item, index) => ({
        id: item.id,
        title: { ...item.title },
        link_type: item.link_type,
        url: item.url.trim(),
        target: item.target,
        sort_order: item.sort_order ?? index,
        enabled: item.enabled,
      })),
    }
    await adminAPI.updateSettings({ key: 'top_action_config', value: payload })
    notifySuccess('顶栏按钮已保存')
    emit('saved')
  } catch {
    notifyError(t('admin.settings.alerts.saveFailed'))
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  fetchConfig()
})

defineExpose({ save, submitting })
</script>

<template>
  <div v-if="loaded" class="space-y-6">
    <div class="rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-6 py-4">
        <div class="flex items-center justify-between gap-3">
          <div>
            <h2 class="text-lg font-semibold">顶栏快捷按钮</h2>
            <p class="mt-1 text-xs text-muted-foreground">
              显示在前台顶栏右侧，可按「显示设备」控制范围；最多 {{ MAX_ITEMS }} 个，按排序值从小到大排列。
            </p>
          </div>
          <button
            class="shrink-0 rounded-md bg-primary px-3 py-1.5 text-xs font-medium text-primary-foreground transition-colors hover:bg-primary/90 disabled:opacity-50"
            :disabled="form.items.length >= MAX_ITEMS"
            @click="addItem"
          >
            {{ form.items.length >= MAX_ITEMS ? '已达上限' : '添加按钮' }}
          </button>
        </div>
      </div>

      <div class="flex flex-col gap-3 border-b border-border px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p class="text-sm font-medium">显示设备</p>
          <p class="mt-0.5 text-xs text-muted-foreground">
            默认仅手机端，电脑端继续使用原导航；需要两端都显示时选「手机 + 电脑」。
          </p>
        </div>
        <Select v-model="form.display_mode">
          <SelectTrigger class="h-9 w-full sm:w-44">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="mobile">仅手机端（默认）</SelectItem>
            <SelectItem value="desktop">仅电脑端</SelectItem>
            <SelectItem value="all">手机 + 电脑</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div v-if="form.items.length === 0" class="px-6 py-10 text-center text-sm text-muted-foreground">
        还没有快捷按钮。添加后会在前台顶栏「暗色模式 / 更多」左侧显示。
      </div>

      <div v-else class="divide-y divide-border">
        <div v-for="(item, index) in form.items" :key="item.id" class="space-y-3 px-6 py-5">
          <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-muted-foreground">按钮 {{ index + 1 }}</span>
            <div class="flex items-center gap-3">
              <div class="flex items-center gap-2 text-xs">
                <Switch v-model="item.enabled" />
                <Label class="text-xs">显示</Label>
              </div>
              <button class="text-xs text-destructive hover:underline" @click="removeItem(index)">
                删除
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                按钮名称（{{ props.currentLang }}）
              </label>
              <Input v-model="item.title[props.currentLang]" placeholder="例如：查订单" />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">跳转类型</label>
              <Select v-model="item.link_type">
                <SelectTrigger class="h-10"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="internal">内置页面</SelectItem>
                  <SelectItem value="external">自定义链接</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">跳转目标</label>
              <Select v-if="item.link_type === 'internal'" v-model="item.url">
                <SelectTrigger class="h-10"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="target in internalTargets" :key="target.value" :value="target.value">
                    {{ target.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <Input v-else v-model="item.url" placeholder="https://example.com" />
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">打开方式</label>
              <Select v-model="item.target">
                <SelectTrigger class="h-10"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="_self">当前窗口</SelectItem>
                  <SelectItem value="_blank">新窗口</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">排序</label>
              <Input v-model.number="item.sort_order" type="number" placeholder="0" />
            </div>
          </div>
        </div>
      </div>

      <div class="border-t border-border bg-muted/20 px-6 py-3 text-xs text-muted-foreground">
        提示：登录 / 注册类按钮会自动使用实心主色样式；其余按钮为描边胶囊。外链请填写完整 URL，未填名称的按钮不会显示。
      </div>
    </div>
  </div>
</template>
