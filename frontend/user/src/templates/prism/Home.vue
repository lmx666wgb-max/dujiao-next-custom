<template>
  <div class="min-h-screen pb-16 pt-[68px] text-foreground">
    <h1 class="sr-only">{{ pageHeading }}</h1>
    <!-- 命令搜索中枢 + Bento 精选展位（真实 Banner / 真实公告动态） + 实时商品货架 -->
    <PrismCatalog
      inline-categories
      @category-name="seoCategoryName = $event"
    >
      <template #showcase>
        <!-- 12 列不对称 Bento 展位：仅当后台真实配置了 Banner 或存在最新公告/文章时展示，零虚构数据 -->
        <section v-if="showHeroSection || showNewsPanel" class="grid grid-cols-1 gap-3 lg:grid-cols-12 lg:gap-4">
          <!-- 左 7 列（或无动态时通栏 12 列）：真实 Banner 轮播主推卡 -->
          <div
            v-if="showHeroSection"
            class="flex flex-col"
            :class="showNewsPanel ? 'lg:col-span-7' : 'lg:col-span-12'"
          >
            <div v-if="bannerLoading" class="h-full min-h-[224px] flex-1 rounded-[16px] theme-skeleton"></div>
            <div
              v-else
              class="prism-bento-banner prism-card relative isolate flex h-full min-h-[164px] flex-1 flex-col justify-between overflow-hidden rounded-[16px] p-[18px] sm:min-h-[224px] sm:p-7"
              :class="heroImage ? 'text-white' : 'bg-card text-foreground'"
              @touchstart="onBannerTouchStart"
              @touchend="onBannerTouchEnd"
            >
              <Transition name="at-banner-fade" mode="out-in">
                <img
                  v-if="heroImage"
                  :key="heroImage"
                  :src="heroImage"
                  alt=""
                  loading="eager"
                  decoding="async"
                  fetchpriority="high"
                  class="absolute inset-0 -z-20 h-full w-full object-cover"
                />
              </Transition>
              <div v-if="heroImage" class="prism-banner-scrim absolute inset-0 -z-10"></div>

              <!-- 顶栏：站点标记 + 多轮播序号 -->
              <div class="flex items-center justify-between gap-3">
                <span
                  class="inline-flex h-6 items-center gap-1.5 rounded-[7px] border px-2.5 text-[12px] font-semibold backdrop-blur-md"
                  :class="heroImage
                    ? 'border-white/20 bg-black/35 text-white/90'
                    : 'border-primary/30 bg-primary/10 text-primary'"
                >
                  <span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
                  <span class="max-w-[14rem] truncate">{{ brandSiteName }}</span>
                </span>

                <span
                  v-if="bannerCount > 1"
                  class="font-mono text-[11px] tracking-[0.06em]"
                  :class="heroImage ? 'text-white/75' : 'text-muted-foreground'"
                >
                  {{ String(currentBannerIndex + 1).padStart(2, '0') }} / {{ String(bannerCount).padStart(2, '0') }}
                </span>
              </div>

              <!-- 主体：真实 Banner 标题 / 副标 / 跳转按钮 + 进度指示器 -->
              <div class="mt-2.5 sm:mt-6">
                <h2 class="line-clamp-2 max-w-[20em] text-[17px] font-bold leading-snug tracking-[-0.025em] sm:text-2xl">
                  {{ heroTitle }}
                </h2>
                <p
                  v-if="heroSubtitle"
                  class="mt-0.5 line-clamp-2 max-w-[48ch] text-[13.5px] sm:mt-1.5"
                  :class="heroImage ? 'text-white/80' : 'text-muted-foreground'"
                >
                  {{ heroSubtitle }}
                </p>

                <div class="mt-2.5 flex flex-wrap items-center justify-between gap-4 sm:mt-5">
                  <button
                    type="button"
                    class="inline-flex h-8 items-center gap-1.5 rounded-[10px] px-4 text-xs font-semibold transition-all hover:opacity-90 sm:h-9"
                    :class="heroImage
                      ? 'bg-[#ffffff] text-[#0f172a]'
                      : 'bg-primary text-primary-foreground shadow-xs'"
                    @click="goToHeroLink"
                  >
                    <span>{{ heroPrimaryButtonText }}</span>
                    <ArrowRight class="h-3.5 w-3.5" aria-hidden="true" />
                  </button>

                  <div
                    v-if="bannerCount > 1"
                    class="prism-banner-pager"
                    :class="heroImage ? 'is-overlay' : 'is-plain'"
                  >
                    <div
                      class="prism-banner-progress"
                      aria-hidden="true"
                      :style="{ '--at-banner-autoplay-duration': `${HERO_AUTOPLAY_INTERVAL}ms` }"
                    >
                      <span
                        :key="`banner-progress-${currentBannerIndex}`"
                        class="prism-banner-progress-thumb"
                      ></span>
                    </div>
                    <span class="prism-banner-pager-divider" aria-hidden="true"></span>
                    <button
                      type="button"
                      class="prism-banner-next"
                      :class="heroImage ? 'is-overlay' : 'is-plain'"
                      :aria-label="t('common.nextBanner')"
                      :title="t('common.nextBanner')"
                      @click.stop="handleNextHeroBanner"
                    >
                      <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 右 5 列（或无 Banner 时通栏 12 列）：真实公告/文章动态流 -->
          <aside
            v-if="showNewsPanel"
            class="prism-card flex flex-col justify-between rounded-[16px] bg-card p-[18px] pb-2.5 sm:p-5"
            :class="[
              showHeroSection ? 'lg:col-span-5' : 'lg:col-span-12',
              homeNewsMobileEnabled ? '' : 'hidden lg:flex',
            ]"
          >
            <div class="flex items-center justify-between gap-2 border-b pb-2.5 sm:pb-3">
              <div class="flex items-center gap-2">
                <h2 class="text-sm font-bold tracking-[-0.015em] text-foreground">{{ t('home.latest.title') }}</h2>
              </div>
              <div class="flex items-center gap-2.5 text-xs font-medium text-muted-foreground">
                <RouterLink v-if="blogEnabled" to="/blog" class="inline-flex items-center gap-0.5 transition-colors hover:text-primary">
                  <span>{{ t('nav.blog') }}</span>
                  <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                </RouterLink>
                <RouterLink v-if="noticeEnabled" to="/notice" class="inline-flex items-center gap-0.5 transition-colors hover:text-primary">
                  <span>{{ t('nav.notice') }}</span>
                  <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
                </RouterLink>
              </div>
            </div>

            <ol class="mt-1 flex-1 divide-y">
              <li
                v-for="(post, index) in posts"
                :key="post.id"
                :class="index >= mobileVisiblePosts && !postsExpanded ? 'hidden sm:block' : ''"
              >
                <RouterLink
                  :to="`/blog/${post.slug}`"
                  class="group flex items-center gap-2.5 py-2 text-[13px] text-foreground/90 transition-colors hover:text-primary sm:py-2.5"
                >
                  <span class="shrink-0 rounded-[5px] border bg-secondary px-1.5 py-0.5 text-[12px] font-semibold text-muted-foreground">
                    {{ postTypeLabel(post) }}
                  </span>
                  <span class="min-w-0 flex-1 truncate font-medium">{{ getLocalizedText(post.title) }}</span>
                  <time class="shrink-0 font-mono text-[12px] text-muted-foreground">{{ formatShortDate(post.published_at) }}</time>
                </RouterLink>
              </li>
              <li v-if="hiddenPostCount > 0" class="sm:hidden">
                <button
                  type="button"
                  class="flex w-full items-center justify-center gap-1 pt-2.5 pb-1 text-xs font-semibold text-primary transition-colors hover:text-primary/80"
                  :aria-expanded="postsExpanded"
                  @click="postsExpanded = !postsExpanded"
                >
                  <span>{{ postsExpanded ? t('home.latest.collapse') : t('home.latest.viewAll', { n: posts.length }) }}</span>
                  <ChevronDown
                    class="h-3 w-3 transition-transform duration-200"
                    :class="postsExpanded ? 'rotate-180' : ''"
                    aria-hidden="true"
                  />
                </button>
              </li>
            </ol>
          </aside>
        </section>
      </template>
    </PrismCatalog>

    <AnnouncementModal
      v-if="activeAnnouncement"
      :announcement="activeAnnouncement"
      :visible="announcementVisible"
      @update:visible="announcementVisible = $event"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ChevronDown, ChevronRight } from 'lucide-vue-next'
