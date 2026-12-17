export interface EmailTypoResult {
  /** 规范化后的完整邮箱（trim + 小写）。 */
  email: string
  localPart: string
  domain: string
  suggestion: string
  suggestedDomain: string
}

export const COMMON_EMAIL_DOMAINS = [
  'qq.com',
  '163.com',
  '126.com',
  'foxmail.com',
  'gmail.com',
  'outlook.com',
  'hotmail.com',
  'icloud.com',
  'sina.com',
  'sohu.com',
  '139.com',
  '189.com',
] as const

// 这些域名同样常见或本身合法，避免把它们误判成某个常见域名的“错一位”。
const OTHER_KNOWN_DOMAINS = new Set([
  'mail.com',
  'yahoo.com',
  'yahoo.co.jp',
  'proton.me',
  'protonmail.com',
  'zoho.com',
  'yandex.com',
  'yandex.ru',
  'mail.ru',
  'aol.com',
  'live.com',
  'msn.com',
  'me.com',
  'mac.com',
  'fastmail.com',
  'gmx.com',
  'gmx.net',
  'web.de',
  't-online.de',
  'yeah.net',
  'vip.qq.com',
  'vip.163.com',
  'vip.126.com',
  '189.cn',
  'sina.cn',
  'tom.com',
  'aliyun.com',
  '21cn.com',
  'eyou.com',
])

// 常见误写中少数无法仅靠“距离 1”稳定命中的，直接显式收敛。
const KNOWN_TYPOS: Record<string, string> = {
  'qq.cpm': 'qq.com',
  'qq.con': 'qq.com',
  'qq.cmo': 'qq.com',
  'qq.ocm': 'qq.com',
  'qq.c0m': 'qq.com',
  '163.cpm': '163.com',
  '163.con': '163.com',
  '163.cmo': '163.com',
  '163.ocm': '163.com',
  '126.cpm': '126.com',
  '126.con': '126.com',
  'gmail.cpm': 'gmail.com',
  'gmail.con': 'gmail.com',
  'outlook.cpm': 'outlook.com',
  'outlook.con': 'outlook.com',
  'hotmail.cpm': 'hotmail.com',
  'hotmail.con': 'hotmail.com',
  'icloud.cpm': 'icloud.com',
  'icloud.con': 'icloud.com',
  'foxmail.con': 'foxmail.com',
  'sina.con': 'sina.com',
  'sohu.con': 'sohu.com',
}

const EMAIL_FORMAT_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const commonDomainSet = new Set<string>(COMMON_EMAIL_DOMAINS)

export const normalizeEmail = (value: string): string => (value || '').trim().toLowerCase()

/**
 * 受限编辑距离（Damerau-Levenshtein，包含相邻字符交换）。
 * 只用于常见邮箱域名长度（<= 20 字符），性能足够。
 */
const editDistance = (a: string, b: string): number => {
  const rows = a.length + 1
  const cols = b.length + 1
  const dp: number[][] = Array.from({ length: rows }, () => Array<number>(cols).fill(0))
  for (let i = 0; i < rows; i += 1) dp[i]![0] = i
  for (let j = 0; j < cols; j += 1) dp[0]![j] = j

  for (let i = 1; i < rows; i += 1) {
    const currRow = dp[i]!
    const prevRow = dp[i - 1]!
    for (let j = 1; j < cols; j += 1) {
      const cost = a.charAt(i - 1) === b.charAt(j - 1) ? 0 : 1
      currRow[j] = Math.min(
        prevRow[j]! + 1,
        currRow[j - 1]! + 1,
        prevRow[j - 1]! + cost,
      )
      if (
        i > 1 &&
        j > 1 &&
        a.charAt(i - 1) === b.charAt(j - 2) &&
        a.charAt(i - 2) === b.charAt(j - 1)
      ) {
        currRow[j] = Math.min(currRow[j]!, dp[i - 2]![j - 2]! + 1)
      }
    }
  }
  return dp[a.length]![b.length]!
}

/**
 * 检测完整邮箱的域名是否疑似拼写错误。
 * 只给出建议，不自动改写用户输入。
 */
export const detectEmailTypo = (value: string): EmailTypoResult | null => {
  const email = normalizeEmail(value)
  if (!email || !EMAIL_FORMAT_RE.test(email)) return null

  const atIndex = email.indexOf('@')
  if (atIndex <= 0 || email.indexOf('@', atIndex + 1) !== -1) return null

  const localPart = email.slice(0, atIndex)
  const domain = email.slice(atIndex + 1)
  if (!domain || domain.startsWith('.') || domain.endsWith('.') || domain.includes('..')) return null
  if (commonDomainSet.has(domain) || OTHER_KNOWN_DOMAINS.has(domain)) return null

  let suggestedDomain = KNOWN_TYPOS[domain]
  if (!suggestedDomain) {
    let bestDistance = Number.POSITIVE_INFINITY
    for (const candidate of COMMON_EMAIL_DOMAINS) {
      if (Math.abs(candidate.length - domain.length) > 1) continue
      const distance = editDistance(domain, candidate)
      if (distance < bestDistance) {
        bestDistance = distance
        suggestedDomain = candidate
      }
    }
    if (bestDistance !== 1) suggestedDomain = ''
  }

  if (!suggestedDomain || suggestedDomain === domain) return null
  return {
    email,
    localPart,
    domain,
    suggestion: `${localPart}@${suggestedDomain}`,
    suggestedDomain,
  }
}

export interface EmailListTypoResult extends EmailTypoResult {
  /** 文本中实际出现的原始邮箱片段。 */
  token: string
}

/** 从多收件人文本（换行/逗号/分号分隔）中找出第一个疑似拼写错误的邮箱。 */
export const detectEmailListTypo = (value: string): EmailListTypoResult | null => {
  const tokens = (value || '').split(/[\s,;，；]+/)
  for (const raw of tokens) {
    const token = raw.trim()
    if (!token) continue
    const typo = detectEmailTypo(token)
    if (typo) return { ...typo, token }
  }
  return null
}

export const isIgnoredTypo = (value: string, ignoredEmail: string): boolean => {
  if (!ignoredEmail) return false
  return normalizeEmail(value) === ignoredEmail
}