<template>
  <template v-if="groups.length">
    <!-- 12px 实体占位：吸顶后由这条空隙承担与头部的距离，避免 margin 影响 sticky 落点 -->
    <div class="at-mcat-gap xl:hidden" aria-hidden="true"></div>

    <div class="at-mcat xl:hidden">
      <div class="at-mcat-card">
        <div class="at-mcat-top">
          <div
            ref="primaryRef"
            class="at-mcat-scroll at-mcat-primary"
            :class="{ 'can-more': primaryCanMore }"
            @scroll.passive="updatePrimaryFade"
          >
            <button
              type="button"
              class="at-mcat-pill"
              :class="{ 'is-active': selectedId === null }"
              :aria-pressed="selectedId === null"
              data-cat-key="all"
              @click="pick(null)"
            >
              <span class="at-mcat-ico is-all"><LayoutGrid :size="14" aria-hidden="true" /></span>
              <span class="at-mcat-pill-name">{{ t('products.allCategories') }}</span>
            </button>

            <button
              v-for="group in groups"
              :key="group.id"
              type="button"
              class="at-mcat-pill"
              :class="{
                'is-active': activeGroup?.id === group.id,
                'is-empty': countsReady && countOf(group.id) === 0,
              }"
              :aria-pressed="activeGroup?.id === group.id"
              :disabled="countsReady && countOf(group.id) === 0"
              :data-cat-key="`g-${group.id}`"
              @click="pick(group.id)"
            >
              <img
                v-if="group.icon"
                :src="getImageUrl(group.icon)"
                alt=""
                loading="lazy"
                class="at-mcat-ico object-cover"
              />
              <span
                v-else
                class="at-mcat-ico is-fallback"
                :style="{ '--h': placeholderHue(group.id) }"
              >{{ firstChar(group.name) }}</span>
              <span class="at-mcat-pill-name">{{ label(group.name) }}</span>
              <span
                v-if="activeGroup?.id === group.id && countOf(group.id) > 0"
                class="at-mcat-pill-count"
              >{{ countOf(group.id) }}</span>
            </button>
          </div>

          <button
            ref="moreRef"
            type="button"
            class="at-mcat-more"
            :aria-label="t('prism.categoryRailTitle')"
            :aria-expanded="sheetOpen"
            aria-haspopup="dialog"
            @click="openSheet"
          >
            <span class="at-mcat-dots" aria-hidden="true"><i></i><i></i><i></i><i></i></span>
          </button>
        </div>

        <div
          v-if="activeGroup && activeGroup.children.length"
          ref="secondaryRef"
          class="at-mcat-scroll at-mcat-secondary"
          :class="{ 'can-more': secondaryCanMore }"
          @scroll.passive="updateSecondaryFade"
        >
          <button
            type="button"
            class="at-mcat-chip"
            :class="{ 'is-active': selectedId === activeGroup.id }"
            :aria-pressed="selectedId === activeGroup.id"
            :data-cat-key="`g-${activeGroup.id}`"
            @click="pick(activeGroup.id)"
          >
            <span>{{ t('prism.categoryAll') }}</span>
            <span v-if="countOf(activeGroup.id) > 0" class="at-mcat-chip-count">{{ countOf(activeGroup.id) }}</span>
          </button>

          <button
            v-for="child in activeGroup.children"
            :key="child.id"
            type="button"
            class="at-mcat-chip"
            :class="{
              'is-active': selectedId === child.id,
              'is-empty': isChildEmpty(child.id),
            }"
            :aria-pressed="selectedId === child.id"
            :disabled="isChildEmpty(child.id)"
            :data-cat-key="`c-${child.id}`"
            @click="pick(child.id)"
          >
            <img
              v-if="child.icon"
              :src="getImageUrl(child.icon)"
              alt=""
              loading="lazy"
              class="at-mcat-chip-ico object-cover"
            />
            <span>{{ label(child.name) }}</span>
            <span v-if="childCount(child.id) > 0" class="at-mcat-chip-count">{{ childCount(child.id) }}</span>
          </button>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <Transition name="at-mcat-sheet">
        <div
          v-if="sheetOpen"
          class="at-mcat-sheet"
          role="dialog"
          aria-modal="true"
          :aria-label="t('prism.categoryRailTitle')"
        >
          <div class="at-mcat-sheet-mask" @click="closeSheet"></div>
          <div class="at-mcat-sheet-panel">
            <div class="at-mcat-sheet-grab" aria-hidden="true"></div>
            <div class="at-mcat-sheet-head">
              <div class="min-w-0">
                <h3>{{ t('prism.categoryRailTitle') }}</h3>
                <p>{{ t('prism.categoryRailHint') }}</p>
              </div>
              <button
                ref="sheetCloseRef"
                type="button"
                class="at-mcat-sheet-close"
                :aria-label="t('common.close')"
                @click="closeSheet"
              >
                <X :size="17" aria-hidden="true" />
              </button>
            </div>

            <div class="at-mcat-sheet-body">
              <div class="at-mcat-sheet-grid">
                <button
                  type="button"
                  class="at-mcat-sheet-item"
                  :class="{ 'is-active': sheetFocusId === null }"
                  @click="pickFromSheet(null)"
                >
                  <span class="at-mcat-ico is-all"><LayoutGrid :size="15" aria-hidden="true" /></span>
                  <span class="at-mcat-sheet-name">{{ t('products.allCategories') }}</span>
                </button>

                <button
                  v-for="group in groups"
                  :key="group.id"
                  type="button"
                  class="at-mcat-sheet-item"
                  :class="{
                    'is-active': sheetFocusId === group.id,
                    'is-empty': countsReady && countOf(group.id) === 0,
                  }"
                  :disabled="countsReady && countOf(group.id) === 0"
                  @click="pickFromSheet(group.id)"
                >
                  <img
                    v-if="group.icon"
                    :src="getImageUrl(group.icon)"
                    alt=""
                    loading="lazy"
                    class="at-mcat-ico object-cover"
                  />
                  <span
                    v-else
                    class="at-mcat-ico is-fallback"
                    :style="{ '--h': placeholderHue(group.id) }"
                  >{{ firstChar(group.name) }}</span>
                  <span class="at-mcat-sheet-name">{{ label(group.name) }}</span>
                  <span v-if="countOf(group.id) > 0" class="at-mcat-sheet-count">{{ countOf(group.id) }}</span>
                </button>
              </div>

              <div v-if="sheetGroup && sheetGroup.children.length" ref="sheetSubRef" class="at-mcat-sheet-sub">
                <div class="at-mcat-sheet-sub-title">
                  <span>{{ label(sheetGroup.name) }}</span>
                  <span aria-hidden="true">·</span>
                  <span>{{ t('prism.categoryAll') }}</span>
                </div>
                <div class="at-mcat-sheet-chips">
                  <button
                    type="button"
                    class="at-mcat-sheet-chip"
                    :class="{ 'is-active': selectedId === sheetGroup.id }"
                    @click="chooseChild(sheetGroup.id)"
                  >
                    <span>{{ t('prism.categoryAll') }}</span>
                    <span v-if="countOf(sheetGroup.id) > 0" class="at-mcat-chip-count">{{ countOf(sheetGroup.id) }}</span>
                  </button>
                  <button
                    v-for="child in sheetGroup.children"
                    :key="child.id"
                    type="button"
                    class="at-mcat-sheet-chip"
                    :class="{
                      'is-active': selectedId === child.id,
                      'is-empty': isChildEmpty(child.id),
                    }"
                    :disabled="isChildEmpty(child.id)"
                    @click="chooseChild(child.id)"
                  >
                    <img
                      v-if="child.icon"
                      :src="getImageUrl(child.icon)"
                      alt=""
                      loading="lazy"
                      class="at-mcat-chip-ico object-cover"
                    />
                    <span>{{ label(child.name) }}</span>
                    <span v-if="childCount(child.id) > 0" class="at-mcat-chip-count">{{ childCount(child.id) }}</span>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </template>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { LayoutGrid, X } from 'lucide-vue-next'
