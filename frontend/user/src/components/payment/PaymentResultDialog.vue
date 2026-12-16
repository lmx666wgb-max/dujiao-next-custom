<template>
  <Teleport to="body">
    <Transition name="pay-dialog">
      <div
        v-if="open && state"
        class="pay-dialog"
        @click="handleOverlayClick"
      >
        <div
          ref="dialogRef"
          class="pay-dialog__card"
          :class="[`is-${state}`, { 'is-success': state === 'success' }]"
          role="dialog"
          aria-modal="true"
          aria-labelledby="payment-result-dialog-title"
          :aria-busy="state === 'checking'"
          tabindex="-1"
        >
          <template v-if="state === 'confirm'">
            <div class="orb-wrap">
              <span class="orb-ring" aria-hidden="true"></span>
              <span class="orb-ring r2" aria-hidden="true"></span>
              <div class="orb orb--question" aria-hidden="true">?</div>
            </div>
            <h3 id="payment-result-dialog-title">{{ t('payment.payConfirmTitle') }}</h3>
            <p class="c-desc">{{ t('payment.payConfirmDesc') }}</p>
            <div v-if="channelName || amountDisplay" class="amount-pill">
              <span v-if="channelName">{{ channelName }}<template v-if="amountDisplay"> ·</template></span>
              <b v-if="amountDisplay">{{ amountDisplay }}</b>
            </div>
            <div class="c-actions">
              <button ref="primaryButtonRef" type="button" class="btn btn-primary" @click="emit('confirm')">
                {{ t('payment.payConfirmedButton') }}
              </button>
              <button type="button" class="link-btn" @click="emit('later')">
                {{ t('payment.payLaterButton') }}
              </button>
            </div>
          </template>

          <template v-else-if="state === 'checking'">
            <div class="orb-wrap">
              <span class="orb-ring" aria-hidden="true"></span>
              <span class="orb-ring r2" aria-hidden="true"></span>
              <div class="orb orb--checking" aria-hidden="true">
                <svg class="spin-svg" viewBox="0 0 24 24" fill="none">
                  <circle cx="12" cy="12" r="8.5" stroke="currentColor" stroke-opacity="0.28" stroke-width="2.4" />
                  <path d="M12 3.5a8.5 8.5 0 0 1 8.5 8.5" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" />
                </svg>
              </div>
            </div>
            <h3 id="payment-result-dialog-title">{{ t('payment.checkingPaymentTitle') }}</h3>
            <p class="c-desc">{{ t('payment.checkingPaymentDesc') }}</p>
            <div class="c-actions">
              <button type="button" class="btn btn-primary" disabled>
                <svg class="spin-svg btn-spinner" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                  <circle cx="12" cy="12" r="8.5" stroke="currentColor" stroke-opacity="0.3" stroke-width="2.4" />
                  <path d="M12 3.5a8.5 8.5 0 0 1 8.5 8.5" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" />
                </svg>
                <span>{{ t('payment.checkingPaymentButton') }}</span>
              </button>
            </div>
          </template>

          <template v-else-if="state === 'unpaid'">
            <div class="orb-wrap">
              <span class="orb-ring warn-ring" aria-hidden="true"></span>
              <div class="orb orb--warn" aria-hidden="true">
                <svg viewBox="0 0 24 24" fill="none">
                  <path d="M12 4.6 20.2 18.8H3.8L12 4.6Z" stroke="currentColor" stroke-width="2" stroke-linejoin="round" />
                  <path d="M12 9.4v4.2" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
                  <circle cx="12" cy="16.2" r="1.1" fill="currentColor" />
                </svg>
              </div>
            </div>
            <h3 id="payment-result-dialog-title">{{ t('payment.payNotFoundTitle') }}</h3>
            <p class="c-desc">{{ t('payment.payNotFoundDesc') }}</p>
            <div class="c-warn">{{ t('payment.payNotFoundHint') }}</div>
            <div class="c-actions">
              <button ref="primaryButtonRef" type="button" class="btn btn-primary" @click="emit('recheck')">
                {{ t('payment.recheckPayment') }}
              </button>
              <button type="button" class="link-btn" @click="emit('later')">
                {{ t('payment.payLaterButton') }}
              </button>
            </div>
          </template>

          <template v-else>
            <div class="orb-wrap">
              <span class="orb-ring" aria-hidden="true"></span>
              <span class="orb-ring r2" aria-hidden="true"></span>
              <div class="sparks" aria-hidden="true">
                <i v-for="index in 8" :key="index"></i>
              </div>
              <div class="orb orb--check" aria-hidden="true">
                <svg class="check-svg" viewBox="0 0 24 24" fill="none">
                  <path d="M5.5 12.4 10 16.8 18.6 7.8" />
                </svg>
              </div>
            </div>
            <div class="success-body">
              <h3 id="payment-result-dialog-title" class="success-title" aria-live="assertive">
                {{ t('payment.paySuccessTitle') }}
              </h3>
              <p class="c-desc success-desc">{{ t('payment.paySuccessDesc') }}</p>
              <div v-if="channelName || amountDisplay" class="amount-pill success-pill">
                <span v-if="channelName">{{ channelName }}<template v-if="amountDisplay"> ·</template></span>
                <b v-if="amountDisplay">{{ amountDisplay }}</b>
              </div>
              <div class="c-progress" aria-hidden="true"><i></i></div>
            </div>
          </template>
        </div>
      </div>
    </Transition>

    <Transition name="pay-notice">
      <div v-if="notice" class="pay-notice" role="status">
        <Info class="pay-notice__icon" aria-hidden="true" />
        <span class="pay-notice__text">{{ notice }}</span>
        <button
          type="button"
          class="pay-notice__close"
          :aria-label="t('common.close')"
          @click="emit('dismiss-notice')"
        >
          <X aria-hidden="true" />
        </button>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Info, X } from 'lucide-vue-next'
