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

const MAX_CUSTOM_ITEMS = 10
const supportedLanguages = ['zh-CN', 'zh-TW', 'en-US'] as const
type SupportedLanguage = (typeof supportedLanguages)[number]


interface CustomNavItem {
  id: number
  title: Record<SupportedLanguage, string>
  link_type: 'internal' | 'external'
  url: string
  target: '_self' | '_blank'
  sort_order: number
  enabled: boolean
  icon: string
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
  builtin: {
    blog: true,
    notice: true,
    about: true,
    home_news_mobile: true,
  },
  customItems: [] as CustomNavItem[],
})

const createEmptyItem = (): CustomNavItem => ({
  id: Date.now(),
  title: { 'zh-CN': '', 'zh-TW': '', 'en-US': '' },
  link_type: 'internal',
  url: '',
  target: '_self',
  sort_order: 0,
  enabled: true,
  icon: 'link',
})

const addItem = () => {
  if (form.customItems.length >= MAX_CUSTOM_ITEMS) return
  form.customItems.push(createEmptyItem())
}

const removeItem = (index: number) => {
  form.customItems.splice(index, 1)
}

const fetchNavConfig = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'nav_config' })
    const data = res.data?.data
    if (data && typeof data === 'object') {
      const d = data as Record<string, unknown>
      if (d.builtin && typeof d.builtin === 'object') {
        const b = d.builtin as Record<string, boolean>
        form.builtin.blog = b.blog !== false
        form.builtin.notice = b.notice !== false
        form.builtin.about = b.about !== false
        form.builtin.home_news_mobile = b.home_news_mobile !== false
      }
      if (Array.isArray(d.custom_items)) {
        form.customItems = (d.custom_items as Array<Record<string, unknown>>).map((item) => ({
          id: (item.id as number) || Date.now(),
          title: {
            'zh-CN': ((item.title as Record<string, string>)?.['zh-CN']) || '',
            'zh-TW': ((item.title as Record<string, string>)?.['zh-TW']) || '',
            'en-US': ((item.title as Record<string, string>)?.['en-US']) || '',
          },
          link_type: item.link_type === 'external' ? 'external' : 'internal',
          url: (item.url as string) || '',
          target: item.target === '_blank' ? '_blank' : '_self',
          sort_order: (item.sort_order as number) || 0,
          enabled: item.enabled !== false,
          icon: (item.icon as string) || 'link',
        }))
      }
    }
  } catch {
    // 首次使用，无数据
  } finally {
    loaded.value = true
  }
}

const save = async () => {
  submitting.value = true
  try {
    const payload = {
      key: 'nav_config',
      value: {
        builtin: { ...form.builtin },
        custom_items: form.customItems.map((item) => ({
          id: item.id,
          title: { ...item.title },
          link_type: item.link_type,
          url: item.url,
          target: item.target,
          sort_order: item.sort_order,
          enabled: item.enabled,
          icon: item.icon,
        })),
      },
    }
    await adminAPI.updateSettings(payload)
    notifySuccess(t('admin.settings.alerts.saveSuccess'))
    emit('saved')
  } catch {
    notifyError(t('admin.settings.alerts.saveFailed'))
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  fetchNavConfig()
})

defineExpose({ save, submitting })
</script>

