<template>
  <div>
    <div class="at-container-wide mx-auto w-full px-4 sm:px-6">
      <!-- 顶部搜索与 Banner/最新动态：保持原版全宽，不受下方分类栏挤压 -->
      <section class="mx-auto max-w-[780px] text-center" :class="compactHero ? 'pb-5 pt-2 sm:pb-7' : 'pb-4 pt-4 sm:pb-7 sm:pt-0'">
        <h1
          v-if="compactHero"
          class="at-h1 text-foreground"
        >
          {{ heroHeadline }}
        </h1>

        <!-- 命令面板风格大搜索输入框 -->
        <div
          class="prism-search-hub mx-auto flex max-w-[640px] items-center gap-2.5 rounded-[16px] px-3.5 py-1.5"
          :class="compactHero ? 'mt-4 sm:mt-6' : 'mt-4 sm:mt-7'"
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

      <div class="atelier-catalog-layout">
        <aside
          v-if="categoryGroups.length > 0"
          ref="categoryRailRef"
          class="atelier-category-rail"
          :aria-label="t('products.categoryLabel')"
        >
          <div class="atelier-rail-card">
            <div class="atelier-rail-head">
              <div class="flex min-w-0 items-center gap-2">
                <h2 class="atelier-rail-title">{{ t('atelier.categoryRailTitle') }}</h2>
                <span v-if="allProductsTotal > 0" class="atelier-rail-total">
                  {{ t('atelier.categoryItemCount', { n: allProductsTotal }) }}
                </span>
              </div>
              <p class="atelier-rail-hint">{{ t('atelier.categoryRailHint') }}</p>
            </div>

            <label class="atelier-rail-search">
              <Search class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
              <input
                v-model="railQuery"
                type="search"
                class="min-w-0 flex-1 border-0 bg-transparent text-[12px] text-foreground outline-none placeholder:text-muted-foreground"
                :placeholder="t('atelier.categoryRailSearch')"
                :aria-label="t('atelier.categoryRailSearch')"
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

            <div class="atelier-rail-list">
              <button
                type="button"
                class="atelier-rail-row"
                :class="{ 'is-active': selectedCategory === null }"
                :aria-pressed="selectedCategory === null"
                @click="selectCategory(null)"
              >
                <span class="atelier-rail-ico all"><LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" /></span>
                <span class="atelier-rail-name">{{ t('products.allCategories') }}</span>
                <span v-if="allProductsTotal > 0" class="atelier-rail-count">{{ allProductsTotal }}</span>
              </button>

              <button
                v-for="group in filteredCategoryGroups"
                :key="group.id"
                type="button"
                class="atelier-rail-row"
                :class="{ 'is-active': activeGroup?.id === group.id }"
                :aria-pressed="activeGroup?.id === group.id"
                @click="selectCategory(group.id)"
              >
                <img
                  v-if="group.icon"
                  :src="getImageUrl(group.icon)"
                  alt=""
                  loading="lazy"
                  class="atelier-rail-ico object-cover"
                />
                <span
                  v-else
                  class="atelier-rail-ico atelier-rail-ico-fallback"
                  :style="{ '--h': placeholderHue(group.id) }"
                >
                  {{ Array.from(getLocalizedText(group.name))[0] }}
                </span>
                <span class="atelier-rail-name">{{ getLocalizedText(group.name) }}</span>
                <span v-if="categoryCount(group.id) > 0" class="atelier-rail-count">{{ categoryCount(group.id) }}</span>
              </button>

              <p v-if="railQuery && filteredCategoryGroups.length === 0" class="atelier-rail-empty">
                {{ t('atelier.categoryRailEmpty') }}
              </p>
            </div>
          </div>
        </aside>

        <div class="atelier-catalog-content min-w-0">
      <!-- 真实一级分类快捷胶囊带：仅将位置移动到公告下方，胶囊样式与原版完全一致 -->
      <nav
        v-if="categoryGroups.length > 0"
        class="mt-4 flex flex-wrap items-center justify-center gap-2 xl:hidden"
        :aria-label="t('products.categoryLabel')"
      >
        <button
          type="button"
          class="inline-flex h-8.5 items-center gap-1.5 rounded-full border px-3.5 text-xs font-semibold transition-all focus-visible:outline-2 focus-visible:outline-primary"
          :class="selectedCategory === null
            ? 'border-primary bg-primary text-primary-foreground shadow-xs'
            : 'bg-card text-muted-foreground hover:border-primary/40 hover:text-foreground'"
          :aria-pressed="selectedCategory === null"
          @click="selectCategory(null)"
        >
          <LayoutGrid class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
          <span>{{ t('products.allCategories') }}</span>
        </button>

        <button
          v-for="group in categoryGroups"
          :key="group.id"
          type="button"
          class="inline-flex h-8.5 items-center gap-1.5 rounded-full border px-3.5 text-xs font-semibold transition-all focus-visible:outline-2 focus-visible:outline-primary"
          :class="activeGroup?.id === group.id
            ? 'border-primary bg-primary text-primary-foreground shadow-xs'
            : 'bg-card text-muted-foreground hover:border-primary/40 hover:text-foreground'"
          :aria-pressed="activeGroup?.id === group.id"
          @click="selectCategory(group.id)"
        >
          <img
            v-if="group.icon"
            :src="getImageUrl(group.icon)"
            alt=""
            loading="lazy"
            class="h-4 w-4 shrink-0 theme-logo-mark object-cover"
          />
          <span class="max-w-[10rem] truncate">{{ getLocalizedText(group.name) }}</span>
        </button>
      </nav>

      <!-- 二级分类带：仅当前一级分类真实存在子类时出现，进入/退出做高度与位移过渡 -->
      <Transition
        name="atelier-subnav"
        @after-enter="syncRailStickyTop"
        @after-leave="syncRailStickyTop"
      >
        <div
          v-if="activeGroup && activeGroup.children.length > 0"
          class="atelier-subnav hidden xl:block"
          :class="{ 'is-multiline': subnavMultiline }"
          role="navigation"
          :aria-label="t('products.categoryLabel')"
        >
          <div ref="subnavCardRef" class="atelier-subnav-card" :class="{ 'is-multiline': subnavMultiline }">
            <div class="atelier-subnav-parent">
              <img
                v-if="activeGroup.icon"
                :src="getImageUrl(activeGroup.icon)"
                alt=""
                loading="lazy"
                class="atelier-subnav-parent-icon object-cover"
              />
              <span
                v-else
                class="atelier-subnav-parent-icon atelier-subnav-parent-fallback"
                :style="{ '--h': placeholderHue(activeGroup.id) }"
              >
                {{ Array.from(getLocalizedText(activeGroup.name))[0] }}
              </span>
              <span class="atelier-subnav-parent-name">{{ getLocalizedText(activeGroup.name) }}</span>
              <span v-if="categoryCount(activeGroup.id) > 0" class="atelier-subnav-parent-count">
                {{ categoryCount(activeGroup.id) }}
              </span>
            </div>

            <div ref="subnavStripRef" class="atelier-subnav-strip">
              <button
                type="button"
                class="atelier-subnav-chip"
                :class="{ 'is-active': selectedCategory === activeGroup.id }"
                :aria-pressed="selectedCategory === activeGroup.id"
                @click="selectCategory(activeGroup.id)"
              >
                <span>{{ t('atelier.categoryAll') }}</span>
              </button>
              <button
                v-for="child in activeGroup.children"
                :key="child.id"
                type="button"
                class="atelier-subnav-chip"
                :class="{ 'is-active': selectedCategory === child.id }"
                :aria-pressed="selectedCategory === child.id"
                @click="selectCategory(child.id)"
              >
                <img
                  v-if="child.icon"
                  :src="getImageUrl(child.icon)"
                  alt=""
                  loading="lazy"
                  class="atelier-subnav-chip-icon object-cover"
                />
                <span>{{ getLocalizedText(child.name) }}</span>
              </button>
            </div>
          </div>
        </div>
      </Transition>

      <!-- 手机/平板保留原二级筛选条；桌面端由 H2 接管，移动端暂不改版 -->
      <div
        v-if="activeGroup && activeGroup.children.length > 0"
        class="mt-2.5 flex flex-wrap items-center justify-center gap-1.5 xl:hidden"
      >
        <button
          type="button"
          class="inline-flex h-7 max-w-[14rem] items-center rounded-lg border px-2.5 text-[12px] font-semibold transition-colors"
          :class="selectedCategory === activeGroup.id
            ? 'border-primary/50 bg-primary/10 text-primary'
            : 'bg-card/70 text-muted-foreground hover:text-foreground'"
          @click="selectCategory(activeGroup.id)"
        >
          <span class="truncate">{{ getLocalizedText(activeGroup.name) }}</span>
        </button>
        <button
          v-for="child in activeGroup.children"
          :key="child.id"
          type="button"
          class="inline-flex h-7 max-w-[14rem] items-center rounded-lg border px-2.5 text-[12px] font-medium transition-colors"
          :class="selectedCategory === child.id
            ? 'border-primary/50 bg-primary/10 font-semibold text-primary'
            : 'bg-card/70 text-muted-foreground hover:border-hairline-strong hover:text-foreground'"
          :aria-pressed="selectedCategory === child.id"
          @click="selectCategory(child.id)"
        >
          <span class="truncate">{{ getLocalizedText(child.name) }}</span>
        </button>
      </div>

      <!-- 实时商品货架顶栏：分类标题 + 接口总数 + 精密卡片/规格横表视图切换 -->
      <div
        ref="shelfRef"
        class="mb-4 mt-3 flex flex-wrap items-center justify-between gap-3 scroll-mt-24 sm:mt-8"
        :class="showSubnav ? 'xl:scroll-mt-[190px]' : ''"
      >
        <div class="flex min-w-0 items-baseline gap-2.5">
          <h2 class="truncate text-lg font-bold tracking-[-0.02em] text-foreground">
            {{ selectedName || t('atelier.catalogHeading') }}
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
            @click="viewMode = 'grid'"
          >
            <LayoutGrid class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('atelier.viewCard') }}</span>
          </button>
          <button
            type="button"
            class="inline-flex h-7.5 items-center gap-1.5 rounded-[8px] px-2.5 text-xs font-semibold transition-colors"
            :class="isTableView ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:text-foreground'"
            :aria-pressed="isTableView"
            @click="viewMode = 'list'"
          >
            <List class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ t('atelier.viewTable') }}</span>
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
                class="atelier-stage grid h-6 w-6 shrink-0 place-items-center theme-logo-mark text-xs font-bold text-[hsl(var(--h)_48%_var(--at-glyph-l))]"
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
              :class="atelierRowColsClass"
              aria-hidden="true"
            >
              <span>{{ t('bottomNav.products') }}</span>
              <span>{{ t('productDetail.fulfillmentLabel') }}</span>
              <span>{{ t('quickBuy.stock') }}</span>
              <span class="text-right">{{ t('products.price') }}</span>
              <span></span>
            </div>
            <div>
              <AtelierProductCard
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
            <AtelierProductCard
              v-for="product in group.products"
              :key="product.id"
              :product="product"
              :category-name="group.categoryName"
              @click="goToProduct"
              @quick-buy="openQuickBuy"
            />
          </div>
        </section>

        <PaginationNav
          :current-page="currentPage"
          :total-pages="totalPages"
          :loading="loading"
          compact
          :scroll-top="false"
          @change-page="changePage"
        />
      </template>

      <AtelierEmptyState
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
      </AtelierEmptyState>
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
import { ChevronRight, LayoutGrid, List, Search, X } from 'lucide-vue-next'
import { getImageUrl, placeholderHue } from '../../../utils/image'
import { productAPI } from '../../../api'
import { useLocalized } from '../../../composables/useProduct'
import { useProductList } from '../../../composables/useProductList'
import { useProductListGroups } from '../../../composables/useProductListGroups'
import { useContentHeightLock } from '../../../composables/useContentHeightLock'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import AtelierProductCard, { atelierRowColsClass } from './AtelierProductCard.vue'
import ProductQuickBuy from '../../../components/ProductQuickBuy.vue'
import PaginationNav from '../../../components/PaginationNav.vue'
import AtelierEmptyState from './AtelierEmptyState.vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{
  homeRouteName?: string
  layout?: 'grid' | 'list'
  /** 商品列表独立页使用紧凑搜索中枢头部 */
  compactHero?: boolean
  /** 可选自定义主标题（默认读取站点品牌名或商品页标题） */
  heading?: string
}>(), {
  homeRouteName: 'home',
  layout: 'grid',
  compactHero: false,
  heading: '',
})