import type { PaymentResultDialogState } from '../../composables/usePayment'

const props = defineProps<{
  open: boolean
  state: PaymentResultDialogState | null
  channelName?: string
  amountDisplay?: string
  orderNo?: string
  notice?: string
}>()

const emit = defineEmits<{
  (event: 'confirm'): void
  (event: 'later'): void
  (event: 'recheck'): void
  (event: 'dismiss-notice'): void
}>()

const { t } = useI18n()
const dialogRef = ref<HTMLElement | null>(null)
const primaryButtonRef = ref<HTMLButtonElement | null>(null)

let previousActiveElement: HTMLElement | null = null
let previousBodyOverflow = ''
let bodyScrollLocked = false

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

const focusPrimary = () => {
  nextTick(() => {
    const target = primaryButtonRef.value || dialogRef.value
    target?.focus?.({ preventScroll: true })
  })
}

const isDismissibleState = () => props.state === 'confirm' || props.state === 'unpaid'

const handleOverlayClick = (event: MouseEvent) => {
  if (event.target !== event.currentTarget) return
  if (!isDismissibleState()) return
  emit('later')
}

const handleKeydown = (event: KeyboardEvent) => {
  if (!props.open || !props.state) return
  if (event.key === 'Escape') {
    if (isDismissibleState()) {
      event.preventDefault()
      emit('later')
    }
    return
  }
  if (event.key !== 'Tab') return
  const root = dialogRef.value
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
  () => props.open,
  (open) => {
    if (typeof window === 'undefined') return
    if (open) {
      previousActiveElement = document.activeElement instanceof HTMLElement ? document.activeElement : null
      lockBodyScroll()
      window.addEventListener('keydown', handleKeydown)
      focusPrimary()
      return
    }
    unlockBodyScroll()
    window.removeEventListener('keydown', handleKeydown)
    const restoreTarget = previousActiveElement
    previousActiveElement = null
    if (restoreTarget && document.contains(restoreTarget)) {
      nextTick(() => restoreTarget.focus({ preventScroll: true }))
    }
  },
)

watch(
  () => [props.open, props.state],
  ([open, state]) => {
    if (!open) return
    if (state === 'confirm' || state === 'unpaid') {
      focusPrimary()
    } else if (state === 'checking') {
      nextTick(() => dialogRef.value?.focus({ preventScroll: true }))
    }
  },
)

onBeforeUnmount(() => {
  unlockBodyScroll()
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', handleKeydown)
  }
})
</script>

<style scoped>
.pay-dialog {
  position: fixed;
  inset: 0;
  z-index: 120;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  padding-top: max(20px, env(safe-area-inset-top));
  padding-bottom: max(20px, env(safe-area-inset-bottom));
  background: rgba(17, 19, 40, 0.45);
  backdrop-filter: blur(4px);
  -webkit-backdrop-filter: blur(4px);
}

