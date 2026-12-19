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
import { computed, ref, watch } from 'vue'
import { Input } from '@/components/ui/input'
import EmailTypoHint from './EmailTypoHint.vue'
import { detectEmailTypo } from '@/utils/emailTypo'
import { useAppStore } from '@/stores/app'
import { useEmailNotAllowedDialog } from '@/composables/useEmailNotAllowedDialog'
import {
  getAllowedEmailDomainsFromConfig,
  isUnsupportedEmailDomain,
} from '@/utils/emailPolicy'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  modelValue?: string | number
  /** 输入时实时校验（例如游客查单需在点击查询前给出提示，避免失焦插入提示导致按钮位移）。 */
  eager?: boolean
  /** 失焦时校验安全邮箱白名单，不支持时弹出统一提示。仅用于要求拦截的入口。 */
  enforceAllowedDomain?: boolean
}>(), {
  modelValue: '',
  eager: false,
  enforceAllowedDomain: false,
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
  (e: 'apply', suggestion: string): void
  (e: 'ignore', normalizedEmail: string): void
}>()

const appStore = useAppStore()
const { openEmailNotAllowed } = useEmailNotAllowedDialog()
const normalizedEmail = computed(() => String(props.modelValue ?? ''))
const typo = computed(() => detectEmailTypo(normalizedEmail.value))
const touched = ref(props.eager || Boolean(normalizedEmail.value.trim()))
const ignoredEmail = ref('')

watch(
  () => props.modelValue,
  (value) => {
    if (props.eager && String(value ?? '').trim()) touched.value = true
  },
  { immediate: true },
)

const showHint = computed(
  () => touched.value && Boolean(typo.value) && ignoredEmail.value !== typo.value?.email,
)

const handleInput = (value: string | number) => {
  emit('update:modelValue', value)
}

const handleBlur = () => {
  touched.value = true
  if (!props.enforceAllowedDomain) return
  const value = normalizedEmail.value.trim()
  if (!value || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) return
  if (isUnsupportedEmailDomain(value, getAllowedEmailDomainsFromConfig(appStore.config))) {
    openEmailNotAllowed({ email: value })
  }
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

const reset = () => {
  touched.value = false
  ignoredEmail.value = ''
}

defineExpose({ reset })
</script>