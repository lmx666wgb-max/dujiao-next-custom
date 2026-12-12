<template>
  <Teleport to="body">
    <div class="dj-support dj-support-backdrop" role="presentation" @click.self="$emit('close')">
      <section
        class="dj-support-login"
        role="dialog"
        aria-modal="true"
        aria-labelledby="dj-support-login-title"
      >
        <button type="button" class="dj-support-icon-btn dj-support-login-close" aria-label="关闭" @click="$emit('close')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <path d="M6 6l12 12M18 6 6 18" />
          </svg>
        </button>

        <div class="dj-support-login-icon">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <rect x="4" y="10" width="16" height="10" rx="3" />
            <path d="M8 10V7a4 4 0 0 1 8 0v3" />
            <path d="M12 14v2.2" />
          </svg>
        </div>

        <h2 id="dj-support-login-title">登录后咨询</h2>
        <p>请登录后才能咨询客服。</p>

        <div class="dj-support-login-actions">
          <button ref="primaryButton" type="button" class="dj-support-primary" @click="$emit('login')">登录并继续</button>
          <button type="button" class="dj-support-link" @click="$emit('register')">还没有账号？注册</button>
        </div>
      </section>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'

const emit = defineEmits<{ close: []; login: []; register: [] }>()
const primaryButton = ref<HTMLButtonElement | null>(null)

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') emit('close')
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  void nextTick(() => primaryButton.value?.focus())
})

onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>
