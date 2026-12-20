export const SUPPORT_MOBILE_MAX_WIDTH = 640
export const SUPPORT_SHEET_TOP = 84
export const SUPPORT_SHEET_KEYBOARD_TOP = 48
export const SUPPORT_SHEET_EDGE = 8
export const SUPPORT_KEYBOARD_MIN_INSET = 80
export const SUPPORT_HISTORY_MARKER = '__djSupportLayer'

export interface SupportSheetLayoutInput {
  layoutHeight: number
  visualHeight: number
  visualOffsetTop?: number
  baselineHeight: number
  editing: boolean
}

export interface SupportSheetLayout {
  keyboardOpen: boolean
  keyboardInset: number
  top: number
  bottom: number
}

/**
 * 计算手机端客服半屏卡片相对布局视口的 top / bottom。
 * 同时兼容「键盘压缩可视视口」与「键盘压缩布局视口」两种移动浏览器行为。
 */
export function resolveSupportSheetLayout(input: SupportSheetLayoutInput): SupportSheetLayout {
  const layoutHeight = Number.isFinite(input.layoutHeight) && input.layoutHeight > 0 ? input.layoutHeight : 0
  const offsetTop = Number.isFinite(input.visualOffsetTop) ? Math.max(0, input.visualOffsetTop ?? 0) : 0
  const visualHeight = Number.isFinite(input.visualHeight) && input.visualHeight > 0
    ? input.visualHeight
    : Math.max(0, layoutHeight - offsetTop)
  const availableHeight = visualHeight + offsetTop
  const baselineHeight = Number.isFinite(input.baselineHeight) && input.baselineHeight > 0
    ? input.baselineHeight
    : availableHeight
  const rawInset = input.editing ? Math.max(0, baselineHeight - availableHeight) : 0
  const keyboardOpen = rawInset >= SUPPORT_KEYBOARD_MIN_INSET
  const belowVisual = Math.max(0, layoutHeight - availableHeight)

  return {
    keyboardOpen,
    keyboardInset: keyboardOpen ? Math.round(rawInset) : 0,
    top: Math.round(offsetTop + (keyboardOpen ? SUPPORT_SHEET_KEYBOARD_TOP : SUPPORT_SHEET_TOP)),
    bottom: Math.round(belowVisual + SUPPORT_SHEET_EDGE),
  }
}