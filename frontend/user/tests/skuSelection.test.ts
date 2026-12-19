import test from 'node:test'
import assert from 'node:assert/strict'
import {
  SKU_DESKTOP_COLLAPSE_THRESHOLD,
  SKU_DESKTOP_VISIBLE_LIMIT,
  SKU_MOBILE_COLLAPSE_THRESHOLD,
  SKU_MOBILE_VISIBLE_LIMIT,
  getSkuCollapseThreshold,
  getSkuGridClass,
  getSkuVisibleLimit,
  hasSkuOverflow,
  selectVisibleSkuRows,
} from '../src/utils/skuSelection.ts'

const rows = (count: number) => Array.from({ length: count }, (_, index) => ({ id: index + 1 }))

test('sku selection: thresholds differ between desktop and mobile', () => {
  assert.equal(getSkuCollapseThreshold(true), SKU_DESKTOP_COLLAPSE_THRESHOLD)
  assert.equal(getSkuCollapseThreshold(false), SKU_MOBILE_COLLAPSE_THRESHOLD)
  assert.equal(getSkuVisibleLimit(true), SKU_DESKTOP_VISIBLE_LIMIT)
  assert.equal(getSkuVisibleLimit(false), SKU_MOBILE_VISIBLE_LIMIT)

  assert.equal(hasSkuOverflow(8, true), false)
  assert.equal(hasSkuOverflow(9, true), true)
  assert.equal(hasSkuOverflow(6, false), false)
  assert.equal(hasSkuOverflow(7, false), true)
})

test('sku selection: mobile shows 5 or 6 variants without collapse and collapses above 6 to 4', () => {
  assert.deepEqual(selectVisibleSkuRows(rows(5), 1, { isDesktop: false, expanded: false }).map((row) => row.id), [1, 2, 3, 4, 5])
  assert.deepEqual(selectVisibleSkuRows(rows(6), 1, { isDesktop: false, expanded: false }).map((row) => row.id), [1, 2, 3, 4, 5, 6])
  assert.deepEqual(selectVisibleSkuRows(rows(10), 1, { isDesktop: false, expanded: false }).map((row) => row.id), [1, 2, 3, 4])
  assert.equal(selectVisibleSkuRows(rows(10), 1, { isDesktop: false, expanded: true }).length, 10)
})

test('sku selection: selected variant outside first page is pinned first when collapsed', () => {
  assert.deepEqual(selectVisibleSkuRows(rows(10), 7, { isDesktop: false, expanded: false }).map((row) => row.id), [7, 1, 2, 3])
  assert.deepEqual(selectVisibleSkuRows(rows(10), 10, { isDesktop: true, expanded: false }).map((row) => row.id), [10, 1, 2, 3, 4, 5, 6, 7])
  // 已在可见范围内时保持原始顺序
  assert.deepEqual(selectVisibleSkuRows(rows(10), 2, { isDesktop: false, expanded: false }).map((row) => row.id), [1, 2, 3, 4])
  assert.deepEqual(selectVisibleSkuRows(rows(10), 9, { isDesktop: true, expanded: true }).map((row) => row.id), rows(10).map((row) => row.id))
})

test('sku selection: grid classes keep desktop column strategy', () => {
  assert.equal(getSkuGridClass(1), '')
  assert.equal(getSkuGridClass(2), 'sm:grid-cols-2')
  assert.equal(getSkuGridClass(3), 'sm:grid-cols-3')
  assert.equal(getSkuGridClass(4), 'sm:grid-cols-2 lg:grid-cols-4')
  assert.equal(getSkuGridClass(10), 'sm:grid-cols-2 lg:grid-cols-4')
})