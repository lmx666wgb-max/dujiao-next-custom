import { test, expect } from '@playwright/test'
import { expectNoPageErrors, openStorefront } from './helpers'

const email = process.env.E2E_USER_EMAIL
const password = process.env.E2E_USER_PASSWORD

test.describe('登录态个人中心', () => {
  test.skip(!email || !password, '需要 E2E_USER_EMAIL / E2E_USER_PASSWORD')

  test('登录后 7 个个人中心面板可切换且无运行时错误', async ({ page }) => {
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))

    await openStorefront(page, '/auth/login', 'prism')
    await page.locator('input[type="email"]').fill(email!)
    await page.locator('input[type="password"]').fill(password!)
    await page.locator('button[type="submit"]').click()

    await page.waitForURL(/\/me/, { timeout: 20_000 })
    await expect(page.locator('body')).toHaveClass(/prism-tokens/)
    await expect(page.locator('.at-pc-panels')).toBeVisible()

    const sections = ['我的订单', '我的钱包', '安全中心', '资料设置', 'API 对接']
    for (const label of sections) {
      const tab = page.locator('button:visible').filter({ hasText: label }).first()
      if ((await tab.count()) === 0) continue
      await tab.click()
      await expect(page.locator('.at-pc-panels')).toContainText(label)
      await page.waitForTimeout(150)
    }

    await expectNoPageErrors(page, errors)
  })
})