import { getImageUrl, placeholderHue } from '../../../utils/image'
import { useLocalized } from '../../../composables/useProduct'
import type { CategoryGroup } from '../../../utils/category'

const props = defineProps<{
  groups: CategoryGroup[]
  selectedId: number | null
  counts: Record<number, number>
  countsReady: boolean
  childCounts: Record<number, number>
}>()

const emit = defineEmits<{
  select: [id: number | null]
  requestChildCounts: [groupId: number]
}>()

const { t } = useI18n()
const { getLocalizedText } = useLocalized()

const primaryRef = ref<HTMLElement | null>(null)
const secondaryRef = ref<HTMLElement | null>(null)
const moreRef = ref<HTMLButtonElement | null>(null)
const sheetCloseRef = ref<HTMLButtonElement | null>(null)
const sheetSubRef = ref<HTMLElement | null>(null)

const sheetOpen = ref(false)
const sheetFocusId = ref<number | null>(null)
const primaryCanMore = ref(false)
const secondaryCanMore = ref(false)
let previousBodyOverflow = ''
let bodyLocked = false

const activeGroup = computed(() => {
  const id = props.selectedId
  if (!id) return undefined
  return props.groups.find((group) => group.id === id || group.children.some((child) => child.id === id))
})

const sheetGroup = computed(() => {
  const id = sheetFocusId.value
  if (!id) return undefined
  return props.groups.find((group) => group.id === id)
})

