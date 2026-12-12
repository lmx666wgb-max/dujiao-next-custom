<template>
  <button type="button" class="dj-support dj-support-launcher" aria-label="客服" @click="$emit('open')">
    <span class="dj-support-launcher-icon">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path fill="currentColor" d="M7.9 20A9 9 0 1 0 4 16.1L2 22 7.9 20Z" />
        <circle cx="8.2" cy="11.6" r="1.15" fill="#4f46e5" />
        <circle cx="12" cy="11.6" r="1.15" fill="#4f46e5" />
        <circle cx="15.8" cy="11.6" r="1.15" fill="#4f46e5" />
      </svg>
      <span v-if="unread > 0" class="dj-support-badge">{{ unread > 99 ? '99+' : unread }}</span>
    </span>
    <span class="dj-support-launcher-text">客服</span>
  </button>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ unread?: number }>(), { unread: 0 })
defineEmits<{ open: [] }>()
</script>
