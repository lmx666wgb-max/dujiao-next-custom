<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="pay-launch"
      @click="handleOverlayClick"
    >
      <div
        ref="cardRef"
        class="pay-launch__card"
        :class="{ 'is-timeout': isTimeout }"
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="payment-launch-dialog-title"
        aria-describedby="payment-launch-dialog-desc"
        :aria-busy="isTimeout ? 'false' : 'true'"
        tabindex="-1"
      >
        <div :key="phase" class="pay-launch__inner">
          <div class="pay-launch__orb-wrap" aria-hidden="true">
            <svg
              v-if="!isTimeout"
              class="pay-launch__orbit-svg"
              viewBox="0 0 88 88"
              fill="none"
            >
              <defs>
                <linearGradient id="paymentLaunchWaitArc" x1="12" y1="12" x2="76" y2="76" gradientUnits="userSpaceOnUse">
                  <stop stop-color="#b7b2ff" />
                  <stop offset=".55" stop-color="#7a73ff" />
                  <stop offset="1" stop-color="#5149df" />
                </linearGradient>
              </defs>
              <circle class="pay-launch__orbit-track" cx="44" cy="44" r="36" />
              <circle class="pay-launch__orbit-arc" cx="44" cy="44" r="36" />
            </svg>
            <svg
              v-else
              class="pay-launch__orbit-svg"
              viewBox="0 0 88 88"
              fill="none"
            >
              <circle class="pay-launch__orbit-track" cx="44" cy="44" r="36" />
              <circle class="pay-launch__timeout-ring" cx="44" cy="44" r="36" />
            </svg>
            <span class="pay-launch__ripple"></span>
            <span class="pay-launch__ripple r2"></span>
            <div class="pay-launch__orb">
              <svg v-if="!isTimeout" viewBox="0 0 24 24" fill="none">
                <path d="M13.5 5.5H8.2A2.7 2.7 0 0 0 5.5 8.2v7.6a2.7 2.7 0 0 0 2.7 2.7h7.6a2.7 2.7 0 0 0 2.7-2.7v-5.3" />
                <path d="M14.6 9.4 19.4 4.6M14.5 4.6h4.9v4.9" />
              </svg>
              <svg v-else viewBox="0 0 24 24" fill="none">
                <circle cx="12" cy="12.2" r="7.1" />
                <path d="M12 8.3v4l2.7 1.7" />
              </svg>
            </div>
          </div>

          <h3
            id="payment-launch-dialog-title"
            :aria-live="isTimeout ? 'assertive' : 'polite'"
          >
            {{ title }}
          </h3>
          <div class="pay-launch__desc-slot">
            <p id="payment-launch-dialog-desc" class="pay-launch__desc">{{ description }}</p>
          </div>

          <div class="pay-launch__pill-slot">
            <div v-if="hasPill" class="pay-launch__pill">
              <span v-if="channelName">{{ channelName }}<template v-if="amountDisplay"> ·</template></span>
              <b v-if="amountDisplay">{{ amountDisplay }}</b>
            </div>
          </div>

          <template v-if="isTimeout">
            <div class="pay-launch__actions">
              <button
                v-if="linkReady"
                ref="primaryButtonRef"
                type="button"
                class="pay-launch__btn pay-launch__btn--primary"
                @click="emit('open-link')"
              >
                <svg viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <path d="M13 5h6v6" />
                  <path d="M19 5l-8.5 8.5" />
                  <path d="M11 5H7a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-4" />
                </svg>
                <span>{{ t('payment.openPayLink') }}</span>
              </button>
              <button
                v-else
                ref="primaryButtonRef"
                type="button"
                class="pay-launch__btn pay-launch__btn--primary"
                :disabled="retrying"
                :aria-busy="retrying"
                @click="emit('retry')"
              >
                <svg v-if="retrying" class="pay-launch__spinner" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <circle cx="12" cy="12" r="8.5" stroke="currentColor" stroke-opacity="0.3" stroke-width="2.4" />
                  <path d="M12 3.5a8.5 8.5 0 0 1 8.5 8.5" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" />
                </svg>
                <svg v-else viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <path d="M19 12a7 7 0 1 1-2.1-5" />
                  <path d="M19 4.8V9h-4.2" />
                </svg>
                <span>{{ retrying ? t('payment.launchRetrying') : t('payment.launchRetryLink') }}</span>
              </button>
              <button
                type="button"
                class="pay-launch__link-btn"
                @click="emit('change-method')"
              >
                {{ orderReady ? t('payment.changeMethod') : t('payment.launchBackToOrder') }}
              </button>
            </div>
            <p v-if="retryFailed" class="pay-launch__error" role="alert">
              {{ t('payment.launchRetryFailed') }}
            </p>
          </template>

          <div v-else class="pay-launch__progress" aria-hidden="true"><i></i></div>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PaymentLaunchPhase } from '../../utils/paymentResumePolicy'

