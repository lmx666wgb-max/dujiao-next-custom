<template>
  <div class="min-w-0 w-full">
    <Textarea
      v-bind="$attrs"
      :model-value="text"
      :class="showHint ? 'border-amber-400 ring-1 ring-amber-300/50 focus-visible:ring-amber-400 dark:border-amber-500/80' : ''"
      @update:model-value="handleInput"
      @blur="touched = true"
    />
    <EmailTypoHint
      v-if="showHint && typo"
      :email="text"
      list
      class="mt-2"
      @apply="applySuggestion"
      @ignore="handleIgnore"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Textarea } from '@/components/ui/textarea'
import EmailTypoHint from './EmailTypoHint.vue'
import { detectEmailListTypo, type EmailListTypoResult } from '@/utils/emailTypo'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  modelValue?: string
}>(), {
  modelValue: '',
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'apply', suggestion: string): void
  (e: 'ignore', normalizedEmail: string): void
}>()

const text = computed(() => String(props.modelValue ?? ''))
const typo = computed<EmailListTypoResult | null>(() => detectEmailListTypo(text.value))
const touched = ref(Boolean(text.value.trim()))
const ignoredEmail = ref('')

const showHint = computed(
  () => touched.value && Boolean(typo.value) && ignoredEmail.value !== typo.value?.email,
)

const handleInput = (value: string | number) => {
  emit('update:modelValue', String(value))
}

const escapeRegExp = (value: string) => value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

const applySuggestion = (suggestion: string) => {
  const current = typo.value
  if (!current) return
  ignoredEmail.value = ''
  const pattern = new RegExp(escapeRegExp(current.token), 'g')
  emit('update:modelValue', text.value.replace(pattern, suggestion))
  emit('apply', suggestion)
}

const handleIgnore = (email: string) => {
  ignoredEmail.value = email
  emit('ignore', email)
}
</script>