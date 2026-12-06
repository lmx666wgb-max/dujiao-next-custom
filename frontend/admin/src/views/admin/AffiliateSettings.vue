<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { adminAPI, type AdminAffiliateSetting } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'
import { Label } from '@/components/ui/label'
import { notifyError, notifySuccess } from '@/utils/notify'
import WithdrawalSettings from './WithdrawalSettings.vue'

const { t } = useI18n()
const route = useRoute()
const loading = ref(true)
const saving = ref(false)
const withdrawalRef = ref<InstanceType<typeof WithdrawalSettings> | null>(null)

const form = reactive({
  enabled: false,
  commission_rate: 0,
  confirm_days: 0,
})

const normalizeNumber = (value: unknown, fallback: number) => {
  if (value === null || value === undefined || value === '') return fallback
  const parsed = Number(value)
  if (Number.isNaN(parsed)) return fallback
  return parsed
}

const clampNumber = (value: unknown, min: number, max: number, fallback: number) => {
  const parsed = normalizeNumber(value, fallback)
  if (parsed < min) return min
  if (parsed > max) return max
  return parsed
}

const canSave = computed(() => !loading.value && !saving.value && withdrawalRef.value?.ready && !withdrawalRef.value?.loading)

const applyAffiliate = (data: AdminAffiliateSetting) => {
  form.enabled = Boolean(data.enabled)
  form.commission_rate = clampNumber(data.commission_rate, 0, 100, 0)
  form.confirm_days = clampNumber(data.confirm_days, 0, 3650, 0)
}

const fetchAffiliateSettings = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getAffiliateSettings()
    if (res.data && res.data.data) {
      applyAffiliate(res.data.data as AdminAffiliateSetting)
    }
  } catch (err: any) {
    notifyError(err?.response?.data?.message || t('admin.settings.alerts.loadFailed'))
  } finally {
    loading.value = false
  }
}

const saveSettings = async () => {
  if (loading.value || saving.value) return
  if (!withdrawalRef.value?.ready || withdrawalRef.value?.loading) {
    notifyError(t('admin.settings.affiliate.withdrawalNotReady'))
    return
  }
  saving.value = true
  try {
    const payload = {
      enabled: form.enabled,
      commission_rate: clampNumber(form.commission_rate, 0, 100, 0),
      confirm_days: clampNumber(form.confirm_days, 0, 3650, 0),
    }
    const response = await adminAPI.updateAffiliateSettings(payload)
    const data = response.data?.data as AdminAffiliateSetting | undefined
    if (data) {
      applyAffiliate(data)
    } else {
      form.commission_rate = payload.commission_rate
      form.confirm_days = payload.confirm_days
    }
    const withdrawalSaved = await withdrawalRef.value.save()
    if (!withdrawalSaved) return
    notifySuccess(t('admin.settings.alerts.saveSuccess'))
  } catch (err: any) {
    notifyError(err?.response?.data?.message || t('admin.settings.alerts.saveFailed'))
  } finally {
    saving.value = false
  }
}

const scrollToWithdrawal = async () => {
  if (route.hash !== '#withdrawal') return
  await nextTick()
  document.getElementById('withdrawal')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

onMounted(async () => {
  await Promise.allSettled([fetchAffiliateSettings(), scrollToWithdrawal()])
})
</script>

<template>
  <div class="space-y-8">
    <div class="flex flex-col gap-2">
      <h1 class="text-2xl font-semibold">{{ t('admin.settings.affiliate.title') }}</h1>
      <p class="text-sm text-muted-foreground">{{ t('admin.settings.affiliate.subtitle') }}</p>
    </div>

    <section class="space-y-4">
      <div>
        <h2 class="text-base font-semibold">{{ t('admin.settings.affiliate.rulesTitle') }}</h2>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.settings.affiliate.rulesSubtitle') }}</p>
      </div>
      <div class="rounded-xl border border-border bg-card">
        <div class="space-y-6 p-6">
          <div class="flex flex-col gap-3 rounded-lg border border-border bg-muted/20 px-4 py-3 sm:flex-row sm:items-center">
            <Switch id="affiliate-enabled" v-model="form.enabled" />
            <div class="space-y-1">
              <Label for="affiliate-enabled" class="text-sm font-medium">{{ t('admin.settings.affiliate.enabled') }}</Label>
              <p class="text-xs text-muted-foreground">{{ t('admin.settings.affiliate.enabledHint') }}</p>
            </div>
          </div>

          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <div class="space-y-2">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.affiliate.commissionRate') }}</label>
              <Input v-model.number="form.commission_rate" type="number" min="0" max="100" step="0.01" />
              <p class="text-xs text-muted-foreground">{{ t('admin.settings.affiliate.commissionRateHint') }}</p>
            </div>
            <div class="space-y-2">
              <label class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.affiliate.confirmDays') }}</label>
              <Input v-model.number="form.confirm_days" type="number" min="0" max="3650" step="1" />
              <p class="text-xs text-muted-foreground">{{ t('admin.settings.affiliate.confirmDaysHint') }}</p>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section id="withdrawal" class="space-y-4 scroll-mt-6">
      <div>
        <h2 class="text-base font-semibold">{{ t('admin.settings.affiliate.withdrawalTitle') }}</h2>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.settings.affiliate.withdrawalSubtitle') }}</p>
      </div>
      <WithdrawalSettings ref="withdrawalRef" embedded />
    </section>

    <div class="flex flex-col gap-3 border-t border-border pt-5 sm:flex-row sm:items-center sm:justify-between">
      <p class="text-xs text-muted-foreground">{{ t('admin.settings.affiliate.saveAllHint') }}</p>
      <Button class="w-full sm:w-auto" :disabled="!canSave" @click="saveSettings">
        {{ saving ? t('admin.settings.actions.saving') : t('admin.settings.actions.save') }}
      </Button>
    </div>
  </div>
</template>
