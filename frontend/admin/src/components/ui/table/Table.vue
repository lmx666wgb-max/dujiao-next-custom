<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, type HTMLAttributes } from "vue"
import { cn } from "@/lib/utils"

const props = withDefaults(defineProps<{
  class?: HTMLAttributes["class"]
  dense?: boolean
}>(), {
  dense: true,
})

const tableRef = ref<HTMLTableElement | null>(null)
let observer: MutationObserver | null = null
let frame = 0

const normalizeLabel = (value: string) => value.replace(/\s+/g, " ").trim()

/**
 * 后台列表统一使用“密集列表”：
 * - 表头文案复制到每个单元格的 data-label，手机端据此变成带字段名的两列列表；
 * - 桌面端由 style.css 统一收紧行高、字号、内边距，不再让每个页面各写一套 py-4。
 * 这里只加数据属性，不改变页面自身的业务结构或交互。
 */
const decorate = () => {
  const table = tableRef.value
  if (!table) return

  const headerCells = Array.from(table.querySelectorAll<HTMLTableCellElement>("thead th"))
  const labels = headerCells.map((cell) => normalizeLabel(cell.textContent || ""))

  table.querySelectorAll<HTMLTableRowElement>("tbody tr").forEach((row) => {
    const cells = Array.from(row.children).filter((node): node is HTMLTableCellElement => node instanceof HTMLTableCellElement)
    if (!cells.length) return

    const isSpanRow = cells.length === 1 && (cells[0]?.colSpan || 0) > 1
    row.classList.toggle("dense-span-row", isSpanRow)
    if (isSpanRow) return

    row.classList.add("dense-row")
    cells.forEach((cell, index) => {
      cell.classList.add("dense-cell")
      const label = labels[index] || ""
      if (cell.dataset.label !== label) {
        cell.dataset.label = label
      }
    })
  })
}

const scheduleDecorate = () => {
  if (frame) return
  frame = window.requestAnimationFrame(() => {
    frame = 0
    decorate()
  })
}

onMounted(() => {
  if (!props.dense) return
  decorate()
  if (!tableRef.value) return
  observer = new MutationObserver(scheduleDecorate)
  observer.observe(tableRef.value, { childList: true, subtree: true, characterData: true })
})

onBeforeUnmount(() => {
  observer?.disconnect()
  observer = null
  if (frame) {
    window.cancelAnimationFrame(frame)
    frame = 0
  }
})
</script>

<template>
  <div class="table-shell relative w-full overflow-auto">
    <table ref="tableRef" :class="cn('w-full caption-bottom text-sm', props.dense && 'dense-table', props.class)">
      <slot />
    </table>
  </div>
</template>
