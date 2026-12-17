<template>
  <div
    v-if="typo"
    data-email-typo-banner
    role="status"
    aria-live="polite"
    class="mb-4 rounded-[14px] border border-amber-300/80 bg-amber-50 px-4 py-3.5 text-amber-900 dark:border-amber-700/70 dark:bg-amber-950/35 dark:text-amber-100"
  >
    <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
      <div class="flex min-w-0 items-start gap-2.5">
        <span class="mt-0.5 grid h-7 w-7 shrink-0 place-items-center rounded-full bg-amber-100 text-amber-600 dark:bg-amber-900/50 dark:text-amber-300">
          <AlertTriangle class="h-4 w-4" aria-hidden="true" />
        </span>
        <div class="min-w-0">
          <p class="text-[13px] font-semibold leading-5">{{ t('emailTypo.savedTitle') }}</p>
          <p class="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs leading-5 text-amber-800 dark:text-amber-200/90">
            <span>{{ t('emailTypo.savedCurrent') }}</span>
            <span class="inline-block max-w-full break-all rounded-md bg-amber-100 px-1.5 py-0.5 font-mono text-[11.5px] text-rose-700 line-through decoration-rose-400/70 dark:bg-amber-900/50 dark:text-rose-300">
              {{ typo.email }}
            </span>
            <span aria-hidden="true">→</span>
            <span>{{ t('emailTypo.savedShould') }}</span>
            <span class="inline-block max-w-full break-all rounded-md bg-primary/10 px-1.5 py-0.5 font-mono text-[11.5px] font-semibold text-primary">
              {{ suggestion || typo.suggestion }}
            </span>
            <span>？</span>
          </p>
        </div>
      </div>
      <div class="flex shrink-0 flex-wrap items-center gap-x-3 gap-y-2 pl-[38px] lg:pl-0">
        <Button
          type="button"
          size="sm"
          class="h-8 rounded-full px-3.5 text-xs font-semibold"
          @click="emit('apply', suggestion || typo.suggestion)"
        >
          {{ t('emailTypo.applyAndSearch', { email: suggestion || typo.suggestion }) }}
        </Button>
        <button
          type="button"
          class="text-xs font-medium text-amber-800 underline-offset-2 transition-colors hover:text-amber-950 hover:underline dark:text-amber-200 dark:hover:text-amber-100"
          @click="emit('dismiss')"
        >
          {{ t('emailTypo.keepOriginal') }}
        </button>
        <button
          type="button"
          class="text-xs font-medium text-amber-800 underline-offset-2 transition-colors hover:text-amber-950 hover:underline dark:text-amber-200 dark:hover:text-amber-100"
          @click="emit('clear')"
        >
          {{ t('guestOrders.clearSaved') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { AlertTriangle } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { detectEmailTypo } from '@/utils/emailTypo'

const props = defineProps<{
  email: string
  suggestion?: string
}>()

const emit = defineEmits<{
  (e: 'apply', suggestion: string): void
  (e: 'dismiss'): void
  (e: 'clear'): void
}>()

const { t } = useI18n()
const typo = computed(() => detectEmailTypo(props.email))
</script>