const emit = defineEmits<{
  categoryName: [name: string]
}>()

const router = useRouter()
const { t, locale } = useI18n()
const { brandSiteName } = useFooterConfig()
const shelfRef = ref<HTMLElement | null>(null)
const resultsRef = ref<HTMLElement | null>(null)
const subnavStripRef = ref<HTMLElement | null>(null)
const subnavCardRef = ref<HTMLElement | null>(null)
const categoryRailRef = ref<HTMLElement | null>(null)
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
      rail.style.removeProperty('--atelier-rail-top')
      return
    }
    const top = Math.max(82, Math.round(card.getBoundingClientRect().top))
    rail.style.setProperty('--atelier-rail-top', `${top}px`)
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
  products,
  selectedCategory,
  searchQuery,
  currentPage,
  totalPages,
  total,
  categoryGroups,
  categoryMap,
  selectCategory,
  changePage,
  clearSearch,
  onSearch,
  initialize,
  cleanup,
} = useProductList({
  pageSize: 24,
  homeRouteName: props.homeRouteName,
  getScrollTop: () => Math.max(0, (shelfRef.value?.getBoundingClientRect().top ?? 0) + window.scrollY - (92 + (subnavOpen.value && window.matchMedia('(min-width: 1280px)').matches ? 98 : 0))),
})