const props = defineProps<{
  phase: PaymentLaunchPhase
  linkReady?: boolean
  retrying?: boolean
  retryFailed?: boolean
  orderReady?: boolean
  channelName?: string
  amountDisplay?: string
}>()

const emit = defineEmits<{
  (event: 'open-link'): void
  (event: 'retry'): void
  (event: 'change-method'): void
  (event: 'close'): void
}>()

const { t } = useI18n()
const cardRef = ref<HTMLElement | null>(null)
const primaryButtonRef = ref<HTMLButtonElement | null>(null)

const open = computed(() => props.phase !== 'idle')
const isTimeout = computed(() => props.phase === 'timeout')
const hasPill = computed(() => Boolean(props.channelName || props.amountDisplay))
const title = computed(() => (
  isTimeout.value ? t('payment.launchTimeoutTitle') : t('payment.launchWaitingTitle')
))
const description = computed(() => {
  if (!isTimeout.value) return t('payment.launchWaitingDesc')
  return props.linkReady
    ? t('payment.launchTimeoutDescReady')
    : t('payment.launchTimeoutDescNoLink')
})

let previousActiveElement: HTMLElement | null = null
let previousBodyOverflow = ''
let bodyScrollLocked = false
let keydownBound = false

const lockBodyScroll = () => {
  if (bodyScrollLocked || typeof document === 'undefined') return
  previousBodyOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  bodyScrollLocked = true
}

const unlockBodyScroll = () => {
  if (!bodyScrollLocked || typeof document === 'undefined') return
  document.body.style.overflow = previousBodyOverflow
  bodyScrollLocked = false
}

const focusPrimaryOrCard = () => {
  nextTick(() => {
    const target = primaryButtonRef.value || cardRef.value
    target?.focus?.({ preventScroll: true })
  })
}

const handleOverlayClick = (event: MouseEvent) => {
  if (event.target !== event.currentTarget) return
  if (!isTimeout.value) return
  emit('close')
}

const handleKeydown = (event: KeyboardEvent) => {
  if (!open.value) return
  if (event.key === 'Escape') {
    if (isTimeout.value) {
      event.preventDefault()
      emit('close')
    }
    return
  }
  if (event.key !== 'Tab') return
  const root = cardRef.value
  if (!root) return
  const focusable = Array.from(
    root.querySelectorAll<HTMLElement>('button:not([disabled]), [href], input, select, textarea, [tabindex]:not([tabindex="-1"])'),
  ).filter((element) => element.offsetParent !== null || element === document.activeElement)
  if (focusable.length === 0) {
    event.preventDefault()
    root.focus({ preventScroll: true })
    return
  }
  const first = focusable[0]!
  const last = focusable[focusable.length - 1]!
  const active = document.activeElement as HTMLElement | null
  if (event.shiftKey) {
    if (active === first || active === root || !root.contains(active)) {
      event.preventDefault()
      last.focus()
    }
  } else if (active === last || active === root || !root.contains(active)) {
    event.preventDefault()
    first.focus()
  }
}

watch(
  open,
  (isOpen) => {
    if (typeof window === 'undefined') return
    if (isOpen) {
      previousActiveElement = document.activeElement instanceof HTMLElement ? document.activeElement : null
      lockBodyScroll()
      if (!keydownBound) {
        window.addEventListener('keydown', handleKeydown)
        keydownBound = true
      }
      focusPrimaryOrCard()
      return
    }
    unlockBodyScroll()
    if (keydownBound) {
      window.removeEventListener('keydown', handleKeydown)
      keydownBound = false
    }
    const restoreTarget = previousActiveElement
    previousActiveElement = null
    if (restoreTarget && document.contains(restoreTarget)) {
      nextTick(() => restoreTarget.focus({ preventScroll: true }))
    }
  },
)

watch(isTimeout, (timeout) => {
  if (!open.value) return
  if (timeout) {
    focusPrimaryOrCard()
  } else {
    nextTick(() => cardRef.value?.focus({ preventScroll: true }))
  }
})

