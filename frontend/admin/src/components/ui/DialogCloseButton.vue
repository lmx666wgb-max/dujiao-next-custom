<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { X } from 'lucide-vue-next'

const props = defineProps<{
  label?: string
}>()

const { t } = useI18n()
const resolvedLabel = computed(() => props.label || t('admin.common.close'))
</script>

<template>
  <button
    type="button"
    class="inline-flex h-10 w-10 cursor-pointer items-center justify-center rounded-lg border border-border bg-card text-muted-foreground shadow-sm transition-colors duration-150 hover:border-[var(--paper-line-strong)] hover:bg-secondary hover:text-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:ring-offset-2 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 active:scale-[0.96] active:bg-[var(--paper-accent-soft)] active:text-[var(--paper-accent)] disabled:pointer-events-none md:h-8 md:w-8"
    :aria-label="resolvedLabel"
  >
    <X class="h-4 w-4" aria-hidden="true" />
    <span class="sr-only">{{ resolvedLabel }}</span>
  </button>
</template>
