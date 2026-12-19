<template>
  <div>
    <div
      class="at-container-wide mx-auto w-full"
      :class="compactHero ? 'px-3 sm:px-6' : 'px-4 sm:px-6'"
    >
      <!-- 顶部搜索与 Banner/最新动态：保持原版全宽，不受下方分类栏挤压 -->
      <section class="mx-auto" :class="compactHero ? 'max-w-[900px] pb-1.5 pt-2 text-left sm:pb-7' : 'max-w-[780px] pb-2.5 pt-0 text-center sm:pb-7 sm:pt-0'">
        <div class="flex items-start justify-between gap-3">
          <div class="min-w-0">
            <h1
              v-if="compactHero"
              class="at-h1 text-foreground"
            >
              {{ heroHeadline }}
            </h1>
            <p v-if="compactHero" class="mt-1.5 text-[11px] text-muted-foreground">
              {{ displayTotal > 0 ? t('prism.catalogSubtitleCount', { n: displayTotal }) : t('prism.catalogSubtitleEmpty') }}
            </p>
          </div>

          <div v-if="compactHero && productCenterCard" class="flex shrink-0 justify-end">
            <router-link
              v-if="!productCenterCard.external"
              :to="productCenterCard.path"
              :class="['items-center gap-2 rounded-xl border border-border bg-card px-2 py-1.5 shadow-sm transition-transform hover:-translate-y-0.5', productCenterCard.displayClass]"
            >
              <img v-if="productCenterCard.image" :src="getImageUrl(productCenterCard.image)" alt="" class="h-9 w-9 shrink-0 rounded-lg object-cover" loading="lazy" />
              <span v-else class="grid h-9 w-9 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
                <ImageIcon class="h-4 w-4" />
              </span>
              <span class="min-w-0 max-w-[100px]">
                <span class="block truncate text-[11px] font-bold leading-tight text-foreground">{{ productCenterCard.title }}</span>
                <span v-if="productCenterCard.description" class="mt-0.5 block truncate text-[9px] leading-tight text-muted-foreground">{{ productCenterCard.description }}</span>
              </span>
              <ChevronRight class="h-3 w-3 shrink-0 text-primary" />
            </router-link>
            <a
              v-else
              :href="productCenterCard.path"
              :target="productCenterCard.target"
              rel="noopener noreferrer"
              :class="['items-center gap-2 rounded-xl border border-border bg-card px-2 py-1.5 shadow-sm transition-transform hover:-translate-y-0.5', productCenterCard.displayClass]"
            >
              <img v-if="productCenterCard.image" :src="getImageUrl(productCenterCard.image)" alt="" class="h-9 w-9 shrink-0 rounded-lg object-cover" loading="lazy" />
              <span v-else class="grid h-9 w-9 shrink-0 place-items-center rounded-lg bg-muted text-muted-foreground">
                <ImageIcon class="h-4 w-4" />
              </span>
              <span class="min-w-0 max-w-[100px]">
                <span class="block truncate text-[11px] font-bold leading-tight text-foreground">{{ productCenterCard.title }}</span>
                <span v-if="productCenterCard.description" class="mt-0.5 block truncate text-[9px] leading-tight text-muted-foreground">{{ productCenterCard.description }}</span>
              </span>
              <ChevronRight class="h-3 w-3 shrink-0 text-primary" />
            </a>
          </div>
        </div>

        <!-- 命令面板风格大搜索输入框 -->
        <div
          class="prism-search-hub flex max-w-[640px] items-center gap-2.5 rounded-[16px] px-3.5 py-1.5"
          :class="[compactHero ? 'mx-0 mt-3 sm:mt-5' : 'mx-auto mt-4 sm:mt-7']"
        >
          <Search class="h-[17px] w-[17px] shrink-0 text-muted-foreground" aria-hidden="true" />
          <input
            ref="searchInputRef"
            v-model="searchQuery"
            type="search"
            class="at-search h-10 min-w-0 flex-1 border-none bg-transparent text-sm text-foreground outline-none placeholder:text-muted-foreground sm:text-[15px]"
            :placeholder="t('products.searchPlaceholder')"
            :aria-label="t('products.searchPlaceholder')"
            @keydown.enter="onSearch"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="grid h-7 w-7 shrink-0 place-items-center rounded-lg text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
            :aria-label="t('products.clearFilters')"
            @click="clearSearch"
          >
            <X class="h-4 w-4" />
          </button>
        </div>

      </section>

      <!-- 插槽：首页在此插入 12 列不对称 Bento 精选展位（真实 Banner + 真实公告/文章） -->
      <slot name="showcase" />

      <div class="prism-catalog-layout">
        <aside
          v-if="categoryGroups.length > 0"
          ref="categoryRailRef"
          class="prism-category-rail"
          :aria-label="t('products.categoryLabel')"
        >
          <div class="prism-rail-card">
            <div class="prism-rail-head">
              <div class="flex min-w-0 items-center gap-2">
                <h2 class="prism-rail-title">{{ t('prism.categoryRailTitle') }}</h2>
                <span v-if="allProductsTotal > 0" class="prism-rail-total">
                  {{ t('prism.categoryItemCount', { n: allProductsTotal }) }}
                </span>
              </div>
              <p class="prism-rail-hint">{{ t('prism.categoryRailHint') }}</p>
            </div>

            <label class="prism-rail-search">
              <Search class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
              <input
                v-model="railQuery"
                type="search"
                class="min-w-0 flex-1 border-0 bg-transparent text-[12px] text-foreground outline-none placeholder:text-muted-foreground"
                :placeholder="t('prism.categoryRailSearch')"
                :aria-label="t('prism.categoryRailSearch')"
              />
              <button
                v-if="railQuery"
                type="button"
                class="grid h-5 w-5 shrink-0 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground"
                :aria-label="t('products.clearFilters')"
                @click="railQuery = ''"
              >
                <X class="h-3 w-3" />
              </button>
            </label>

            <div class="prism-rail-list">
              <button
                type="button"
                class="prism-rail-row"
                :class="{ 'is-active': selectedCategory === null }"
                :aria-pressed="selectedCategory === null"
                @click="selectCategory(null)"
              >
                <span class="prism-rail-ico all"><LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" /></span>
                <span class="prism-rail-name">{{ t('products.allCategories') }}</span>
                <span v-if="allProductsTotal > 0" class="prism-rail-count">{{ allProductsTotal }}</span>
              </button>

              <button
                v-for="group in filteredCategoryGroups"
                :key="group.id"
                type="button"
                class="prism-rail-row"
                :class="{ 'is-active': activeGroup?.id === group.id }"
                :aria-pressed="activeGroup?.id === group.id"
                @click="selectCategory(group.id)"
              >
                <img
                  v-if="group.icon"
                  :src="getImageUrl(group.icon)"
                  alt=""
                  loading="lazy"
                  class="prism-rail-ico object-cover"
                />
                <span
                  v-else
                  class="prism-rail-ico prism-rail-ico-fallback"
                  :style="{ '--h': placeholderHue(group.id) }"
                >
                  {{ Array.from(getLocalizedText(group.name))[0] }}
                </span>
                <span class="prism-rail-name">{{ getLocalizedText(group.name) }}</span>
                <span v-if="categoryCount(group.id) > 0" class="prism-rail-count">{{ categoryCount(group.id) }}</span>
              </button>

              <p v-if="railQuery && filteredCategoryGroups.length === 0" class="prism-rail-empty">
                {{ t('prism.categoryRailEmpty') }}
              </p>
            </div>
          </div>
        </aside>

        <div class="prism-catalog-content min-w-0">
      <!-- 手机端分类码头：一级/二级双行横滑 + 吸顶 + 全部分类面板 -->
      <PrismMobileCategoryDock
        v-if="categoryGroups.length > 0"
        :groups="categoryGroups"
        :selected-id="selectedCategory"
        :counts="categoryCounts"
        :counts-ready="categoryCountsReady"
        :child-counts="childCategoryCounts"
        @select="selectCategory"
        @request-child-counts="loadChildCategoryCounts"
      />

      <!-- 二级分类带：仅当前一级分类真实存在子类时出现，进入/退出做高度与位移过渡 -->
      <Transition
        name="prism-subnav"
        @after-enter="syncRailStickyTop"
        @after-leave="syncRailStickyTop"
      >
        <div
          v-if="activeGroup && activeGroup.children.length > 0"
          class="prism-subnav hidden xl:block"
          :class="{ 'is-multiline': subnavMultiline }"
          role="navigation"
          :aria-label="t('products.categoryLabel')"
        >
          <div ref="subnavCardRef" class="prism-subnav-card" :class="{ 'is-multiline': subnavMultiline }">
            <div class="prism-subnav-parent">
              <img
                v-if="activeGroup.icon"
                :src="getImageUrl(activeGroup.icon)"
                alt=""
                loading="lazy"
                class="prism-subnav-parent-icon object-cover"
              />
              <span
                v-else
                class="prism-subnav-parent-icon prism-subnav-parent-fallback"
                :style="{ '--h': placeholderHue(activeGroup.id) }"
              >
                {{ Array.from(getLocalizedText(activeGroup.name))[0] }}
              </span>
              <span class="prism-subnav-parent-name">{{ getLocalizedText(activeGroup.name) }}</span>
              <span v-if="categoryCount(activeGroup.id) > 0" class="prism-subnav-parent-count">
                {{ categoryCount(activeGroup.id) }}
              </span>
            </div>

            <div ref="subnavStripRef" class="prism-subnav-strip">
              <button
                type="button"
                class="prism-subnav-chip"
                :class="{ 'is-active': selectedCategory === activeGroup.id }"
                :aria-pressed="selectedCategory === activeGroup.id"
                @click="selectCategory(activeGroup.id)"
              >
                <span>{{ t('prism.categoryAll') }}</span>
              </button>
              <button
                v-for="child in activeGroup.children"
                :key="child.id"
                type="button"
                class="prism-subnav-chip"
                :class="{ 'is-active': selectedCategory === child.id }"
                :aria-pressed="selectedCategory === child.id"
                @click="selectCategory(child.id)"
              >
                <img
                  v-if="child.icon"
                  :src="getImageUrl(child.icon)"
                  alt=""
                  loading="lazy"
                  class="prism-subnav-chip-icon object-cover"
                />
                <span>{{ getLocalizedText(child.name) }}</span>
              </button>
            </div>
          </div>
        </div>
      </Transition>

      <!-- 实时商品货架顶栏：分类标题 + 接口总数 + 精密卡片/规格横表视图切换 -->
      <div
        ref="shelfRef"
        class="mb-2.5 mt-2.5 flex flex-wrap items-center justify-between gap-3 scroll-mt-24 sm:mb-4 sm:mt-8"
        :class="showSubnav ? 'xl:scroll-mt-[190px]' : ''"
      >
        <div class="flex min-w-0 items-baseline gap-2.5">
          <h2 class="truncate text-lg font-bold tracking-[-0.02em] text-foreground">
            {{ selectedName || t('prism.catalogHeading') }}
          </h2>
          <span
            v-if="!loading && (displayTotal > 0 || selectedCategory || searchQuery)"
            class="font-mono text-xs text-muted-foreground"
          >
            {{ displayTotal }}
          </span>
        </div>

        <div
          v-if="loading || groups.length > 0"
          class="inline-flex items-center rounded-[10px] border bg-card p-0.5 shadow-xs"
        >
          <button
            type="button"
            class="inline-flex h-7.5 items-center gap-1.5 rounded-[8px] px-2.5 text-xs font-semibold transition-colors"
            :class="!isTableView ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:text-foreground'"
            :aria-pressed="!isTableView"
            @click="setViewMode('grid')"
          >
            <LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('prism.viewCard') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex h-7.5 items-center gap-1.5 rounded-[8px] px-2.5 text-xs font-semibold transition-colors"
            :class="isTableView ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:text-foreground'"
            :aria-pressed="isTableView"
            @click="setViewMode('list')"
          >
            <List class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('prism.viewTable') }}</span>
          </button>
        </div>
      </div>

      <!-- 结果区：加载/空态切换时锁住上一屏高度，避免浏览器把滚动位置夹上去 -->
      <div ref="resultsRef" :style="resultsHeightStyle">
      <!-- 骨架屏：仅首次加载显示；之后切分类（包括空分类互切）保留当前结果区，避免空态→骨架→空态闪动 -->
      <div
        v-if="loading && !hasLoadedOnce"
        :class="isTableView ? 'prism-card overflow-hidden rounded-[16px] bg-card' : gridClass"
        aria-hidden="true"
      >
        <template v-if="isTableView">
          <div v-for="i in 8" :key="i" class="flex items-center gap-3.5 border-b px-5 py-3.5 last:border-b-0">
            <div class="h-10 w-10 shrink-0 rounded-[10px] theme-skeleton"></div>
            <div class="h-4 w-1/3 rounded theme-skeleton"></div>
            <div class="ml-auto h-5 w-20 rounded theme-skeleton"></div>
          </div>
        </template>
        <div v-for="i in 6" v-else :key="i" class="prism-card rounded-[16px] bg-card p-4.5">
          <div class="flex items-start gap-3.5">
            <div class="h-12 w-12 shrink-0 rounded-[12px] theme-skeleton"></div>
            <div class="min-w-0 flex-1 space-y-2">
              <div class="h-3 w-20 rounded theme-skeleton"></div>
              <div class="h-4 w-4/5 rounded theme-skeleton"></div>
            </div>
          </div>
          <div class="mt-3.5 h-3.5 w-full rounded theme-skeleton"></div>
          <div class="mt-2 h-3.5 w-2/3 rounded theme-skeleton"></div>
          <div class="mt-5 flex items-center justify-between border-t pt-3.5">
            <div class="h-6 w-20 rounded theme-skeleton"></div>
            <div class="h-8 w-20 rounded-[9px] theme-skeleton"></div>
          </div>
        </div>
      </div>

      <!-- 真实商品分组展示（统一分组标题，内部按视图模式切换规格横表或精密卡片网格） -->
      <template v-else-if="groups.length > 0">
        <section
          v-for="group in groups"
          :key="group.categoryId ?? 'uncategorized'"
          :class="[isTableView ? 'mb-8 last:mb-0' : 'mb-9 last:mb-0', loading ? 'pointer-events-none' : '']"
        >
          <div
            v-if="groups.length > 1 || !selectedCategory"
            class="flex items-center justify-between gap-3"
            :class="isTableView ? 'mb-3' : 'mb-3.5'"
          >
            <div class="flex min-w-0 items-center gap-2">
              <img
                v-if="group.categoryIcon"
                :src="getImageUrl(group.categoryIcon)"
                alt=""
                loading="lazy"
                class="h-6 w-6 shrink-0 theme-logo-mark object-cover"
              />
              <span
                v-else
                class="prism-stage grid h-6 w-6 shrink-0 place-items-center theme-logo-mark text-xs font-bold text-[hsl(var(--h)_48%_var(--at-glyph-l))]"
                :style="{ '--h': placeholderHue(group.categoryId ?? group.categoryName) }"
              >
                {{ Array.from(group.categoryName)[0] }}
              </span>
              <h3 class="truncate text-[15.5px] font-bold tracking-[-0.015em] text-foreground">
                {{ group.categoryName }}
              </h3>
              <span class="font-mono text-xs text-muted-foreground">{{ group.products.length }}</span>
            </div>
            <button
              v-if="group.categoryId && selectedCategory !== group.categoryId"
              type="button"
              class="inline-flex shrink-0 items-center gap-0.5 text-xs font-semibold text-muted-foreground transition-colors hover:text-primary"
              @click="selectCategoryFromGroup(group.categoryId)"
            >
              <span>{{ t('home.featured.viewAll') }}</span>
              <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>

          <div v-if="isTableView" class="prism-card overflow-hidden rounded-[16px] bg-card">
            <div
              class="hidden items-center gap-x-4 border-b bg-secondary/50 px-5 py-2.5 text-[12px] font-semibold tracking-[0.02em] text-muted-foreground"
              :class="prismRowColsClass"
              aria-hidden="true"
            >
              <span>{{ t('bottomNav.products') }}</span>
              <span>{{ t('productDetail.fulfillmentLabel') }}</span>
              <span>{{ t('quickBuy.stock') }}</span>
              <span class="text-right">{{ t('products.price') }}</span>
              <span></span>
            </div>
            <div>
              <PrismProductCard
                v-for="product in group.products"
                :key="product.id"
                :product="product"
                :category-name="group.categoryName"
                row
                @click="goToProduct"
                @quick-buy="openQuickBuy"
              />
            </div>
          </div>

          <div v-else :class="gridClass">
            <PrismProductCard
              v-for="product in group.products"
              :key="product.id"
              :product="product"
              :category-name="group.categoryName"
              @click="goToProduct"
              @quick-buy="openQuickBuy"
            />
          </div>
        </section>

        <div
          v-if="hasMore"
          ref="loadMoreRef"
          class="flex h-12 items-center justify-center"
          role="status"
        >
          <span v-if="loadingMore" class="text-xs text-muted-foreground">{{ t('common.loading') }}</span>
        </div>
      </template>

      <PrismEmptyState
        v-else
        size="page"
        :icon="(searchQuery || selectedCategory) ? 'search' : 'package'"
        :title="(searchQuery || selectedCategory) ? t('products.emptyFiltered') : t('products.empty')"
        :description="(searchQuery || selectedCategory) ? t('emptyState.catalogFilteredHint') : t('emptyState.catalogHint')"
      >
        <template v-if="searchQuery || selectedCategory" #action>
          <Button variant="secondary" class="rounded-[10px]" @click="clearSearch(); selectCategory(null)">
            {{ t('products.clearFilters') }}
          </Button>
        </template>
      </PrismEmptyState>
      </div>
        </div>
      </div>
    </div>

    <ProductQuickBuy
      v-if="quickBuyProduct"
      :product="quickBuyProduct"
      :visible="quickBuyVisible"
      @update:visible="quickBuyVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronRight, Image as ImageIcon, LayoutGrid, List, Search, X } from 'lucide-vue-next'
