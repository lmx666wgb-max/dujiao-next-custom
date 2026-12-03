<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'
import { actionIconPresets as presetIcons } from './actionIcons'

const { t } = useI18n()

const MAX_ITEMS = 2
const supportedLanguages = ['zh-CN', 'zh-TW', 'en-US'] as const
type SupportedLanguage = (typeof supportedLanguages)[number]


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

interface BottomActionItem {
  id: number
  title: Record<SupportedLanguage, string>
  icon: string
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
  items: [] as BottomActionItem[],
})

const createEmptyItem = (): BottomActionItem => ({
  id: Date.now(),
  title: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
  icon: 'link',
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

const removeItem = (index: number) => {
  form.items.splice(index, 1)
}

const fetchConfig = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'bottom_action_config' })
    const data = res.data?.data
    if (data && typeof data === 'object') {
      const actions = (data as Record<string, unknown>).items
      if (Array.isArray(actions)) {
        form.items = (actions as Array<Record<string, unknown>>).slice(0, MAX_ITEMS).map((item, index) => ({
          id: (item.id as number) || Date.now() + index,
          title: {
            'zh-CN': ((item.title as Record<string, string>)?.['zh-CN']) || '',
            'zh-TW': ((item.title as Record<string, string>)?.['zh-TW']) || '',
            'en-US': ((item.title as Record<string, string>)?.['en-US']) || '',
          },
          icon: (item.icon as string) || 'link',
          link_type: item.link_type === 'external' ? 'external' : 'internal',
          url: (item.url as string) || '',
          target: item.target === '_blank' ? '_blank' : '_self',
          sort_order: typeof item.sort_order === 'number' ? item.sort_order : index,
          enabled: item.enabled !== false,
        }))
      }
    }
  } catch {
    // 首次使用无 bottom_action_config
  } finally {
    loaded.value = true
  }
}

const save = async () => {
  submitting.value = true
  try {
    const payload = {
      items: form.items.map((item, index) => ({
        id: item.id,
        title: { ...item.title },
        icon: item.icon,
        link_type: item.link_type,
        url: item.url.trim(),
        target: item.target,
        sort_order: item.sort_order ?? index,
        enabled: item.enabled,
      })),
    }
    await adminAPI.updateSettings({ key: 'bottom_action_config', value: payload })
    notifySuccess('底部按钮已保存')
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
            <h2 class="text-lg font-semibold">手机端底部按钮</h2>
            <p class="mt-1 text-xs text-muted-foreground">
              仅 Prism 手机端生效。固定保留「首页 / 购物车 / 我的」，最多再添加 {{ MAX_ITEMS }} 个；卡片样式不随按钮数量变化。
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

      <div v-if="form.items.length === 0" class="px-6 py-10 text-center text-sm text-muted-foreground">
        还没有底部按钮。默认显示「首页 / 购物车 / 我的」3 个；添加 1 个后共 4 个，添加 2 个后共 5 个。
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
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-muted-foreground">图标</label>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="preset in presetIcons"
                  :key="preset.key"
                  type="button"
                  class="flex h-8 w-8 items-center justify-center rounded-md border transition-colors"
                  :class="item.icon === preset.key ? 'border-primary bg-primary/10 text-primary' : 'border-input bg-background text-muted-foreground hover:border-primary/50'"
                  :title="preset.label"
                  @click="item.icon = preset.key"
                >
                  <component :is="preset.icon" class="h-4 w-4" :stroke-width="1.75" />
                </button>
              </div>
            </div>

            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                按钮名称（{{ props.currentLang }}）
              </label>
              <Input v-model="item.title[props.currentLang]" placeholder="例如：公告" />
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
        提示：4 个按钮时，第 1 个显示在「首页」旁边；5 个按钮时，第 2 个显示在「购物车」右侧、保持左右对称。未填名称或链接的按钮不会显示。
      </div>
    </div>
  </div>
</template>
