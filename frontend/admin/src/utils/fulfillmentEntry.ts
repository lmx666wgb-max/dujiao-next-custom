import type { AdminOrder, AdminOrderItem } from '@/api/types'

export type FulfillmentEntryMode = 'create' | 'edit' | 'view'

export interface FulfillmentEntry {
  mode: FulfillmentEntryMode
  targetOrderId: number
  targets: AdminOrder[]
  pendingCount: number
  totalCount: number
}

const BLOCKED_STATUSES = new Set(['canceled', 'refunded', 'pending_payment'])

const isManualItem = (item: AdminOrderItem) => item.fulfillment_type === 'manual'

export const canCreateFulfillment = (order: AdminOrder | null | undefined) => {
  if (!order) return false
  if (order.fulfillment) return false
  if (order.parent_id == null && Array.isArray(order.children) && order.children.length > 0) return false
  if (Array.isArray(order.items) && order.items.length > 0 && !order.items.every(isManualItem)) return false
  return order.status === 'paid' || order.status === 'fulfilling'
}

export const canEditFulfillment = (order: AdminOrder | null | undefined) => {
  if (!order?.fulfillment) return false
  if (order.fulfillment.type === 'auto') return false
  return !BLOCKED_STATUSES.has(order.status)
}

export const canCreateChildFulfillment = (order: AdminOrder | null | undefined) => {
  if (!canCreateFulfillment(order)) return false
  if (!order?.items?.length) return false
  return order.items.every(isManualItem)
}

export const getFulfillmentTargets = (parent: AdminOrder | null | undefined): AdminOrder[] => {
  if (!parent) return []
  const children = parent.children || []
  if (!children.length) return [parent]
  return children.filter((child) => {
    if (BLOCKED_STATUSES.has(child.status)) return false
    return canCreateFulfillment(child) || canEditFulfillment(child) || Boolean(child.fulfillment)
  })
}

export const resolveFulfillmentEntry = (
  order: AdminOrder | null | undefined,
  preferredOrderId?: number | null
): FulfillmentEntry | null => {
  if (!order || BLOCKED_STATUSES.has(order.status)) return null

  const targets = getFulfillmentTargets(order)
  if (!targets.length) return null

  const pendingTargets = targets.filter((target) => canCreateFulfillment(target))
  const editableTargets = targets.filter((target) => canEditFulfillment(target))
  const existingTargets = targets.filter((target) => Boolean(target.fulfillment))
  const latestExistingTarget = [...existingTargets].sort((a, b) => {
    const aTime = Date.parse(a.updated_at || '') || 0
    const bTime = Date.parse(b.updated_at || '') || 0
    return bTime - aTime
  })[0]

  const target =
    targets.find((item) => item.id === preferredOrderId) ||
    pendingTargets[0] ||
    latestExistingTarget ||
    editableTargets[0] ||
    targets[0]

  if (!target) return null

  let mode: FulfillmentEntryMode
  if (target.fulfillment) {
    mode = canEditFulfillment(target) ? 'edit' : 'view'
  } else if (canCreateFulfillment(target)) {
    mode = 'create'
  } else {
    return null
  }

  return {
    mode,
    targetOrderId: target.id,
    targets,
    pendingCount: pendingTargets.length,
    totalCount: targets.length,
  }
}