import { getImageUrl, placeholderHue } from '../../../utils/image'
import { productAPI } from '../../../api'
import { useLocalized } from '../../../composables/useProduct'
import { useProductList } from '../../../composables/useProductList'
import { useProductListGroups } from '../../../composables/useProductListGroups'
import { useContentHeightLock } from '../../../composables/useContentHeightLock'
import { useFooterConfig } from '../../../features/navigation/useFooterConfig'
import { useAppStore } from '../../../stores/app'
import PrismProductCard, { prismRowColsClass } from './PrismProductCard.vue'
import PrismMobileCategoryDock from './PrismMobileCategoryDock.vue'
import ProductQuickBuy from './ProductQuickBuy.vue'
import PrismEmptyState from './PrismEmptyState.vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{
  homeRouteName?: string
  layout?: 'grid' | 'list'
  /** 商品列表独立页使用紧凑搜索中枢头部 */
  compactHero?: boolean
  /** 分类选择只做本地筛选，不跳转分类页（Prism 首页使用） */
  inlineCategories?: boolean
  /** 可选自定义主标题（默认读取站点品牌名或商品页标题） */
  heading?: string
}>(), {
  homeRouteName: 'home',
  layout: 'list',
  compactHero: false,
  inlineCategories: false,
  heading: '',
})

