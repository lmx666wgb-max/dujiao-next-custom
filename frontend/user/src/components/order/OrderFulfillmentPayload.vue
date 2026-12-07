<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  payload?: string | null
  lines?: string[] | null
}>(), {
  payload: '',
  lines: null,
})

type LineKind = 'blank' | 'url' | 'secret' | 'text'

const URL_LINE = /^(https?:\/\/|www\.)\S+$/i
const SECRET_LINE = /^[A-Za-z0-9+/=_\-.:@#$%^&*!~]{8,}$/
const CJK = /[\u3400-\u9fff\uf900-\ufaff]/

const classify = (line: string): LineKind => {
  const value = line.trim()
  if (!value) return 'blank'
  if (URL_LINE.test(value)) return 'url'
  if (CJK.test(value)) return 'text'
  if (SECRET_LINE.test(value)) return 'secret'
  return 'text'
}

const renderedLines = computed(() => {
  const source = Array.isArray(props.lines) && props.lines.length > 0
    ? props.lines
    : String(props.payload || '').replace(/\r\n?/g, '\n').split('\n')
  return source
    .map((line, index) => ({ index, value: line, kind: classify(line) }))
    .filter((line, index, all) => !(line.kind === 'blank' && index === all.length - 1))
})

const hrefFor = (line: string) => {
  const value = line.trim()
  return /^https?:\/\//i.test(value) ? value : `https://${value}`
}
</script>

<template>
  <div class="min-w-0 space-y-1.5" data-fulfillment-payload>
    <template v-for="line in renderedLines" :key="line.index">
      <div v-if="line.kind === 'blank'" class="h-2" aria-hidden="true" />
      <a
        v-else-if="line.kind === 'url'"
        :href="hrefFor(line.value)"
        target="_blank"
        rel="noopener noreferrer"
        class="block min-w-0 whitespace-pre-wrap break-words font-mono text-[13px] leading-6 text-primary underline decoration-primary/30 underline-offset-2 [overflow-wrap:anywhere] hover:decoration-primary"
        data-line-kind="url"
      >{{ line.value }}</a>
      <div
        v-else-if="line.kind === 'secret'"
        class="min-w-0 whitespace-pre-wrap break-words text-foreground font-mono text-[13px] leading-6 [overflow-wrap:anywhere]"
        data-line-kind="secret"
      >
        {{ line.value }}
      </div>
      <div
        v-else
        class="min-w-0 whitespace-pre-wrap break-words text-foreground font-sans text-[15px] leading-[1.8] [overflow-wrap:anywhere]"
        data-line-kind="text"
      >
        {{ line.value }}
      </div>
    </template>
  </div>
</template>
