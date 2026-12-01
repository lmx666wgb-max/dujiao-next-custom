<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Image as ImageIcon, PawPrint } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    src?: string | null
    alt?: string
    imgClass?: string
    loading?: 'lazy' | 'eager'
    decoding?: 'async' | 'sync' | 'auto'
    /** 图片缺失时的首字，例如商品标题；仅在 fallbackVariant="brand" 时生效 */
    fallbackLabel?: string
    /** default=原有图标占位；brand=品牌浅底 + 首字/猫爪 + 1px 内描边 */
    fallbackVariant?: 'default' | 'brand'
  }>(),
  {
    alt: '',
    loading: 'lazy',
    decoding: 'async',
    fallbackLabel: '',
    fallbackVariant: 'default',
  },
)

const errored = ref(false)
watch(
  () => props.src,
  () => { errored.value = false },
)

const handleError = () => { errored.value = true }

const fallbackChar = computed(() => Array.from(props.fallbackLabel.trim())[0] ?? '')
</script>

<template>
  <img
    v-if="src && !errored"
    :src="src"
    :alt="alt"
    :loading="loading"
    :decoding="decoding"
    :class="imgClass"
    @error="handleError"
  />
  <div
    v-else-if="fallbackVariant === 'brand'"
    class="flex h-full w-full items-center justify-center bg-primary/10 text-primary ring-1 ring-inset ring-border/70"
    role="img"
    :aria-label="alt || undefined"
  >
    <span
      v-if="fallbackChar"
      class="select-none text-lg font-extrabold leading-none tracking-tight"
      aria-hidden="true"
    >
      {{ fallbackChar }}
    </span>
    <PawPrint v-else class="h-6 w-6 opacity-70" :stroke-width="1.6" aria-hidden="true" />
  </div>
  <slot v-else name="fallback">
    <div
      class="flex h-full w-full items-center justify-center text-muted-foreground bg-muted"
      role="img"
      :aria-label="alt || undefined"
    >
      <ImageIcon class="h-8 w-8 opacity-60" :stroke-width="1.5" aria-hidden="true" />
    </div>
  </slot>
</template>
