<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { Button } from '@/components/ui/button'
import { Switch } from '@/components/ui/switch'
import { notifyError, notifySuccess } from '@/utils/notify'

type SupportAnchor = 'bottom-right' | 'bottom-left' | 'top-right' | 'top-left' | 'right-center'

interface SideForm {
  enabled: boolean
  anchor: SupportAnchor
  offsetX: number
  offsetY: number
}

interface SupportWidgetForm {
  desktop: SideForm
  mobile: SideForm
}

const desktopAnchors: { key: SupportAnchor; x: number; y: number }[] = [
  { key: 'top-left', x: 16, y: 18 },
  { key: 'top-right', x: 84, y: 18 },
  { key: 'right-center', x: 84, y: 50 },
  { key: 'bottom-left', x: 16, y: 82 },
  { key: 'bottom-right', x: 84, y: 82 },
]

const mobileAnchors: { key: SupportAnchor; x: number; y: number }[] = [
  { key: 'bottom-left', x: 24, y: 84 },
  { key: 'bottom-right', x: 76, y: 84 },
]

const defaultForm = (): SupportWidgetForm => ({
  desktop: { enabled: true, anchor: 'bottom-right', offsetX: 24, offsetY: 24 },
  mobile: { enabled: true, anchor: 'bottom-right', offsetX: 14, offsetY: 90 },
})

const { t } = useI18n()
const emit = defineEmits<{ saved: [] }>()
const loading = ref(false)
const submitting = ref(false)
const form = reactive<SupportWidgetForm>(defaultForm())

const anchorLabel = (anchor: SupportAnchor) => t(`admin.settings.supportWidget.anchors.${anchor}`)

const previewDesktop = computed(() => {
  const anchor = desktopAnchors.find((item) => item.key === form.desktop.anchor) ?? desktopAnchors[4]!
  return { left: `${anchor.x}%`, top: `${anchor.y}%` }
})

const previewMobile = computed(() => {
  const anchor = mobileAnchors.find((item) => item.key === form.mobile.anchor) ?? mobileAnchors[1]!
  return { left: `${anchor.x}%`, top: `${anchor.y}%` }
})

const toNumber = (value: unknown, fallback: number) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return fallback
  return Math.min(200, Math.max(0, Math.round(num)))
}

const applySide = (target: SideForm, raw: unknown, fallback: SideForm, mobile: boolean) => {
  const source = (raw || {}) as Record<string, unknown>
  const allowed = (mobile ? mobileAnchors : desktopAnchors).map((item) => item.key)
  const anchor = String(source.anchor || '').trim() as SupportAnchor
  target.enabled = typeof source.enabled === 'boolean' ? source.enabled : fallback.enabled
  target.anchor = allowed.includes(anchor) ? anchor : fallback.anchor
  target.offsetX = toNumber(source.offset_x, fallback.offsetX)
  target.offsetY = toNumber(source.offset_y, fallback.offsetY)
}

const load = async () => {
  loading.value = true
  try {
    const res = await adminAPI.getSettings({ key: 'support_widget_config' })
    const data = (res.data?.data || {}) as Record<string, unknown>
    const fallback = defaultForm()
    applySide(form.desktop, data.desktop, fallback.desktop, false)
    applySide(form.mobile, data.mobile, fallback.mobile, true)
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.supportWidget.loadFailed'))
  } finally {
    loading.value = false
  }
}

const save = async (options: { silent?: boolean } = {}) => {
  submitting.value = true
  try {
    await adminAPI.updateSettings({
      key: 'support_widget_config',
      value: {
        desktop: {
          enabled: form.desktop.enabled,
          anchor: form.desktop.anchor,
          offset_x: form.desktop.offsetX,
          offset_y: form.desktop.offsetY,
        },
        mobile: {
          enabled: form.mobile.enabled,
          anchor: form.mobile.anchor,
          offset_x: form.mobile.offsetX,
          offset_y: form.mobile.offsetY,
        },
      },
    } as any)
    if (!options.silent) {
      notifySuccess(t('admin.settings.alerts.saveSuccess'))
      emit('saved')
    }
  } catch (err: any) {
    notifyError(err?.message || t('admin.settings.alerts.saveFailed'))
    throw err
  } finally {
    submitting.value = false
  }
}

const restoreDefaults = async () => {
  Object.assign(form, defaultForm())
  await save()
}

onMounted(load)

defineExpose({ save, restoreDefaults, submitting, loading })
</script>

