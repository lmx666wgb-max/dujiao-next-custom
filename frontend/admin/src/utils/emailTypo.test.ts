import { describe, it, expect } from 'vitest'
import { detectEmailTypo, detectEmailListTypo } from './emailTypo'

describe('admin email typo detection', () => {
  it('detects common domain typo and keeps local part', () => {
    expect(detectEmailTypo('example@qq.cpm')?.suggestion).toBe('example@qq.com')
  })

  it('ignores common, other known, malformed and corporate domains', () => {
    expect(detectEmailTypo('a@qq.com')).toBeNull()
    expect(detectEmailTypo('a@proton.me')).toBeNull()
    expect(detectEmailTypo('not-an-email')).toBeNull()
    expect(detectEmailTypo('ops@company.com')).toBeNull()
  })

  it('finds the first suspected recipient in a multi-line list', () => {
    const result = detectEmailListTypo('ops@company.com\nexample@qq.cpm\nadmin@163.com')
    expect(result?.token).toBe('example@qq.cpm')
    expect(result?.suggestion).toBe('example@qq.com')
  })
})