const groups = useProductListGroups(products, categoryMap)
const displayTotal = computed(() => total.value || products.value.length)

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

// 初始视图跟随后台配置的 template_mode，同时允许用户自由切换精密卡片 / 规格横表
const viewMode = ref<'grid' | 'list'>(props.layout)
watch(() => props.layout, (val) => {
  viewMode.value = val
})
const isTableView = computed(() => viewMode.value === 'list')

const gridClass = 'grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3'

const heroHeadline = computed(() => {
  if (props.heading) return props.heading
  if (!props.compactHero) return brandSiteName.value
  const category = selectedCategory.value ? categoryMap.value.get(selectedCategory.value) : undefined
  return category ? getLocalizedText(category.name) : t('nav.products')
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
  const chips = Array.from(strip.querySelectorAll<HTMLElement>('.atelier-subnav-chip'))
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
const categoryCount = (id: number) => categoryCounts.value[id] ?? 0
let categoryCountRequest = 0
const readProductTotal = (response: any) => Number(response?.data?.pagination?.total ?? 0)
const loadCategoryCounts = async () => {
  const groups = categoryGroups.value
  if (!groups.length) return
  const request = ++categoryCountRequest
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
  } catch (error) {
    if (request === categoryCountRequest) console.warn('Failed to load category counts:', error)
  }
}
watch(categoryGroups, (groups) => {
  if (!groups.length) {
    categoryCountRequest += 1
    categoryCounts.value = {}
    allProductsTotal.value = 0
    return
  }
  void loadCategoryCounts()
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
  window.addEventListener('atelier:focus-search', focusSearchInput)
  window.addEventListener('resize', measureSubnavLayout)
  window.addEventListener('resize', syncRailStickyTop)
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
  window.removeEventListener('atelier:focus-search', focusSearchInput)
  window.removeEventListener('resize', measureSubnavLayout)
  window.removeEventListener('resize', syncRailStickyTop)
  window.removeEventListener('scroll', syncRailStickyTop)
  if (railTopFrame) cancelAnimationFrame(railTopFrame)
})
</script>

<style scoped>
.at-search::-webkit-search-cancel-button {
  display: none;
}

/* ---- 桌面端：左侧常驻分类栏 + 920px 内容列 ---- */
.atelier-catalog-layout {
  display: block;
}

.atelier-category-rail {
  display: none;
}

.atelier-rail-card {
  display: flex;
  max-height: calc(100vh - var(--atelier-rail-top, 82px) - 20px);
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--ui-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ui-bg-elevated) 92%, transparent);
  box-shadow: var(--at-shadow-card);
  -webkit-backdrop-filter: blur(22px) saturate(1.45);
  backdrop-filter: blur(22px) saturate(1.45);
}

