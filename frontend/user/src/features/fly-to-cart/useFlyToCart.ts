/**
 * 「飞入购物车」动画：加购时从触发位置飞出一个小购物车，沿抛物线落入底部悬浮购物车。
 * 落点依赖 MobileBottomNav 悬浮形态里的 #cart-fab 元素；不存在时返回 false，调用方回退到普通 toast。
 */

const CART_FAB_ID = 'cart-fab'
let lastSource: HTMLElement | null = null
let tracking = false
let inFlight = false

/** 记录最近一次在页面（非弹窗）上的点击位置，作为飞行动画的起点 */
export function trackFlySource() {
  if (tracking || typeof document === 'undefined') return
  tracking = true
  document.addEventListener(
    'pointerdown',
    (event) => {
      const target = event.target as HTMLElement | null
      if (!target) return
      // 弹窗内的点击不作为起点，保留弹窗前那次点击（通常是商品行上的购物车按钮）
      if (target.closest('[role="dialog"]') || target.closest('.z-50')) return
      lastSource = target
    },
    true,
  )
}

function buildFlyer() {
  const node = document.createElement('div')
  node.setAttribute('aria-hidden', 'true')
  node.style.cssText = [
    'position:fixed',
    'left:0',
    'top:0',
    'width:26px',
    'height:26px',
    'border-radius:999px',
    'display:flex',
    'align-items:center',
    'justify-content:center',
    'background:linear-gradient(160deg,#6366f1,#4f46e5)',
    'box-shadow:0 10px 18px -8px rgba(79,70,229,.75)',
    'z-index:90',
    'pointer-events:none',
    'will-change:transform',
  ].join(';')
  node.innerHTML =
    '<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="21" r="1"/><circle cx="19" cy="21" r="1"/><path d="M2.05 2.05h2l2.66 12.42a2 2 0 0 0 2 1.58h9.78a2 2 0 0 0 1.95-1.57l1.65-7.43H5.12"/></svg>'
  return node
}

/** 播放飞入动画；无可用落点或用户开启「减少动态效果」时返回 false */
export function flyToCart(): boolean {
  if (typeof window === 'undefined' || typeof document === 'undefined') return false
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return false

  const fab = document.getElementById(CART_FAB_ID)
  if (!fab || !fab.isConnected) return false
  const target = fab.getBoundingClientRect()
  if (target.width === 0) return false

  // 连点加购：前一段飞行还没落地时不再叠加新的飞行物，等它落地后数字统一 +1
  if (inFlight) return true

  const sourceRect = lastSource && lastSource.isConnected ? lastSource.getBoundingClientRect() : null
  const hasSource = !!sourceRect && sourceRect.width > 0 && sourceRect.height > 0
  const startX = hasSource ? sourceRect!.left + sourceRect!.width / 2 : window.innerWidth / 2
  const startY = hasSource ? sourceRect!.top + sourceRect!.height / 2 : window.innerHeight - 240
  const endX = target.left + target.width / 2
  const endY = target.top + target.height / 2

  const node = buildFlyer()
  document.body.appendChild(node)
  inFlight = true
  // 通知底部购物车进入「飞行中」状态：先把旧角标收起来，落地时再让数字长出来
  window.dispatchEvent(new CustomEvent('dujiao:cart-fly-start'))

  const dx = endX - startX
  const dy = endY - startY
  const steps = 28
  const frames: Keyframe[] = []
  for (let i = 0; i <= steps; i += 1) {
    const p = i / steps
    // 水平先慢后快，垂直走一条先略微上扬、再加速下落的弧线
    const x = startX + dx * (p * p * 0.35 + p * 0.65)
    const y = startY + dy * (p * p) - Math.sin(Math.PI * p) * Math.min(96, Math.abs(dy) * 0.35 + 40)
    const scale = 1 - 0.42 * p
    const rotate = 10 * Math.sin(Math.PI * p)
    frames.push({
      transform: `translate(${x - 13}px, ${y - 13}px) scale(${scale}) rotate(${rotate}deg)`,
      opacity: p > 0.9 ? String(1 - (p - 0.9) / 0.1) : '1',
      offset: p,
    })
  }

  const animation = node.animate(frames, {
    duration: 620,
    easing: 'linear',
    fill: 'forwards',
  })

  animation.onfinish = () => {
    node.remove()
    inFlight = false
    window.dispatchEvent(new CustomEvent('dujiao:cart-landed'))
  }
  animation.oncancel = () => {
    node.remove()
    inFlight = false
  }

  return true
}
