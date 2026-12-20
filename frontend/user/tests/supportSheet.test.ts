import test from 'node:test'
import assert from 'node:assert/strict'
import {
  SUPPORT_SHEET_EDGE,
  SUPPORT_SHEET_KEYBOARD_TOP,
  SUPPORT_SHEET_TOP,
  resolveSupportSheetLayout,
} from '../src/features/support/supportSheet.ts'

test('support sheet layout: closed keyboard keeps top 84px and 8px edge', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 844,
    visualHeight: 844,
    visualOffsetTop: 0,
    baselineHeight: 844,
    editing: false,
  })
  assert.deepEqual(layout, {
    keyboardOpen: false,
    keyboardInset: 0,
    top: SUPPORT_SHEET_TOP,
    bottom: SUPPORT_SHEET_EDGE,
  })
})

test('support sheet layout: visual viewport keyboard keeps 8px gap above keyboard', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 844,
    visualHeight: 594,
    visualOffsetTop: 0,
    baselineHeight: 844,
    editing: true,
  })
  assert.deepEqual(layout, {
    keyboardOpen: true,
    keyboardInset: 250,
    top: SUPPORT_SHEET_KEYBOARD_TOP,
    bottom: 258,
  })
})

test('support sheet layout: layout viewport keyboard only adds 8px bottom edge', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 594,
    visualHeight: 594,
    visualOffsetTop: 0,
    baselineHeight: 844,
    editing: true,
  })
  assert.deepEqual(layout, {
    keyboardOpen: true,
    keyboardInset: 250,
    top: SUPPORT_SHEET_KEYBOARD_TOP,
    bottom: SUPPORT_SHEET_EDGE,
  })
})

test('support sheet layout: blur closes keyboard state before viewport restores', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 844,
    visualHeight: 594,
    visualOffsetTop: 0,
    baselineHeight: 844,
    editing: false,
  })
  assert.deepEqual(layout, {
    keyboardOpen: false,
    keyboardInset: 0,
    top: SUPPORT_SHEET_TOP,
    bottom: 258,
  })
})

test('support sheet layout: small visual viewport changes do not trigger keyboard state', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 844,
    visualHeight: 800,
    visualOffsetTop: 0,
    baselineHeight: 844,
    editing: true,
  })
  assert.equal(layout.keyboardOpen, false)
  assert.equal(layout.top, SUPPORT_SHEET_TOP)
  assert.equal(layout.bottom, SUPPORT_SHEET_EDGE + 44)
})

test('support sheet layout: fallback when visualViewport is unavailable', () => {
  const layout = resolveSupportSheetLayout({
    layoutHeight: 844,
    visualHeight: 0,
    visualOffsetTop: 0,
    baselineHeight: 0,
    editing: false,
  })
  assert.equal(layout.keyboardOpen, false)
  assert.equal(layout.top, SUPPORT_SHEET_TOP)
  assert.equal(layout.bottom, SUPPORT_SHEET_EDGE)
})