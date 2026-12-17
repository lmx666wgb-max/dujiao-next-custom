import { amountToCents, basisPointsToPercent, centsToAmount, rateToBasisPoints } from './money.ts'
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