const emit = defineEmits<{
  categoryName: [name: string]
}>()

const router = useRouter()
const { t, locale } = useI18n()
const appStore = useAppStore()
const { brandSiteName } = useFooterConfig()
const shelfRef = ref<HTMLElement | null>(null)
const resultsRef = ref<HTMLElement | null>(null)
const subnavStripRef = ref<HTMLElement | null>(null)
const subnavCardRef = ref<HTMLElement | null>(null)
const categoryRailRef = ref<HTMLElement | null>(null)
/** 手机端分类码头占用的滚动避让高度（72 顶距 + 52/86 卡高 + 12 间距） */
let mobileDockOffset = 0
/** 左栏顶部跟随二级带：二级带尚未吸顶时，一级卡片不允许超过它 */
let railTopFrame = 0
const syncRailStickyTop = () => {
  if (railTopFrame) return
  railTopFrame = requestAnimationFrame(() => {
    railTopFrame = 0
    const rail = categoryRailRef.value
    if (!rail) return
    const desktop = window.matchMedia('(min-width: 1280px)').matches
    const card = subnavCardRef.value
    if (!desktop || !card || !showSubnav.value) {
      rail.style.removeProperty('--prism-rail-top')
      return
    }
    const top = Math.max(82, Math.round(card.getBoundingClientRect().top))
    rail.style.setProperty('--prism-rail-top', `${top}px`)
  })
}
/** 二级带出现后，翻页/分类切换的落点要额外避让它的高度 */
const subnavOpen = ref(false)
const {
  lockedHeight: resultsLockedHeight,
  hold: holdResultsHeight,
  release: releaseResultsHeight,
  style: resultsHeightStyle,
} = useContentHeightLock(resultsRef)
let hadResultsBeforeLoad = false
/** 首次加载完成后不再用骨架屏替换结果区，空分类之间切换保留空态本身 */
const hasLoadedOnce = ref(false)
const searchInputRef = ref<HTMLInputElement | null>(null)
const { getLocalizedText } = useLocalized()

