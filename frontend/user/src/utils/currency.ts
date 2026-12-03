import { amountToCents, centsToAmount } from './money'

export interface CurrencyParts {
  /** 前置符号，例如 ¥（半角 U+00A5）/ $；英文站通常为空 */
  prefix: string
  /** 纯金额，例如 1.11 */
  amount: string
  /** 后置币种代码，例如 " CNY"；中文站通常为空 */
  suffix: string
  /** 完整展示文本 */
  text: string
}

const CURRENCY_SYMBOLS: Record<string, string> = {
  // 统一使用半角 ¥（U+00A5），不要改成全角 ￥。
  CNY: '¥',
  USD: '$',
  EUR: '€',
  GBP: '£',
  JPY: '¥',
  KRW: '₩',
  HKD: 'HK$',
  TWD: 'NT$',
  SGD: 'S$',
  AUD: 'A$',
  CAD: 'C$',
}

const normalizeCurrency = (currency?: string | null) => {
  const code = String(currency || '').trim().toUpperCase()
  // 除 ISO 三位代码外，也兼容 USDT 等常见四位币种代码。
  return /^[A-Z]{3,8}$/.test(code) ? code : ''
}

const normalizeLocale = (locale?: string | null) => String(locale || 'zh-CN').trim().toLowerCase()

const formatAmount = (amount: unknown): string => {
  const cents = amountToCents(amount)
  if (cents !== null) return centsToAmount(cents)
  return String(amount ?? '').trim()
}

/**
 * 统一价格展示：
 * - 中文：¥1.11 / $1.11（CNY 使用半角 ¥，U+00A5）
 * - 英文及其他：1.11 CNY / 1.11 USD
 *
 * 只负责展示，不参与任何金额计算或汇率换算。
 */
export const formatCurrencyParts = (
  amount: unknown,
  currency?: string | null,
  locale?: string | null,
  unified = true,
): CurrencyParts => {
  if (amount === null || amount === undefined || String(amount).trim() === '') {
    return { prefix: '', amount: '-', suffix: '', text: '-' }
  }

  const displayAmount = formatAmount(amount)
  const code = normalizeCurrency(currency)
  if (!code) {
    return { prefix: '', amount: displayAmount, suffix: '', text: displayAmount }
  }

  if (!unified) {
    const suffix = ` ${code}`
    return { prefix: '', amount: displayAmount, suffix, text: `${displayAmount}${suffix}` }
  }

  const isChinese = normalizeLocale(locale).startsWith('zh')
  const symbol = CURRENCY_SYMBOLS[code]

  if (isChinese && symbol) {
    return {
      prefix: symbol,
      amount: displayAmount,
      suffix: '',
      text: `${symbol}${displayAmount}`,
    }
  }

  const suffix = ` ${code}`
  return {
    prefix: '',
    amount: displayAmount,
    suffix,
    text: `${displayAmount}${suffix}`,
  }
}

export const formatCurrency = (
  amount: unknown,
  currency?: string | null,
  locale?: string | null,
  unified = true,
): string => formatCurrencyParts(amount, currency, locale, unified).text