<template>
  <div class="rounded-xl border border-border bg-card p-6">
    <div class="flex flex-col gap-3 border-b border-border pb-5 sm:flex-row sm:items-start sm:justify-between">
      <div>
        <h2 class="text-lg font-semibold">{{ t('admin.settings.supportWidget.title') }}</h2>
        <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.settings.supportWidget.subtitle') }}</p>
      </div>
      <Button variant="outline" size="sm" :disabled="loading || submitting" @click="restoreDefaults">
        {{ t('admin.settings.storefrontFeatures.restoreDefaults') }}
      </Button>
    </div>

    <div v-if="loading" class="py-10 text-center text-sm text-muted-foreground">
      {{ t('common.loading') }}
    </div>

    <div v-else class="mt-5 grid gap-8 lg:grid-cols-[minmax(0,1fr)_248px]">
      <div class="space-y-7">
        <!-- 电脑端 -->
        <section>
          <div class="mb-3 flex items-center gap-2 text-sm font-semibold text-foreground">
            {{ t('admin.settings.supportWidget.desktop') }}
            <span class="rounded-full border border-border bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">≥ 1024px</span>
          </div>

          <div class="flex items-center justify-between rounded-lg border border-border px-4 py-3">
            <div>
              <div class="text-sm font-medium text-foreground">{{ t('admin.settings.supportWidget.showLauncher') }}</div>
              <div class="mt-0.5 text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.showLauncherDesktopHint') }}</div>
            </div>
            <Switch v-model="form.desktop.enabled" :aria-label="t('admin.settings.supportWidget.showLauncher')" :disabled="submitting" />
          </div>

          <div class="mt-4 flex flex-col gap-4 sm:flex-row">
            <div class="relative h-[104px] w-[190px] shrink-0 rounded-lg border border-border bg-muted/30">
              <div class="absolute inset-x-0 top-0 h-3 rounded-t-lg border-b border-border bg-muted/60" />
              <button
                v-for="anchor in desktopAnchors"
                :key="anchor.key"
                type="button"
                class="absolute h-4 w-6 -translate-x-1/2 -translate-y-1/2 rounded border transition-colors"
                :class="form.desktop.anchor === anchor.key
                  ? 'border-primary bg-primary/15 ring-2 ring-primary/15'
                  : 'border-dashed border-border bg-card hover:border-primary/40'"
                :style="{ left: `${anchor.x}%`, top: `${anchor.y}%` }"
                :aria-label="anchorLabel(anchor.key)"
                :title="anchorLabel(anchor.key)"
                :disabled="submitting"
                @click="form.desktop.anchor = anchor.key"
              />
            </div>

            <div class="min-w-0 flex-1">
              <p class="text-xs text-muted-foreground">
                {{ t('admin.settings.supportWidget.currentPosition') }}
                <span class="font-medium text-foreground">{{ anchorLabel(form.desktop.anchor) }}</span>
              </p>
              <div class="mt-3 grid grid-cols-2 gap-3">
                <label class="block">
                  <span class="mb-1 block text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.offsetX') }}</span>
                  <input
                    v-model.number="form.desktop.offsetX"
                    type="number"
                    min="0"
                    max="200"
                    class="h-9 w-full rounded-lg border border-border bg-background px-3 text-sm text-foreground outline-none focus:border-primary"
                  />
                </label>
                <label class="block">
                  <span class="mb-1 block text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.offsetY') }}</span>
                  <input
                    v-model.number="form.desktop.offsetY"
                    type="number"
                    min="0"
                    max="200"
                    class="h-9 w-full rounded-lg border border-border bg-background px-3 text-sm text-foreground outline-none focus:border-primary"
                  />
                </label>
              </div>
            </div>
          </div>
        </section>

        <!-- 手机端 -->
        <section class="border-t border-border pt-6">
          <div class="mb-3 flex items-center gap-2 text-sm font-semibold text-foreground">
            {{ t('admin.settings.supportWidget.mobile') }}
            <span class="rounded-full border border-border bg-muted px-2 py-0.5 text-[11px] font-medium text-muted-foreground">≤ 640px</span>
          </div>

          <div class="flex items-center justify-between rounded-lg border border-border px-4 py-3">
            <div>
              <div class="text-sm font-medium text-foreground">{{ t('admin.settings.supportWidget.showLauncher') }}</div>
              <div class="mt-0.5 text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.showLauncherMobileHint') }}</div>
            </div>
            <Switch v-model="form.mobile.enabled" :aria-label="t('admin.settings.supportWidget.showLauncher')" :disabled="submitting" />
          </div>

          <div class="mt-4 flex flex-col gap-4 sm:flex-row">
            <div class="relative h-[104px] w-[72px] shrink-0 rounded-lg border border-border bg-muted/30">
              <div class="absolute inset-x-0 bottom-0 h-4 rounded-b-lg border-t border-border bg-muted/60" />
              <button
                v-for="anchor in mobileAnchors"
                :key="anchor.key"
                type="button"
                class="absolute h-3.5 w-3.5 -translate-x-1/2 -translate-y-1/2 rounded-full border transition-colors"
                :class="form.mobile.anchor === anchor.key
                  ? 'border-primary bg-primary/25 ring-2 ring-primary/15'
                  : 'border-dashed border-border bg-card hover:border-primary/40'"
                :style="{ left: `${anchor.x}%`, top: `${anchor.y}%` }"
                :aria-label="anchorLabel(anchor.key)"
                :title="anchorLabel(anchor.key)"
                :disabled="submitting"
                @click="form.mobile.anchor = anchor.key"
              />
            </div>

            <div class="min-w-0 flex-1">
              <p class="text-xs text-muted-foreground">
                {{ t('admin.settings.supportWidget.currentPosition') }}
                <span class="font-medium text-foreground">{{ anchorLabel(form.mobile.anchor) }}</span>
              </p>
              <div class="mt-3 grid grid-cols-2 gap-3">
                <label class="block">
                  <span class="mb-1 block text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.offsetX') }}</span>
                  <input
                    v-model.number="form.mobile.offsetX"
                    type="number"
                    min="0"
                    max="200"
                    class="h-9 w-full rounded-lg border border-border bg-background px-3 text-sm text-foreground outline-none focus:border-primary"
                  />
                </label>
                <label class="block">
                  <span class="mb-1 block text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.offsetY') }}</span>
                  <input
                    v-model.number="form.mobile.offsetY"
                    type="number"
                    min="0"
                    max="200"
                    class="h-9 w-full rounded-lg border border-border bg-background px-3 text-sm text-foreground outline-none focus:border-primary"
                  />
                </label>
              </div>
              <p class="mt-2 text-[11px] leading-relaxed text-muted-foreground">
                {{ t('admin.settings.supportWidget.mobileHint') }}
              </p>
            </div>
          </div>
        </section>
      </div>

      <!-- 预览 -->
      <div class="rounded-lg border border-border bg-muted/20 p-4">
        <p class="text-xs font-medium text-muted-foreground">{{ t('admin.settings.supportWidget.preview') }}</p>
        <div class="relative mt-3 h-[92px] w-full overflow-hidden rounded-md border border-border bg-card">
          <div class="absolute inset-x-0 top-0 h-2.5 border-b border-border bg-muted/50" />
          <div
            class="absolute h-4 -translate-x-1/2 -translate-y-1/2 rounded-full px-2 text-[9px] font-medium leading-4 text-primary-foreground shadow-sm transition-all"
            :class="form.desktop.enabled ? 'bg-primary' : 'bg-muted-foreground/40'"
            :style="previewDesktop"
          >
            {{ t('admin.settings.supportWidget.launcherShort') }}
          </div>
        </div>
        <div class="relative mx-auto mt-3 h-[132px] w-[76px] overflow-hidden rounded-xl border border-border bg-card">
          <div class="absolute inset-x-0 bottom-0 h-4 border-t border-border bg-muted/50" />
          <div
            class="absolute h-3.5 w-3.5 -translate-x-1/2 -translate-y-1/2 rounded-full transition-all"
            :class="form.mobile.enabled ? 'bg-primary' : 'bg-muted-foreground/40'"
            :style="previewMobile"
          />
        </div>
        <p class="mt-3 text-[11px] leading-relaxed text-muted-foreground">{{ t('admin.settings.supportWidget.previewHint') }}</p>
      </div>
    </div>

    <div class="mt-5 flex flex-col gap-3 border-t border-border pt-5 sm:flex-row sm:items-center sm:justify-between">
      <p class="text-xs text-muted-foreground">{{ t('admin.settings.supportWidget.saveHint') }}</p>
      <Button :disabled="loading || submitting" @click="save">
        {{ submitting ? t('admin.settings.actions.saving') : t('admin.settings.actions.save') }}
      </Button>
    </div>
  </div>
</template>