watch(
  () => props.linkReady,
  (ready, previous) => {
    if (!isTimeout.value || !open.value || ready === previous) return
    focusPrimaryOrCard()
  },
)

onBeforeUnmount(() => {
  unlockBodyScroll()
  if (typeof window !== 'undefined' && keydownBound) {
    window.removeEventListener('keydown', handleKeydown)
    keydownBound = false
  }
})
</script>

<style scoped>
.pay-launch {
  position: fixed;
  inset: 0;
  z-index: 116;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  padding-top: max(20px, env(safe-area-inset-top));
  padding-bottom: max(20px, env(safe-area-inset-bottom));
  background: rgba(17, 19, 40, 0.42);
  backdrop-filter: blur(4px) saturate(0.9);
  -webkit-backdrop-filter: blur(4px) saturate(0.9);
}

:global(.dark .pay-launch) {
  background: rgba(6, 7, 14, 0.6);
}

.pay-launch__card {
  --launch-ink: #181925;
  --launch-ink-2: #44465a;
  --launch-muted: #808296;
  --launch-line: rgba(24, 25, 37, 0.08);
  --launch-pill: #f4f4fa;
  --launch-track: #ececf8;
  position: relative;
  width: min(310px, 100%);
  max-height: calc(100dvh - 40px);
  overflow-x: hidden;
  overflow-y: auto;
  padding: 26px 22px 22px;
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.97);
  color: var(--launch-ink);
  text-align: center;
  box-shadow:
    0 28px 70px -22px rgba(18, 20, 45, 0.34),
    0 4px 14px rgba(18, 20, 45, 0.08);
  outline: none;
  animation: payLaunchModalIn 0.34s cubic-bezier(0.2, 0.9, 0.2, 1) both;
}

:global(.dark .pay-launch__card) {
  --launch-ink: #f4f5fb;
  --launch-ink-2: #c9cbe0;
  --launch-muted: #9fa2b8;
  --launch-line: rgba(255, 255, 255, 0.1);
  --launch-pill: #2a2c3d;
  --launch-track: rgba(255, 255, 255, 0.1);
  background: rgba(30, 31, 43, 0.97);
  box-shadow:
    0 28px 70px -22px rgba(0, 0, 0, 0.65),
    0 0 0 1px rgba(255, 255, 255, 0.06);
}

.pay-launch__card::before {
  content: '';
  position: absolute;
  left: 50%;
  top: -72px;
  width: 230px;
  height: 155px;
  transform: translateX(-50%);
  background: radial-gradient(closest-side, rgba(108, 96, 255, 0.2), transparent);
  pointer-events: none;
  transition: background 0.3s ease;
}

.pay-launch__card.is-timeout::before {
  background: radial-gradient(closest-side, rgba(242, 178, 75, 0.2), transparent);
}

.pay-launch__inner {
  position: relative;
  animation: payLaunchContentIn 0.3s cubic-bezier(0.2, 0.9, 0.2, 1) both;
}

.pay-launch__orb-wrap {
  position: relative;
  width: 88px;
  height: 88px;
  margin: 0 auto 12px;
  display: grid;
  place-items: center;
}

.pay-launch__orbit-svg {
  position: absolute;
  inset: 0;
  width: 88px;
  height: 88px;
  overflow: visible;
}

.pay-launch__orbit-track {
  fill: none;
  stroke: rgba(86, 80, 232, 0.14);
  stroke-width: 1.4;
}

:global(.dark .pay-launch__orbit-track) {
  stroke: rgba(154, 148, 255, 0.18);
}