.pay-dialog__card {
  --dialog-ink: #181925;
  --dialog-ink-2: #44465a;
  --dialog-muted: #808296;
  --dialog-line: rgba(24, 25, 37, 0.08);
  --dialog-pill: #f4f4fa;
  --dialog-warn-bg: #fff6e7;
  --dialog-warn-ink: #9b5d0b;
  width: min(310px, 100%);
  max-height: calc(100dvh - 40px);
  overflow-x: hidden;
  overflow-y: auto;
  padding: 26px 22px 22px;
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.97);
  color: var(--dialog-ink);
  text-align: center;
  box-shadow:
    0 28px 70px -22px rgba(18, 20, 45, 0.34),
    0 4px 14px rgba(18, 20, 45, 0.08);
  position: relative;
  outline: none;
  animation: payModalIn 0.34s cubic-bezier(0.2, 0.9, 0.2, 1) both;
}

:global(.dark .pay-dialog__card) {
  --dialog-ink: #f4f5fb;
  --dialog-ink-2: #c9cbe0;
  --dialog-muted: #9fa2b8;
  --dialog-line: rgba(255, 255, 255, 0.1);
  --dialog-pill: #2a2c3d;
  --dialog-warn-bg: rgba(242, 178, 75, 0.14);
  --dialog-warn-ink: #f3c46b;
  background: rgba(30, 31, 43, 0.97);
  box-shadow:
    0 28px 70px -22px rgba(0, 0, 0, 0.65),
    0 0 0 1px rgba(255, 255, 255, 0.06);
}

.pay-dialog__card::before {
  content: '';
  position: absolute;
  left: 50%;
  top: -72px;
  width: 230px;
  height: 155px;
  transform: translateX(-50%);
  background: radial-gradient(closest-side, rgba(108, 96, 255, 0.2), transparent);
  pointer-events: none;
}

.pay-dialog__card.is-success::before {
  background: radial-gradient(closest-side, rgba(40, 190, 133, 0.18), transparent);
}

.pay-dialog__card h3 {
  margin: 0;
  position: relative;
  font-size: 19px;
  line-height: 1.25;
  letter-spacing: -0.03em;
  font-weight: 750;
  color: var(--dialog-ink);
}

.orb-wrap {
  position: relative;
  width: 88px;
  height: 88px;
  margin: 0 auto 12px;
  display: grid;
  place-items: center;
}

.orb-ring {
  position: absolute;
  inset: 7px;
  border-radius: 50%;
  border: 1.5px solid rgba(86, 80, 232, 0.22);
  opacity: 0;
}

.orb-ring.r2 {
  inset: 2px;
}

.pay-dialog__card.is-success .orb-ring {
  animation: payOrbPulse 1.05s ease-out both;
}

.pay-dialog__card.is-success .orb-ring.r2 {
  animation-delay: 0.18s;
  border-color: rgba(19, 154, 104, 0.24);
}

.orb {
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
  font-size: 21px;
  font-weight: 750;
  transition: background 0.3s ease, box-shadow 0.3s ease;
}

.orb svg {
  width: 25px;
  height: 25px;
}

.orb--question {
  line-height: 1;
  font-family: inherit;
}

