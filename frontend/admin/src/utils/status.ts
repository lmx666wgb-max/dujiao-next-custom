export type TranslateFn = (...args: any[]) => string

export const orderStatusLabel = (t: TranslateFn, status?: string) => {
  if (!status) return '-'
  const map: Record<string, string> = {
    pending_payment: t('order.status.pending_payment'),
    paid: t('order.status.paid'),
    fulfilling: t('order.status.fulfilling'),
    partially_delivered: t('order.status.partially_delivered'),
    partially_refunded: t('order.status.partially_refunded'),
    delivered: t('order.status.delivered'),
    completed: t('order.status.completed'),
    canceled: t('order.status.canceled'),
    refunded: t('order.status.refunded'),
  }
  return map[status] || status
}

export const orderStatusClass = (status?: string) => {
  switch (status) {
    case 'pending_payment':
      return 'paper-status warn'
    case 'paid':
      return 'paper-status ok'
    case 'partially_delivered':
    case 'partially_refunded':
      return 'paper-status warn'
    case 'delivered':
    case 'completed':
      return 'paper-status info'
    case 'canceled':
      return 'paper-status neutral'
    case 'refunded':
      return 'paper-status info'
    default:
      return 'paper-status neutral'
  }
}

export const paymentStatusLabel = (t: TranslateFn, status?: string) => {
  if (!status) return '-'
  const map: Record<string, string> = {
    initiated: t('payment.status.initiated'),
    pending: t('payment.status.pending'),
    success: t('payment.status.success'),
    failed: t('payment.status.failed'),
    expired: t('payment.status.expired'),
  }
  return map[status] || status
}

// 支付异常码未配置翻译时原样显示，方便排查新增的异常码
export const paymentExceptionLabel = (t: TranslateFn, code?: string) => {
  if (!code) return '-'
  const key = `admin.payments.exceptions.${code}`
  const translated = t(key)
  return translated === key ? code : translated
}

export const paymentStatusClass = (status?: string) => {
  switch (status) {
    case 'success':
      return 'paper-status ok'
    case 'pending':
      return 'paper-status warn'
    case 'failed':
      return 'paper-status bad'
    case 'expired':
      return 'paper-status neutral'
    default:
      return 'paper-status neutral'
  }
}

export const rechargeStatusLabel = (t: TranslateFn, status?: string) => {
  if (status === 'partially_refunded' || status === 'refunded') {
    return t(`admin.walletRecharges.status.${status}`)
  }
  return paymentStatusLabel(t, status)
}

export const rechargeStatusClass = (status?: string) => {
  if (status === 'partially_refunded' || status === 'refunded') return orderStatusClass(status)
  return paymentStatusClass(status)
}

export const userStatusLabel = (t: TranslateFn, status?: string) => {
  if (!status) return '-'
  const map: Record<string, string> = {
    active: t('admin.users.status.active'),
    disabled: t('admin.users.status.disabled'),
  }
  return map[status] || status
}

export const userStatusClass = (status?: string) => {
  if (status === 'active') return 'text-status-ok-fg border-status-ok-border bg-status-ok-bg'
  if (status === 'disabled') return 'text-status-danger-fg border-status-danger-border bg-status-danger-bg'
  return 'text-slate-600 border-slate-200 bg-slate-50'
}
