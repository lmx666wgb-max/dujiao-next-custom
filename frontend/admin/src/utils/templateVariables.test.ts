import { describe, expect, it } from 'vitest'
import { extractTemplateKeys, insertTemplateToken, unknownTemplateKeys } from './templateVariables'

describe('templateVariables', () => {
  it('extracts unique keys in first-seen order and tolerates spaces', () => {
    expect(extractTemplateKeys('{{a}} {{ b }} {{a}} {{c}}')).toEqual(['a', 'b', 'c'])
  })

  it('returns unknown keys against available system/custom keys', () => {
    expect(unknownTemplateKeys('{{a}} {{b}} {{c}}', ['a', 'c'])).toEqual(['b'])
  })

  it('inserts at the cursor and replaces a selection', () => {
    expect(insertTemplateToken('订单：', '{{order_no}}', 3, 3)).toEqual({
      value: '订单：{{order_no}}',
      cursor: 15,
    })
    expect(insertTemplateToken('abcdef', '{{x}}', 2, 5)).toEqual({
      value: 'ab{{x}}f',
      cursor: 7,
    })
  })

  it('appends when cursor position is null', () => {
    const result = insertTemplateToken('abc', '{{x}}', null, null)
    expect(result.value).toBe('abc{{x}}')
    expect(result.cursor).toBe(8)
  })
})