const {
  loading,
  loadingMore,
  products,
  selectedCategory,
  searchQuery,
  total,
  categoryGroups,
  categoryMap,
  hasMore,
  selectCategory,
  loadMore,
  clearSearch,
  onSearch,
  initialize,
  cleanup,
} = useProductList({
  pageSize: 24,
  infinite: true,
  homeRouteName: props.homeRouteName,
  syncCategoryToRoute: !props.inlineCategories,
  syncCategoryToQuery: props.inlineCategories,
  getScrollTop: () => Math.max(0, (shelfRef.value?.getBoundingClientRect().top ?? 0) + window.scrollY - (92 + (subnavOpen.value && window.matchMedia('(min-width: 1280px)').matches ? 98 : 0) + mobileDockOffset)),
})

const groups = useProductListGroups(products, categoryMap, categoryGroups)
const displayTotal = computed(() => total.value || products.value.length)
const loadMoreRef = ref<HTMLElement | null>(null)
let loadMoreObserver: IntersectionObserver | null = null

/** 商品列表改为连续滚动：底部哨兵进入预加载区时自动追加下一页。 */
watch(hasMore, async (more) => {
  await nextTick()
  loadMoreObserver?.disconnect()
  loadMoreObserver = null
  if (!more || !loadMoreRef.value || typeof IntersectionObserver === 'undefined') return
  loadMoreObserver = new IntersectionObserver((entries) => {
    if (entries.some((entry) => entry.isIntersecting)) loadMore()
  }, { rootMargin: '600px 0px' })
  loadMoreObserver.observe(loadMoreRef.value)
})

