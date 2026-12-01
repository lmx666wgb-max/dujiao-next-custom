import { ref, readonly } from 'vue'

export interface ToastAction {
  label: string
  onClick: () => void
}

export interface ToastItem {
  id: number
  message: string
  type: 'success' | 'error' | 'info'
  action?: ToastAction
  /** arrival：单行到货提醒回执，左侧绿勾、右侧邮件图标 */
  variant?: 'arrival'
}

const toasts = ref<ToastItem[]>([])
let nextId = 0

const removeToast = (id: number) => {
  toasts.value = toasts.value.filter(t => t.id !== id)
}

const addToast = (
  message: string,
  type: ToastItem['type'],
  options?: { duration?: number; action?: ToastAction; variant?: ToastItem['variant'] },
) => {
  const id = ++nextId
  const duration = options?.duration ?? 3000
  toasts.value.push({ id, message, type, action: options?.action, variant: options?.variant })
  const timer = setTimeout(() => removeToast(id), duration)
  return { id, cancel: () => { clearTimeout(timer); removeToast(id) } }
}

export const toast = {
  success: (message: string, options?: { duration?: number; action?: ToastAction }) => addToast(message, 'success', options),
  error: (message: string, options?: { duration?: number; action?: ToastAction }) => addToast(message, 'error', options),
  info: (message: string, options?: { duration?: number; action?: ToastAction }) => addToast(message, 'info', options),
  arrival: (message: string, options?: { duration?: number }) => addToast(message, 'success', {
    ...options,
    variant: 'arrival',
    duration: options?.duration ?? 2800,
  }),
}

export function useToast() {
  return {
    toasts: readonly(toasts),
    removeToast,
    toast,
  }
}
