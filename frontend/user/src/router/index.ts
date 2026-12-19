import { createRouter, createWebHistory } from 'vue-router'
import { nextTick } from 'vue'
import { useUserAuthStore } from '../stores/userAuth'
import { useAppStore } from '../stores/app'
import { useTelegramMiniAppStore } from '../stores/telegramMiniApp'
import { captureAffiliateFromRoute, getAffiliateCode } from '../utils/affiliate'
import { captureGuestPayResumeFromLocation } from '../utils/guestOrderAuth'
import { templateView } from '../templates/registry'
import { GOOGLE_REDIRECT_FRONTEND_CALLBACK_PATH } from '../utils/googleRedirect'
import { waitForListScrollSignal } from '../utils/listScrollSignal'
import { waitPageCommit } from '../features/scroll-restoration/pageScrollCommit'
import { captureListAnchor, readListAnchor, waitForListAnchor, waitForStableAnchor, alignToAnchor, LIST_ANCHOR_ROUTES } from '../features/scroll-restoration/listAnchor'
import { isFeatureFlagEnabled } from '../features/feature-flags/useFeatureFlags'
import { toast } from '../composables/useToast'
import i18n from '../i18n'

type RouteComponentLoader = () => Promise<unknown>

const homeViewLoader: RouteComponentLoader = () => import('../views/Home.vue')
const productsViewLoader: RouteComponentLoader = () => import('../views/Products.vue')
const productDetailViewLoader: RouteComponentLoader = () => import('../views/ProductDetail.vue')
const cartViewLoader: RouteComponentLoader = () => import('../views/Cart.vue')
const checkoutViewLoader: RouteComponentLoader = () => import('../views/Checkout.vue')
const paymentViewLoader: RouteComponentLoader = () => import('../views/Payment.vue')
const blogViewLoader: RouteComponentLoader = () => import('../views/Blog.vue')
const noticeViewLoader: RouteComponentLoader = () => import('../views/Notice.vue')
const loginViewLoader: RouteComponentLoader = () => import('../views/auth/Login.vue')
const resellerLayoutLoader: RouteComponentLoader = () => import('../views/reseller/ResellerConsoleLayout.vue')

const routeWarmupLoaders: RouteComponentLoader[] = [
    productsViewLoader,
    productDetailViewLoader,
    cartViewLoader,
    checkoutViewLoader,
    paymentViewLoader,
    blogViewLoader,
    noticeViewLoader,
    loginViewLoader,
]

let hasScheduledRouteWarmup = false

const shouldWarmupRoutes = () => {
    if (typeof window === 'undefined' || typeof navigator === 'undefined') {
        return false
    }

    const connection = (navigator as Navigator & {
        connection?: {
            saveData?: boolean
            effectiveType?: string
        }
    }).connection

    if (connection?.saveData) {
        return false
    }

    return connection?.effectiveType !== 'slow-2g' && connection?.effectiveType !== '2g'
}

const scheduleIdleTask = (task: () => void) => {
    if (typeof window === 'undefined') {
        return
    }

    if ('requestIdleCallback' in window && typeof window.requestIdleCallback === 'function') {
        window.requestIdleCallback(task, { timeout: 1500 })
        return
    }

    window.setTimeout(task, 600)
}

const runRouteWarmupQueue = (loaders: RouteComponentLoader[]) => {
    const nextLoader = loaders.shift()
    if (!nextLoader || typeof window === 'undefined') {
        return
    }

    void nextLoader()
        .catch(() => undefined)
        .finally(() => {
            window.setTimeout(() => {
                scheduleIdleTask(() => runRouteWarmupQueue(loaders))
            }, 400)
        })
}

export const warmupCommonRoutes = () => {
    if (hasScheduledRouteWarmup || !shouldWarmupRoutes()) {
        return
    }

    hasScheduledRouteWarmup = true

    const startWarmup = () => {
        window.setTimeout(() => {
            scheduleIdleTask(() => runRouteWarmupQueue([...routeWarmupLoaders]))
        }, 1200)
    }

    if (document.readyState === 'complete') {
        startWarmup()
        return
    }

    window.addEventListener('load', startWarmup, { once: true })
}