/**
 * 加载期间撑住上一屏结果高度；加载完成后：
 * - 有结果：正常释放，列表位置不变
 * - 空结果：先平滑落到结果区标题，再延迟释放高度，避免浏览器把页面夹到半空
 */
watch(loading, async (isLoading, wasLoading) => {
  if (isLoading && !wasLoading) {
    hadResultsBeforeLoad = groups.value.length > 0
    if (hadResultsBeforeLoad) holdResultsHeight()
    return
  }
  if (!isLoading && wasLoading) {
    hasLoadedOnce.value = true
    const becameEmpty = hadResultsBeforeLoad && groups.value.length === 0
    hadResultsBeforeLoad = false
    await nextTick()
    if (becameEmpty) {
      // 先算出空态真实高度下的最大可滚动值，把视口平滑移到「结果区标题」，
      // 到达后再释放高度锁，避免释放瞬间浏览器二次夹取（空态先落地，再收高度）。
      const locked = resultsLockedHeight.value
      const actualHeight = (resultsRef.value?.firstElementChild as HTMLElement | null)?.getBoundingClientRect().height ?? 0
      const finalMaxScroll = Math.max(
        0,
        document.documentElement.scrollHeight - locked + actualHeight - window.innerHeight,
      )
      const shelfTop = Math.max(0, (shelfRef.value?.getBoundingClientRect().top ?? 0) + window.scrollY - 96)
      const target = Math.min(shelfTop, finalMaxScroll)
      // 已经在结果区上方或正好在目标位置时，不主动向下滚，只收掉临时高度
      if (window.scrollY <= target + 2) {
        releaseResultsHeight()
        return
      }
      const startedAt = performance.now()
      const settle = () => {
        if (Math.abs(window.scrollY - target) <= 2 || performance.now() - startedAt > 700) {
          releaseResultsHeight()
          return
        }
        requestAnimationFrame(settle)
      }
      window.scrollTo({ top: target, behavior: 'smooth' })
      requestAnimationFrame(settle)
      return
    }
    releaseResultsHeight()
  }
})

// 用户选择优先；没有本地选择时才跟随后台 template_mode
type CatalogViewMode = 'grid' | 'list'

const PRODUCTS_VIEW_MODE_KEY = 'prism:catalog:view-mode:products'

function readStoredProductsViewMode(): CatalogViewMode | null {
  // 只让 /products 分类页使用持久化；Prism 首页不读不写
  if (!props.compactHero || typeof window === 'undefined') return null
  try {
    const value = window.localStorage.getItem(PRODUCTS_VIEW_MODE_KEY)
    return value === 'grid' || value === 'list' ? value : null
  } catch {
    return null
  }
}

function persistProductsViewMode(value: CatalogViewMode) {
  if (!props.compactHero || typeof window === 'undefined') return
  try {
    window.localStorage.setItem(PRODUCTS_VIEW_MODE_KEY, value)
  } catch {
    // 隐私模式 / 存储不可写时，保留本次会话内切换即可
  }
}

const viewMode = ref<CatalogViewMode>(
  readStoredProductsViewMode() ?? props.layout,
)

function setViewMode(value: CatalogViewMode) {
  viewMode.value = value
  persistProductsViewMode(value)
}

// 后台默认值变化时，只在用户尚未形成本地偏好时跟随
watch(() => props.layout, (val) => {
  if (!props.compactHero || readStoredProductsViewMode() === null) {
    viewMode.value = val
  }
})
const isTableView = computed(() => viewMode.value === 'list')

const gridClass = 'grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3'

const heroHeadline = computed(() => {
  if (props.heading) return props.heading
  if (!props.compactHero) return brandSiteName.value
  const category = selectedCategory.value ? categoryMap.value.get(selectedCategory.value) : undefined
  return category ? getLocalizedText(category.name) : t('nav.products')
})

interface ProductCenterCardRaw {
  enabled?: boolean
  title?: Record<string, string>
  description?: Record<string, string>
  image?: string
  link_type?: string
  url?: string
  target?: string
  display_mode?: string
}

const productCenterCard = computed(() => {
  const raw = (appStore.config as Record<string, unknown> | null | undefined)?.product_center_card_config as ProductCenterCardRaw | undefined
  if (!raw || raw.enabled === false) return null
  const title = String(raw.title?.[locale.value] || raw.title?.['zh-CN'] || '').trim()
  if (!title) return null
  const url = String(raw.url || '/products').trim()
  const external = raw.link_type === 'external' || /^([a-z][a-z0-9+.-]*:)?\/\//i.test(url)
  const path = external || url.startsWith('/') ? url : `/${url}`
  const displayMode = raw.display_mode === 'desktop' || raw.display_mode === 'mobile' ? raw.display_mode : 'all'
  return {
    title,
    description: String(raw.description?.[locale.value] || raw.description?.['zh-CN'] || '').trim(),
    image: String(raw.image || '').trim(),
    path,
    external,
    target: raw.target === '_blank' ? '_blank' : '_self',
    displayClass: displayMode === 'mobile' ? 'flex lg:hidden' : displayMode === 'desktop' ? 'hidden lg:flex' : 'flex',
  }
})

const activeGroup = computed(() => {
  const id = selectedCategory.value
  if (!id) return undefined
  return categoryGroups.value.find((group) => group.id === id || group.children.some((child) => child.id === id))
})

