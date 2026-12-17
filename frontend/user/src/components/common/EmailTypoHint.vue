<template>
  <div
    v-if="typo"
    data-email-typo-hint
    role="status"
    aria-live="polite"
    class="rounded-[12px] border border-amber-300/80 bg-amber-50 px-3.5 py-3 text-amber-900 dark:border-amber-700/70 dark:bg-amber-950/35 dark:text-amber-100"
  >
    <div class="flex items-start gap-2.5">
      <AlertTriangle class="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden="true" />
      <div class="min-w-0 flex-1">
        <p class="text-[13px] font-semibold leading-5">{{ t('emailTypo.inlineTitle') }}</p>
        <p class="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs leading-5 text-amber-800 dark:text-amber-200/90">
          <span>{{ t('emailTypo.currentInput') }}</span>
          <span class="inline-block max-w-full break-all rounded-md bg-amber-100 px-1.5 py-0.5 font-mono text-[11.5px] text-rose-700 line-through decoration-rose-400/70 dark:bg-amber-900/50 dark:text-rose-300">
            {{ typo.email }}
          </span>
          <span>{{ t('emailTypo.shouldBe') }}</span>
          <span class="inline-block max-w-full break-all rounded-md bg-primary/10 px-1.5 py-0.5 font-mono text-[11.5px] font-semibold text-primary">
            {{ typo.suggestion }}
          </span>
          <span>？</span>
        </p>
        <div class="mt-2.5 flex flex-wrap items-center gap-x-3 gap-y-2">
          <Button
            type="button"
            size="sm"
            class="h-8 rounded-full px-3.5 text-xs font-semibold"
            @click="emit('apply', typo.suggestion)"
          >
            {{ t('emailTypo.apply', { email: typo.suggestion }) }}
          </Button>
          <button
            type="button"
            class="text-xs font-medium text-amber-800 underline-offset-2 transition-colors hover:text-amber-950 hover:underline dark:text-amber-200 dark:hover:text-amber-100"
            @click="emit('ignore', typo.email)"
          >
            {{ t('emailTypo.keepCurrent') }}
          </button>
        </div>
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
}>()

const emit = defineEmits<{
  (e: 'apply', suggestion: string): void
  (e: 'ignore', normalizedEmail: string): void
}>()

const { t } = useI18n()
const typo = computed(() => detectEmailTypo(props.email))
</script>