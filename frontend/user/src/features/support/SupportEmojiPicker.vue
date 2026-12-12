<template>
  <div class="dj-support-emoji" role="dialog" aria-label="表情">
    <button
      v-for="emoji in emojis"
      :key="emoji"
      type="button"
      :aria-label="emoji"
      @click="$emit('select', emoji)"
    >{{ emoji }}</button>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'

const emit = defineEmits<{ select: [emoji: string]; close: [] }>()

const emojis = [
  '😀', '😄', '😊', '🙂', '😉', '😍', '🤔', '😅',
  '😂', '🥰', '😎', '😭', '😢', '😡', '👍', '👏',
  '🙏', '💪', '🤝', '❤️', '💜', '🔥', '✅', '🎉',
  '😴', '🤗', '😱', '🤣', '😇', '🥳', '😋', '😮',
]

const onPointerDown = (event: PointerEvent) => {
  const target = event.target as Element | null
  if (target?.closest('.dj-support-emoji, .dj-support-emoji-btn')) return
  emit('close')
}

onMounted(() => document.addEventListener('pointerdown', onPointerDown))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onPointerDown))
</script>