const selectedName = computed(() => {
  const category = selectedCategory.value ? categoryMap.value.get(selectedCategory.value) : undefined
  return category ? getLocalizedText(category.name) : ''
})
watch(selectedName, (name) => emit('categoryName', name))

const railQuery = ref('')
const filteredCategoryGroups = computed(() => {
  const keyword = railQuery.value.trim().toLocaleLowerCase()
  if (!keyword) return categoryGroups.value
  return categoryGroups.value.filter((group) => {
    const labels = [getLocalizedText(group.name), ...group.children.map((child) => getLocalizedText(child.name))]
    return labels.some((label) => label.toLocaleLowerCase().includes(keyword))
  })
})

const showSubnav = computed(() => Boolean(activeGroup.value && activeGroup.value.children.length > 0))
/** 分类切换后的落点要避开手机端吸顶码头：72 顶距 + 卡高 + 12 间距 */
const syncMobileDockOffset = () => {
  mobileDockOffset = window.matchMedia('(min-width: 1280px)').matches
    ? 0
    : 72 + (showSubnav.value ? 86 : 52) + 12
}
watch(showSubnav, syncMobileDockOffset, { immediate: true })
/** 只按真实宽度判断：芯片总宽超过二级带可用宽度才折成第二行 */
const subnavMultiline = ref(false)
const measureSubnavLayout = async () => {
  await nextTick()
  if (!window.matchMedia('(min-width: 1280px)').matches) {
    subnavMultiline.value = false
    return
  }
  const strip = subnavStripRef.value
  if (!strip) {
    subnavMultiline.value = false
    return
  }
  const chips = Array.from(strip.querySelectorAll<HTMLElement>('.prism-subnav-chip'))
  if (!chips.length) {
    subnavMultiline.value = false
    return
  }
  const style = getComputedStyle(strip)
  const paddingX = (parseFloat(style.paddingLeft) || 0) + (parseFloat(style.paddingRight) || 0)
  const gap = parseFloat(style.columnGap || '') || parseFloat(style.gap || '') || 0
  const available = Math.max(0, strip.clientWidth - paddingX)
  const needed = chips.reduce((sum, chip) => sum + chip.getBoundingClientRect().width, 0) + gap * Math.max(0, chips.length - 1)
  subnavMultiline.value = needed > available + 0.5
}
watch(showSubnav, async (open) => {
  subnavOpen.value = open
  if (open) {
    await measureSubnavLayout()
  } else {
    subnavMultiline.value = false
  }
  await nextTick()
  syncRailStickyTop()
}, { immediate: true })
watch(
  () => [activeGroup.value?.id, activeGroup.value?.children.length, locale.value] as const,
  async () => {
    await measureSubnavLayout()
    await nextTick()
    syncRailStickyTop()
  },
  { flush: 'post' },
)

/** 左侧分类栏与二级带的真实数量；接口不可用时只是不显示数字，不影响筛选。 */
const allProductsTotal = ref(0)
const categoryCounts = ref<Record<number, number>>({})
const categoryCountsReady = ref(false)
const childCategoryCounts = ref<Record<number, number>>({})
const categoryCount = (id: number) => categoryCounts.value[id] ?? 0
let categoryCountRequest = 0
let childCountRequest = 0
const readProductTotal = (response: any) => Number(response?.data?.pagination?.total ?? 0)
const loadCategoryCounts = async () => {
  const groups = categoryGroups.value
  if (!groups.length) return
  const request = ++categoryCountRequest
  categoryCountsReady.value = false
  try {
    const [allResponse, ...groupResponses] = await Promise.all([
      productAPI.list({ page: 1, page_size: 1 }),
      ...groups.map((group) => productAPI.list({ page: 1, page_size: 1, category_id: group.id })),
    ])
    if (request !== categoryCountRequest) return
    allProductsTotal.value = readProductTotal(allResponse)
    const nextCounts: Record<number, number> = {}
    groups.forEach((group, index) => {
      nextCounts[group.id] = readProductTotal(groupResponses[index])
    })
    categoryCounts.value = nextCounts
    categoryCountsReady.value = true
  } catch (error) {
    if (request === categoryCountRequest) console.warn('Failed to load category counts:', error)
  }
}
/** 二级分类数量按需加载：打开对应一级或分类面板时才请求，避免首屏 17 个并发请求 */
const loadChildCategoryCounts = async (groupId: number) => {
  const group = categoryGroups.value.find((item) => item.id === groupId)
  if (!group?.children.length) return
  const missing = group.children.filter((child) => childCategoryCounts.value[child.id] === undefined)
  if (!missing.length) return
  const request = ++childCountRequest
  try {
    const responses = await Promise.all(
      missing.map((child) => productAPI.list({ page: 1, page_size: 1, category_id: child.id })),
    )
    if (request !== childCountRequest) return
    const nextCounts = { ...childCategoryCounts.value }
    missing.forEach((child, index) => {
      nextCounts[child.id] = readProductTotal(responses[index])
    })
    childCategoryCounts.value = nextCounts
  } catch (error) {
    if (request === childCountRequest) console.warn('Failed to load child category counts:', error)
  }
}
watch(categoryGroups, (groups) => {
  if (!groups.length) {
    categoryCountRequest += 1
    childCountRequest += 1
    categoryCounts.value = {}
    childCategoryCounts.value = {}
    allProductsTotal.value = 0
    categoryCountsReady.value = false
    return
  }
  void loadCategoryCounts()
}, { immediate: true })
watch(() => activeGroup.value?.id, (id) => {
  if (id) void loadChildCategoryCounts(id)
}, { immediate: true })


const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)
const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyVisible.value = true
}

const goToProduct = (slug: string) => {
  router.push(`/products/${slug}`)
}

