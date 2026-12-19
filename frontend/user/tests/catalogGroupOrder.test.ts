import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildCategoryOrderRank,
  sortGroupsByCategoryOrder,
  type CategoryGroup,
} from '../src/utils/category.ts'

const categoryGroups: CategoryGroup[] = [
  { id: 4, name: '组合规格演示', parent_id: 0, children: [{ id: 41, name: '子分类', parent_id: 4 }] },
  { id: 2, name: '二手闲置', parent_id: 0, children: [] },
  { id: 1, name: '测试商品', parent_id: 0, children: [] },
  { id: 3, name: '活动演示专区', parent_id: 0, children: [] },
]

test('category group order: rank follows category groups and maps children to parent position', () => {
  const rank = buildCategoryOrderRank(categoryGroups)
  assert.equal(rank.get(4), 0)
  assert.equal(rank.get(41), 0)
  assert.equal(rank.get(2), 1)
  assert.equal(rank.get(1), 2)
  assert.equal(rank.get(3), 3)
  assert.equal(rank.get(99), undefined)
})

test('category group order: all-products groups follow category order instead of product sort order', () => {
  const rank = buildCategoryOrderRank(categoryGroups)
  const groups = [
    { categoryId: 2, products: ['second'] },
    { categoryId: 4, products: ['combo'] },
    { categoryId: null, products: ['uncategorized-a'] },
    { categoryId: 3, products: ['promo'] },
    { categoryId: 1, products: ['test'] },
    { categoryId: 99, products: ['unknown'] },
    { categoryId: null, products: ['uncategorized-b'] },
  ]

  const sorted = sortGroupsByCategoryOrder(groups, rank)
  assert.deepEqual(
    sorted.map((group) => group.categoryId),
    [4, 2, 1, 3, null, 99, null],
  )
  // 同组内商品顺序与未匹配分组之间的原始出现顺序保持不变
  assert.deepEqual(sorted[0].products, ['combo'])
  assert.deepEqual(sorted[4].products, ['uncategorized-a'])
  assert.deepEqual(sorted[6].products, ['uncategorized-b'])
})

test('category group order: empty rank keeps original group order', () => {
  const groups = [{ categoryId: 2 }, { categoryId: 4 }, { categoryId: null }]
  assert.deepEqual(sortGroupsByCategoryOrder(groups, new Map()), groups)
})