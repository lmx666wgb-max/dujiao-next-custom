import { test, expect } from '@playwright/test'
import { expectNoPageErrors, openStorefront, type StorefrontTemplate } from './helpers'

type RouteCase = {
  name: string
  path: string
}

const routes: RouteCase[] = [
  { name: 'home', path: '/' },
  { name: 'products', path: '/products' },
  { name: 'product-detail', path: '/products/demo-mmsp-7d-01' },
  { name: 'cart', path: '/cart' },
  { name: 'guest-orders', path: '/guest/orders' },
  { name: 'blog', path: '/blog' },
  { name: 'notice', path: '/notice' },
  { name: 'about', path: '/about' },
  { name: 'terms', path: '/terms' },
  { name: 'privacy', path: '/privacy' },
  { name: 'login', path: '/auth/login' },
  { name: 'register', path: '/auth/register' },
  { name: 'not-found', path: '/this-route-does-not-exist' },
]

const templates: StorefrontTemplate[] = ['prism', 'classic']

for (const template of templates) {
  test.describe(`${template} 前台路由 smoke`, () => {
    for (const route of routes) {
      test(`${route.name} 可打开且无运行时错误`, async ({ page }) => {
        const errors: string[] = []
        page.on('pageerror', (error) => errors.push(error.message))

        await openStorefront(page, route.path, template)

        await expect(page.locator('#app').first()).not.toBeEmpty()
        await expectNoPageErrors(page, errors)

        if (template === 'prism') {
          await expect(page.locator('body')).toHaveClass(/prism-tokens/)
        } else {
          await expect(page.locator('body')).not.toHaveClass(/prism-tokens/)
        }
      })
    }
  })
}
