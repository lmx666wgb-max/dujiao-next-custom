import { describe, expect, it } from 'vitest'
import type { AdminOrder, AdminOrderItem } from '@/api/types'
import {
  canCreateChildFulfillment,
  canCreateFulfillment,
  canEditFulfillment,
  resolveFulfillmentEntry,
} from './fulfillmentEntry'

const manualItem = { fulfillment_type: 'manual' } as AdminOrderItem
const autoItem = { fulfillment_type: 'auto' } as AdminOrderItem

const order = (patch: Partial<AdminOrder> = {}): AdminOrder =>
  ({
    id: 1,
    order_no: 'DJ0001',
    status: 'paid',
    items: [manualItem],
    updated_at: '2026-12-05T10:00:00+08:00',
    ...patch,
  }) as AdminOrder

const manualFulfillment = {
  id: 10,
  order_id: 1,
  type: 'manual',
  status: 'delivered',
  content: 'DELIVERED',
  payload: 'DELIVERED',
  current_version: 1,
  created_at: '2026-12-05T10:00:00+08:00',
  updated_at: '2026-12-05T10:00:00+08:00',
}

describe('fulfillmentEntry', () => {
  it('routes a paid single order to create itself', () => {
    const entry = resolveFulfillmentEntry(order())
    expect(entry).toMatchObject({ mode: 'create', targetOrderId: 1, pendingCount: 1, totalCount: 1 })
  })

  it('routes a manual delivered single order to edit itself', () => {
    const entry = resolveFulfillmentEntry(order({ status: 'delivered', fulfillment: manualFulfillment }))
    expect(entry).toMatchObject({ mode: 'edit', targetOrderId: 1 })
  })

  it('routes an auto delivered single order to read-only view', () => {
    const entry = resolveFulfillmentEntry(
      order({ status: 'delivered', fulfillment: { ...manualFulfillment, type: 'auto' } })
    )
    expect(entry).toMatchObject({ mode: 'view', targetOrderId: 1 })
  })

  it('skips the parent and routes a single delivered child to edit', () => {
    const child = order({
      id: 36,
      order_no: 'DJ0001-01',
      parent_id: 1,
      status: 'delivered',
      fulfillment: { ...manualFulfillment, order_id: 36, current_version: 2 },
    })
    const entry = resolveFulfillmentEntry(
      order({ id: 35, order_no: 'DJ0001', status: 'delivered', children: [child], fulfillment: manualFulfillment })
    )
    expect(entry).toMatchObject({ mode: 'edit', targetOrderId: 36, targets: [child], totalCount: 1 })
  })

  it('prefers the only pending child when another child is delivered', () => {
    const delivered = order({
      id: 45,
      order_no: 'DJ0002-01',
      parent_id: 2,
      status: 'delivered',
      fulfillment: { ...manualFulfillment, order_id: 45 },
    })
    const pending = order({ id: 46, order_no: 'DJ0002-02', parent_id: 2, status: 'fulfilling' })
    const entry = resolveFulfillmentEntry(
      order({ id: 2, order_no: 'DJ0002', status: 'partially_delivered', children: [delivered, pending] })
    )
    expect(entry).toMatchObject({
      mode: 'create',
      targetOrderId: 46,
      pendingCount: 1,
      totalCount: 2,
      targets: [delivered, pending],
    })
  })

  it('routes multiple pending children to the first one and keeps all targets', () => {
    const first = order({ id: 51, order_no: 'DJ0003-01', parent_id: 3, status: 'paid' })
    const second = order({ id: 52, order_no: 'DJ0003-02', parent_id: 3, status: 'fulfilling' })
    const entry = resolveFulfillmentEntry(
      order({ id: 3, order_no: 'DJ0003', status: 'partially_delivered', children: [first, second] })
    )
    expect(entry).toMatchObject({ mode: 'create', targetOrderId: 51, pendingCount: 2, totalCount: 2 })
  })

  it('picks the most recently updated delivered child when all are delivered', () => {
    const older = order({
      id: 61,
      order_no: 'DJ0004-01',
      parent_id: 4,
      status: 'delivered',
      updated_at: '2026-12-01T10:00:00+08:00',
      fulfillment: { ...manualFulfillment, order_id: 61 },
    })
    const newer = order({
      id: 62,
      order_no: 'DJ0004-02',
      parent_id: 4,
      status: 'delivered',
      updated_at: '2026-12-04T10:00:00+08:00',
      fulfillment: { ...manualFulfillment, order_id: 62 },
    })
    const entry = resolveFulfillmentEntry(
      order({ id: 4, order_no: 'DJ0004', status: 'delivered', children: [older, newer] })
    )
    expect(entry).toMatchObject({ mode: 'edit', targetOrderId: 62, pendingCount: 0, totalCount: 2 })
  })

  it('ignores canceled or refunded children', () => {
    const canceled = order({ id: 71, order_no: 'DJ0005-01', parent_id: 5, status: 'canceled' })
    const refunded = order({ id: 72, order_no: 'DJ0005-02', parent_id: 5, status: 'refunded' })
    const entry = resolveFulfillmentEntry(
      order({ id: 5, order_no: 'DJ0005', status: 'canceled', children: [canceled, refunded] })
    )
    expect(entry).toBeNull()
  })

  it('honors preferredOrderId when it matches a candidate', () => {
    const older = order({
      id: 81,
      order_no: 'DJ0006-01',
      parent_id: 6,
      status: 'delivered',
      updated_at: '2026-12-04T10:00:00+08:00',
      fulfillment: { ...manualFulfillment, order_id: 81 },
    })
    const newer = order({
      id: 82,
      order_no: 'DJ0006-02',
      parent_id: 6,
      status: 'delivered',
      updated_at: '2026-12-05T10:00:00+08:00',
      fulfillment: { ...manualFulfillment, order_id: 82 },
    })
    const entry = resolveFulfillmentEntry(
      order({ id: 6, order_no: 'DJ0006', status: 'delivered', children: [older, newer] }),
      81
    )
    expect(entry).toMatchObject({ targetOrderId: 81 })
  })

  it('falls back to the default target when preferredOrderId is missing', () => {
    const first = order({ id: 91, order_no: 'DJ0007-01', parent_id: 7, status: 'paid' })
    const entry = resolveFulfillmentEntry(
      order({ id: 7, order_no: 'DJ0007', status: 'partially_delivered', children: [first] }),
      999
    )
    expect(entry).toMatchObject({ targetOrderId: 91 })
  })

  it('does not allow a parent with children to create its own fulfillment', () => {
    const child = order({ id: 101, order_no: 'DJ0008-01', parent_id: 8 })
    expect(canCreateFulfillment(order({ id: 8, children: [child] }))).toBe(false)
    expect(canCreateChildFulfillment(order({ id: 8, children: [child] }))).toBe(false)
  })

  it('does not allow auto items to be manually fulfilled', () => {
    expect(canCreateFulfillment(order({ items: [autoItem] }))).toBe(false)
  })

  it('does not allow auto fulfillment to be edited', () => {
    expect(
      canEditFulfillment(order({ status: 'delivered', fulfillment: { ...manualFulfillment, type: 'auto' } }))
    ).toBe(false)
  })
})
