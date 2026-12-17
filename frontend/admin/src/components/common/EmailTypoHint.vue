<template>
  <div
    v-if="typo"
    data-email-typo-hint
    role="status"
    aria-live="polite"
    class="rounded-lg border border-amber-300/80 bg-amber-50 px-3 py-2.5 text-amber-900 dark:border-amber-700/70 dark:bg-amber-950/35 dark:text-amber-100"
  >
    <div class="flex items-start gap-2">
      <AlertTriangle class="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" aria-hidden="true" />
      <div class="min-w-0 flex-1">
        <p class="text-xs font-semibold leading-5">{{ t('emailTypo.inlineTitle') }}</p>
        <p class="mt-0.5 flex flex-wrap items-center gap-x-1.5 gap-y-1 text-xs leading-5 text-amber-800 dark:text-amber-200/90">
          <span>{{ t('emailTypo.currentInput') }}</span>
          <span class="inline-block max-w-full break-all rounded bg-amber-100 px-1 py-0.5 font-mono text-[11px] text-rose-700 line-through decoration-rose-400/70 dark:bg-amber-900/50 dark:text-rose-300">
            {{ typo.email }}
          </span>
          <span>{{ t('emailTypo.shouldBe') }}</span>
          <span class="inline-block max-w-full break-all rounded bg-primary/10 px-1 py-0.5 font-mono text-[11px] font-semibold text-primary">
            {{ typo.suggestion }}
          </span>
          <span>？</span>
        </p>
        <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1.5">
          <button
            type="button"
            class="rounded-md bg-primary px-2.5 py-1.5 text-xs font-semibold text-primary-foreground transition-colors hover:bg-primary/90"
            @click="emit('apply', typo.suggestion)"
          >
            {{ t('emailTypo.apply', { email: typo.suggestion }) }}
          </button>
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
import { detectEmailTypo, detectEmailListTypo, type EmailTypoResult } from '@/utils/emailTypo'

const props = defineProps<{
  email: string
  /** 多收件人文本模式：从整段文本中找第一个疑似邮箱。 */
  list?: boolean
}>()

const emit = defineEmits<{
  (e: 'apply', suggestion: string): void
  (e: 'ignore', normalizedEmail: string): void
}>()

const { t } = useI18n()
const typo = computed<EmailTypoResult | null>(() => (props.list ? detectEmailListTypo(props.email) : detectEmailTypo(props.email)))
</script>