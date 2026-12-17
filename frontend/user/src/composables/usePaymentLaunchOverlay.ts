import { ref } from 'vue'
import type { PaymentLaunchPhase } from '../utils/paymentResumePolicy'

export const PAYMENT_LAUNCH_TIMEOUT_MS = 6000

export interface UsePaymentLaunchOverlayOptions {
  timeoutMs?: number
  onTimeout?: () => void
}

/**
 * 支付首次自动拉起的等待/超时状态机（仅由当前 /pay 页面实例持有）。
 * 0–6 秒为 waiting，到点原地切换 timeout，并通知调用方取消本次自动跳转意图。
 */
export function usePaymentLaunchOverlay(options: UsePaymentLaunchOverlayOptions = {}) {
  const timeoutMs = Number.isFinite(options.timeoutMs)
    ? Math.max(0, Number(options.timeoutMs))
    : PAYMENT_LAUNCH_TIMEOUT_MS
  const phase = ref<PaymentLaunchPhase>('idle')
  const retrying = ref(false)
  const retryFailed = ref(false)

  let timeoutTimer: ReturnType<typeof setTimeout> | null = null
  let session = 0

  const clearTimer = () => {
    if (timeoutTimer === null) return
    clearTimeout(timeoutTimer)
    timeoutTimer = null
  }

  const start = () => {
    clearTimer()
    session += 1
    const currentSession = session
    phase.value = 'waiting'
    retrying.value = false
    retryFailed.value = false
    timeoutTimer = setTimeout(() => {
      timeoutTimer = null
      if (session !== currentSession || phase.value !== 'waiting') return
      phase.value = 'timeout'
      options.onTimeout?.()
    }, timeoutMs)
  }

  const end = () => {
    clearTimer()
    session += 1
    phase.value = 'idle'
    retrying.value = false
    retryFailed.value = false
  }

  const beginRetry = () => {
    if (phase.value !== 'timeout' || retrying.value) return false
    retrying.value = true
    retryFailed.value = false
    return true
  }

  const finishRetry = (succeeded: boolean) => {
    if (phase.value !== 'timeout') return
    retrying.value = false
    retryFailed.value = !succeeded
  }

  return {
    phase,
    retrying,
    retryFailed,
    start,
    end,
    beginRetry,
    finishRetry,
  }
}