.pay-launch__orbit-arc {
  fill: none;
  stroke: url(#paymentLaunchWaitArc);
  stroke-width: 2.2;
  stroke-linecap: round;
  stroke-dasharray: 54 173.2;
  transform-origin: 44px 44px;
  animation: payLaunchOrbitSpin 1.65s linear infinite;
}

.pay-launch__card.is-timeout .pay-launch__orbit-track {
  stroke: rgba(201, 121, 18, 0.16);
}

:global(.dark .pay-launch__card.is-timeout .pay-launch__orbit-track) {
  stroke: rgba(242, 178, 75, 0.18);
}

.pay-launch__timeout-ring {
  fill: none;
  stroke: rgba(201, 121, 18, 0.5);
  stroke-width: 2;
  stroke-linecap: round;
  stroke-dasharray: 3 8.2;
  transform-origin: 44px 44px;
  animation: payLaunchRingPause 2.8s ease-in-out infinite;
}

:global(.dark .pay-launch__timeout-ring) {
  stroke: rgba(246, 189, 92, 0.55);
}

.pay-launch__ripple {
  position: absolute;
  width: 58px;
  height: 58px;
  border-radius: 50%;
  border: 1.5px solid rgba(86, 80, 232, 0.3);
  opacity: 0;
  animation: payLaunchRipple 2s cubic-bezier(0.25, 0.6, 0.3, 1) infinite;
}

.pay-launch__ripple.r2 {
  animation-delay: 1s;
}

:global(.dark .pay-launch__ripple) {
  border-color: rgba(154, 148, 255, 0.3);
}

.pay-launch__card.is-timeout .pay-launch__ripple {
  border-color: rgba(242, 178, 75, 0.32);
  animation: payLaunchTimeoutRipple 2.8s cubic-bezier(0.25, 0.6, 0.3, 1) infinite;
}

.pay-launch__card.is-timeout .pay-launch__ripple.r2 {
  animation-delay: 1.4s;
}

.pay-launch__orb {
  position: relative;
  z-index: 2;
  width: 58px;
  height: 58px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  color: #fff;
  background: linear-gradient(145deg, #7a73ff, #5149df);
  box-shadow: 0 13px 28px -11px rgba(86, 80, 232, 0.58);
  animation: payLaunchOrbBreathe 2.4s ease-in-out infinite;
}

.pay-launch__orb svg {
  display: block;
  width: 26px;
  height: 26px;
}

.pay-launch__orb svg path,
.pay-launch__orb svg circle {
  fill: none;
  stroke: currentColor;
  stroke-width: 2.15;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.pay-launch__card.is-timeout .pay-launch__orb {
  background: linear-gradient(145deg, #f6bd5c, #cf8416);
  box-shadow: 0 14px 30px -11px rgba(201, 121, 18, 0.45);
  animation:
    payLaunchTimeoutOrbIn 0.58s cubic-bezier(0.34, 1.56, 0.64, 1) both,
    payLaunchTimeoutBreathe 2.8s 0.6s ease-in-out infinite;
}

.pay-launch__card h3 {
  margin: 0;
  position: relative;
  font-size: 19px;
  line-height: 1.25;
  letter-spacing: -0.03em;
  font-weight: 750;
  color: var(--launch-ink);
}

.pay-launch__desc-slot {
  position: relative;
  min-height: 40px;
  margin-top: 7px;
  display: grid;
  place-items: center;
}

.pay-launch__desc {
  margin: 0;
  max-width: 236px;
  color: var(--launch-muted);
  font-size: 12px;
  line-height: 1.62;
}

.pay-launch__pill-slot {
  min-height: 27px;
  margin-top: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.pay-launch__pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 11px;
  border: 1px solid var(--launch-line);
  border-radius: 999px;
  background: var(--launch-pill);
  color: var(--launch-ink-2);
  font-size: 10px;
  font-weight: 650;
  max-width: 100%;
  overflow-wrap: anywhere;
}

.pay-launch__pill b {
  color: var(--launch-ink);
  font-variant-numeric: tabular-nums;
}

.pay-launch__progress {
  width: 100%;
  height: 4px;
  margin-top: 16px;
  position: relative;
  overflow: hidden;
  border-radius: 999px;
  background: var(--launch-track);
}

.pay-launch__progress i {
  position: absolute;
  top: 0;
  left: 0;
  width: 42%;
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, rgba(122, 115, 255, 0), #7a73ff 42%, #b3adff 58%, rgba(122, 115, 255, 0));
  animation: payLaunchBarSlide 1.35s cubic-bezier(0.4, 0, 0.2, 1) infinite;
}

.pay-launch__actions {
  display: grid;
  gap: 7px;
  margin-top: 17px;
  position: relative;
}

.pay-launch__btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  width: 100%;
  height: 43px;
  padding: 0 16px;
  border: 0;
  border-radius: 999px;
  font-family: inherit;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: transform 0.18s ease, opacity 0.18s ease, box-shadow 0.18s ease, background 0.18s ease;
}

.pay-launch__btn:active:not(:disabled) {
  transform: scale(0.985);
}

.pay-launch__btn svg {
  width: 15px;
  height: 15px;
  flex: none;
}

.pay-launch__btn svg path,
.pay-launch__btn svg circle {
  fill: none;
  stroke: currentColor;
  stroke-width: 2.1;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.pay-launch__btn--primary {
  color: #fff;
  background: linear-gradient(180deg, #615bf0, #5650e8);
  box-shadow: 0 12px 24px -12px rgba(86, 80, 232, 0.28);
}

.pay-launch__btn--primary:hover:not(:disabled) {
  background: linear-gradient(180deg, #5b55ec, #4c46db);
}

.pay-launch__btn--primary:disabled {
  cursor: default;
  opacity: 0.82;
}

.pay-launch__spinner {
  animation: payLaunchSpin 0.9s linear infinite;
}

.pay-launch__link-btn {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--launch-muted);
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.18s ease, background 0.18s ease;
}

.pay-launch__link-btn:hover {
  color: var(--launch-ink-2);
  background: color-mix(in srgb, var(--launch-ink) 5%, transparent);
}

.pay-launch__btn:focus-visible,
.pay-launch__link-btn:focus-visible {
  outline: 3px solid rgba(86, 80, 232, 0.3);
  outline-offset: 2px;
}

.pay-launch__error {
  margin: 10px 0 0;
  padding: 7px 9px;
  position: relative;
  border-radius: 10px;
  background: #fff6e7;
  color: #9b5d0b;
  font-size: 10px;
  line-height: 1.45;
  text-align: center;
}

:global(.dark .pay-launch__error) {
  background: rgba(242, 178, 75, 0.14);
  color: #f3c46b;
}

@keyframes payLaunchModalIn {
  from {
    opacity: 0;
    transform: translateY(10px) scale(0.96);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes payLaunchContentIn {
  from {
    opacity: 0;
    transform: translateY(6px) scale(0.985);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes payLaunchOrbitSpin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes payLaunchRipple {
  0% {
    opacity: 0.62;
    transform: scale(0.86);
  }
  72%,
  100% {
    opacity: 0;
    transform: scale(1.48);
  }
}

@keyframes payLaunchTimeoutRipple {
  0% {
    opacity: 0.55;
    transform: scale(0.88);
  }
  70%,
  100% {
    opacity: 0;
    transform: scale(1.46);
  }
}

@keyframes payLaunchOrbBreathe {
  0%,
  100% {
    transform: scale(1);
    box-shadow: 0 13px 28px -11px rgba(86, 80, 232, 0.58);
  }
  50% {
    transform: scale(1.035);
    box-shadow: 0 16px 32px -10px rgba(86, 80, 232, 0.68);
  }
}

@keyframes payLaunchTimeoutBreathe {
  0%,
  100% {
    transform: scale(1);
    box-shadow: 0 14px 30px -11px rgba(201, 121, 18, 0.45);
  }
  50% {
    transform: scale(1.025);
    box-shadow: 0 17px 32px -10px rgba(201, 121, 18, 0.55);
  }
}

@keyframes payLaunchTimeoutOrbIn {
  0% {
    opacity: 0;
    transform: scale(0.7) rotate(-12deg);
  }
  60% {
    opacity: 1;
    transform: scale(1.07) rotate(2deg);
  }
  100% {
    opacity: 1;
    transform: scale(1) rotate(0);
  }
}

@keyframes payLaunchRingPause {
  0%,
  100% {
    opacity: 0.45;
  }
  50% {
    opacity: 0.9;
  }
}

@keyframes payLaunchBarSlide {
  0% {
    transform: translateX(-125%);
  }
  100% {
    transform: translateX(340%);
  }
}

@keyframes payLaunchSpin {
  to {
    transform: rotate(360deg);
  }
}

@media (max-width: 480px) {
  .pay-launch {
    padding: 16px;
    padding-top: max(16px, env(safe-area-inset-top));
    padding-bottom: max(16px, env(safe-area-inset-bottom));
  }

  .pay-launch__card {
    padding: 25px 20px 21px;
  }

  .pay-launch__orb-wrap {
    margin-bottom: 8px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .pay-launch__card,
  .pay-launch__inner,
  .pay-launch__orbit-arc,
  .pay-launch__ripple,
  .pay-launch__orb,
  .pay-launch__progress i,
  .pay-launch__timeout-ring,
  .pay-launch__spinner {
    animation: none !important;
  }

  .pay-launch__ripple {
    display: none;
  }
}
</style>