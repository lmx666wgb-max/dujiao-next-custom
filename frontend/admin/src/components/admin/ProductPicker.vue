<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { Check, Copy, Search, X } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import type { AdminProduct } from '@/api/types'
import { Input } from '@/components/ui/input'
import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'
import { getLocalizedText } from '@/utils/format'
import { copyText } from '@/utils/clipboard'
import { notifyError } from '@/utils/notify'

const props = withDefaults(defineProps<{
  modelValue: string
  options: AdminProduct[]
  loading?: boolean
  allowAll?: boolean
  disabled?: boolean
  placeholder?: string
}>(), {
  loading: false,
  allowAll: false,
  disabled: false,
  placeholder: '',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  change: [value: string]
  search: [keyword: string]
}>()

const { t } = useI18n()
const keyword = ref('')
const open = ref(false)
const activeIndex = ref(-1)

const selectedId = computed(() => {
  const value = String(props.modelValue || '')
  return value && value !== '__all__' ? value : ''
})
const isAll = computed(() => props.modelValue === '__all__')
const hasProductSelection = computed(() => Boolean(selectedId.value))
const selectedProduct = computed(() => {
  if (!selectedId.value) return null
  return props.options.find((item) => String(item.id) === selectedId.value) || null
})
const selectedTitle = computed(() => {
  if (selectedProduct.value) return getLocalizedText(selectedProduct.value.title)
  return selectedId.value ? `#${selectedId.value}` : ''
})
const resolvedPlaceholder = computed(() => props.placeholder || t('admin.cardSecrets.productSearchPlaceholder'))
const flatOptions = computed(() => {
  const items: Array<{ id: string; label: string }> = []
  if (props.allowAll) {
    items.push({ id: '__all__', label: t('admin.cardSecrets.productAll') })
  }
  props.options.forEach((product) => {
    items.push({ id: String(product.id), label: getLocalizedText(product.title) })
  })
  return items
})

const moveActive = (step: number) => {
  if (!open.value) {
    open.value = true
    return
  }
  if (!flatOptions.value.length) return
  const length = flatOptions.value.length
  activeIndex.value = (activeIndex.value + step + length) % length
}

const emitSearch = useDebounceFn((value: string) => {
  emit('search', value.trim())
}, 300)

const handleInput = () => {
  open.value = true
  activeIndex.value = -1
  emitSearch(keyword.value)
}

const selectValue = (value: string) => {
  emit('update:modelValue', value)
  emit('change', value)
  keyword.value = ''
  activeIndex.value = -1
  open.value = false
}

const handleClear = () => {
  selectValue(props.allowAll ? '__all__' : '')
}

const handleEnter = () => {
  const active = activeIndex.value >= 0 ? flatOptions.value[activeIndex.value] : undefined
  if (active) {
    selectValue(active.id)
    return
  }
  const value = keyword.value.trim()
  if (!value) {
    open.value = true
    return
  }
  const lowered = value.toLowerCase()
  const exact = props.options.find((item) => {
    const title = getLocalizedText(item.title).toLowerCase()
    return String(item.id) === value || title === lowered
  })
  if (exact) {
    selectValue(String(exact.id))
    return
  }
  if (props.options.length === 1) {
    selectValue(String(props.options[0]?.id || ''))
    return
  }
  open.value = true
}

const handleCopy = async (event: Event, value: number | string) => {
  event.stopPropagation()
  try {
    await copyText(String(value))
  } catch {
    notifyError(t('admin.common.copyFailed'))
  }
}

watch(() => props.disabled, (disabled) => {
  if (disabled) open.value = false
})

watch(open, (value) => {
  if (!value) activeIndex.value = -1
})

watch(() => props.options, () => {
  activeIndex.value = -1
})
</script>

<template>
  <Popover :open="open" @update:open="(value) => (open = value)">
    <div class="relative min-w-0">
      <div
        v-if="hasProductSelection"
        class="flex h-10 w-full min-w-0 items-center gap-1.5 rounded-md border border-primary/35 bg-primary/5 px-2.5 text-xs text-foreground"
        :title="selectedTitle"
      >
        <Check class="h-3.5 w-3.5 shrink-0 text-primary" />
        <span class="shrink-0 font-mono text-[11px] text-primary">#{{ selectedId }}</span>
        <span class="min-w-0 flex-1 truncate font-medium">{{ selectedTitle }}</span>
        <button
          type="button"
          class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :title="t('admin.common.copy')"
          :aria-label="t('admin.common.copy')"
          @click="handleCopy($event, selectedId)"
        >
          <Copy class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :title="t('admin.cardSecrets.productPickerClear')"
          :aria-label="t('admin.cardSecrets.productPickerClear')"
          @click="handleClear"
        >
          <X class="h-3.5 w-3.5" />
        </button>
      </div>

      <PopoverAnchor v-else as-child>
        <div class="relative min-w-0">
          <Search class="pointer-events-none absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="keyword"
            :placeholder="resolvedPlaceholder"
            :disabled="disabled"
            class="h-10 pl-8"
            :class="isAll ? 'pr-16' : 'pr-8'"
            role="combobox"
            aria-autocomplete="list"
            :aria-expanded="open"
            @focus="open = true"
            @click="open = true"
            @input="handleInput"
            @keydown.down.prevent="moveActive(1)"
            @keydown.up.prevent="moveActive(-1)"
            @keydown.enter.prevent="handleEnter"
            @keydown.esc.prevent="open = false"
          />
          <span
            v-if="isAll"
            class="pointer-events-none absolute right-2 top-1/2 -translate-y-1/2 rounded-full border border-border bg-muted/50 px-2 py-0.5 text-[10px] text-muted-foreground"
          >
            {{ t('admin.cardSecrets.productAll') }}
          </span>
        </div>
      </PopoverAnchor>
    </div>

    <PopoverContent
      v-if="!hasProductSelection && !disabled"
      data-product-picker
      align="start"
      side="bottom"
      :side-offset="4"
      :collision-padding="12"
      class="z-[80] max-h-80 w-[var(--reka-popover-trigger-width)] min-w-[260px] max-w-[calc(100vw-1rem)] overflow-hidden rounded-xl border border-border bg-popover p-1.5 shadow-xl"
      @open-auto-focus.prevent
    >
      <div class="max-h-72 overflow-y-auto">
        <button
          v-if="allowAll"
          type="button"
          class="flex h-8 w-full items-center gap-2 rounded-lg px-2 text-left text-xs transition-colors hover:bg-secondary/70"
          :class="[isAll ? 'bg-primary/5 text-primary' : 'text-foreground', activeIndex === 0 ? 'bg-secondary/70' : '']"
          :data-active="activeIndex === 0 ? 'true' : undefined"
          @click="selectValue('__all__')"
        >
          <Check class="h-3.5 w-3.5" :class="isAll ? 'opacity-100' : 'opacity-0'" />
          <span class="font-medium">{{ t('admin.cardSecrets.productAll') }}</span>
        </button>

        <div v-if="loading" class="px-2 py-3 text-xs text-muted-foreground">{{ t('admin.common.loading') }}</div>
        <div v-else-if="options.length === 0" class="px-2 py-3 text-xs text-muted-foreground">{{ t('admin.cardSecrets.productPickerNoResults') }}</div>
        <template v-else>
          <button
            v-for="(product, index) in options"
            :key="product.id"
            type="button"
            class="flex min-h-9 w-full min-w-0 items-center gap-2 rounded-lg px-2 py-1.5 text-left text-xs transition-colors hover:bg-secondary/70"
            :class="activeIndex === index + (allowAll ? 1 : 0) ? 'bg-secondary/70' : ''"
            :data-active="activeIndex === index + (allowAll ? 1 : 0) ? 'true' : undefined"
            @click="selectValue(String(product.id))"
          >
            <span class="shrink-0 font-mono text-[10px] text-muted-foreground">#{{ product.id }}</span>
            <span class="min-w-0 flex-1 truncate text-foreground">{{ getLocalizedText(product.title) }}</span>
            <span
              class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-card hover:text-foreground"
              role="button"
              tabindex="0"
              :title="t('admin.common.copy')"
              :aria-label="t('admin.common.copy')"
              @click.stop="handleCopy($event, product.id)"
              @keydown.enter.stop="handleCopy($event, product.id)"
            >
              <Copy class="h-3.5 w-3.5" />
            </span>
          </button>
        </template>
      </div>
    </PopoverContent>
  </Popover>
</template>

