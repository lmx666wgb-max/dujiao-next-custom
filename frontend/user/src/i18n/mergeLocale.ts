/**
 * 深合并 locale：Prism 覆盖同名 key，新增 key 直接补进作者语言包。
 * 数组按整体覆盖，避免语言包里的数组被逐项合并成脏数据。
 */
export function mergeLocaleMessages(base: any, override: any): any {
  if (override === undefined) return base
  if (
    !base ||
    typeof base !== 'object' ||
    Array.isArray(base) ||
    !override ||
    typeof override !== 'object' ||
    Array.isArray(override)
  ) {
    return override
  }
  const merged: Record<string, any> = { ...base }
  for (const [key, value] of Object.entries(override)) {
    merged[key] = mergeLocaleMessages(base[key], value)
  }
  return merged
}