// 点某个分类区块的「查看全部商品」：切到该分类并落到商品列表标题，而不是页面最顶
const selectCategoryFromGroup = (categoryId: number) => {
  selectCategory(categoryId)
  // 分类页现在是静切换（不重挂），路由滚动处理完后直接落到列表标题
  window.setTimeout(() => {
    shelfRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }, 160)
}

const focusSearchInput = () => {
  searchInputRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  searchInputRef.value?.focus()
}

onMounted(() => {
  initialize()
  window.addEventListener('prism:focus-search', focusSearchInput)
  window.addEventListener('resize', measureSubnavLayout)
  window.addEventListener('resize', syncRailStickyTop)
  window.addEventListener('resize', syncMobileDockOffset)
  window.addEventListener('scroll', syncRailStickyTop, { passive: true })
  void nextTick(() => syncRailStickyTop())
  void document.fonts?.ready.then(() => {
    void measureSubnavLayout()
    syncRailStickyTop()
  })
  if (history.state?.focusSearch) {
    // 消费一次性聚焦意图，防止刷新或后退时重复触发
    history.replaceState({ ...history.state, focusSearch: false }, '')
    void nextTick(() => focusSearchInput())
  }
})

onUnmounted(() => {
  cleanup()
  loadMoreObserver?.disconnect()
  loadMoreObserver = null
  window.removeEventListener('prism:focus-search', focusSearchInput)
  window.removeEventListener('resize', measureSubnavLayout)
  window.removeEventListener('resize', syncRailStickyTop)
  window.removeEventListener('resize', syncMobileDockOffset)
  window.removeEventListener('scroll', syncRailStickyTop)
  if (railTopFrame) cancelAnimationFrame(railTopFrame)
})
</script>

<style scoped>
.at-search::-webkit-search-cancel-button {
  display: none;
}

/* ---- 桌面端：左侧常驻分类栏 + 920px 内容列 ---- */
.prism-catalog-layout {
  display: block;
}

.prism-category-rail {
  display: none;
}

.prism-rail-card {
  display: flex;
  max-height: calc(100vh - var(--prism-rail-top, 82px) - 20px);
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--ui-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 92%, transparent);
  box-shadow: var(--at-shadow-card);
  -webkit-backdrop-filter: blur(22px) saturate(1.45);
  backdrop-filter: blur(22px) saturate(1.45);
}

.prism-rail-head {
  flex: 0 0 auto;
  padding: 18px 16px 12px;
}

.prism-rail-title {
  margin: 0;
  color: var(--ui-text-primary);
  font-size: 18px;
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.045em;
}

.prism-rail-total {
  display: inline-flex;
  height: 20px;
  align-items: center;
  padding: 0 7px;
  border-radius: 999px;
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 8.5px;
  font-weight: 700;
  white-space: nowrap;
}

.prism-rail-hint {
  margin: 5px 0 0;
  color: var(--ui-text-muted);
  font-size: 12px;
  line-height: 1.35;
}

.prism-rail-search {
  display: flex;
  height: 34px;
  flex: 0 0 auto;
  align-items: center;
  gap: 7px;
  margin: 0 12px 8px;
  padding: 0 9px;
  border: 1px solid var(--ui-border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 78%, transparent);
  color: var(--ui-text-muted);
  transition: border-color 160ms ease, background 160ms ease;
}

.prism-rail-search:focus-within {
  border-color: color-mix(in srgb, var(--ui-accent) 48%, transparent);
  background: var(--ui-bg-elevated);
}

.prism-rail-search input::-webkit-search-cancel-button {
  display: none;
}

.prism-rail-list {
  min-height: 0;
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 8px;
  scrollbar-width: thin;
}

.prism-rail-row {
  display: flex;
  width: 100%;
  height: 44px;
  align-items: center;
  gap: 9px;
  padding: 0 9px;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--ui-text-secondary);
  font-size: 12px;
  font-weight: 600;
  text-align: left;
  transition: background 180ms ease, color 180ms ease, border-radius 180ms ease;
}

.prism-rail-row:hover {
  background: var(--ui-bg-soft);
}

.prism-rail-row.is-active {
  border-radius: 999px;
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  font-weight: 750;
  box-shadow: none;
}

.prism-rail-row.is-active:hover {
  background: var(--ui-accent-soft);
}

.prism-rail-ico {
  display: grid;
  width: 24px;
  height: 24px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 7px;
  background: var(--ui-bg-soft);
  object-fit: cover;
}

.prism-rail-ico.all {
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
}

.prism-rail-ico-fallback {
  color: hsl(var(--h) 48% 38%);
  font-size: 10px;
  font-weight: 800;
  background: hsl(var(--h) 52% 91%);
}

