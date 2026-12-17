import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const root = process.cwd()
const paymentPages = [
  'src/views/Payment.vue',
  'src/templates/atelier/Payment.vue',
  'src/templates/prism/Payment.vue',
  'src/templates/vault/Payment.vue',
]

function templateBody(source: string): string {
  const start = source.indexOf('<template>')
  const end = source.lastIndexOf('</template>')
  assert.ok(start !== -1 && end > start, 'Payment page must contain a <template> block')
  return source.slice(start + '<template>'.length, end).replace(/<!--[\s\S]*?-->/g, '')
}

function topLevelTags(body: string): string[] {
  const roots: string[] = []
  let depth = 0
  let index = 0
  while (index < body.length) {
    const open = body.indexOf('<', index)
    if (open === -1) break
    if (body.startsWith('</', open)) {
      const end = body.indexOf('>', open)
      assert.notEqual(end, -1, 'closing template tag must end')
      depth -= 1
      index = end + 1
      continue
    }
    const nameMatch = body.slice(open + 1).match(/^[A-Za-z][\w-]*/)
    if (!nameMatch) {
      index = open + 1
      continue
    }
    let cursor = open + 1 + nameMatch[0].length
    let quote = ''
    while (cursor < body.length) {
      const char = body[cursor]
      if (quote) {
        if (char === quote) quote = ''
      } else if (char === '"' || char === "'") {
        quote = char
      } else if (char === '>') {
        break
      }
      cursor += 1
    }
    assert.ok(cursor < body.length, 'opening template tag must end')
    const selfClosing = /\/\s*$/.test(body.slice(open, cursor))
    if (depth === 0) roots.push(nameMatch[0])
    if (!selfClosing) depth += 1
    index = cursor + 1
  }
  assert.equal(depth, 0, 'template tags must be balanced')
  return roots
}

test('payment pages keep a single root element for out-in route transitions', () => {
  for (const file of paymentPages) {
    const source = readFileSync(join(root, file), 'utf8')
    const roots = topLevelTags(templateBody(source))
    assert.deepEqual(
      roots,
      ['div'],
      `${file} must render exactly one root element so <Transition mode="out-in"> can finish leaving`,
    )
    assert.match(source, /<PaymentLaunchOverlay\b/, `${file} must still render the launch overlay`)
    assert.match(source, /<PaymentResultDialog\b/, `${file} must still render the result dialog`)
  }
})