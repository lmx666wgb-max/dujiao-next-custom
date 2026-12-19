<template>
  <Teleport to="body">
    <Transition name="email-policy-fade">
      <div
        v-if="state.open"
        class="email-policy-overlay"
        role="dialog"
        aria-modal="true"
        :aria-label="t('emailPolicy.dialog.title')"
        @click.self="closeEmailNotAllowed"
      >
        <div class="email-policy-card">
          <div class="email-policy-warn" aria-hidden="true">!</div>
          <h2 class="email-policy-title">{{ t('emailPolicy.dialog.title') }}</h2>
          <p class="email-policy-desc">
            {{ state.mode === 'google' ? t('emailPolicy.dialog.googleDescription') : t('emailPolicy.dialog.description') }}
          </p>

          <div v-if="state.email" class="email-policy-bad-mail">
            <span class="email-policy-bad-mail-text">{{ state.email }}</span>
            <span class="email-policy-bad-mail-tag">{{ t('emailPolicy.dialog.unsupportedTag') }}</span>
          </div>

          <template v-if="state.mode === 'default'">
            <div class="email-policy-supported-title">{{ t('emailPolicy.dialog.supportedTitle') }}</div>
            <div class="email-policy-chips">
              <span v-for="domain in allowedDomains" :key="domain" class="email-policy-chip">{{ domain }}</span>
            </div>
            <button type="button" class="email-policy-primary" @click="triggerEmailNotAllowedPrimary">
              {{ t('emailPolicy.dialog.retry') }}
            </button>
          </template>

          <template v-else>
            <button type="button" class="email-policy-primary" @click="triggerEmailNotAllowedPrimary">
              {{ t('emailPolicy.dialog.switchAccount') }}
            </button>
            <button type="button" class="email-policy-ghost" @click="triggerEmailNotAllowedSecondary">
              {{ t('emailPolicy.dialog.backToLogin') }}
            </button>
          </template>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import {
  useEmailNotAllowedDialog,
} from '@/composables/useEmailNotAllowedDialog'
import { getAllowedEmailDomainsFromConfig } from '@/utils/emailPolicy'

const { t } = useI18n()
const appStore = useAppStore()
const {
  emailNotAllowedState: state,
  closeEmailNotAllowed,
  triggerEmailNotAllowedPrimary,
  triggerEmailNotAllowedSecondary,
} = useEmailNotAllowedDialog()

const allowedDomains = computed(() => getAllowedEmailDomainsFromConfig(appStore.config))

let previousBodyOverflow = ''
const lockBodyScroll = () => {
  if (typeof document === 'undefined') return
  previousBodyOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
}
const unlockBodyScroll = () => {
  if (typeof document === 'undefined') return
  document.body.style.overflow = previousBodyOverflow
}

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && state.open) {
    closeEmailNotAllowed()
  }
}

watch(
  () => state.open,
  (open) => {
    if (open) lockBodyScroll()
    else unlockBodyScroll()
  },
)

onMounted(() => window.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  if (state.open) unlockBodyScroll()
})
</script>

<style scoped>
.email-policy-overlay {
  position: fixed;
  inset: 0;
  z-index: 3000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(15, 23, 42, 0.5);
  font-family: "Segoe UI", "Microsoft YaHei", system-ui, -apple-system, sans-serif;
}

.email-policy-card {
  width: min(360px, 100%);
  box-sizing: border-box;
  padding: 22px 20px 18px;
  border-radius: 20px;
  background: #ffffff;
  box-shadow: 0 24px 64px rgba(15, 23, 42, 0.22);
  text-align: center;
  color: #0f172a;
}

.email-policy-warn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  margin: 0 auto 10px;
  border-radius: 50%;
  background: #fff7e6;
  border: 1px solid #f3dfb8;
  color: #d97706;
  font-size: 18px;
  font-weight: 800;
  line-height: 1;
}

.email-policy-title {
  margin: 0;
  font-size: 17px;
  font-weight: 800;
  letter-spacing: -0.01em;
  color: #0f172a;
}

.email-policy-desc {
  margin: 6px 0 0;
  font-size: 12.5px;
  line-height: 1.6;
  color: #64748b;
}

.email-policy-bad-mail {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
  padding: 10px 12px;
  border-radius: 12px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  text-align: left;
}

.email-policy-bad-mail-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12.5px;
  font-weight: 700;
  color: #b91c1c;
  font-family: "Segoe UI", "Microsoft YaHei", sans-serif;
}

.email-policy-bad-mail-tag {
  flex: none;
  font-size: 11px;
  font-weight: 700;
  color: #dc2626;
}

.email-policy-supported-title {
  margin-top: 12px;
  font-size: 11px;
  font-weight: 700;
  color: #7b8496;
}

.email-policy-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 6px;
  margin-top: 7px;
}

.email-policy-chip {
  padding: 4px 8px;
  border-radius: 999px;
  border: 1px solid #dce0fb;
  background: #f0f1ff;
  color: #3f3a9c;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.3;
}

.email-policy-primary,
.email-policy-ghost {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 44px;
  margin-top: 16px;
  border-radius: 12px;
  font-size: 13.5px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 150ms ease, border-color 150ms ease, color 150ms ease;
}

.email-policy-primary {
  border: 1px solid #4f46e5;
  background: #4f46e5;
  color: #ffffff;
}

.email-policy-primary:hover {
  background: #4338ca;
  border-color: #4338ca;
}

.email-policy-ghost {
  margin-top: 9px;
  border: 1px solid #dbe2ee;
  background: #ffffff;
  color: #334155;
}

.email-policy-ghost:hover {
  border-color: #c3ccdb;
  background: #f8fafc;
}

.email-policy-fade-enter-active,
.email-policy-fade-leave-active {
  transition: opacity 160ms ease;
}

.email-policy-fade-enter-active .email-policy-card,
.email-policy-fade-leave-active .email-policy-card {
  transition: transform 180ms cubic-bezier(0.22, 1, 0.36, 1), opacity 160ms ease;
}

.email-policy-fade-enter-from,
.email-policy-fade-leave-to {
  opacity: 0;
}

.email-policy-fade-enter-from .email-policy-card,
.email-policy-fade-leave-to .email-policy-card {
  opacity: 0;
  transform: translateY(8px) scale(0.98);
}

@media (max-width: 420px) {
  .email-policy-card {
    padding: 20px 16px 16px;
    border-radius: 18px;
  }
}
</style>