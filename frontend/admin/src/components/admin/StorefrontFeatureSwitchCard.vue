<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

const props = defineProps<{
  flagKey: 'api_access' | 'reseller_console'
  title: string
  description: string
}>()

const { t } = useI18n()
const enabled = ref(false)
const loading = ref(true)
const saving = ref(false)

const load = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getSettings({ key: 'storefront_feature_flags' })
    const flags = (res.data?.data || {}) as Record<string, unknown>
    enabled.value = flags[props.flagKey] === true
  } catch (err: any) {
    notifyError(err?.message || t('admin.featureFlags.loadFailed'))
  } finally {
    loading.value = false
  }
}

const toggle = async (next: boolean) => {
  if (saving.value) return
  saving.value = true
  try {
    const res = await adminAPI.getSettings({ key: 'storefront_feature_flags' })
    const flags = { ...((res.data?.data || {}) as Record<string, unknown>), [props.flagKey]: next }
    await adminAPI.updateSettings({ key: 'storefront_feature_flags', value: flags } as any)
    enabled.value = next
    notifySuccess(next ? t('admin.featureFlags.enabled') : t('admin.featureFlags.disabled'))
  } catch (err: any) {
    notifyError(err?.message || t('admin.featureFlags.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="flex flex-col gap-3 rounded-xl border border-border bg-card p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
    <div class="min-w-0">
      <div class="flex items-center gap-2">
        <span class="font-medium text-foreground">{{ title }}</span>
        <span
          class="rounded-full border px-2 py-0.5 text-[11px]"
          :class="enabled
            ? 'border-status-ok-border bg-status-ok-bg text-status-ok-fg'
            : 'border-border bg-muted/40 text-muted-foreground'"
        >
          {{ enabled ? t('admin.featureFlags.on') : t('admin.featureFlags.off') }}
        </span>
      </div>
      <p class="mt-1 text-xs leading-5 text-muted-foreground">{{ description }}</p>
    </div>
    <div class="flex shrink-0 items-center gap-2">
      <span class="text-xs text-muted-foreground">{{ t('admin.featureFlags.toggleLabel') }}</span>
      <Switch :model-value="enabled" :loading="loading || saving" @update:model-value="toggle" />
    </div>
  </div>
</template>