import { postAPI } from '../../api'
import { useLocalized } from '../../composables/useProduct'
import { HERO_AUTOPLAY_INTERVAL, useBannerCarousel } from '../../composables/useBannerCarousel'
import { useNavConfig } from '../../features/navigation/useNavConfig'
import { useFooterConfig } from '../../features/navigation/useFooterConfig'
import { usePageSeo } from '../../composables/usePageSeo'
import { useAppStore } from '../../stores/app'
import { useAnnouncement, type HomeAnnouncement } from '../../composables/useAnnouncement'
import PrismCatalog from './components/PrismCatalog.vue'
import AnnouncementModal from './components/AnnouncementModal.vue'

const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const appStore = useAppStore()
const route = useRoute()

const { blogEnabled, noticeEnabled, homeNewsMobileEnabled } = useNavConfig()
const { brandSiteName } = useFooterConfig()
const latestSectionVisible = computed(() => blogEnabled.value || noticeEnabled.value)

const posts = ref<any[]>([])
const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)

const {
  bannerLoading,
  currentBannerIndex,
  bannerCount,
  showHeroSection,
  heroImage,
  heroTitle,
  heroSubtitle,
  heroPrimaryButtonText,
  loadBanners,
  goToHeroLink,
  handleNextHeroBanner,
  onBannerTouchStart,
  onBannerTouchEnd,
  stopHeroAutoPlay,
} = useBannerCarousel({ fallbackPath: '/' })

