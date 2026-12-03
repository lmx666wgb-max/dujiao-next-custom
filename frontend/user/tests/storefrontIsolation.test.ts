import test from 'node:test'
import assert from 'node:assert/strict'
import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'

const prismRoot = join(process.cwd(), 'src/templates/prism')

function walk(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = join(dir, entry.name)
    return entry.isDirectory() ? walk(full) : [full]
  })
}

/**
 * 阶段 2 的架构护栏：Prism 页面必须走 features/ 下的本地模块，
 * 不能再直接引用作者共享层里的这些业务 composable。
 */
const forbiddenImports = [
  'composables/useGuestOrders',
  'composables/useGuestOrderDetail',
  'composables/useArrivalReminder',
  'composables/useFlyToCart',
  'composables/useNavConfig',
  'composables/useFooterConfig',
]

function importSpecifiers(source: string): string[] {
  return Array.from(source.matchAll(/from\s+['"]([^'"]+)['"]/g), (match) => match[1])
}

test('prism pages do not import shared storefront business composables', () => {
  const violations: string[] = []
  for (const file of walk(prismRoot)) {
    if (!file.endsWith('.vue') && !file.endsWith('.ts')) continue
    const specifiers = importSpecifiers(readFileSync(file, 'utf8'))
    for (const specifier of specifiers) {
      for (const banned of forbiddenImports) {
        if (specifier === banned || specifier.endsWith(`/${banned}`)) {
          violations.push(`${relative(process.cwd(), file)} -> ${specifier}`)
        }
      }
    }
  }
  assert.deepEqual(violations, [])
})
