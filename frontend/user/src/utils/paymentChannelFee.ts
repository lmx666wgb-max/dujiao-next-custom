import { amountToCents, basisPointsToPercent, calculateFeeCents, centsToAmount, rateToBasisPoints } from './money.ts'
import { isCustomerSurchargePayment } from './paymentResumePolicy.ts'

export interface ChannelFeeDisplay {
  free: boolean
  rate: string | null
  fixed: string | null
}

const formatPositiveRate = (basisPoints: number): string => {
  const text = basisPointsToPercent(basisPoints)
  if (!text.includes('.')) return text
  return text.replace(/0+$/, '').replace(/\.$/, '')
}

export const resolveChannelFeeDisplay = (
  channel?: { fee_policy?: unknown; fee_rate?: unknown; fixed_fee?: unknown } | null,
): ChannelFeeDisplay => {
  if (!isCustomerSurchargePayment(channel)) {
    return { free: true, rate: null, fixed: null }
  }

  const rateBasisPoints = rateToBasisPoints(channel?.fee_rate)
  const fixedCents = amountToCents(channel?.fixed_fee)
  const rate = rateBasisPoints !== null && rateBasisPoints > 0 ? formatPositiveRate(rateBasisPoints) : null
  const fixed = fixedCents !== null && fixedCents > 0 ? centsToAmount(fixedCents) : null

  if (!rate && !fixed) {
    return { free: true, rate: null, fixed: null }
  }
  return { free: false, rate, fixed }
}

/**
 * 预估渠道向用户加收的手续费（分）。
 * 与后端 calculatePaymentAmounts 口径一致：固定手续费 + 按比例手续费，四舍五入到分。
 * 商户承担、免手续费、无手续费或金额无效时返回 0。
 */
export const calculateChannelFeeCents = (
  channel?: { fee_policy?: unknown; fee_rate?: unknown; fixed_fee?: unknown } | null,
  baseCents?: number | null,
): number => {
  if (!channel || !Number.isSafeInteger(baseCents) || (baseCents as number) <= 0) return 0
  const display = resolveChannelFeeDisplay(channel)
  if (display.free) return 0

  const rateBasisPoints = rateToBasisPoints(channel.fee_rate)
  const fixedCents = amountToCents(channel.fixed_fee)
  const safeRate = rateBasisPoints !== null && rateBasisPoints > 0 ? rateBasisPoints : 0
  const safeFixed = fixedCents !== null && fixedCents > 0 ? fixedCents : 0
  const variableFeeCents = safeRate > 0 ? calculateFeeCents(baseCents as number, safeRate) ?? 0 : 0
  return safeFixed + variableFeeCents
}