const label = (value: unknown) => getLocalizedText(value)
const firstChar = (value: unknown) => Array.from(label(value))[0] ?? '#'
const countOf = (id: number) => props.counts[id] ?? 0
const childCount = (id: number) => props.childCounts[id] ?? 0
const isChildEmpty = (id: number) => props.childCounts[id] === 0

const reducedMotion = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

const updatePrimaryFade = () => {
  const el = primaryRef.value
  if (!el) return
  primaryCanMore.value = el.scrollWidth - el.clientWidth - el.scrollLeft > 2
}

const updateSecondaryFade = () => {
  const el = secondaryRef.value
  if (!el) return
  secondaryCanMore.value = el.scrollWidth - el.clientWidth - el.scrollLeft > 2
}

const centerInScroller = (scroller: HTMLElement | null, target: HTMLElement | null) => {
  if (!scroller || !target) return
  const left = target.offsetLeft - (scroller.clientWidth - target.offsetWidth) / 2
  scroller.scrollTo({ left: Math.max(0, left), behavior: reducedMotion() ? 'auto' : 'smooth' })
}

const scrollActiveIntoView = async () => {
  await nextTick()
  updatePrimaryFade()
  updateSecondaryFade()
  const groupKey = activeGroup.value ? `g-${activeGroup.value.id}` : 'all'
  const primaryTarget = primaryRef.value?.querySelector<HTMLElement>(`[data-cat-key="${groupKey}"]`) ?? null
  centerInScroller(primaryRef.value, primaryTarget)

  if (props.selectedId) {
    const childTarget = secondaryRef.value?.querySelector<HTMLElement>(`[data-cat-key="c-${props.selectedId}"]`) ?? null
    centerInScroller(secondaryRef.value, childTarget)
  }
}

watch(
  () => [props.selectedId, activeGroup.value?.id, activeGroup.value?.children.length] as const,
  () => { void scrollActiveIntoView() },
)
onMounted(() => {
  void scrollActiveIntoView()
  window.addEventListener('resize', updatePrimaryFade)
  window.addEventListener('resize', updateSecondaryFade)
})
onUnmounted(() => {
  window.removeEventListener('resize', updatePrimaryFade)
  window.removeEventListener('resize', updateSecondaryFade)
})

const pick = (id: number | null) => {
  emit('select', id)
}

const openSheet = () => {
  sheetFocusId.value = activeGroup.value?.id ?? null
  sheetOpen.value = true
  if (sheetGroup.value?.children.length) emit('requestChildCounts', sheetGroup.value.id)
}

const closeSheet = () => {
  sheetOpen.value = false
}

const chooseFromSheet = (id: number | null) => {
  emit('select', id)
  closeSheet()
}

const pickFromSheet = async (id: number | null) => {
  emit('select', id)
  sheetFocusId.value = id
  if (!id) {
    closeSheet()
    return
  }
  const group = props.groups.find((item) => item.id === id)
  if (!group?.children.length) {
    closeSheet()
    return
  }
  emit('requestChildCounts', id)
  await nextTick()
  sheetSubRef.value?.scrollIntoView({ block: 'nearest', behavior: reducedMotion() ? 'auto' : 'smooth' })
}