const showNewsPanel = computed(() => latestSectionVisible.value && posts.value.length > 0)

// 手机端只露出最新 2 条，其余折叠；桌面端始终展示全部
const mobileVisiblePosts = 2
const postsExpanded = ref(false)
const hiddenPostCount = computed(() => Math.max(0, posts.value.length - mobileVisiblePosts))

const postTypeLabel = (post: { type?: string }) => (post.type === 'notice' ? t('nav.notice') : t('nav.blog'))

const seoCategoryName = ref('')
const pageHeading = computed(() => {
  if (route.name === 'products') return `${t('nav.products')} · ${brandSiteName.value}`
  if (route.name === 'category-products') return `${seoCategoryName.value || t('nav.products')} · ${brandSiteName.value}`
  return `${brandSiteName.value} · ${t('prism.homeTagline')}`
})
usePageSeo({
  canonicalPath: () => route.path,
  title: () => {
    if (route.name === 'category-products') return seoCategoryName.value || t('nav.products')
    if (route.name === 'products') return t('nav.products')
    return undefined
  },
  fullTitle: () => {
    if (route.name === 'category-products') return undefined
    if (route.name === 'products') return undefined
    return `${brandSiteName.value} · ${t('prism.homeTagline')}`
  },
})

const formatShortDate = (dateString: string) => {
  if (!dateString) return ''
  const d = new Date(dateString)
  if (Number.isNaN(d.getTime())) return ''
  return `${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const loadLatestPosts = async () => {
  if (!latestSectionVisible.value) return
  try {
    const params: Record<string, unknown> = { page: 1, page_size: 4 }
    if (blogEnabled.value && !noticeEnabled.value) params.type = 'blog'
    if (!blogEnabled.value && noticeEnabled.value) params.type = 'notice'
    const response = await postAPI.list(params)
    posts.value = response.data.data || []
  } catch (error) {
    console.error('Failed to load posts:', error)
  }
}

const showAnnouncementIfNeeded = () => {
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) {
    activeAnnouncement.value = announcement
    announcementVisible.value = true
  }
}

onMounted(async () => {
  await appStore.loadConfig()
  await Promise.all([loadBanners(), loadLatestPosts()])
  showAnnouncementIfNeeded()
})

onUnmounted(() => {
  stopHeroAutoPlay()
})
</script>

<style scoped>
.prism-bento-banner {
  background-image: linear-gradient(135deg, var(--at-brand-soft) 0%, transparent 62%);
}

.prism-banner-scrim {
  background: linear-gradient(15deg, rgba(8, 9, 13, 0.84) 0%, rgba(8, 9, 13, 0.42) 55%, rgba(8, 9, 13, 0.16) 100%);
}

/* 右下角集成式轮播控制：一根自动填满的进度条 + 单一“下一张”箭头 */
.prism-banner-pager {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  height: auto;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: transparent;
  box-shadow: none;
  transition: background 180ms ease, border-color 180ms ease;
}

.prism-banner-progress {
  position: relative;
  display: block;
  width: 44px;
  height: 4px;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.24);
}

.prism-banner-progress-thumb {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  background: rgba(255, 255, 255, 0.95);
  box-shadow: 0 0 8px rgba(255, 255, 255, 0.16);
  transform: scaleX(0);
  transform-origin: left center;
  animation: prism-banner-progress-fill var(--at-banner-autoplay-duration, 5000ms) linear forwards;
  will-change: transform;
}

@keyframes prism-banner-progress-fill {
  from {
    transform: scaleX(0);
  }
  to {
    transform: scaleX(1);
  }
}

.prism-banner-pager-divider {
  display: none;
  width: 1px;
  height: 14px;
  margin: 0 1px;
  background: rgba(255, 255, 255, 0.18);
}

.prism-banner-next {
  display: none;
  place-items: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
  color: rgba(255, 255, 255, 0.78);
  cursor: pointer;
  transition: background 160ms ease, color 160ms ease, transform 160ms ease;
}

.prism-banner-next:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.23);
  transform: translateX(2px);
}

.prism-banner-next:active {
  transform: translateX(2px) scale(0.95);
}

.prism-banner-next:focus-visible {
  outline: 2px solid rgba(255, 255, 255, 0.82);
  outline-offset: 3px;
}

.prism-banner-pager.is-plain .prism-banner-progress {
  background: var(--ui-border);
}

.prism-banner-pager.is-plain .prism-banner-progress-thumb {
  background: var(--ui-accent);
  box-shadow: none;
}

.prism-banner-pager.is-plain .prism-banner-pager-divider {
  background: var(--ui-border);
}

.prism-banner-pager.is-plain .prism-banner-next {
  border-color: var(--ui-border);
  background: var(--ui-bg-soft);
  color: var(--ui-text-primary);
}

.prism-banner-pager.is-plain .prism-banner-next:hover {
  background: var(--ui-bg-muted);
}

.prism-banner-pager.is-plain .prism-banner-next:focus-visible {
  outline-color: var(--ui-accent);
}

@media (min-width: 640px) {
  .prism-banner-pager {
    height: 38px;
    gap: 8px;
    padding: 0 5px 0 11px;
    border: 1px solid rgba(255, 255, 255, 0.2);
    background: rgba(8, 9, 13, 0.27);
    -webkit-backdrop-filter: blur(12px);
    backdrop-filter: blur(12px);
    box-shadow: 0 8px 26px rgba(0, 0, 0, 0.16);
  }

  .prism-banner-pager:hover {
    border-color: rgba(255, 255, 255, 0.3);
    background: rgba(8, 9, 13, 0.4);
  }

  .prism-banner-pager.is-plain {
    border-color: var(--ui-border);
    background: color-mix(in srgb, var(--ui-bg-elevated) 76%, transparent);
  }

  .prism-banner-pager.is-plain:hover {
    border-color: var(--ui-border-strong);
    background: var(--ui-bg-elevated);
  }

  .prism-banner-pager-divider {
    display: block;
  }

  .prism-banner-next {
    display: grid;
  }
}

@media (prefers-reduced-motion: reduce) {
  .prism-banner-pager,
  .prism-banner-progress-thumb,
  .prism-banner-next {
    transition: none;
  }

  .prism-banner-progress-thumb {
    animation: none;
    opacity: 0.55;
    transform: scaleX(1);
  }
}

.at-banner-fade-enter-active,
.at-banner-fade-leave-active {
  transition: opacity 280ms ease;
}
.at-banner-fade-enter-from,
.at-banner-fade-leave-to {
  opacity: 0;
}
</style>
