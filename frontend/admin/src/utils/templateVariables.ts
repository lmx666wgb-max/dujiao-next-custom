const tokenPattern = /\{\{\s*([a-zA-Z0-9_]+)\s*\}\}/g

export function extractTemplateKeys(content: string): string[] {
  const result: string[] = []
  const seen = new Set<string>()
  let match: RegExpExecArray | null
  tokenPattern.lastIndex = 0
  while ((match = tokenPattern.exec(content || ''))) {
    const key = (match[1] || '').trim()
    if (!key || seen.has(key)) continue
    seen.add(key)
    result.push(key)
  }
  return result
}

export function unknownTemplateKeys(content: string, knownKeys: string[]): string[] {
  const known = new Set(knownKeys)
  return extractTemplateKeys(content).filter((key) => !known.has(key))
}

export function insertTemplateToken(
  value: string,
  token: string,
  selectionStart: number | null,
  selectionEnd: number | null,
): { value: string; cursor: number } {
  const start = Math.max(0, Math.min(selectionStart ?? value.length, value.length))
  const end = Math.max(start, Math.min(selectionEnd ?? start, value.length))
  return {
    value: `${value.slice(0, start)}${token}${value.slice(end)}`,
    cursor: start + token.length,
  }
}