const chooseChild = (id: number) => {
  chooseFromSheet(id)
}

watch(sheetOpen, (open) => {
  if (typeof document === 'undefined') return
  if (open) {
    if (!bodyLocked) {
      previousBodyOverflow = document.body.style.overflow
      document.body.style.overflow = 'hidden'
      bodyLocked = true
    }
    void nextTick(() => sheetCloseRef.value?.focus())
  } else {
    if (bodyLocked) {
      document.body.style.overflow = previousBodyOverflow
      bodyLocked = false
    }
    moreRef.value?.focus()
  }
})

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape' && sheetOpen.value) {
    event.preventDefault()
    closeSheet()
  }
}

onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
  if (typeof document !== 'undefined' && bodyLocked) document.body.style.overflow = previousBodyOverflow
})
</script>

<style scoped>
.at-mcat-gap {
  height: 6px;
}

.at-mcat {
  position: sticky;
  top: 66px;
  z-index: 30;
  padding: 6px 0;
  background: var(--ui-bg-page);
}

.at-mcat-card {
  position: relative;
  max-width: 720px;
  margin-inline: auto;
  padding: 8px 0;
  overflow: hidden;
  border: 1px solid var(--ui-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 93%, transparent);
  box-shadow: 0 10px 28px -14px rgba(15, 23, 42, 0.18), 0 1px 2px rgba(15, 23, 42, 0.04);
  -webkit-backdrop-filter: blur(18px) saturate(1.4);
  backdrop-filter: blur(18px) saturate(1.4);
}

.at-mcat-top {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 6px 0 10px;
}

.at-mcat-scroll {
  position: relative;
  display: flex;
  align-items: center;
  gap: 6px;
  overflow-x: auto;
  overflow-y: hidden;
  scrollbar-width: none;
  -ms-overflow-style: none;
  -webkit-overflow-scrolling: touch;
  touch-action: pan-x;
}

.at-mcat-scroll::-webkit-scrollbar {
  display: none;
}

.at-mcat-primary {
  height: 36px;
  min-width: 0;
  flex: 1 1 auto;
}

