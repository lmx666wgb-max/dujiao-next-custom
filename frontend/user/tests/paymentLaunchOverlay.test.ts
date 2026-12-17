import test from 'node:test'
import assert from 'node:assert/strict'
import { usePaymentLaunchOverlay } from '../src/composables/usePaymentLaunchOverlay.ts'

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

test('launch overlay switches from waiting to timeout after the deadline', async () => {
  let timeoutCount = 0
  const overlay = usePaymentLaunchOverlay({
    timeoutMs: 15,
    onTimeout: () => {
      timeoutCount += 1
    },
  })

  assert.equal(overlay.phase.value, 'idle')
  overlay.start()
  assert.equal(overlay.phase.value, 'waiting')
  await wait(35)
  assert.equal(overlay.phase.value, 'timeout')
  assert.equal(timeoutCount, 1)
})

test('ending the launch overlay cancels the pending timeout', async () => {
  let timeoutCount = 0
  const overlay = usePaymentLaunchOverlay({
    timeoutMs: 20,
    onTimeout: () => {
      timeoutCount += 1
    },
  })

  overlay.start()
  overlay.end()
  assert.equal(overlay.phase.value, 'idle')
  await wait(35)
  assert.equal(overlay.phase.value, 'idle')
  assert.equal(timeoutCount, 0)
})

test('restarting the launch overlay replaces the old timeout session', async () => {
  let timeoutCount = 0
  const overlay = usePaymentLaunchOverlay({
    timeoutMs: 25,
    onTimeout: () => {
      timeoutCount += 1
    },
  })

  overlay.start()
  await wait(8)
  overlay.start()
  await wait(22)
  assert.equal(overlay.phase.value, 'waiting')
  await wait(15)
  assert.equal(overlay.phase.value, 'timeout')
  assert.equal(timeoutCount, 1)
})

test('retry state is only available in timeout state and reports success or failure', () => {
  const overlay = usePaymentLaunchOverlay({ timeoutMs: 6000 })

  assert.equal(overlay.beginRetry(), false)
  overlay.start()
  assert.equal(overlay.beginRetry(), false)
  overlay.end()
  return new Promise<void>((resolve) => {
    const quick = usePaymentLaunchOverlay({
      timeoutMs: 5,
      onTimeout: () => {
        assert.equal(quick.phase.value, 'timeout')
        assert.equal(quick.beginRetry(), true)
        assert.equal(quick.retrying.value, true)
        assert.equal(quick.beginRetry(), false)
        quick.finishRetry(false)
        assert.equal(quick.retrying.value, false)
        assert.equal(quick.retryFailed.value, true)
        assert.equal(quick.beginRetry(), true)
        assert.equal(quick.retryFailed.value, false)
        quick.finishRetry(true)
        assert.equal(quick.retrying.value, false)
        assert.equal(quick.retryFailed.value, false)
        quick.end()
        assert.equal(quick.phase.value, 'idle')
        resolve()
      },
    })
    quick.start()
  })
})