<template>
  <div v-if="loaded" class="space-y-6">
    <!-- 内置导航项 -->
    <div class="rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-6 py-4">
        <h2 class="text-lg font-semibold">{{ t('admin.settings.navigation.builtin.title') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.navigation.builtin.subtitle') }}</p>
      </div>
      <div class="divide-y divide-border px-6">
        <div class="flex items-center justify-between py-4">
          <Label class="text-sm font-medium">{{ t('admin.settings.navigation.builtin.blog') }}</Label>
          <Switch v-model="form.builtin.blog" />
        </div>
        <div class="flex items-center justify-between py-4">
          <Label class="text-sm font-medium">{{ t('admin.settings.navigation.builtin.notice') }}</Label>
          <Switch v-model="form.builtin.notice" />
        </div>
        <div class="flex items-center justify-between py-4">
          <Label class="text-sm font-medium">{{ t('admin.settings.navigation.builtin.about') }}</Label>
          <Switch v-model="form.builtin.about" />
        </div>
      </div>
    </div>

    <!-- 首页模块 -->
    <div class="rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-6 py-4">
        <h2 class="text-lg font-semibold">{{ t('admin.settings.navigation.homeModule.title') }}</h2>
        <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.navigation.homeModule.subtitle') }}</p>
      </div>
      <div class="divide-y divide-border px-6">
        <div class="flex items-center justify-between gap-4 py-4">
          <div>
            <Label class="text-sm font-medium">{{ t('admin.settings.navigation.homeModule.latestMobile') }}</Label>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.navigation.homeModule.latestMobileDesc') }}</p>
          </div>
          <Switch v-model="form.builtin.home_news_mobile" />
        </div>
      </div>
    </div>

    <!-- 自定义导航项 -->
    <div class="rounded-xl border border-border bg-card">
      <div class="border-b border-border bg-muted/40 px-6 py-4">
        <div class="flex items-center justify-between">
          <div>
            <h2 class="text-lg font-semibold">{{ t('admin.settings.navigation.custom.title') }}</h2>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('admin.settings.navigation.custom.subtitle', { max: MAX_CUSTOM_ITEMS }) }}</p>
          </div>
          <button
            class="rounded-md bg-primary px-3 py-1.5 text-xs font-medium text-primary-foreground transition-colors hover:bg-primary/90 disabled:opacity-50"
            :disabled="form.customItems.length >= MAX_CUSTOM_ITEMS"
            @click="addItem"
          >
            {{ form.customItems.length >= MAX_CUSTOM_ITEMS ? t('admin.settings.navigation.custom.maxReached') : t('admin.settings.navigation.custom.add') }}
          </button>
        </div>
      </div>

      <div v-if="form.customItems.length === 0" class="px-6 py-8 text-center text-sm text-muted-foreground">
        {{ t('admin.settings.navigation.custom.empty') }}
      </div>

      <div v-else class="divide-y divide-border">
        <div v-for="(item, index) in form.customItems" :key="item.id" class="px-6 py-4 space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-sm font-medium text-muted-foreground">#{{ index + 1 }}</span>
            <div class="flex items-center gap-3">
              <div class="flex items-center gap-2 text-xs">
                <Switch v-model="item.enabled" />
                <Label class="text-xs">{{ t('admin.settings.navigation.custom.fields.enabled') }}</Label>
              </div>
              <button
                class="text-xs text-destructive hover:underline"
                @click="removeItem(index)"
              >
                {{ t('admin.settings.navigation.custom.delete') }}
              </button>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <!-- 图标 -->
            <div class="sm:col-span-2">
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.icon') }}
              </label>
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

            <!-- 标题 -->
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.title') }} ({{ props.currentLang }})
              </label>
              <Input v-model="item.title[props.currentLang]" :placeholder="t('admin.settings.navigation.custom.fields.title')" />
            </div>

            <!-- 链接类型 -->
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.linkType') }}
              </label>
              <Select v-model="item.link_type">
                <SelectTrigger class="h-10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="internal">{{ t('admin.settings.navigation.custom.fields.linkTypeInternal') }}</SelectItem>
                  <SelectItem value="external">{{ t('admin.settings.navigation.custom.fields.linkTypeExternal') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- URL -->
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.url') }}
              </label>
              <Input
                v-model="item.url"
                :placeholder="item.link_type === 'internal' ? t('admin.settings.navigation.custom.fields.urlPlaceholderInternal') : t('admin.settings.navigation.custom.fields.urlPlaceholderExternal')"
              />
            </div>

            <!-- 打开方式 -->
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.target') }}
              </label>
              <Select v-model="item.target">
                <SelectTrigger class="h-10">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="_self">{{ t('admin.settings.navigation.custom.fields.targetSelf') }}</SelectItem>
                  <SelectItem value="_blank">{{ t('admin.settings.navigation.custom.fields.targetBlank') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- 排序 -->
            <div>
              <label class="mb-1 block text-xs font-medium text-muted-foreground">
                {{ t('admin.settings.navigation.custom.fields.sortOrder') }}
              </label>
              <Input v-model.number="item.sort_order" type="number" placeholder="0" />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