const suspendScrollAnchoring = () => {
    const html = document.documentElement
    const body = document.body
    const htmlPrev = html.style.getPropertyValue('overflow-anchor')
    const bodyPrev = body?.style.getPropertyValue('overflow-anchor') ?? ''
    html.style.setProperty('overflow-anchor', 'none')
    body?.style.setProperty('overflow-anchor', 'none')
    return () => {
        if (htmlPrev) html.style.setProperty('overflow-anchor', htmlPrev)
        else html.style.removeProperty('overflow-anchor')
        if (!body) return
        if (bodyPrev) body.style.setProperty('overflow-anchor', bodyPrev)
        else body.style.removeProperty('overflow-anchor')
    }
}

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    async scrollBehavior(to, from, savedPosition) {
        const appStore = useAppStore()
        if (!isFeatureFlagEnabled(appStore.config, 'scroll_restoration')) {
            if (savedPosition) return savedPosition
            if (to.path === from.path) return false
            return to.hash ? { el: to.hash, top: 80 } : { top: 0 }
        }
        const toComponent = to.matched[0]?.components?.default
        const fromComponent = from.matched[0]?.components?.default
        const isListRoute = ['home', 'products', 'category-products'].includes(String(to.name))
        if (savedPosition) {
            await waitPageCommit()
            const anchor = readListAnchor()
            if (anchor && anchor.path === to.path) {
                // 恢复锚点期间关闭浏览器滚动锚定，否则图片/高度稳定过程中的
                // 布局变化会让浏览器把滚动位置二次推到 774，再被我们拉回 700。
                const restoreScrollAnchoring = suspendScrollAnchoring()
                // 新页面刚插入时高度往往还没撑开，先锁住旧页面高度并把滚动放回原位，
                // 避免浏览器在内容变短的一瞬间把页面夹到顶部，用户会看到「跳顶再回来」
                const app = document.getElementById('app')
                let locked = false
                if (app && anchor.height > document.documentElement.scrollHeight) {
                    app.style.minHeight = `${anchor.height}px`
                    locked = true
                }
                if (anchor.top > 0) window.scrollTo(0, savedPosition.top)
                const release = () => {
                    if (locked && app) app.style.minHeight = ''
                }
                // 优先按离开时记录的「第一件商品」锚点恢复，位置更准
                if (anchor.selector) {
                    const el = await waitForListAnchor(anchor)
                    if (el) {
                        // 先释放临时高度，再按真实文档高度对齐，避免锁高时算出越界位置又回落
                        release()
                        await waitForStableAnchor(el)
                        alignToAnchor(anchor, el)
                        restoreScrollAnchoring()
                        return false
                    }
                }
                window.setTimeout(() => {
                    release()
                    restoreScrollAnchoring()
                }, 120)
            }
            // 没有锚点时退回像素位置，等列表撑开后再应用
            if (isListRoute) {
                await waitForListScrollSignal()
                await nextTick()
            }
            return savedPosition
        }
        // 列表页内翻页/搜索只改 query，滚动由 useProductList 决定（首页要停在商品区而不是横幅）
        if (isListRoute && to.path === from.path) {
            return false
        }
        if (!from.name) {
            // 首次进入没有旧页面可闪，直接定位
            return to.hash ? { el: to.hash, top: 80 } : { top: 0 }
        }
        // 同一路由组件被复用（分类切换、个人中心 tab 等）时不会触发页面过渡
        if (toComponent && toComponent === fromComponent) {
            await nextTick()
            // 分类/首页/商品列表之间切换：保持用户当前浏览位置，只换列表数据。
            // 高度稳定与空态落点由列表组件自己的 useContentHeightLock 负责，
            // 这里不再用固定 650ms 的全局撑高，避免数据回来释放时二次夹滚动。
            if (isListRoute) {
                return false
            }
            // 个人中心 tab：滚到内容面板顶部，而不是整页最顶（保留头像卡上下文）
            if (String(to.name).startsWith('personal-center')) {
                await waitPageCommit()
                await nextTick()
                const panel = document.querySelector<HTMLElement>('.pc-panels')
                if (panel) return { el: panel, top: 12 }
                return { top: 0 }
            }
            // 其余同组件页面（如分销控制台、条款/隐私互切）等新页面挂载后再回顶部
            await waitPageCommit()
            await nextTick()
            return to.hash ? { el: to.hash, top: 80 } : { top: 0 }
        }
        // 等新页面插入 DOM（Transition before-enter）后再滚动，避免旧页面被滚到顶部
        await waitPageCommit()
        if (to.hash) {
            return { el: to.hash, top: 80 }
        }
        return { top: 0 }
    },
    routes: [
        {
            path: '/',
            name: 'home',
            component: templateView('Home', homeViewLoader),
            meta: { silentSwitch: true },
        },
        {
            path: '/products',
            name: 'products',
            component: () => {
                const appStore = useAppStore()
                return appStore.config?.template_mode === 'list'
                    ? templateView('Home', homeViewLoader)()
                    : templateView('Products', productsViewLoader)()
            },
            meta: { silentSwitch: true },
        },
        {
            path: '/categories/:slug',
            name: 'category-products',
            component: () => {
                const appStore = useAppStore()
                return appStore.config?.template_mode === 'list'
                    ? templateView('Home', homeViewLoader)()
                    : templateView('Products', productsViewLoader)()
            },
            meta: { silentSwitch: true },
        },
        {
            path: '/products/:slug',
            name: 'product-detail',
            component: templateView('ProductDetail', productDetailViewLoader),
        },
        {
            path: '/cart',
            name: 'cart',
            component: templateView('Cart', cartViewLoader),
        },
        {
            path: '/checkout',
            name: 'checkout',
            component: templateView('Checkout', checkoutViewLoader),
        },
        {
            path: '/pay',
            name: 'payment',
            component: templateView('Payment', paymentViewLoader),
        },
        {
            path: '/me',
            name: 'personal-center',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'overview' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/profile',
            name: 'personal-center-profile',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'profile' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/security',
            name: 'personal-center-security',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'security' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/orders',
            name: 'personal-center-orders',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'orders' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/wallet',
            name: 'personal-center-wallet',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'wallet' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/gift-cards',
            name: 'personal-center-gift-cards',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'giftCard' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/api',
            name: 'personal-center-api',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'api' },
            meta: { requiresUserAuth: true, apiAccess: true }
        },
        {
            path: '/me/affiliate',
            name: 'personal-center-affiliate',
            component: templateView('PersonalCenter', () => import('../views/PersonalCenter.vue')),
            props: { section: 'affiliate' },
            meta: { requiresUserAuth: true }
        },
        {
            path: '/me/reseller',
            name: 'personal-center-reseller',
            redirect: '/reseller',
            meta: { requiresUserAuth: true, resellerConsole: true }
        },
        {
            path: '/reseller',
            component: resellerLayoutLoader,
            meta: { requiresUserAuth: true, resellerConsole: true },
            children: [
                { path: '', name: 'reseller-dashboard', component: () => import('../views/reseller/ResellerDashboard.vue') },
                { path: 'apply', name: 'reseller-apply', component: () => import('../views/reseller/ResellerApply.vue') },
                { path: 'domains', name: 'reseller-domains', component: () => import('../views/reseller/ResellerDomains.vue') },
                { path: 'site', name: 'reseller-site', component: () => import('../views/reseller/ResellerSiteConfig.vue') },
                { path: 'products', name: 'reseller-products', component: () => import('../views/reseller/ResellerProducts.vue') },
                { path: 'orders', name: 'reseller-orders', component: () => import('../views/reseller/ResellerOrders.vue') },
                { path: 'orders/:order_no', name: 'reseller-order-detail', component: () => import('../views/reseller/ResellerOrderDetail.vue') },
                { path: 'finance', name: 'reseller-finance', component: () => import('../views/reseller/ResellerFinance.vue') },
                { path: 'ledger', name: 'reseller-ledger', component: () => import('../views/reseller/ResellerLedger.vue') },
                { path: 'withdraws', name: 'reseller-withdraws', component: () => import('../views/reseller/ResellerWithdraws.vue') },
            ],
        },
        {
            path: '/orders/:order_no',
            name: 'order-detail',
            component: templateView('OrderDetail', () => import('../views/OrderDetail.vue')),
            meta: { requiresUserAuth: true }
        },
        {
            path: '/orders/:order_no/pickup',
            name: 'order-pickup',
            component: templateView('OrderPickup', () => import('../views/OrderDetail.vue')),
            meta: { requiresUserAuth: true }
        },
        {
            path: '/recharge-orders/:recharge_no',
            name: 'recharge-order-detail',
            component: templateView('RechargeOrderDetail', () => import('../views/RechargeOrderDetail.vue')),
            meta: { requiresUserAuth: true }
        },
        {
            path: '/guest/orders',
            name: 'guest-orders',
            component: templateView('GuestOrders', () => import('../views/GuestOrders.vue')),
        },
        {
            path: '/guest/orders/:order_no',
            name: 'guest-order-detail',
            component: templateView('GuestOrderDetail', () => import('../views/GuestOrderDetail.vue')),
        },
        {
            path: '/guest/orders/:order_no/pickup',
            name: 'guest-order-pickup',
            component: templateView('GuestOrderPickup', () => import('../views/GuestOrderDetail.vue')),
        },
        {
            path: '/blog',
            name: 'blog',
            component: templateView('Blog', blogViewLoader),
        },
        {
            path: '/blog/:slug',
            name: 'blog-detail',
            component: templateView('BlogDetail', () => import('../views/BlogDetail.vue')),
        },
        {
            path: '/notice',
            name: 'notice',
            component: templateView('Notice', noticeViewLoader),
        },
        {
            path: '/about',
            name: 'about',
            component: templateView('About', () => import('../views/About.vue')),
        },
        {
            path: '/terms',
            name: 'terms',
            component: templateView('Legal', () => import('../views/Legal.vue')),
            props: { type: 'terms' }
        },
        {
            path: '/privacy',
            name: 'privacy',
            component: templateView('Legal', () => import('../views/Legal.vue')),
            props: { type: 'privacy' }
        },
        {
            path: '/auth/login',
            name: 'user-login',
            component: templateView('auth/Login', loginViewLoader),
            meta: { userGuest: true }
        },
        {
            path: '/auth/register',
            name: 'user-register',
            component: templateView('auth/Register', () => import('../views/auth/Register.vue')),
            meta: { userGuest: true }
        },
        {
            path: '/auth/forgot',
            name: 'user-forgot',
            component: templateView('auth/Forgot', () => import('../views/auth/Forgot.vue')),
            meta: { userGuest: true }
        },
        {
            path: '/auth/telegram/callback',
            name: 'user-telegram-callback',
            component: templateView('auth/TelegramCallback', () => import('../views/auth/TelegramCallback.vue')),
        },
        {
            path: '/auth/telegram/bind',
            name: 'user-telegram-bind',
            component: templateView('auth/TelegramBind', () => import('../views/auth/TelegramBind.vue')),
            meta: { userGuest: true }
        },
        {
            path: GOOGLE_REDIRECT_FRONTEND_CALLBACK_PATH,
            name: 'user-google-callback',
            component: templateView('auth/GoogleCallback', () => import('../views/auth/GoogleCallback.vue')),
        },
        {
            path: '/:pathMatch(.*)*',
            name: 'not-found',
            component: templateView('NotFound', () => import('../views/NotFound.vue')),
        },
    ],
})