.prism-rail-name {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prism-rail-count {
  margin-left: auto;
  color: var(--ui-text-muted);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 10px;
  font-weight: 600;
}

.prism-rail-row.is-active .prism-rail-count {
  color: color-mix(in srgb, var(--ui-accent) 72%, var(--ui-text-muted));
}

.prism-rail-empty {
  margin: 10px 8px;
  color: var(--ui-text-muted);
  font-size: 10px;
  line-height: 1.5;
  text-align: center;
}

/* ---- 二级分类带：56px 单行 / 88px 双行，外层 16px ---- */
.prism-subnav {
  --subnav-height: 56px;
  position: sticky;
  top: 72px;
  z-index: 30;
  max-height: var(--subnav-height);
  overflow: hidden;
  margin: 32px 0 14px;
  border-radius: 16px;
  box-shadow: 0 16px 38px rgba(30, 25, 55, 0.12), 0 2px 6px rgba(30, 25, 55, 0.04);
  transition: max-height 300ms cubic-bezier(0.22, 0.8, 0.24, 1);
}

.prism-subnav.is-multiline {
  --subnav-height: 88px;
}

.prism-subnav-card {
  display: flex;
  width: 100%;
  height: 56px;
  align-items: stretch;
  overflow: hidden;
  border: 1px solid var(--ui-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 94%, transparent);
  -webkit-backdrop-filter: blur(22px) saturate(1.45);
  backdrop-filter: blur(22px) saturate(1.45);
  transform-origin: top center;
  transition: height 300ms cubic-bezier(0.22, 0.8, 0.24, 1), transform 340ms cubic-bezier(0.22, 0.8, 0.24, 1), opacity 240ms ease;
}

.prism-subnav-card.is-multiline {
  height: 88px;
}

.prism-subnav-parent {
  position: relative;
  display: flex;
  flex: 0 0 220px;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 0 16px;
}

.prism-subnav-parent::after {
  position: absolute;
  top: 50%;
  right: 0;
  width: 1px;
  height: 24px;
  background: var(--ui-border);
  content: "";
  transform: translateY(-50%);
}

.prism-subnav-card.is-multiline .prism-subnav-parent::after {
  top: 14px;
  bottom: 14px;
  height: auto;
  transform: none;
}

.prism-subnav-parent-icon {
  display: grid;
  width: 24px;
  height: 24px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 7px;
  background: var(--ui-bg-soft);
  object-fit: cover;
}

.prism-subnav-parent-fallback {
  color: hsl(var(--h) 48% 38%);
  font-size: 10px;
  font-weight: 800;
  background: hsl(var(--h) 52% 91%);
}

.prism-subnav-parent-name {
  min-width: 0;
  overflow: hidden;
  color: var(--ui-text-primary);
  font-size: 12.5px;
  font-weight: 800;
  letter-spacing: -0.01em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.prism-subnav-parent-count {
  flex: 0 0 auto;
  color: var(--ui-text-muted);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 10.5px;
  font-weight: 600;
}

.prism-subnav-strip {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  justify-content: flex-start;
  gap: 6px;
  overflow: hidden;
  padding: 0 14px;
}

.prism-subnav-card.is-multiline .prism-subnav-strip {
  flex-wrap: wrap;
  align-content: center;
  row-gap: 4px;
  padding: 0 14px;
  overflow-y: hidden;
}

.prism-subnav-chip {
  display: inline-flex;
  height: 34px;
  flex: 0 0 auto;
  align-items: center;
  gap: 6px;
  padding: 0 11px;
  border: 0;
  border-radius: 9px;
  background: transparent;
  color: var(--ui-text-secondary);
  font-size: 12px;
  font-weight: 650;
  white-space: nowrap;
  transition: background 160ms ease, color 160ms ease, border-radius 180ms ease, box-shadow 180ms ease;
}

.prism-subnav-chip:hover {
  background: var(--ui-bg-soft);
}

.prism-subnav-chip.is-active {
  border-radius: 999px;
  background: var(--ui-accent);
  color: var(--ui-text-on-accent);
  box-shadow: 0 6px 15px color-mix(in srgb, var(--ui-accent) 25%, transparent);
}

.prism-subnav-chip-icon {
  width: 16px;
  height: 16px;
  flex: 0 0 auto;
  border-radius: 4px;
}

/* 出现 / 退出：高度 + 位移 + 透明度，避免生硬跳变 */
.prism-subnav-enter-active,
.prism-subnav-leave-active {
  overflow: hidden;
  transition: max-height 340ms cubic-bezier(0.22, 0.8, 0.24, 1), margin-top 340ms cubic-bezier(0.22, 0.8, 0.24, 1), margin-bottom 340ms cubic-bezier(0.22, 0.8, 0.24, 1), opacity 240ms ease;
}

.prism-subnav-enter-from,
.prism-subnav-leave-to {
  max-height: 0;
  /* 顶部基线不参与过渡：两张卡都固定在 32px，只让二级带向下展开 */
  margin-top: 32px;
  margin-bottom: 0;
  opacity: 0;
}

.prism-subnav-enter-from .prism-subnav-card,
.prism-subnav-leave-to .prism-subnav-card {
  opacity: 0;
  transform: scale(0.985);
}

.prism-subnav-enter-to,
.prism-subnav-leave-from {
  max-height: var(--subnav-height);
  opacity: 1;
}

@media (min-width: 1280px) {
  .prism-catalog-layout {
    display: grid;
    grid-template-columns: 238px minmax(0, 1fr);
    gap: 42px;
    align-items: start;
  }

  .prism-category-rail {
    position: sticky;
    top: var(--prism-rail-top, 82px);
    display: block;
    align-self: start;
    margin-top: 32px;
    max-height: calc(100vh - var(--prism-rail-top, 82px) - 20px);
  }

  .prism-subnav {
    /* 吸顶时与左侧一级分类卡片共用同一顶部基线 */
    top: 82px;
  }
}

@media (max-width: 640px) {
  .prism-subnav {
    top: 72px;
    margin-top: 10px;
    margin-bottom: 12px;
  }

  .prism-subnav-parent {
    flex-basis: 132px;
    padding: 0 10px;
  }

  .prism-subnav-chip {
    height: 30px;
    padding: 0 8px;
    font-size: 9.5px;
  }

  .prism-subnav-card.is-multiline .prism-subnav-strip {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    overflow-x: auto;
    overflow-y: hidden;
    padding: 0 10px;
  }

  .prism-subnav.is-multiline {
    --subnav-height: 56px;
  }

  .prism-subnav-card.is-multiline {
    height: 56px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .prism-subnav,
  .prism-subnav-card,
  .prism-subnav-chip,
  .prism-rail-row {
    transition: none !important;
  }
}
</style>
