import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { mergeLocaleMessages } from '../src/i18n/mergeLocale.ts'

const sourceRoot = join(process.cwd(), 'src')
const locales = ['zh-CN', 'zh-TW', 'en-US']

function readJson(path: string): Record<string, any> {
  return JSON.parse(readFileSync(path, 'utf8'))
}

function readSource(path: string): string {
  return readFileSync(join(sourceRoot, path), 'utf8')
}

function getValue(source: Record<string, any>, key: string): any {
  return key.split('.').reduce((value, part) => value?.[part], source)
}

function flattenKeys(source: Record<string, any>, prefix = '', output: string[] = []): string[] {
  for (const [key, value] of Object.entries(source)) {
    const path = prefix ? `${prefix}.${key}` : key
    if (value && typeof value === 'object' && !Array.isArray(value)) {
      flattenKeys(value as Record<string, any>, path, output)
    } else {
      output.push(path)
    }
  }
  return output
}

const globalLocales = Object.fromEntries(
  locales.map((locale) => [locale, readJson(join(sourceRoot, 'i18n/locales', `${locale}.json`))]),
)
const prismLocales = Object.fromEntries(
  locales.map((locale) => [
    locale,
    readJson(join(sourceRoot, 'templates/prism/i18n', `${locale}.json`)),
  ]),
)

test('prism locale owns moved copy while global locale keeps author baseline', () => {
  for (const locale of locales) {
    const global = globalLocales[locale]
    const prism = prismLocales[locale]

    assert.equal(global.prism, undefined, `${locale}: global locale must not ship prism namespace`)
    assert.ok(prism.prism, `${locale}: prism locale must own prism namespace`)

    for (const moved of [
      'emptyState.cartHint',
      'arrivalReminder.enabled',
      'guestOrderDetail.authHintEmailOnly',
      'productDetail.restockTitle',
    ]) {
      assert.equal(getValue(global, moved), undefined, `${locale}: ${moved} must leave global locale`)
      assert.ok(getValue(prism, moved), `${locale}: ${moved} must exist in prism locale`)
    }

    for (const shared of [
      'about.fallbackSubtitle',
      'checkout.noPaymentChannelsHint',
      'checkout.phoneLabel',
      'checkout.phonePlaceholder',
      'checkout.errors.missingGuestEmail',
    ]) {
      assert.ok(getValue(global, shared), `${locale}: shared key ${shared} must stay global`)
    }

    for (const authorOnly of [
      'vault.footer.tagline',
      'personalCenter.wallet.transactionsLabel',
      'personalCenter.wallet.currentPageLabel',
    ]) {
      assert.ok(getValue(global, authorOnly), `${locale}: author key ${authorOnly} must be restored`)
    }

    assert.equal(getValue(global, 'atelier.categoryRail'), undefined)
    assert.equal(getValue(prism, 'atelier.categoryRail'), undefined)
    assert.ok(getValue(prism, 'common.close'), `${locale}: prism close label must exist`)
    assert.ok(getValue(prism, 'common.thisSite'), `${locale}: prism site fallback must exist`)
    assert.ok(
      getValue(prism, 'prism.catalogSubtitleCount'),
      `${locale}: prism catalog subtitle must be localized`,
    )
  }

  assert.equal(getValue(globalLocales['zh-CN'], 'personalCenter.affiliate.openButton'), '立即开通')
  assert.equal(getValue(prismLocales['zh-CN'], 'personalCenter.affiliate.openButton'), '重试开通')
  assert.equal(getValue(globalLocales['zh-CN'], 'personalCenter.affiliate.notOpened'), '你还没有开通推广返利，开通后可获得专属联盟ID与推广链接。')
  assert.equal(getValue(prismLocales['zh-CN'], 'personalCenter.affiliate.notOpened'), '系统尚未完成自动开通，可手动重试。')
})

test('prism and global locale files keep identical key sets across languages', () => {
  const globalKeys = flattenKeys(globalLocales['zh-CN']).sort()
  const prismKeys = flattenKeys(prismLocales['zh-CN']).sort()

  for (const locale of locales.slice(1)) {
    assert.deepEqual(flattenKeys(globalLocales[locale]).sort(), globalKeys, `${locale}: global key drift`)
    assert.deepEqual(flattenKeys(prismLocales[locale]).sort(), prismKeys, `${locale}: prism key drift`)
  }
})

test('mergeLocaleMessages deep merges objects, replaces arrays and never mutates the author baseline', () => {
  const base = {
    common: { siteName: 'author', keep: 'yes' },
    list: ['author'],
    hero: 'author hero',
  }
  const override = {
    common: { siteName: 'prism' },
    list: ['prism'],
    hero: 'prism hero',
  }

  const merged = mergeLocaleMessages(base, override)

  assert.deepEqual(merged, {
    common: { siteName: 'prism', keep: 'yes' },
    list: ['prism'],
    hero: 'prism hero',
  })
  assert.equal(base.common.siteName, 'author')
  assert.deepEqual(base.list, ['author'])
  assert.notEqual(merged.common, base.common)
})

test('global stylesheet no longer owns prism-only selectors', () => {
  const globalCss = readSource('style.css')

  for (const token of [
    'stock-chip',
    'stock-action',
    'is-sold-out',
    'soldout-price',
    'product-purchase-card-shadow',
    'theme-logo-mark',
    'theme-content-in',
    'theme-switch',
    '::view-transition',
  ]) {
    assert.equal(globalCss.includes(token), false, `style.css must not contain ${token}`)
  }

  assert.match(globalCss, /body:not\(\.vault-tokens\):not\(\.atelier-tokens\):not\(\.prism-tokens\)/)
})

test('prism stylesheet owns scoped stock, logo, content and mobile bar rules', () => {
  const prismCss = readSource('templates/prism/styles/prism.css')

  for (const token of [
    'stock-chip',
    'stock-action',
    'is-sold-out',
    'soldout-price',
    'product-purchase-card-shadow',
    'theme-logo-mark',
    'theme-content-in',
    'has-product-mobile-bar',
  ]) {
    assert.ok(prismCss.includes(token), `prism.css must contain ${token}`)
  }

  assert.match(prismCss, /\.prism-scope \.stock-chip/)
  assert.match(prismCss, /body\.prism-tokens \.has-product-mobile-bar|body\.prism-tokens\.has-product-mobile-bar/)
  assert.doesNotMatch(prismCss, /(^|\n)\.stock-chip/)
  assert.doesNotMatch(prismCss, /(^|\n)\.theme-logo-mark/)
  assert.doesNotMatch(prismCss, /(^|\n)\.is-sold-out/)
})

test('theme animation stays in a shared stylesheet and prism.css stays route-loaded', () => {
  const mainSource = readSource('main.ts')
  const layoutSource = readSource('templates/prism/layout/PrismLayout.vue')
  const themeSwitchCss = readSource('styles/theme-switch.css')

  assert.match(mainSource, /styles\/theme-switch\.css/)
  assert.match(themeSwitchCss, /::view-transition-new\(root\)/)
  assert.match(layoutSource, /styles\/prism\.css/)
  assert.doesNotMatch(mainSource, /prism\.css/)
})

test('vite i18n precompile covers prism override locale files', () => {
  const viteConfig = readFileSync(join(process.cwd(), 'vite.config.ts'), 'utf8')
  assert.match(viteConfig, /src\/templates\/prism\/i18n\/\*\*/)
})
