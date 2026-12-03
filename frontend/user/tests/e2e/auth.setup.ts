import { test as setup, expect } from '@playwright/test'
import { openStorefront } from './helpers'
import { authFile } from './auth-state'

const email = process.env.E2E_USER_EMAIL
const password = process.env.E2E_USER_PASSWORD

setup('登录一次并保存会话', async ({ page }) => {
  setup.skip(!email || !password, '需要 E2E_USER_EMAIL / E2E_USER_PASSWORD')

  await openStorefront(page, '/auth/login', 'prism')
  await page.locator('input[type="email"]').fill(email!)
  await page.locator('input[type="password"]').fill(password!)
  await page.locator('button[type="submit"]').click()
  await page.waitForURL(/\/me/, { timeout: 20_000 })
  await expect(page.locator('body')).toHaveClass(/prism-tokens/)

  await page.context().storageState({ path: authFile })
})
