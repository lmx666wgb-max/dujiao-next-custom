import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { useEmailNotAllowedDialog } from './useEmailNotAllowedDialog'
import {
  DEFAULT_ALLOWED_EMAIL_DOMAINS,
  TG_EMAIL_BIND_REDIRECT_KEY,
  getAllowedEmailDomainsFromConfig,
  isEmailDomainNotAllowedError,
  isUnsupportedEmailDomain,
} from '../utils/emailPolicy'
import { debounceAsync } from '../utils/debounce'

const DEFAULT_FAMILY_DOMAINS = new Set<string>(DEFAULT_ALLOWED_EMAIL_DOMAINS)

export function useTelegramEmailBind() {
  const router = useRouter()
  const route = useRoute()
  const appStore = useAppStore()
  const userAuthStore = useUserAuthStore()
  const { t } = useI18n()
  const { openEmailNotAllowed } = useEmailNotAllowedDialog()

  const email = ref('')
  const password = ref('')
  const showPassword = ref(false)
  const code = ref('')
  const inviteCode = ref('')
  const error = ref('')
  const sending = ref(false)
  const submitting = ref(false)
  const countdown = ref(0)
  let timer: number | undefined

  const emailVerificationEnabled = computed(() => appStore.config?.email_verification_enabled !== false)
  const inviteOnlyEnabled = computed(() => appStore.config?.invite_only_enabled === true)
  const allowedEmailDomains = computed(() => getAllowedEmailDomainsFromConfig(appStore.config))
  const emailHelperText = computed(() => {
    const domains = allowedEmailDomains.value
    if (domains.every((domain) => DEFAULT_FAMILY_DOMAINS.has(domain))) {
      return t('auth.telegramBind.emailHelper')
    }
    return t('auth.telegramBind.supportedDomainsHint', {
      domains: domains.map((domain) => `@${domain}`).join('、'),
    })
  })

  const stopCountdown = () => {
    if (timer) {
      window.clearInterval(timer)
      timer = undefined
    }
  }

  const startCountdown = () => {
    stopCountdown()
    countdown.value = 60
    timer = window.setInterval(() => {
      countdown.value -= 1
      if (countdown.value <= 0) stopCountdown()
    }, 1000)
  }

  const validateEmail = (): string => {
    const normalized = email.value.trim().toLowerCase()
    if (!normalized) {
      error.value = t('auth.telegramBind.errors.emailRequired')
      return ''
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(normalized)) {
      error.value = t('formValidation.emailInvalid')
      return ''
    }
    if (isUnsupportedEmailDomain(normalized, allowedEmailDomains.value)) {
      openEmailNotAllowed({ email: normalized })
      return ''
    }
    return normalized
  }

  const performSendCode = async () => {
    error.value = ''
    const currentEmail = validateEmail()
    if (!currentEmail || countdown.value > 0) return
    sending.value = true
    try {
      await userAuthStore.sendVerifyCode({
        email: currentEmail,
        purpose: 'telegram_bind',
      })
      startCountdown()
    } catch (err: any) {
      if (isEmailDomainNotAllowedError(err)) {
        openEmailNotAllowed({ email: currentEmail })
      } else {
        error.value = err?.message || t('auth.telegramBind.errors.sendCodeFailed')
      }
    } finally {
      sending.value = false
    }
  }

  const handleSendCode = debounceAsync(performSendCode, 200)

  const performBind = async () => {
    error.value = ''
    if (!userAuthStore.emailBindTicket) {
      error.value = t('auth.telegramBind.errors.ticketMissing')
      return
    }
    const currentEmail = validateEmail()
    if (!currentEmail) return
    if (!password.value) {
      error.value = t('auth.telegramBind.errors.passwordRequired')
      return
    }
    if (emailVerificationEnabled.value && !code.value.trim()) {
      error.value = t('auth.telegramBind.errors.codeRequired')
      return
    }
    if (inviteOnlyEnabled.value && !inviteCode.value.trim()) {
      error.value = t('auth.telegramBind.errors.inviteCodeRequired')
      return
    }

    submitting.value = true
    try {
      const result = await userAuthStore.completeTelegramEmailBind({
        email: currentEmail,
        password: password.value,
        code: emailVerificationEnabled.value ? code.value.trim() : undefined,
        invite_code: inviteOnlyEnabled.value ? inviteCode.value.trim() : undefined,
      })
      const stored = sessionStorage.getItem(TG_EMAIL_BIND_REDIRECT_KEY) || ''
      const target = stored.startsWith('/') && !stored.startsWith('//') ? stored : '/me/orders'
      sessionStorage.removeItem(TG_EMAIL_BIND_REDIRECT_KEY)
      if (result.requiresTotp) {
        await router.replace({
          path: '/auth/login',
          query: {
            tg2fa: '1',
            ...(target !== '/me/orders' ? { redirect: target } : {}),
          },
        })
        return
      }
      await router.replace(target)
    } catch (err: any) {
      if (isEmailDomainNotAllowedError(err)) {
        openEmailNotAllowed({ email: currentEmail })
      } else {
        const raw = String(err?.message || '').trim()
        error.value = Number(err?.status || 0) >= 500 || !raw
          ? t('auth.telegramBind.errors.bindFailed')
          : raw
      }
    } finally {
      submitting.value = false
    }
  }

  const handleBind = debounceAsync(performBind, 200)

  const cancelBind = () => {
    stopCountdown()
    userAuthStore.clearEmailBindTicket()
    sessionStorage.removeItem(TG_EMAIL_BIND_REDIRECT_KEY)
    void router.replace('/auth/login')
  }

  onMounted(async () => {
    if (!userAuthStore.emailBindTicket) {
      await router.replace('/auth/login')
      return
    }
    await appStore.loadConfig(true)
    const redirect = route.query.redirect
    if (typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')) {
      sessionStorage.setItem(TG_EMAIL_BIND_REDIRECT_KEY, redirect)
    }
  })

  onBeforeUnmount(stopCountdown)

  return {
    appStore,
    userAuthStore,
    email,
    password,
    showPassword,
    code,
    inviteCode,
    error,
    sending,
    submitting,
    countdown,
    emailVerificationEnabled,
    inviteOnlyEnabled,
    allowedEmailDomains,
    emailHelperText,
    handleSendCode,
    handleBind,
    cancelBind,
  }
}