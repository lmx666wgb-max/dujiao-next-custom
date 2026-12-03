import { expect, test } from '@playwright/test'
import { openStorefront, type StorefrontTemplate } from './helpers'

type VisualCase = {
  name: string
  path: string
}

const visualCases: VisualCase[] = [
  { name: 'home', path: '/' },
  { name: 'products', path: '/products' },
  { name: 'product-detail', path: '/products/demo-mmsp-7d-01' },
  { name: 'cart', path: '/cart' },
  { name: 'guest-orders', path: '/guest/orders' },
  { name: 'login', path: '/auth/login' },
]

const templates: StorefrontTemplate[] = ['prism', 'classic']

for (const template of templates) {
  test.describe(`${template} 视觉基线`, () => {
    for (const item of visualCases) {
      test(`${item.name} 截图`, async ({ page }) => {
        await openStorefront(page, item.path, template)
        await page.waitForTimeout(250)
        await test.info().attach(`${template}-${item.name}-url`, {
          body: page.url(),
          contentType: 'text/plain',
        })
        await test.info().attach(`${template}-${item.name}-title`, {
          body: await page.title(),
          contentType: 'text/plain',
        })
        await test.info().attach(`${template}-${item.name}-body-class`, {
          body: (await page.locator('body').getAttribute('class')) ?? '',
          contentType: 'text/plain',
        })

        await expect(page).toHaveScreenshot(`${template}-${item.name}.png`, {
          // 手机端固定底栏在 fullPage 截图中会被拼到页面中部，用视口截图更接近真实首屏。
          fullPage: test.info().project.name !== 'mobile',
          maxDiffPixelRatio: 0.02,
          // 首页 Banner 每 5 秒自动轮播，截图时可能停在不同帧，视觉基线只比对轮播以外的布局。
          mask: template === 'prism' && item.name === 'home' ? [page.locator('.prism-bento-banner')] : [],
          maskColor: '#f3f0ff',
        })
      })
    }
  })
}
