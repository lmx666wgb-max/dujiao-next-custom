import { test, expect } from '@playwright/test'
import { expectNoPageErrors, openStorefront } from './helpers'
import { authFile } from './auth-state'

const email = process.env.E2E_USER_EMAIL
const password = process.env.E2E_USER_PASSWORD

test.use({ storageState: authFile })

test.describe('登录态到货提醒', () => {
  test.skip(!email || !password, '需要 E2E_USER_EMAIL / E2E_USER_PASSWORD')

  test('Prism 售罄商品可开启并关闭到货提醒', async ({ page }) => {
    const errors: string[] = []
    page.on('pageerror', (error) => errors.push(error.message))

    await openStorefront(page, '/products/demo-mmsp-7d-03', 'prism')
    await expect(page.locator('body')).toHaveClass(/prism-tokens/)
    await expect(page.getByText('暂时售罄', { exact: true }).first()).toBeVisible()

    // 测试账号可能残留上一次订阅状态；先归零，保证断言从「未订阅」开始。
    const disableBefore = page.getByRole('button', { name: '关闭到货提醒' })
    if (await disableBefore.count()) {
      await disableBefore.click()
      await expect(page.getByRole('alert').filter({ hasText: '已关闭到货提醒' }).last()).toBeVisible()
    }

    const enable = page.getByRole('button', { name: '开启到货提醒' })
    await expect(enable).toBeVisible()
    await enable.click()
    await expect(page.getByRole('alert').filter({ hasText: '已开启到货提醒' }).last()).toBeVisible()

    const disable = page.getByRole('button', { name: '关闭到货提醒' })
    await expect(disable).toBeVisible()
    await disable.click()
    await expect(page.getByRole('alert').filter({ hasText: '已关闭到货提醒' }).last()).toBeVisible()

    await expectNoPageErrors(page, errors)
  })
})
