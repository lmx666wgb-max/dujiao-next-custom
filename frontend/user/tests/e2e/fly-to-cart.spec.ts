import { test, expect } from '@playwright/test'
import { expectNoPageErrors, openStorefront } from './helpers'

test.describe('Prism 飞入购物车', () => {
  test('手机端加购会触发飞入动画事件', async ({ page }) => {
    test.skip(test.info().project.name !== 'mobile', '飞入落点只在手机端悬浮底栏存在')

    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))

    await openStorefront(page, '/products', 'prism')
    await expect(page.locator('#cart-fab')).toBeVisible()

    await page.getByRole('button', { name: '快速购买' }).first().click()
    await expect(page.getByRole('dialog')).toBeVisible()

    await page.evaluate(() => {
      ;(window as unknown as { __e2eFlyStarted?: boolean }).__e2eFlyStarted = false
      window.addEventListener('dujiao:cart-fly-start', () => {
        ;(window as unknown as { __e2eFlyStarted?: boolean }).__e2eFlyStarted = true
      }, { once: true })
    })

    await page.getByRole('dialog').getByRole('button', { name: '加入购物车' }).click()
    await expect.poll(
      () => page.evaluate(() => (window as unknown as { __e2eFlyStarted?: boolean }).__e2eFlyStarted),
      { timeout: 3000 },
    ).toBe(true)

    await expectNoPageErrors(page, errors)
  })
})
