import test from 'node:test'
import assert from 'node:assert/strict'
import { htmlToPlainText, isHtmlMessage, messageText } from '../src/features/support/support.utils.ts'

function message(overrides: Record<string, unknown>) {
  return {
    uuid: 'm1',
    conversation_uuid: 'c1',
    created_at: '2026-12-19T00:00:00Z',
    ...overrides,
  } as any
}

test('support message text: html reply prefers text_content', () => {
  const msg = message({ content_type: 'html', content: '<p>您好</p>', text_content: '您好' })
  assert.equal(isHtmlMessage(msg), true)
  assert.equal(messageText(msg), '您好')
})

test('support message text: html reply falls back to readable plain text', () => {
  assert.equal(htmlToPlainText('<p>第一行</p><p>第二行</p>'), '第一行\n第二行')
  assert.equal(htmlToPlainText('<p>A &amp; B</p><p>C &#x4e2d;</p>'), 'A & B\nC 中')
  const msg = message({ content_type: 'html', content: '<p>您好</p>', text_content: '' })
  assert.equal(messageText(msg), '您好')
})

test('support message text: empty html attachment has no bubble text', () => {
  const msg = message({ content_type: 'html', content: '<p></p>', text_content: '' })
  assert.equal(messageText(msg), '')
  assert.equal(htmlToPlainText('<p><br></p>'), '')
})

test('support message text: plain text keeps literal angle brackets', () => {
  const msg = message({ content_type: 'text', content: '<p>客户原文</p>' })
  assert.equal(isHtmlMessage(msg), false)
  assert.equal(messageText(msg), '<p>客户原文</p>')
})

test('support message text: plain text falls back to text_content when content empty', () => {
  const msg = message({ content_type: 'text', content: '', text_content: '备用文本' })
  assert.equal(messageText(msg), '备用文本')
})