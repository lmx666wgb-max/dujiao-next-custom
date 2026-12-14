<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'
import SupportWidgetSettingsCard from './SupportWidgetSettingsCard.vue'

type FeatureKey =
  | 'arrival_reminder'
  | 'guest_order_summary'
  | 'guest_order_balance_pay'
  | 'fly_to_cart'
  | 'currency_format'
  | 'scroll_restoration'
  | 'prism_top_actions'
  | 'prism_bottom_actions'
  | 'prism_theme_transition'

type FeatureScope = 'prism' | 'global'

interface FeatureDefinition {
  key: FeatureKey
  scope: FeatureScope
}

const featureDefinitions: FeatureDefinition[] = [
  { key: 'arrival_reminder', scope: 'prism' },
  { key: 'guest_order_summary', scope: 'prism' },
  { key: 'guest_order_balance_pay', scope: 'prism' },
  { key: 'fly_to_cart', scope: 'prism' },
  { key: 'currency_format', scope: 'global' },
  { key: 'scroll_restoration', scope: 'global' },
  { key: 'prism_top_actions', scope: 'prism' },
  { key: 'prism_bottom_actions', scope: 'prism' },
  { key: 'prism_theme_transition', scope: 'prism' },
]

const defaultFlags = (): Record<FeatureKey, boolean> => ({
  arrival_reminder: true,
  guest_order_summary: true,
  guest_order_balance_pay: true,
  fly_to_cart: true,
  currency_format: true,
  scroll_restoration: true,
  prism_top_actions: true,
  prism_bottom_actions: true,
  prism_theme_transition: true,
})

const { t } = useI18n()
const emit = defineEmits<{ saved: [] }>()
const loading = ref(false)
const submitting = ref(false)
const form = reactive<Record<FeatureKey, boolean>>(defaultFlags())
const supportWidgetRef = ref<InstanceType<typeof SupportWidgetSettingsCard>>()

const featureItems = computed(() =>
  featureDefinitions.map((item) => ({
    ...item,
    title: t(`admin.settings.storefrontFeatures.items.${item.key}.title`),
    description: t(`admin.settings.storefrontFeatures.items.${item.key}.description`),
  })),
)

const load = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getSettings({ key: 'storefront_feature_flags' })
    const data = res.data?.data as Record<string, unknown> | undefined
    const next = defaultFlags()
    for (const item of featureDefinitions) {
      if (typeof data?.[item.key] === 'boolean') {
        next[item.key] = data[item.key] as boolean
      }
    }
    Object.assign(form, next)
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.storefrontFeatures.loadFailed'))
  } finally {
    loading.value = false
  }
}

const save = async () => {
  submitting.value = true
  try {
    await adminAPI.updateSettings({
      key: 'storefront_feature_flags',
      value: { ...form },
    })
    await supportWidgetRef.value?.save({ silent: true })
    notifySuccess(t('admin.settings.alerts.saveSuccess'))
    emit('saved')
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.alerts.saveFailed'))
  } finally {
    submitting.value = false
  }
}

const restoreDefaults = async () => {
  Object.assign(form, defaultFlags())
  await save()
}

onMounted(load)

defineExpose({ save, restoreDefaults, submitting, loading })
</script>

<template>
  <div class="space-y-6">
    <div class="rounded-xl border border-border bg-card p-6">
      <div class="flex flex-col gap-3 border-b border-border pb-5 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h2 class="text-lg font-semibold">{{ t('admin.settings.storefrontFeatures.title') }}</h2>
          <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.settings.storefrontFeatures.subtitle') }}</p>
        </div>
        <Button variant="outline" size="sm" :disabled="loading || submitting" @click="restoreDefaults">
          {{ t('admin.settings.storefrontFeatures.restoreDefaults') }}
        </Button>
      </div>

      <div class="mt-4 rounded-lg border border-status-warn-border bg-status-warn-bg px-4 py-3 text-sm text-status-warn-fg dark:border-status-warn-border dark:bg-status-warn-bg dark:text-status-warn-fg">
        {{ t('admin.settings.storefrontFeatures.hint') }}
      </div>

      <div v-if="loading" class="py-10 text-center text-sm text-muted-foreground">
        {{ t('common.loading') }}
      </div>

      <div v-else class="mt-5 divide-y divide-border">
        <div v-for="item in featureItems" :key="item.key" class="flex items-start justify-between gap-4 py-4">
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="font-medium text-foreground">{{ item.title }}</span>
              <span
                class="rounded-full border px-2 py-0.5 text-[11px] font-medium"
                :class="item.scope === 'prism'
                  ? 'border-primary/30 bg-primary/10 text-primary'
                  : 'border-border bg-muted text-foreground'"
              >
                {{ item.scope === 'prism' ? t('admin.settings.storefrontFeatures.scopePrism') : t('admin.settings.storefrontFeatures.scopeGlobal') }}
              </span>
            </div>
            <p class="mt-1 text-sm leading-relaxed text-muted-foreground">{{ item.description }}</p>
          </div>
          <Switch v-model="form[item.key]" :aria-label="item.title" :disabled="submitting" />
        </div>
      </div>

      <div class="mt-2 flex flex-col gap-3 border-t border-border pt-5 sm:flex-row sm:items-center sm:justify-between">
        <p class="text-xs text-muted-foreground">{{ t('admin.settings.storefrontFeatures.saveHint') }}</p>
        <Button :disabled="loading || submitting" @click="save">
          {{ submitting ? t('admin.settings.actions.saving') : t('admin.settings.actions.save') }}
        </Button>
      </div>
    </div>

    <SupportWidgetSettingsCard ref="supportWidgetRef" @saved="emit('saved')" />
  </div>
</template>
