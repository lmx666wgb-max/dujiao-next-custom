import test from 'node:test'
import assert from 'node:assert/strict'
import {
  comboSelectionLabel,
  isComboValueSelectable,
  resolveComboDimensionsForSkus,
  resolveSelectionForComboValue,
  selectionFromComboSku,
} from '../src/utils/skuCombo.ts'

const dimensions = {
  dimensions: [
    {
      key: 'd_color',
      label: { 'zh-CN': '颜色', 'en-US': 'Color' },
      values: [
        { key: 'v_black', label: { 'zh-CN': '黑色', 'en-US': 'Black' } },
        { key: 'v_white', label: { 'zh-CN': '白色', 'en-US': 'White' } },
        { key: 'v_unused', label: { 'zh-CN': '灰色', 'en-US': 'Gray' } },
      ],
    },
    {
      key: 'd_version',
      label: { 'zh-CN': '版本', 'en-US': 'Version' },
      values: [
        { key: 'v_std', label: { 'zh-CN': '标准版', 'en-US': 'Standard' } },
        { key: 'v_long', label: { 'zh-CN': '长续航版', 'en-US': 'Long Battery' } },
      ],
    },
  ],
}

const skus = [
  { id: 1, is_active: true, spec_key_values: { d_color: 'v_black', d_version: 'v_std' }, stock: 10 },
  { id: 2, is_active: true, spec_key_values: { d_color: 'v_white', d_version: 'v_long' }, stock: 5 },
  { id: 3, is_active: true, spec_key_values: { d_color: 'v_black', d_version: 'v_long' }, stock: 0 },
]

const purchasable = (sku: any) => Number(sku?.stock || 0) > 0

test('combo sku: only values present in active SKUs are rendered', () => {
  const dims = resolveComboDimensionsForSkus(dimensions, skus)
  assert.deepEqual(dims.map((dim) => dim.key), ['d_color', 'd_version'])
  assert.deepEqual(dims[0]?.values.map((value) => value.key), ['v_black', 'v_white'])
  assert.deepEqual(dims[1]?.values.map((value) => value.key), ['v_std', 'v_long'])
})

test('combo sku: option availability follows sellable SKUs', () => {
  assert.equal(isComboValueSelectable(skus, 'd_color', 'v_black', purchasable), true)
  assert.equal(isComboValueSelectable(skus, 'd_color', 'v_unused', purchasable), false)
  assert.equal(isComboValueSelectable(skus, 'd_version', 'v_std', purchasable), true)
  assert.equal(isComboValueSelectable(skus, 'd_version', 'v_long', purchasable), true)
})

test('combo sku: clicking a value auto-adjusts other dimensions instead of dead-ending', () => {
  const dims = resolveComboDimensionsForSkus(dimensions, skus)
  const current = selectionFromComboSku(skus[0], dims)
  assert.deepEqual(current, { d_color: 'v_black', d_version: 'v_std' })

  // 黑色 / 长续航缺货：点击长续航应自动切到唯一可售的白色 / 长续航
  const pickedLong = resolveSelectionForComboValue(dims, skus, current, 'd_version', 'v_long', purchasable)
  assert.equal(pickedLong?.sku.id, 2)
  assert.deepEqual(pickedLong?.selection, { d_color: 'v_white', d_version: 'v_long' })

  // 当前已选标准版时点击白色：白色 / 标准版不存在，应自动落到白色 / 长续航
  const pickedWhite = resolveSelectionForComboValue(dims, skus, current, 'd_color', 'v_white', purchasable)
  assert.equal(pickedWhite?.sku.id, 2)
  assert.deepEqual(pickedWhite?.selection, { d_color: 'v_white', d_version: 'v_long' })
})

test('combo sku: selecting an unavailable value returns null', () => {
  const dims = resolveComboDimensionsForSkus(dimensions, skus)
  assert.equal(
    resolveSelectionForComboValue(dims, skus, {}, 'd_color', 'v_unused', purchasable),
    null,
  )
})

test('combo sku: selection label follows locale with fallback', () => {
  const dims = resolveComboDimensionsForSkus(dimensions, skus)
  assert.equal(comboSelectionLabel(dims, { d_color: 'v_white', d_version: 'v_long' }, 'zh-CN'), '白色 / 长续航版')
  assert.equal(comboSelectionLabel(dims, { d_color: 'v_white', d_version: 'v_long' }, 'en-US'), 'White / Long Battery')
})