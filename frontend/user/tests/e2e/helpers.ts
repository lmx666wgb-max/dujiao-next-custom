import { expect, type Page } from '@playwright/test'

export type StorefrontTemplate = 'prism' | 'classic' | 'vault' | 'atelier'

const themeKey = 'dujiao_theme'
const templateKey = 'dj-storefront-template'

async function dismissAnnouncement(page: Page) {
  const dialog = page.locator('[role="dialog"]').last()
  await dialog.waitFor({ state: 'visible', timeout: 2_000 }).catch(() => undefined)

  if (await dialog.isVisible().catch(() => false)) {
    const close = dialog.getByRole('button', { name: /关闭|Close|關閉/i }).last()
    if (await close.isVisible().catch(() => false)) {
      await close.click({ timeout: 2_000 }).catch(() => undefined)
    } else {
      await page.keyboard.press('Escape').catch(() => undefined)
    }

    if (!(await dialog.isHidden().catch(() => true))) {
      const dismiss = dialog
        .getByRole('button', { name: /今日不再提示|不再提示|Dismiss/i })
        .first()
      if (await dismiss.isVisible().catch(() => false)) {
        await dismiss.click({ timeout: 2_000 }).catch(() => undefined)
      }
    }
    await dialog.waitFor({ state: 'hidden', timeout: 3_000 }).catch(() => undefined)
  }

  await page.evaluate(() => {
    document.body.style.overflow = ''
    document.documentElement.style.overflow = ''
    window.scrollTo(0, 0)
  })
}

/**
 * 打开前台页面并固定主题/模板，避免本地 localStorage 影响截图。
 * 只读 smoke/visual 可指向 8080；涉及写入订单的用例必须指向 8081 测试环境。
 */
export async function openStorefront(
  page: Page,
  path: string,
  template: StorefrontTemplate = 'prism',
) {
  await page.addInitScript(
    ({ themeKey, templateKey, template }) => {
      localStorage.setItem(themeKey, 'light')
      localStorage.setItem(templateKey, template)
    },
    { themeKey, templateKey, template },
  )

  await page.goto(path, { waitUntil: 'domcontentloaded' })
  await expect(page.locator('#app').first()).toBeVisible()
  await dismissAnnouncement(page)
  await page.waitForTimeout(700)
  await page.waitForLoadState('networkidle').catch(() => undefined)

  // 只用于截图/布局 smoke：冻结过渡，避免基线因动画帧不同而抖动。
  await page.addStyleTag({
    content: `
      *, *::before, *::after {
        animation-duration: 0.001ms !important;
        animation-delay: 0ms !important;
        transition-duration: 0.001ms !important;
        transition-delay: 0ms !important;
        caret-color: transparent !important;
      }
    `,
  })
  await page.waitForTimeout(150)
}

export async function expectNoPageErrors(page: Page, errors: string[]) {
  expect(errors, `页面运行错误：\n${errors.join('\n')}`).toEqual([])
}
