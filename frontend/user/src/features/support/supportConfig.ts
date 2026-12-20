export type SupportAnchor =
  | 'bottom-right'
  | 'bottom-left'
  | 'top-right'
  | 'top-left'
  | 'right-center'

export interface SupportSideConfig {
  enabled: boolean
  anchor: SupportAnchor
  offsetX: number
  offsetY: number
}

export interface SupportWidgetConfig {
  desktop: SupportSideConfig
  mobile: SupportSideConfig
}

export const supportAnchorOptions: SupportAnchor[] = [
  'top-left',
  'top-right',
  'right-center',
  'bottom-left',
  'bottom-right',
]

export const supportMobileAnchorOptions: SupportAnchor[] = ['bottom-left', 'bottom-right']

export const defaultSupportWidgetConfig: SupportWidgetConfig = {
  desktop: { enabled: true, anchor: 'bottom-right', offsetX: 24, offsetY: 24 },
  mobile: { enabled: true, anchor: 'bottom-right', offsetX: 14, offsetY: 90 },
}

const desktopAnchors = new Set<SupportAnchor>(supportAnchorOptions)
const mobileAnchors = new Set<SupportAnchor>(supportMobileAnchorOptions)
const offsetMin = 0
const offsetMax = 200

const clampOffset = (value: unknown, fallback: number): number => {
  const num = typeof value === 'number' ? value : Number(value)
  if (!Number.isFinite(num)) return fallback
  return Math.min(offsetMax, Math.max(offsetMin, Math.round(num)))
}

const normalizeSide = (raw: unknown, fallback: SupportSideConfig, mobile: boolean): SupportSideConfig => {
  if (!raw || typeof raw !== 'object') return { ...fallback }
  const source = raw as Record<string, unknown>
  const allowed = mobile ? mobileAnchors : desktopAnchors
  const anchor = String(source.anchor || '').trim().toLowerCase() as SupportAnchor
  return {
    enabled: typeof source.enabled === 'boolean' ? source.enabled : fallback.enabled,
    anchor: allowed.has(anchor) ? anchor : fallback.anchor,
    offsetX: clampOffset(source.offset_x, fallback.offsetX),
    offsetY: clampOffset(source.offset_y, fallback.offsetY),
  }
}

export const resolveSupportWidgetConfig = (raw: unknown): SupportWidgetConfig => {
  if (!raw || typeof raw !== 'object') {
    return {
      desktop: { ...defaultSupportWidgetConfig.desktop },
      mobile: { ...defaultSupportWidgetConfig.mobile },
    }
  }
  const source = raw as Record<string, unknown>
  return {
    desktop: normalizeSide(source.desktop, defaultSupportWidgetConfig.desktop, false),
    mobile: normalizeSide(source.mobile, defaultSupportWidgetConfig.mobile, true),
  }
}

/** 悬浮球四边偏移；suffix 用于按断点区分桌面与手机两套变量。 */
export const launcherEdgeVars = (side: SupportSideConfig, suffix = ''): Record<string, string> => {
  const x = `${side.offsetX}px`
  const y = `${side.offsetY}px`
  const vars: Record<string, string> = {
    [`--dj-launch-left${suffix}`]: 'auto',
    [`--dj-launch-right${suffix}`]: 'auto',
    [`--dj-launch-top${suffix}`]: 'auto',
    [`--dj-launch-bottom${suffix}`]: 'auto',
  }
  switch (side.anchor) {
    case 'bottom-left':
      vars[`--dj-launch-left${suffix}`] = x
      vars[`--dj-launch-bottom${suffix}`] = y
      break
    case 'top-left':
      vars[`--dj-launch-left${suffix}`] = x
      vars[`--dj-launch-top${suffix}`] = y
      break
    case 'top-right':
      vars[`--dj-launch-right${suffix}`] = x
      vars[`--dj-launch-top${suffix}`] = y
      break
    case 'right-center':
      vars[`--dj-launch-right${suffix}`] = x
      vars[`--dj-launch-top${suffix}`] = 'calc(50% - 21px)'
      break
    default:
      vars[`--dj-launch-right${suffix}`] = x
      vars[`--dj-launch-bottom${suffix}`] = y
  }
  return vars
}

/** 面板锚点，仅在电脑端使用；手机端为悬浮半屏卡片，不使用桌面锚点。 */
export const panelEdgeVars = (side: SupportSideConfig): Record<string, string> => {
  const x = `${side.offsetX}px`
  const y = `${side.offsetY}px`
  const vars: Record<string, string> = {
    '--dj-panel-left': 'auto',
    '--dj-panel-right': 'auto',
    '--dj-panel-top': 'auto',
    '--dj-panel-bottom': 'auto',
  }
  switch (side.anchor) {
    case 'bottom-left':
      vars['--dj-panel-left'] = x
      vars['--dj-panel-bottom'] = y
      break
    case 'top-left':
      vars['--dj-panel-left'] = x
      vars['--dj-panel-top'] = y
      break
    case 'top-right':
      vars['--dj-panel-right'] = x
      vars['--dj-panel-top'] = y
      break
    case 'right-center':
      vars['--dj-panel-right'] = x
      vars['--dj-panel-top'] = 'max(16px, calc(50% - 290px))'
      break
    default:
      vars['--dj-panel-right'] = x
      vars['--dj-panel-bottom'] = y
  }
  return vars
}

/** 与「回到顶部」同侧同底时，回到顶部需要的上移量。 */
export const backToTopLift = (side: SupportSideConfig, launcherSize: number): number => {
  if (!side.enabled) return 0
  if (side.anchor !== 'bottom-right') return 0
  return side.offsetY + launcherSize + 12
}