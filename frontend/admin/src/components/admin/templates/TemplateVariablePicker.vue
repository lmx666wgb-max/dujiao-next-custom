<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy, Lock, Search, Settings2 } from 'lucide-vue-next'
import { Input } from '@/components/ui/input'
import type { AdminCustomTemplateVariable, AdminSystemTemplateVariable, AdminTemplateVariableScope } from '@/api/types'

const props = withDefaults(
  defineProps<{
    scope: Exclude<AdminTemplateVariableScope, 'both'>
    systemVariables: AdminSystemTemplateVariable[]
    customVariables: AdminCustomTemplateVariable[]
    loading?: boolean
    compact?: boolean
  }>(),
  { loading: false, compact: false },
)

const emit = defineEmits<{
  insert: [key: string]
  manage: []
}>()

const { t } = useI18n()
const keyword = ref('')
const copiedKey = ref('')

const normalizedKeyword = computed(() => keyword.value.trim().toLowerCase())

const scopedSystem = computed(() =>
  props.systemVariables.filter((item) => item.applies_to === 'both' || item.applies_to === props.scope),
)

const filteredSystem = computed(() => {
  const query = normalizedKeyword.value
  if (!query) return scopedSystem.value
  return scopedSystem.value.filter((item) =>
    [item.key, item.label_zh, item.sample, item.description].some((value) => value.toLowerCase().includes(query)),
  )
})

const filteredCustom = computed(() => {
  const query = normalizedKeyword.value
  if (!query) return props.customVariables
  return props.customVariables.filter((item) =>
    [item.key, item.label, item.value].some((value) => value.toLowerCase().includes(query)),
  )
})

const hasResults = computed(() => filteredSystem.value.length > 0 || filteredCustom.value.length > 0)

const tooltip = (item: AdminSystemTemplateVariable) => {
  const lines = [item.description, `${t('admin.templateVariables.sample')}：${item.sample}`]
  return lines.filter(Boolean).join('\n')
}

const customTooltip = (item: AdminCustomTemplateVariable) =>
  [`${t('admin.templateVariables.value')}：${item.value || '—'}`].join('\n')

const insert = (key: string) => emit('insert', key)

const tokenLabel = (key: string) => `{{${key}}}`

const copyLabel = (key: string) => `${t('admin.common.copy')} ${tokenLabel(key)}`

const copy = async (key: string) => {
  try {
    await navigator.clipboard.writeText(`{{${key}}}`)
    copiedKey.value = key
    window.setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = ''
    }, 1500)
  } catch {
    copiedKey.value = ''
  }
}
</script>

<template>
  <div class="rounded-lg border border-border bg-muted/20 p-3">
    <div class="flex items-start justify-between gap-2">
      <div class="min-w-0">
        <div class="text-xs font-medium text-foreground">{{ t('admin.templateVariables.title') }}</div>
        <p class="mt-0.5 text-[11px] text-muted-foreground">{{ t('admin.templateVariables.hint') }}</p>
      </div>
      <button
        type="button"
        class="inline-flex shrink-0 items-center gap-1 rounded-md border border-border bg-background px-1.5 py-1 text-[11px] text-muted-foreground transition-colors hover:border-primary hover:text-foreground"
        @click="emit('manage')"
      >
        <Settings2 class="h-3 w-3" />
        {{ t('admin.templateVariables.manage') }}
      </button>
    </div>

    <label class="mt-2 flex h-8 items-center gap-1.5 rounded-md border border-border bg-background px-2">
      <Search class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
      <Input
        v-model="keyword"
        class="h-7 border-0 bg-transparent px-0 text-xs shadow-none focus-visible:ring-0"
        :placeholder="t('admin.templateVariables.search')"
      />
    </label>

    <div v-if="loading" class="mt-3 space-y-1.5">
      <div v-for="i in 3" :key="i" class="h-6 animate-pulse rounded bg-muted"></div>
    </div>

    <div v-else class="mt-3 flex max-h-[290px] flex-col space-y-3 overflow-auto pr-0.5">
      <div v-if="filteredSystem.length" class="order-2">
        <div class="mb-1.5 flex items-center gap-1 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
          <Lock class="h-3 w-3" />
          {{ t('admin.templateVariables.systemGroup') }}
        </div>
        <div class="flex flex-wrap gap-1.5">
          <div
            v-for="item in filteredSystem"
            :key="item.key"
            class="group inline-flex max-w-full items-center overflow-hidden rounded-md border border-border bg-background transition-colors hover:border-primary"
            :title="tooltip(item)"
          >
            <button type="button" class="min-w-0 px-1.5 py-0.5 text-left font-mono text-[11px] text-foreground" @click="insert(item.key)">
              <span>{{ tokenLabel(item.key) }}</span>
              <span class="ml-1 font-sans text-[11px] text-muted-foreground">{{ item.label_zh }}</span>
            </button>
            <button
              type="button"
              class="grid h-6 w-6 shrink-0 place-items-center border-l border-border/60 text-muted-foreground opacity-0 transition-opacity hover:bg-muted group-hover:opacity-100"
              :aria-label="copyLabel(item.key)"
              @click="copy(item.key)"
            >
              <Check v-if="copiedKey === item.key" class="h-3 w-3 text-success" />
              <Copy v-else class="h-3 w-3" />
            </button>
          </div>
        </div>
      </div>

      <div v-if="filteredCustom.length" class="order-1">
        <div class="mb-1.5 text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
          {{ t('admin.templateVariables.customGroup') }}
        </div>
        <div class="flex flex-wrap gap-1.5">
          <div
            v-for="item in filteredCustom"
            :key="item.key"
            class="group inline-flex max-w-full items-center overflow-hidden rounded-md border border-primary/30 bg-primary/5 transition-colors hover:border-primary"
            :title="customTooltip(item)"
          >
            <button type="button" class="min-w-0 px-1.5 py-0.5 text-left font-mono text-[11px] text-foreground" @click="insert(item.key)">
              <span>{{ tokenLabel(item.key) }}</span>
              <span class="ml-1 font-sans text-[11px] text-muted-foreground">{{ item.label }}</span>
            </button>
            <button
              type="button"
              class="grid h-6 w-6 shrink-0 place-items-center border-l border-primary/20 text-muted-foreground opacity-0 transition-opacity hover:bg-primary/10 group-hover:opacity-100"
              :aria-label="copyLabel(item.key)"
              @click="copy(item.key)"
            >
              <Check v-if="copiedKey === item.key" class="h-3 w-3 text-success" />
              <Copy v-else class="h-3 w-3" />
            </button>
          </div>
        </div>
      </div>

      <p v-if="!hasResults" class="rounded-md bg-background px-2 py-2 text-[11px] text-muted-foreground">
        {{ t('admin.templateVariables.noMatch') }}
      </p>
    </div>
  </div>
</template>
