<template>
  <div class="min-w-0 w-full">
    <Input
      v-bind="$attrs"
      :model-value="modelValue"
      :class="showHint ? 'border-amber-400 ring-1 ring-amber-300/50 focus-visible:ring-amber-400 dark:border-amber-500/80' : ''"
      @update:model-value="handleInput"
      @blur="handleBlur"
    />
    <EmailTypoHint
      v-if="showHint && typo"
      :email="normalizedEmail"
      class="mt-2"
      @apply="applySuggestion"
      @ignore="handleIgnore"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Input } from '@/components/ui/input'
import EmailTypoHint from './EmailTypoHint.vue'
import { detectEmailTypo } from '@/utils/emailTypo'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  modelValue?: string | number
  /** 字段一出现就带有值（例如旧凭据回填）时，允许立即展示提示。 */
  eager?: boolean
}>(), {
  modelValue: '',
  eager: false,
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
  (e: 'apply', suggestion: string): void
  (e: 'ignore', normalizedEmail: string): void
}>()

const normalizedEmail = computed(() => String(props.modelValue ?? ''))
const typo = computed(() => detectEmailTypo(normalizedEmail.value))
const touched = ref(props.eager || Boolean(normalizedEmail.value.trim()))
const ignoredEmail = ref('')

const showHint = computed(
  () => touched.value && Boolean(typo.value) && ignoredEmail.value !== typo.value?.email,
)

const handleInput = (value: string | number) => {
  emit('update:modelValue', value)
}

const handleBlur = () => {
  touched.value = true
}

const applySuggestion = (suggestion: string) => {
  ignoredEmail.value = ''
  emit('update:modelValue', suggestion)
  emit('apply', suggestion)
}

const handleIgnore = (email: string) => {
  ignoredEmail.value = email
  emit('ignore', email)
}
</script>