.at-mcat-primary.can-more {
  -webkit-mask-image: linear-gradient(to right, #000 calc(100% - 18px), transparent);
  mask-image: linear-gradient(to right, #000 calc(100% - 18px), transparent);
}

.at-mcat-pill {
  display: inline-flex;
  height: 36px;
  flex: 0 0 auto;
  align-items: center;
  gap: 4px;
  padding: 0 8px 0 4px;
  border: 1px solid var(--ui-border);
  border-radius: 999px;
  background: var(--ui-bg-elevated);
  color: var(--ui-text-secondary);
  font-size: 12px;
  font-weight: 650;
  letter-spacing: -0.01em;
  white-space: nowrap;
  transition: border-color 160ms ease, background 160ms ease, color 160ms ease, box-shadow 160ms ease, transform 160ms ease;
}

.at-mcat-pill.is-active {
  border-color: transparent;
  background: linear-gradient(135deg, color-mix(in srgb, var(--ui-accent) 78%, #fff) 0%, var(--ui-accent) 100%);
  color: #fff;
  /* 外阴影会被横向滚动容器的 overflow-y: hidden 裁成方角色块，改用内高光保留层次 */
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.18);
}

.at-mcat-pill.is-empty {
  opacity: 0.42;
}

.at-mcat-pill:not(.is-active):not(:disabled):active {
  transform: scale(0.97);
}

@media (hover: hover) {
  .at-mcat-pill:not(.is-active):not(:disabled):hover {
    border-color: color-mix(in srgb, var(--ui-accent) 32%, var(--ui-border));
    background: var(--ui-bg-soft);
    color: var(--ui-text-primary);
  }
}

.at-mcat-pill-name {
  max-width: 9.5rem;
  overflow: hidden;
  text-overflow: ellipsis;
}

.at-mcat-ico {
  display: grid;
  width: 18px;
  height: 18px;
  flex: 0 0 auto;
  place-items: center;
  overflow: hidden;
  border-radius: 6px;
  background: var(--ui-bg-soft);
  font-size: 11px;
  font-weight: 800;
  line-height: 1;
}

.at-mcat-ico.is-all {
  background: color-mix(in srgb, var(--ui-accent) 12%, transparent);
  color: var(--ui-accent);
}

.at-mcat-pill.is-active .at-mcat-ico {
  background: rgba(255, 255, 255, 0.18);
  color: #fff;
}

.at-mcat-ico.is-fallback {
  background: hsl(var(--h) 55% 92%);
  color: hsl(var(--h) 48% 38%);
}

.at-mcat-pill-count {
  display: inline-flex;
  height: 18px;
  min-width: 18px;
  align-items: center;
  justify-content: center;
  padding: 0 5px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.22);
  color: #fff;
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 9.5px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.at-mcat-more {
  display: grid;
  width: 36px;
  height: 36px;
  flex: 0 0 36px;
  place-items: center;
  border: 1px solid var(--ui-border);
  border-radius: 12px;
  background: var(--ui-bg-soft);
  color: var(--ui-text-secondary);
  transition: background 160ms ease, color 160ms ease, transform 160ms ease;
}

.at-mcat-more:active {
  transform: scale(0.94);
}

@media (hover: hover) {
  .at-mcat-more:hover {
    background: color-mix(in srgb, var(--ui-accent) 10%, var(--ui-bg-soft));
    color: var(--ui-accent);
  }
}

.at-mcat-dots {
  display: grid;
  grid-template-columns: repeat(2, 4px);
  grid-auto-rows: 4px;
  gap: 3px;
}

.at-mcat-dots i {
  display: block;
  width: 4px;
  height: 4px;
  border-radius: 1.5px;
  background: currentColor;
  opacity: 0.85;
}

.at-mcat-secondary {
  height: 28px;
  margin: 6px 10px 0;
}

.at-mcat-secondary.can-more {
  -webkit-mask-image: linear-gradient(to right, #000 calc(100% - 24px), transparent);
  mask-image: linear-gradient(to right, #000 calc(100% - 24px), transparent);
}

.at-mcat-chip {
  display: inline-flex;
  height: 28px;
  flex: 0 0 auto;
  align-items: center;
  gap: 5px;
  padding: 0 9px;
  border: 0;
  border-radius: 999px;
  background: var(--ui-bg-soft);
  color: var(--ui-text-secondary);
  font-size: 11px;
  font-weight: 650;
  white-space: nowrap;
  transition: background 160ms ease, color 160ms ease, box-shadow 160ms ease;
}

.at-mcat-chip.is-active {
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ui-accent) 24%, transparent);
}

.at-mcat-chip.is-empty {
  opacity: 0.4;
}

.at-mcat-chip-ico {
  width: 16px;
  height: 16px;
  flex: 0 0 auto;
  border-radius: 5px;
}

.at-mcat-chip-count {
  color: currentColor;
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 9.5px;
  font-weight: 700;
  opacity: 0.62;
  font-variant-numeric: tabular-nums;
}

/* ---- 全部分类面板 ---- */
.at-mcat-sheet {
  position: fixed;
  inset: 0;
  z-index: 120;
}

.at-mcat-sheet-mask {
  position: absolute;
  inset: 0;
  background: rgba(8, 9, 13, 0.46);
  -webkit-backdrop-filter: blur(3px);
  backdrop-filter: blur(3px);
}

.at-mcat-sheet-panel {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  display: flex;
  max-height: 78vh;
  flex-direction: column;
  overflow: hidden;
  border-radius: 24px 24px 0 0;
  background: var(--ui-bg-elevated);
  box-shadow: 0 -18px 48px rgba(8, 9, 13, 0.22);
  padding-bottom: env(safe-area-inset-bottom);
}

.at-mcat-sheet-grab {
  width: 36px;
  height: 4px;
  flex: 0 0 auto;
  margin: 10px auto 0;
  border-radius: 999px;
  background: var(--ui-border-strong);
}

.at-mcat-sheet-head {
  display: flex;
  flex: 0 0 auto;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 18px 8px;
}

.at-mcat-sheet-head h3 {
  margin: 0;
  color: var(--ui-text-primary);
  font-size: 17px;
  font-weight: 800;
  letter-spacing: -0.03em;
  line-height: 1.2;
}

.at-mcat-sheet-head p {
  margin: 3px 0 0;
  color: var(--ui-text-muted);
  font-size: 11px;
  line-height: 1.35;
}

.at-mcat-sheet-close {
  display: grid;
  width: 32px;
  height: 32px;
  flex: 0 0 32px;
  place-items: center;
  border: 0;
  border-radius: 10px;
  background: var(--ui-bg-soft);
  color: var(--ui-text-secondary);
}

.at-mcat-sheet-body {
  min-height: 0;
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 4px 16px 18px;
  -webkit-overflow-scrolling: touch;
  overscroll-behavior: contain;
}

.at-mcat-sheet-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}

.at-mcat-sheet-item {
  display: flex;
  min-width: 0;
  height: 46px;
  align-items: center;
  gap: 7px;
  padding: 0 8px;
  border: 1px solid var(--ui-border);
  border-radius: 12px;
  background: var(--ui-bg-soft);
  color: var(--ui-text-secondary);
  font-size: 11.5px;
  font-weight: 650;
  text-align: left;
  transition: background 160ms ease, border-color 160ms ease, color 160ms ease;
}

.at-mcat-sheet-item.is-active {
  border-color: color-mix(in srgb, var(--ui-accent) 40%, transparent);
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
}

.at-mcat-sheet-item.is-empty {
  opacity: 0.4;
}

.at-mcat-sheet-item .at-mcat-ico {
  width: 24px;
  height: 24px;
}

.at-mcat-sheet-name {
  min-width: 0;
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.at-mcat-sheet-count {
  flex: 0 0 auto;
  color: var(--ui-text-muted);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 9px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.at-mcat-sheet-item.is-active .at-mcat-sheet-count {
  color: color-mix(in srgb, var(--ui-accent) 72%, var(--ui-text-muted));
}

.at-mcat-sheet-sub {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px dashed var(--ui-border);
}

.at-mcat-sheet-sub-title {
  display: flex;
  align-items: center;
  gap: 5px;
  margin-bottom: 8px;
  color: var(--ui-text-muted);
  font-size: 10.5px;
  font-weight: 750;
  letter-spacing: 0.02em;
}

.at-mcat-sheet-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.at-mcat-sheet-chip {
  display: inline-flex;
  height: 32px;
  align-items: center;
  gap: 5px;
  padding: 0 10px;
  border: 1px solid var(--ui-border);
  border-radius: 999px;
  background: var(--ui-bg-soft);
  color: var(--ui-text-secondary);
  font-size: 11.5px;
  font-weight: 650;
  white-space: nowrap;
}

.at-mcat-sheet-chip.is-empty {
  opacity: 0.4;
}

.at-mcat-sheet-chip.is-active {
  border-color: color-mix(in srgb, var(--ui-accent) 28%, transparent);
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  font-weight: 750;
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ui-accent) 18%, transparent);
}

/* ---- 面板动效 ---- */
.at-mcat-sheet-enter-active,
.at-mcat-sheet-leave-active {
  transition: opacity 220ms ease;
}

.at-mcat-sheet-enter-active .at-mcat-sheet-panel,
.at-mcat-sheet-leave-active .at-mcat-sheet-panel {
  transition: transform 280ms cubic-bezier(0.22, 0.8, 0.24, 1);
}

.at-mcat-sheet-enter-from,
.at-mcat-sheet-leave-to {
  opacity: 0;
}

.at-mcat-sheet-enter-from .at-mcat-sheet-panel,
.at-mcat-sheet-leave-to .at-mcat-sheet-panel {
  transform: translateY(26px);
}

@media (max-width: 360px) {
  .at-mcat-sheet-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (prefers-reduced-motion: reduce) {
  .at-mcat-pill,
  .at-mcat-chip,
  .at-mcat-more,
  .at-mcat-sheet-enter-active,
  .at-mcat-sheet-leave-active,
  .at-mcat-sheet-enter-active .at-mcat-sheet-panel,
  .at-mcat-sheet-leave-active .at-mcat-sheet-panel {
    transition: none !important;
  }
}

.dark .at-mcat-ico.is-fallback {
  background: hsl(var(--h) 38% 22%);
  color: hsl(var(--h) 60% 78%);
}
</style>



