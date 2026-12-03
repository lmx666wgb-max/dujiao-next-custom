/**
 * 游客结算策略（纯函数）。
 *
 * 结算页、游客订单页和后台设置对于「游客订单是否必须设置查询密码」必须使用同一套
 * 规则；把判断放在这里，避免三个入口各写一份长度/必填逻辑后逐渐走偏。
 */

export const GUEST_PASSWORD_MIN_LENGTH = 6

export type GuestPasswordIssue = 'missing' | 'tooShort' | null

export function isGuestPasswordRequired(
  config: { guest_order_password_required?: boolean } | null | undefined,
): boolean {
  return Boolean(config?.guest_order_password_required)
}

/**
 * 返回 null 表示密码通过；required=false 时允许留空。
 * 与旧逻辑一致：必填时先判空，再判最小长度。
 */
export function validateGuestPassword(password: unknown, required: boolean): GuestPasswordIssue {
  if (!required) return null
  const value = String(password ?? '').trim()
  if (!value) return 'missing'
  if (value.length < GUEST_PASSWORD_MIN_LENGTH) return 'tooShort'
  return null
}

export function isGuestPasswordValid(password: unknown, required: boolean): boolean {
  return validateGuestPassword(password, required) === null
}

export type PaymentBlockReason = 'walletInsufficient' | 'noPaymentChannels' | null

/**
 * 结算页支付阻断判断：钱包余额不足，或需要在线支付但没有任何可用通道。
 * 返回原因 key，由调用方负责翻译，避免纯函数依赖 i18n 上下文。
 */
export function resolvePaymentBlock(input: {
  walletOnlyPayment: boolean
  expectedOnlinePayCents: number
  requiresOnlineChannel: boolean
  paymentChannelCount: number
}): PaymentBlockReason {
  if (input.walletOnlyPayment && input.expectedOnlinePayCents > 0) return 'walletInsufficient'
  if (input.requiresOnlineChannel && input.paymentChannelCount === 0) return 'noPaymentChannels'
  return null
}
