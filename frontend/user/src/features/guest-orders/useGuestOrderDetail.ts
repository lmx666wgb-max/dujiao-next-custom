import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { guestOrderAPI } from '@/api'
import { debounceAsync } from '@/utils/debounce'
import { clearGuestOrderAuth, loadGuestOrderAuth, saveGuestOrderAuth } from '@/utils/guestOrderAuth'
import { resolveGuestOrderDetailViewState } from '@/utils/guestOrderDetailState'
import { useOrderDisplayHelpers } from '@/composables/useOrderDisplayHelpers'
import { useAppStore } from '@/stores/app'
import { useEmailNotAllowedDialog } from '@/composables/useEmailNotAllowedDialog'
import {
  getAllowedEmailDomainsFromConfig,
  isEmailDomainNotAllowedError,
  isUnsupportedEmailDomain,
} from '@/utils/emailPolicy'

/**
 * Prism 本地游客订单详情逻辑；classic / vault 继续使用共享 composable。
 */
export function useGuestOrderDetail() {
  const route = useRoute()
  const router = useRouter()
  const { t } = useI18n()
  const appStore = useAppStore()
  const { openEmailNotAllowed } = useEmailNotAllowedDialog()

  const loading = ref(true)
  const domainBlocked = ref(false)
  const order = ref<any>(null)
  const authError = ref('')
  const auth = ref({
    email: '',
    order_password: '',
  })
  const fulfillmentDownloading = ref(false)

  const helpers = useOrderDisplayHelpers(order)

  const handleDownloadFulfillment = async (orderNo: string) => {
    if (fulfillmentDownloading.value) return
    fulfillmentDownloading.value = true
    try {
      const res = await guestOrderAPI.downloadFulfillment(orderNo, {
        email: auth.value.email,
        order_password: auth.value.order_password,
      })
      const blob = new Blob([res.data], { type: 'text/plain; charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `fulfillment-${orderNo}.txt`
      a.click()
      URL.revokeObjectURL(url)
    } catch (err: any) {
      if (isEmailDomainNotAllowedError(err)) {
        openEmailNotAllowed({ email: auth.value.email.trim() })
      }
    } finally {
      fulfillmentDownloading.value = false
    }
  }

  const loadSavedAuth = () => {
    auth.value = loadGuestOrderAuth()
  }

  const guestPasswordRequired = computed(() => Boolean(appStore.config?.guest_order_password_required))
  const hasAuth = computed(() => Boolean(auth.value.email && (!guestPasswordRequired.value || auth.value.order_password)))
  const showAuthForm = computed(() => !hasAuth.value || authError.value !== '' || domainBlocked.value)
  const viewState = computed(() => resolveGuestOrderDetailViewState({
    loading: loading.value,
    order: order.value,
    showAuthForm: showAuthForm.value,
  }))

  const loadOrder = async () => {
    loading.value = true
    try {
      if (!hasAuth.value) {
        order.value = null
        authError.value = guestPasswordRequired.value ? t('guestOrderDetail.authRequired') : t('guestOrderDetail.authRequiredEmail')
        return
      }
      if (isUnsupportedEmailDomain(auth.value.email, getAllowedEmailDomainsFromConfig(appStore.config))) {
        order.value = null
        authError.value = ''
        domainBlocked.value = true
        openEmailNotAllowed({ email: auth.value.email.trim() })
        return
      }
      const response = await guestOrderAPI.detail(String(route.params.order_no || '').trim(), {
        email: auth.value.email,
        order_password: auth.value.order_password,
      })
      order.value = response.data.data
      authError.value = ''
      domainBlocked.value = false
    } catch (error: any) {
      order.value = null
      if (isEmailDomainNotAllowedError(error)) {
        authError.value = ''
        domainBlocked.value = true
        openEmailNotAllowed({ email: auth.value.email.trim() })
      } else {
        authError.value = t('guestOrderDetail.authInvalid')
      }
    } finally {
      loading.value = false
    }
  }

  const debouncedLoadOrder = debounceAsync(loadOrder, 300)

  const persistAuth = () => {
    saveGuestOrderAuth({
      email: auth.value.email,
      order_password: auth.value.order_password,
    })
  }

  const handleAuthSubmit = async () => {
    authError.value = ''
    if (!hasAuth.value) {
      authError.value = guestPasswordRequired.value ? t('guestOrderDetail.authRequired') : t('guestOrderDetail.authRequiredEmail')
      return
    }
    if (isUnsupportedEmailDomain(auth.value.email, getAllowedEmailDomainsFromConfig(appStore.config))) {
      domainBlocked.value = true
      openEmailNotAllowed({ email: auth.value.email.trim() })
      return
    }
    persistAuth()
    loading.value = true
    await debouncedLoadOrder()
  }

  const clearAuth = () => {
    clearGuestOrderAuth()
    auth.value = { email: '', order_password: '' }
    order.value = null
    domainBlocked.value = false
    authError.value = guestPasswordRequired.value ? t('guestOrderDetail.authRequired') : t('guestOrderDetail.authRequiredEmail')
  }

  onMounted(() => {
    if (!route.params.order_no) {
      router.push('/guest/orders')
      return
    }
    loadSavedAuth()
    loadOrder()
  })

  onUnmounted(() => {
    debouncedLoadOrder.cancel()
  })

  return {
    loading,
    order,
    authError,
    auth,
    showAuthForm,
    guestPasswordRequired,
    viewState,
    handleAuthSubmit,
    clearAuth,
    fulfillmentDownloading,
    handleDownloadFulfillment,
    ...helpers,
  }
}