.pay-dialog__card.is-success .orb {
  background: linear-gradient(145deg, #2ec68d, #10945f);
  box-shadow: 0 14px 30px -11px rgba(19, 154, 104, 0.55);
  animation: payOrbPop 0.56s cubic-bezier(0.34, 1.56, 0.64, 1) both;
}

.orb--warn {
  background: linear-gradient(145deg, #f2b24b, #cf8416);
  box-shadow: 0 14px 30px -11px rgba(201, 121, 18, 0.45);
}

.warn-ring {
  border-color: rgba(201, 121, 18, 0.25);
  opacity: 1;
  animation: payWarnRing 2.4s ease-out infinite;
}

.sparks {
  position: absolute;
  inset: 0;
  pointer-events: none;
  z-index: 1;
}

.sparks i {
  position: absolute;
  left: 50%;
  top: 50%;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  opacity: 0;
  transform: translate(-50%, -50%);
}

.pay-dialog__card.is-success .sparks i {
  animation: paySpark 0.82s cubic-bezier(0.2, 0.8, 0.2, 1) both;
}

.sparks i:nth-child(1) {
  --sx: -38px;
  --sy: -30px;
  background: #2ec68d;
}

.sparks i:nth-child(2) {
  --sx: 36px;
  --sy: -33px;
  background: #6d64ff;
}

.sparks i:nth-child(3) {
  --sx: 44px;
  --sy: 10px;
  background: #f2b24b;
}

.sparks i:nth-child(4) {
  --sx: -45px;
  --sy: 12px;
  background: #35b6ff;
}

.sparks i:nth-child(5) {
  --sx: 20px;
  --sy: 40px;
  background: #2ec68d;
}

.sparks i:nth-child(6) {
  --sx: -18px;
  --sy: 42px;
  background: #6d64ff;
}

.sparks i:nth-child(7) {
  --sx: 0;
  --sy: -44px;
  background: #f2b24b;
}

.sparks i:nth-child(8) {
  --sx: -24px;
  --sy: 32px;
  background: #35b6ff;
}

.check-svg {
  display: block;
  width: 26px;
  height: 26px;
}

.check-svg path {
  fill: none;
  stroke: currentColor;
  stroke-width: 3;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-dasharray: 30;
  stroke-dashoffset: 30;
}

.pay-dialog__card.is-success .check-svg path {
  animation: payDrawCheck 0.48s 0.2s cubic-bezier(0.3, 0.9, 0.3, 1) forwards;
}

.spin-svg {
  animation: paySpin 1s linear infinite;
}

.btn-spinner {
  width: 16px;
  height: 16px;
  flex: none;
}

.c-desc {
  margin: 7px auto 0;
  position: relative;
  max-width: 232px;
  color: var(--dialog-muted);
  font-size: 12px;
  line-height: 1.62;
}

.amount-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 13px;
  padding: 6px 11px;
  position: relative;
  border: 1px solid var(--dialog-line);
  border-radius: 999px;
  background: var(--dialog-pill);
  color: var(--dialog-ink-2);
  font-size: 10px;
  font-weight: 650;
}

.amount-pill b {
  color: var(--dialog-ink);
}

.c-actions {
  display: grid;
  gap: 7px;
  margin-top: 17px;
  position: relative;
}

.btn {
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
  transition: transform 0.18s ease, opacity 0.18s ease, box-shadow 0.18s ease;
}

.btn:active:not(:disabled) {
  transform: scale(0.985);
}

.btn:focus-visible,
.link-btn:focus-visible {
  outline: 3px solid rgba(86, 80, 232, 0.3);
  outline-offset: 2px;
}

.btn-primary {
  color: #fff;
  background: linear-gradient(180deg, #615bf0, #5650e8);
  box-shadow: 0 12px 24px -12px rgba(86, 80, 232, 0.28);
}

.btn-primary:hover:not(:disabled) {
  background: linear-gradient(180deg, #5b55ec, #4c46db);
}

.btn-primary:disabled {
  cursor: default;
  opacity: 0.82;
}

.link-btn {
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--dialog-muted);
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.18s ease, background 0.18s ease;
}

.link-btn:hover {
  color: var(--dialog-ink-2);
  background: color-mix(in srgb, var(--dialog-ink) 5%, transparent);
}

.c-warn {
  margin-top: 11px;
  padding: 7px 9px;
  position: relative;
  border-radius: 10px;
  background: var(--dialog-warn-bg);
  color: var(--dialog-warn-ink);
  font-size: 10px;
  line-height: 1.45;
}

.success-body {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.success-title {
  animation: payFadeUp 0.45s 0.24s both;
}

.success-desc {
  animation: payFadeUp 0.45s 0.34s both;
}

.success-pill {
  animation: payFadeUp 0.45s 0.42s both;
}

.c-progress {
  width: 100%;
  height: 4px;
  margin-top: 16px;
  position: relative;
  overflow: hidden;
  border-radius: 999px;
  background: #eef3f0;
}

:global(.dark .c-progress) {
  background: rgba(255, 255, 255, 0.1);
}

.c-progress i {
  display: block;
  width: 0;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, #35c995, #139a68);
  animation: payFillBar 1.75s 0.35s cubic-bezier(0.25, 0.7, 0.25, 1) forwards;
}

.pay-notice {
  position: fixed;
  top: max(18px, env(safe-area-inset-top));
  left: 50%;
  z-index: 130;
  display: flex;
  align-items: flex-start;
  gap: 9px;
  width: min(440px, calc(100vw - 32px));
  padding: 13px 12px 13px 14px;
  transform: translateX(-50%);
  border: 1px solid #f0d9b5;
  border-radius: 16px;
  background: #fffaf0;
  color: #7a4a08;
  box-shadow: 0 18px 44px -20px rgba(18, 20, 45, 0.3), 0 4px 12px rgba(18, 20, 45, 0.06);
  font-size: 13px;
  line-height: 1.55;
  text-align: left;
}

:global(.dark .pay-notice) {
  border-color: rgba(242, 178, 75, 0.24);
  background: #2b2530;
  color: #f3c46b;
  box-shadow: 0 18px 44px -20px rgba(0, 0, 0, 0.6);
}

.pay-notice__icon {
  width: 18px;
  height: 18px;
  flex: none;
  margin-top: 1px;
}

.pay-notice__text {
  min-width: 0;
  flex: 1;
}

.pay-notice__close {
  display: grid;
  place-items: center;
  flex: none;
  width: 26px;
  height: 26px;
  margin: -2px -2px 0 0;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: inherit;
  opacity: 0.72;
  cursor: pointer;
}

.pay-notice__close:hover {
  opacity: 1;
  background: rgba(0, 0, 0, 0.05);
}

.pay-notice__close:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

.pay-notice__close svg {
  width: 15px;
  height: 15px;
}

.pay-dialog-enter-active,
.pay-dialog-leave-active {
  transition: opacity 0.22s ease;
}

.pay-dialog-enter-from,
.pay-dialog-leave-to {
  opacity: 0;
}

.pay-dialog-leave-active .pay-dialog__card {
  animation: payModalOut 0.2s ease both;
}

.pay-notice-enter-active,
.pay-notice-leave-active {
  transition: opacity 0.22s ease, transform 0.22s ease;
}

.pay-notice-enter-from,
.pay-notice-leave-to {
  opacity: 0;
  transform: translate(-50%, -10px);
}

@keyframes payModalIn {
  from {
    opacity: 0;
    transform: translateY(10px) scale(0.96);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes payModalOut {
  to {
    opacity: 0;
    transform: translateY(6px) scale(0.98);
  }
}

@keyframes paySpin {
  to {
    transform: rotate(360deg);
  }
}

@keyframes payDrawCheck {
  to {
    stroke-dashoffset: 0;
  }
}

@keyframes payFadeUp {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes payOrbPulse {
  0% {
    transform: scale(0.82);
    opacity: 0.75;
  }
  75%,
  100% {
    transform: scale(1.56);
    opacity: 0;
  }
}

@keyframes payWarnRing {
  0% {
    transform: scale(0.9);
    opacity: 0.65;
  }
  75%,
  100% {
    transform: scale(1.35);
    opacity: 0;
  }
}

@keyframes payOrbPop {
  0% {
    transform: scale(0.56);
    opacity: 0;
  }
  100% {
    transform: scale(1);
    opacity: 1;
  }
}

@keyframes paySpark {
  0% {
    opacity: 0;
    transform: translate(-50%, -50%) scale(0.4);
  }
  30% {
    opacity: 1;
  }
  100% {
    opacity: 0;
    transform: translate(calc(-50% + var(--sx)), calc(-50% + var(--sy))) scale(0.8);
  }
}

@keyframes payFillBar {
  0% {
    width: 0;
  }
  100% {
    width: 100%;
  }
}

@media (max-width: 380px) {
  .pay-dialog {
    padding-left: 16px;
    padding-right: 16px;
  }

  .pay-dialog__card {
    padding: 24px 18px 20px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .pay-dialog__card,
  .pay-dialog__card.is-success .orb,
  .pay-dialog__card.is-success .orb-ring,
  .pay-dialog__card.is-success .sparks i,
  .pay-dialog__card.is-success .check-svg path,
  .success-title,
  .success-desc,
  .success-pill,
  .c-progress i,
  .spin-svg,
  .warn-ring {
    animation: none !important;
  }

  .pay-dialog__card.is-success .check-svg path {
    stroke-dashoffset: 0;
  }

  .c-progress i {
    width: 100%;
  }

  .pay-dialog-enter-active,
  .pay-dialog-leave-active,
  .pay-notice-enter-active,
  .pay-notice-leave-active {
    transition-duration: 0.01ms;
  }
}
</style>