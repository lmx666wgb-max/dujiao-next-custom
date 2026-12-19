<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ExternalLink } from 'lucide-vue-next'
import { sourceCollectAPI, type SourceSKUUpstreamLinks } from '@/api/sourcecollect'

const props = defineProps<{
  skuIds: number[]
  compact?: boolean
}>()

const { locale } = useI18n()
const loading = ref(false)
const groups = ref<SourceSKUUpstreamLinks[]>([])
let seq = 0

const label = computed(() => {
  if (String(locale.value).startsWith('en')) return { title: 'Upstream source', open: 'Open upstream' }
  if (String(locale.value).startsWith('zh-TW')) return { title: '上游貨源', open: '查看上游' }
  return { title: '上游货源', open: '查看上游' }
})

const links = computed(() => {
  const result: Array<{ url: string; price_amount: number }> = []
  const seen = new Set<string>()
  for (const group of groups.value) {
    for (const link of group.links || []) {
      if (!link.url || seen.has(link.url)) continue
      seen.add(link.url)
      result.push(link)
    }
  }
  return result
})

const load = async (ids: number[]) => {
  const current = ++seq
  const normalized = Array.from(new Set((ids || []).map(Number).filter((id) => Number.isFinite(id) && id > 0)))
  if (!normalized.length) {
    groups.value = []
    return
  }
  loading.value = true
  try {
    const result = await sourceCollectAPI.getUpstreamLinks(normalized)
    if (current !== seq) return
    groups.value = Array.isArray(result) ? result : []
  } catch {
    if (current === seq) groups.value = []
  } finally {
    if (current === seq) loading.value = false
  }
}

watch(() => props.skuIds, (ids) => { load(ids || []) }, { immediate: true, deep: true })

const formatPrice = (value: unknown) => {
  const num = Number(value)
  if (!Number.isFinite(num)) return '-'
  return `¥${num.toFixed(2)}`
}
</script>

<template>
  <div v-if="loading || links.length" :class="compact ? 'mt-2' : 'mt-2.5'">
    <div class="mb-1.5 flex items-center gap-1.5 text-[11px] font-medium text-muted-foreground">
      <ExternalLink class="h-3.5 w-3.5" />
      <span>{{ label.title }}</span>
      <span v-if="loading" class="opacity-70">...</span>
    </div>
    <div v-if="links.length" class="flex flex-wrap gap-1.5">
      <a
        v-for="link in links"
        :key="link.url"
        :href="link.url"
        target="_blank"
        rel="noopener noreferrer"
        class="inline-flex items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 py-1 text-xs text-foreground transition-colors hover:border-[var(--paper-accent)] hover:text-[var(--paper-accent)]"
      >
        <span>{{ label.open }}</span>
        <span class="font-mono text-[11px] text-muted-foreground">{{ formatPrice(link.price_amount) }}</span>
        <ExternalLink class="h-3 w-3 opacity-60" />
      </a>
    </div>
  </div>
</template>