import { expect, test } from '@playwright/test'
import { openStorefront } from './helpers'

const localeCases = [
  { locale: 'zh-CN', viewTable: '规格横表' },
  { locale: 'zh-TW', viewTable: '規格橫表' },
  { locale: 'en-US', viewTable: 'Table' },
]

for (const item of localeCases) {
  test(`Prism 覆盖文案随 ${item.locale} 语言包加载`, async ({ page }) => {
    await page.addInitScript((locale) => {
      localStorage.setItem('locale', locale)
    }, item.locale)

    await openStorefront(page, '/products', 'prism')
    await expect(page.getByRole('button', { name: item.viewTable }).first()).toBeVisible()
  })
}

test('Prism 商品中心副标题跟随语言', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('locale', 'en-US')
  })

  await openStorefront(page, '/products', 'prism')
  await expect(page.getByText(/\d+ digital products · instant delivery/).first()).toBeVisible()
})

test('Prism 专属空态文案不会回退成作者全局文案', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('locale', 'en-US')
  })

  await openStorefront(page, '/cart', 'prism')
  await expect(page.getByText('Your cart is empty', { exact: false }).first()).toBeVisible()
})

test('Prism 样式只在 Prism 路由加载，切回 classic 不残留', async ({ page }) => {
  await openStorefront(page, '/products', 'prism')
  await expect(page.locator('body')).toHaveClass(/prism-tokens/)
  await expect(page.locator('.stock-chip').first()).toHaveCSS('border-radius', '4px')

  const prismStyles = await page
    .locator('link[rel="stylesheet"]')
    .evaluateAll((links) => links.map((link) => (link as HTMLLinkElement).href))
  expect(prismStyles.some((href) => /Prism(Layout|Catalog)/.test(href))).toBe(true)

  await openStorefront(page, '/', 'classic')
  await expect(page.locator('body')).not.toHaveClass(/prism-tokens/)

  const classicStyles = await page
    .locator('link[rel="stylesheet"]')
    .evaluateAll((links) => links.map((link) => (link as HTMLLinkElement).href))
  expect(classicStyles.some((href) => /Prism(Layout|Catalog)/.test(href))).toBe(false)
})