const PAYMENT_RETURN_MARKERS = [
    'epay_return',
    'alipay_return',
    'wechat_return',
    'epusdt_return',
    'bepusdt_return',
    'tokenpay_return',
    'okpay_return',
    'pp_return',
    'stripe_return',
]

const hasPaymentReturnQuery = (query: Record<string, unknown>) => PAYMENT_RETURN_MARKERS.some(
    (marker) => String(query[marker] ?? '').toLowerCase() === '1',
)

const extractSearchFromFullPath = (fullPath: string) => {
    const index = fullPath.indexOf('?')
    return index >= 0 ? fullPath.slice(index) : ''
}

// Navigation Guard
router.beforeEach(async (to, from, next) => {
    // 支付回跳携带的游客凭证先落盘，后续路由重定向/清理 query 不会丢失。
    captureGuestPayResumeFromLocation(extractSearchFromFullPath(to.fullPath))
    if (to.name !== 'payment' && hasPaymentReturnQuery(to.query as Record<string, unknown>)) {
        next({ path: '/pay', query: to.query, replace: true })
        return
    }
    // 离开列表页前记住用户正在看的商品，返回时按锚点恢复
    if (from.name && to.path !== from.path && LIST_ANCHOR_ROUTES.has(String(from.name))) {
        captureListAnchor(from.path)
    }
    const userAuthStore = useUserAuthStore()
    const appStore = useAppStore()
    // 先完成推广码校验与落盘，再做结算登录判断；否则直接打开 /checkout?aff=xxx
    // 时归因尚未写入，游客会被放行。
    await captureAffiliateFromRoute(to)

    // Ensure config is loaded before checking template mode
    if (!appStore.config) {
        await appStore.loadConfig()
    }

    // 通过推广链接进入的访客必须登录/注册后才能下单，避免佣金绕过注册绑定。
    // 游客查单、商品浏览、公告、客服等功能不受影响。
    if ((to.name === 'checkout' || to.name === 'payment') && !userAuthStore.isAuthenticated && getAffiliateCode() && !hasPaymentReturnQuery(to.query as Record<string, unknown>)) {
        const redirect = encodeURIComponent(to.fullPath)
        next(`/auth/login?redirect=${redirect}`)
        return
    }

    if (to.meta.requiresUserAuth) {
        if (!userAuthStore.isAuthenticated) {
            const redirect = encodeURIComponent(to.fullPath)
            next(`/auth/login?redirect=${redirect}`)
        } else if (to.meta.resellerConsole && !appStore.canAccessResellerConsole) {
            toast.info(i18n.global.t('personalCenter.featureDisabled.reseller'))
            next('/me')
        } else if (to.meta.apiAccess && !isFeatureFlagEnabled(appStore.config, 'api_access')) {
            toast.info(i18n.global.t('personalCenter.featureDisabled.api'))
            next('/me')
        } else {
            next()
        }
    }
    else if (to.meta.userGuest) {
        if (userAuthStore.isAuthenticated) {
            const redirect = typeof to.query.redirect === 'string' ? to.query.redirect : ''
            next(redirect.startsWith('/') && !redirect.startsWith('//') ? redirect : '/me/orders')
        } else {
            next()
        }
    }
    else {
        next()
    }
})

// Update SEO on route change
router.afterEach(() => {
    const appStore = useAppStore()
    const telegramMiniAppStore = useTelegramMiniAppStore()
    appStore.applySEO()
    telegramMiniAppStore.syncRouteBackButton(router.currentRoute.value.path, () => {
        if (window.history.length > 1) {
            router.back()
            return
        }
        void router.push('/')
    })
})

// 滚动完全交给 scrollBehavior / 锚点恢复，避免浏览器原生恢复抢跑后再被纠正
if (typeof window !== 'undefined') {
    // 从支付 App 返回触发 bfcache 恢复时，若停留在首页等非支付页，兜底送回支付返回页。
    window.addEventListener('pageshow', (event) => {
        if (!event.persisted) return
        const current = router.currentRoute.value
        if (current.name !== 'payment' && hasPaymentReturnQuery(current.query as Record<string, unknown>)) {
            void router.replace({ path: '/pay', query: current.query })
        }
    })
    if ('scrollRestoration' in window.history) {
        window.history.scrollRestoration = 'manual'
    }
}

export default router
