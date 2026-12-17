import test from 'node:test'
import assert from 'node:assert/strict'
import {
  detectEmailTypo,
  isIgnoredTypo,
  normalizeEmail,
} from '../src/utils/emailTypo.ts'

test('detects common qq.com typo and preserves the local part', () => {
  const result = detectEmailTypo(' 1517615378@QQ.CPM ')
  assert.equal(result?.email, '1517615378@qq.cpm')
  assert.equal(result?.domain, 'qq.cpm')
  assert.equal(result?.suggestion, '1517615378@qq.com')
})

test('supports adjacent transposition and other common domains', () => {
  assert.equal(detectEmailTypo('user@gmial.com')?.suggestion, 'user@gmail.com')
  assert.equal(detectEmailTypo('user@163.con')?.suggestion, 'user@163.com')
  assert.equal(detectEmailTypo('user@outlook.cpm')?.suggestion, 'user@outlook.com')
  assert.equal(detectEmailTypo('user@icloud.con')?.suggestion, 'user@icloud.com')
})

test('does not warn for common, other known, or normal corporate domains', () => {
  assert.equal(detectEmailTypo('user@qq.com'), null)
  assert.equal(detectEmailTypo('user@163.com'), null)
  assert.equal(detectEmailTypo('user@mail.com'), null)
  assert.equal(detectEmailTypo('user@company.com'), null)
  assert.equal(detectEmailTypo('name@sub.example.org'), null)
})

test('returns null for malformed emails so format errors are not doubled', () => {
  assert.equal(detectEmailTypo(''), null)
  assert.equal(detectEmailTypo('qq.cpm'), null)
  assert.equal(detectEmailTypo('user@@qq.cpm'), null)
  assert.equal(detectEmailTypo('@qq.cpm'), null)
  assert.equal(detectEmailTypo('user@qq'), null)
  assert.equal(detectEmailTypo('user name@qq.cpm'), null)
})

test('normalizes and compares ignored emails', () => {
  assert.equal(normalizeEmail(' User@QQ.CPM '), 'user@qq.cpm')
  assert.equal(isIgnoredTypo('User@QQ.CPM', 'user@qq.cpm'), true)
  assert.equal(isIgnoredTypo('other@qq.cpm', 'user@qq.cpm'), false)
})