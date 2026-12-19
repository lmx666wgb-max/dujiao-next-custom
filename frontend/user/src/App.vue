<template>
  <div id="app" class="min-h-screen bg-background text-foreground flex flex-col">
    <!-- 首次访问还不知道站点用哪套模板时先不渲染外壳，等配置返回（见 shellReady） -->
    <template v-if="shellReady">
      <!-- vault 模板：自带顶栏/页脚的外壳包裹页面（控制台仍走下方分支） -->
      <VaultLayout v-if="activeTemplate === 'vault' && !isResellerConsole">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in" @before-enter="handlePageBeforeEnter">
              <component :is="Component" :key="route.path" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </VaultLayout>

      <!-- prism 模板：目录优先的 Prism 外壳 -->
      <PrismLayout v-else-if="activeTemplate === 'prism' && !isResellerConsole">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in" @before-enter="handlePageBeforeEnter">
              <component :is="Component" :key="catalogPageKey" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </PrismLayout>

      <!-- atelier 模板：Prism 精密科技外壳（悬浮导航 + 点阵画布 + 靛蓝令牌） -->
      <AtelierLayout v-else-if="activeTemplate === 'atelier' && !isResellerConsole">
        <ErrorBoundary>
          <RouterView v-slot="{ Component }">
            <Transition name="page-fade" mode="out-in" @before-enter="handlePageBeforeEnter">
              <component :is="Component" :key="catalogPageKey" />
            </Transition>
          </RouterView>
        </ErrorBoundary>
      </AtelierLayout>

      <!-- classic 模板 / 分销控制台（保持原有结构不变） -->
      <template v-else>
        <Navbar v-if="!isResellerConsole" />
        <main class="flex-1" :class="isResellerConsole ? '' : 'pb-14 lg:pb-0'">
          <ErrorBoundary>
            <RouterView v-slot="{ Component }">
              <Transition name="page-fade" mode="out-in" @before-enter="handlePageBeforeEnter">
                <component :is="Component" :key="route.path" />
              </Transition>
            </RouterView>
          </ErrorBoundary>
        </main>
        <Footer v-if="!isResellerConsole" />
        <BackToTop v-if="!isResellerConsole" />
        <MobileBottomNav v-if="!isResellerConsole" />
      </template>
    </template>

    <PrismLoading v-if="activeTemplate === 'prism'" :loading="appStore.loading" />
    <Loading v-else :loading="appStore.loading" />
    <PrismToast v-if="activeTemplate === 'prism'" />
    <Toast v-else />
    <PrismConfirmDialog v-if="activeTemplate === 'prism'" />
    <ConfirmDialog v-else />
    <EmailNotAllowedDialog />
    <SupportWidget />
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from './stores/app'
import { getActiveTemplate, hasTemplateHint, rememberTemplate } from './templates/registry'
import Navbar from './components/Navbar.vue'
import Footer from './components/Footer.vue'
import Loading from './components/Loading.vue'
import Toast from './components/Toast.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import EmailNotAllowedDialog from './components/EmailNotAllowedDialog.vue'
import PrismLoading from './templates/prism/components/Loading.vue'
import PrismToast from './templates/prism/components/Toast.vue'
import PrismConfirmDialog from './templates/prism/components/ConfirmDialog.vue'
import ErrorBoundary from './components/ErrorBoundary.vue'
import BackToTop from './components/BackToTop.vue'
import MobileBottomNav from './components/MobileBottomNav.vue'
import { resolvePageCommit } from './features/scroll-restoration/pageScrollCommit'

// 独立模板外壳按需加载，classic 用户不会拉取其 chunk/样式
const VaultLayout = defineAsyncComponent(() => import('./templates/vault/layout/VaultLayout.vue'))
const AtelierLayout = defineAsyncComponent(() => import('./templates/atelier/layout/AtelierLayout.vue'))
const PrismLayout = defineAsyncComponent(() => import('./templates/prism/layout/PrismLayout.vue'))
const SupportWidget = defineAsyncComponent(() => import('./features/support/SupportWidget.vue'))

// config 由 router.beforeEach 统一加载，无需在此重复调用
const appStore = useAppStore()
const route = useRoute()
const isResellerConsole = computed(() => route.meta.resellerConsole === true)
// getActiveTemplate 读取 appStore.config（响应式），config 加载后会重新计算
const activeTemplate = computed(() => getActiveTemplate())
// 列表族（首页/全部商品/分类）共用同一模板组件：切分类时复用实例静切换，不跑页面淡入淡出
const catalogPageKey = computed(() =>
  (activeTemplate.value === 'atelier' || activeTemplate.value === 'prism') && route.meta.silentSwitch === true
    ? `${activeTemplate.value}-catalog`
    : route.path,
)

// 模板来自异步的站点配置。已有线索（预览覆盖 / 上次访问记住的模板）时立即渲染外壳；
// 首次访问则等配置返回再渲染，避免先闪一下 classic 外壳。配置加载失败时由首个路由就绪兜底
// （守卫里的加载无论成败都会结束），不会一直停在空白。
const shellReady = ref(hasTemplateHint())
if (!shellReady.value) {
  watch(() => appStore.config, (config) => { if (config) shellReady.value = true }, { immediate: true })
  void useRouter().isReady().catch(() => {}).finally(() => { shellReady.value = true })
}
watch(() => appStore.config?.storefront_template, (value) => rememberTemplate(value), { immediate: true })

// 新页面插入 DOM 的时机：放行 scrollBehavior 的滚动，旧页面此时已移除
const handlePageBeforeEnter = () => resolvePageCommit()
</script>

<style>
.page-fade-enter-active,
.page-fade-leave-active {
  transition: opacity 180ms var(--ui-ease-out);
}

.page-fade-enter-from,
.page-fade-leave-to {
  opacity: 0;
}
</style>
