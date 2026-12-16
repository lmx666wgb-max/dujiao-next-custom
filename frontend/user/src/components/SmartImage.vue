<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Image as ImageIcon } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{
    src?: string | null
    /** 缩略图加载失败时回退的原图地址（例如 Nginx 直出 /uploads 时旧图缩略图尚未生成） */
    fallbackSrc?: string | null
    alt?: string
    imgClass?: string
    loading?: 'lazy' | 'eager'
    decoding?: 'async' | 'sync' | 'auto'
  }>(),
  {
    alt: '',
    loading: 'lazy',
    decoding: 'async',
  },
)

// 允许调用方直接把 class/style 透传到 <img> 或兜底占位容器上（例如 absolute inset-0）
defineOptions({ inheritAttrs: false })

const errored = ref(false)
const usingFallback = ref(false)

watch(
  () => [props.src, props.fallbackSrc],
  () => {
    errored.value = false
    usingFallback.value = false
  },
)

const resolvedSrc = computed(() => {
  if (usingFallback.value && props.fallbackSrc) return props.fallbackSrc
  return props.src || ''
})

const handleError = () => {
  // 缩略图失败先尝试原图，原图也失败才显示统一占位
  if (!usingFallback.value && props.fallbackSrc && props.fallbackSrc !== props.src) {
    usingFallback.value = true
    return
  }
  errored.value = true
}
</script>

<template>
  <img
    v-if="resolvedSrc && !errored"
    v-bind="$attrs"
    :src="resolvedSrc"
    :alt="alt"
    :loading="loading"
    :decoding="decoding"
    :class="imgClass"
    @error="handleError"
  />
  <slot v-else name="fallback">
    <div
      v-bind="$attrs"
      class="flex h-full w-full items-center justify-center text-muted-foreground bg-muted"
      role="img"
      :aria-label="alt || undefined"
    >
      <ImageIcon class="h-1/2 w-1/2 max-h-8 max-w-8 min-h-3 min-w-3 opacity-60" :stroke-width="1.5" aria-hidden="true" />
    </div>
  </slot>
</template>