.atelier-rail-head {
  flex: 0 0 auto;
  padding: 18px 16px 12px;
}

.atelier-rail-title {
  margin: 0;
  color: var(--ui-text-primary);
  font-size: 18px;
  font-weight: 800;
  line-height: 1.1;
  letter-spacing: -0.045em;
}

.atelier-rail-total {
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

.atelier-rail-hint {
  margin: 5px 0 0;
  color: var(--ui-text-muted);
  font-size: 12px;
  line-height: 1.35;
}

.atelier-rail-search {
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

.atelier-rail-search:focus-within {
  border-color: color-mix(in srgb, var(--ui-accent) 48%, transparent);
  background: var(--ui-bg-elevated);
}

.atelier-rail-search input::-webkit-search-cancel-button {
  display: none;
}

.atelier-rail-list {
  min-height: 0;
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 8px;
  scrollbar-width: thin;
}

.atelier-rail-row {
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

.atelier-rail-row:hover {
  background: var(--ui-bg-soft);
}

.atelier-rail-row.is-active {
  border-radius: 999px;
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
  font-weight: 750;
  box-shadow: none;
}

.atelier-rail-row.is-active:hover {
  background: var(--ui-accent-soft);
}

.atelier-rail-ico {
  display: grid;
  width: 24px;
  height: 24px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 7px;
  background: var(--ui-bg-soft);
  object-fit: cover;
}

.atelier-rail-ico.all {
  background: var(--ui-accent-soft);
  color: var(--ui-accent);
}

.atelier-rail-ico-fallback {
  color: hsl(var(--h) 48% 38%);
  font-size: 10px;
  font-weight: 800;
  background: hsl(var(--h) 52% 91%);
}

.atelier-rail-name {
  min-width: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.atelier-rail-count {
  margin-left: auto;
  color: var(--ui-text-muted);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 10px;
  font-weight: 600;
}

.atelier-rail-row.is-active .atelier-rail-count {
  color: color-mix(in srgb, var(--ui-accent) 72%, var(--ui-text-muted));
}

.atelier-rail-empty {
  margin: 10px 8px;
  color: var(--ui-text-muted);
  font-size: 10px;
  line-height: 1.5;
  text-align: center;
}

/* ---- 二级分类带：56px 单行 / 88px 双行，外层 16px ---- */
.atelier-subnav {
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

.atelier-subnav.is-multiline {
  --subnav-height: 88px;
}

.atelier-subnav-card {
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

.atelier-subnav-card.is-multiline {
  height: 88px;
}

.atelier-subnav-parent {
  position: relative;
  display: flex;
  flex: 0 0 220px;
  align-items: center;
  gap: 10px;
  min-width: 0;
  padding: 0 16px;
}

.atelier-subnav-parent::after {
  position: absolute;
  top: 50%;
  right: 0;
  width: 1px;
  height: 24px;
  background: var(--ui-border);
  content: "";
  transform: translateY(-50%);
}

.atelier-subnav-card.is-multiline .atelier-subnav-parent::after {
  top: 14px;
  bottom: 14px;
  height: auto;
  transform: none;
}

.atelier-subnav-parent-icon {
  display: grid;
  width: 24px;
  height: 24px;
  flex: 0 0 auto;
  place-items: center;
  border-radius: 7px;
  background: var(--ui-bg-soft);
  object-fit: cover;
}

.atelier-subnav-parent-fallback {
  color: hsl(var(--h) 48% 38%);
  font-size: 10px;
  font-weight: 800;
  background: hsl(var(--h) 52% 91%);
}

.atelier-subnav-parent-name {
  min-width: 0;
  overflow: hidden;
  color: var(--ui-text-primary);
  font-size: 12.5px;
  font-weight: 800;
  letter-spacing: -0.01em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.atelier-subnav-parent-count {
  flex: 0 0 auto;
  color: var(--ui-text-muted);
  font-family: var(--mono, ui-monospace, SFMono-Regular, Menlo, monospace);
  font-size: 10.5px;
  font-weight: 600;
}

.atelier-subnav-strip {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  justify-content: flex-start;
  gap: 6px;
  overflow: hidden;
  padding: 0 14px;
}

.atelier-subnav-card.is-multiline .atelier-subnav-strip {
  flex-wrap: wrap;
  align-content: center;
  row-gap: 4px;
  padding: 0 14px;
  overflow-y: hidden;
}

.atelier-subnav-chip {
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

.atelier-subnav-chip:hover {
  background: var(--ui-bg-soft);
}

.atelier-subnav-chip.is-active {
  border-radius: 999px;
  background: var(--ui-accent);
  color: var(--ui-text-on-accent);
  box-shadow: 0 6px 15px color-mix(in srgb, var(--ui-accent) 25%, transparent);
}

.atelier-subnav-chip-icon {
  width: 16px;
  height: 16px;
  flex: 0 0 auto;
  border-radius: 4px;
}

/* 出现 / 退出：高度 + 位移 + 透明度，避免生硬跳变 */
.atelier-subnav-enter-active,
.atelier-subnav-leave-active {
  overflow: hidden;
  transition: max-height 340ms cubic-bezier(0.22, 0.8, 0.24, 1), margin-top 340ms cubic-bezier(0.22, 0.8, 0.24, 1), margin-bottom 340ms cubic-bezier(0.22, 0.8, 0.24, 1), opacity 240ms ease;
}

.atelier-subnav-enter-from,
.atelier-subnav-leave-to {
  max-height: 0;
  /* 顶部基线不参与过渡：两张卡都固定在 32px，只让二级带向下展开 */
  margin-top: 32px;
  margin-bottom: 0;
  opacity: 0;
}

.atelier-subnav-enter-from .atelier-subnav-card,
.atelier-subnav-leave-to .atelier-subnav-card {
  opacity: 0;
  transform: scale(0.985);
}

.atelier-subnav-enter-to,
.atelier-subnav-leave-from {
  max-height: var(--subnav-height);
  opacity: 1;
}

@media (min-width: 1280px) {
  .atelier-catalog-layout {
    display: grid;
    grid-template-columns: 238px minmax(0, 1fr);
    gap: 42px;
    align-items: start;
  }

  .atelier-category-rail {
    position: sticky;
    top: var(--atelier-rail-top, 82px);
    display: block;
    align-self: start;
    margin-top: 32px;
    max-height: calc(100vh - var(--atelier-rail-top, 82px) - 20px);
  }

  .atelier-subnav {
    /* 吸顶时与左侧一级分类卡片共用同一顶部基线 */
    top: 82px;
  }
}

@media (max-width: 640px) {
  .atelier-subnav {
    top: 72px;
    margin-top: 10px;
    margin-bottom: 12px;
  }

  .atelier-subnav-parent {
    flex-basis: 132px;
    padding: 0 10px;
  }

  .atelier-subnav-chip {
    height: 30px;
    padding: 0 8px;
    font-size: 9.5px;
  }

  .atelier-subnav-card.is-multiline .atelier-subnav-strip {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    overflow-x: auto;
    overflow-y: hidden;
    padding: 0 10px;
  }

  .atelier-subnav.is-multiline {
    --subnav-height: 56px;
  }

  .atelier-subnav-card.is-multiline {
    height: 56px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .atelier-subnav,
  .atelier-subnav-card,
  .atelier-subnav-chip,
  .atelier-rail-row {
    transition: none !important;
  }
}
</style>
