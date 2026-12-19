<template>
  <div :class="outerClass">
    <div :class="containerClass">
      <div :class="topBarClass">
        <a href="/auth/login" :class="backLinkClass" @click.prevent="cancelBind">
          <component :is="variant === 'vault' ? ArrowLeft : ChevronLeft" :class="variant === 'vault' ? 'h-4 w-4' : 'h-3.5 w-3.5'" aria-hidden="true" />
          {{ t('auth.telegramCallback.backToLogin') }}
        </a>
        <span v-if="variant === 'vault'" class="inline-flex items-center rounded-full bg-muted px-2.5 py-1 text-[11px] font-semibold text-muted-foreground">
          {{ t('navbar.personalCenter') }}
        </span>
      </div>

      <component :is="cardTag" :class="cardClass">
        <div :class="headerClass">
          <template v-if="variant === 'prism' || variant === 'atelier'">
            <span class="inline-flex h-5 items-center rounded-[6px] border bg-background px-2 text-[11px] font-semibold tracking-[0.03em] text-muted-foreground">
              {{ brandSiteName }}
            </span>
          </template>
          <template v-else-if="variant === 'vault'">
            <p class="text-[11px] font-bold uppercase tracking-[0.2em] text-primary">{{ brandSiteName }}</p>
          </template>
          <template v-else>
            <p class="text-[13px] font-semibold text-muted-foreground">{{ brandSiteName }}</p>
          </template>

          <h1 :class="titleClass">{{ t('auth.telegramBind.title') }}</h1>
          <p :class="subtitleClass">{{ t('auth.telegramBind.subtitle') }}</p>
        </div>

        <form class="space-y-4" novalidate @submit.prevent="handleBind">
          <div>
            <label for="telegram-bind-email" class="mb-2 flex items-center gap-1.5 text-[12.5px] font-semibold text-muted-foreground">
              <Mail class="h-3.5 w-3.5 opacity-60" aria-hidden="true" />
              {{ t('auth.telegramBind.emailLabel') }}
            </label>
            <Input
              id="telegram-bind-email"
              v-model="email"
              type="email"
              inputmode="email"
              autocomplete="email"
              autocapitalize="none"
              spellcheck="false"
              class="h-11 rounded-[12px]"
              :placeholder="t('auth.telegramBind.emailPlaceholder')"
            />
            <p class="mt-1.5 text-xs text-muted-foreground">{{ emailHelperText }}</p>
          </div>

          <div v-if="inviteOnlyEnabled">
            <label for="telegram-bind-invite" class="mb-2 flex items-center gap-1.5 text-[12.5px] font-semibold text-muted-foreground">
              <Ticket class="h-3.5 w-3.5 opacity-60" aria-hidden="true" />
              {{ t('auth.invite.codeLabel') }}
            </label>
            <Input
              id="telegram-bind-invite"
              v-model="inviteCode"
              type="text"
              autocomplete="off"
              class="h-11 rounded-[12px]"
              :placeholder="t('auth.invite.codePlaceholder')"
            />
            <p class="mt-1.5 text-xs text-muted-foreground">{{ t('auth.telegramBind.inviteHint') }}</p>
          </div>

          <div>
            <label for="telegram-bind-password" class="mb-2 flex items-center gap-1.5 text-[12.5px] font-semibold text-muted-foreground">
              <Lock class="h-3.5 w-3.5 opacity-60" aria-hidden="true" />
              {{ t('auth.login.passwordLabel') }}
            </label>
            <div class="relative">
              <Input
                id="telegram-bind-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                autocomplete="current-password"
                class="h-11 rounded-[12px] pr-10"
                :placeholder="t('auth.telegramBind.passwordPlaceholder')"
              />
              <button
                type="button"
                class="absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground transition-colors hover:text-foreground"
                :aria-label="showPassword ? t('auth.login.hidePassword') : t('auth.login.showPassword')"
                @click="showPassword = !showPassword"
              >
                <EyeOff v-if="showPassword" class="h-4 w-4" aria-hidden="true" />
                <Eye v-else class="h-4 w-4" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div v-if="emailVerificationEnabled">
            <label for="telegram-bind-code" class="mb-2 flex items-center gap-1.5 text-[12.5px] font-semibold text-muted-foreground">
              <ShieldCheck class="h-3.5 w-3.5 opacity-60" aria-hidden="true" />
              {{ t('auth.register.codeLabel') }}
            </label>
            <div class="flex gap-2">
              <Input
                id="telegram-bind-code"
                v-model="code"
                type="text"
                inputmode="numeric"
                autocomplete="one-time-code"
                class="h-11 min-w-0 flex-1 rounded-[12px]"
                :placeholder="t('auth.register.codePlaceholder')"
              />
              <Button
                type="button"
                variant="secondary"
                class="h-11 shrink-0 whitespace-nowrap rounded-[11px] px-4"
                :disabled="sending || countdown > 0"
                @click="handleSendCode"
              >
                {{ countdown > 0 ? t('auth.common.countdown', { seconds: countdown }) : t('auth.common.sendCode') }}
              </Button>
            </div>
          </div>

          <Alert v-if="error" variant="destructive" class="text-center">
            <AlertDescription>{{ error }}</AlertDescription>
          </Alert>

          <Button
            type="submit"
            :disabled="submitting"
            class="h-11.5 w-full rounded-[11px] bg-primary font-semibold text-primary-foreground shadow-xs hover:bg-primary/90"
          >
            <Loader2 v-if="submitting" class="h-4 w-4 animate-spin" aria-hidden="true" />
            <UserCheck v-else class="h-4 w-4" aria-hidden="true" />
            {{ submitting ? t('auth.telegramBind.submitting') : t('auth.telegramBind.submit') }}
          </Button>
        </form>

        <div class="mt-4 text-center">
          <button
            type="button"
            class="text-sm font-medium text-muted-foreground underline-offset-4 transition-colors hover:text-foreground hover:underline"
            @click="cancelBind"
          >
            {{ t('auth.telegramBind.cancel') }}
          </button>
        </div>
      </component>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeft,
  ChevronLeft,
  Eye,
  EyeOff,
  Loader2,
  Lock,
  Mail,
  ShieldCheck,
  Ticket,
  UserCheck,
} from 'lucide-vue-next'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { useAppStore } from '@/stores/app'
import { useTelegramEmailBind } from '@/composables/useTelegramEmailBind'
import { usePageSeo } from '@/composables/usePageSeo'

const props = withDefaults(defineProps<{
  variant?: 'prism' | 'atelier' | 'vault' | 'classic'
}>(), {
  variant: 'classic',
})

const { t } = useI18n()
const appStore = useAppStore()
usePageSeo({ title: () => t('auth.telegramBind.title'), noindex: () => true })

const {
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
  emailHelperText,
  handleSendCode,
  handleBind,
  cancelBind,
} = useTelegramEmailBind()

const brandSiteName = computed(() => {
  const siteName = String(appStore.config?.brand?.site_name || '').trim()
  return siteName !== '' ? siteName : '喵喵小店'
})

const outerClass = computed(() => {
  if (props.variant === 'vault') return 'flex min-h-[70vh] items-center justify-center px-4 py-12 text-foreground'
  if (props.variant === 'classic') return 'relative flex min-h-screen items-center justify-center bg-background px-4 py-16 text-foreground sm:px-6'
  return 'relative flex min-h-screen items-center justify-center px-4 pb-16 pt-[96px] text-foreground sm:px-6'
})

const containerClass = computed(() => {
  if (props.variant === 'prism') return 'at-container-form w-full'
  if (props.variant === 'classic') return 'relative z-10 w-full max-w-lg'
  return 'w-full max-w-[460px]'
})

const topBarClass = computed(() => {
  if (props.variant === 'vault') return 'mb-3.5 flex items-center justify-between px-1'
  return 'mb-4'
})

const backLinkClass = computed(() => {
  if (props.variant === 'vault') return 'inline-flex items-center gap-1.5 text-sm font-semibold text-muted-foreground transition-colors hover:text-primary'
  return 'theme-pill-link pl-2.5 pr-3.5'
})

const cardTag = computed(() => (props.variant === 'vault' ? Card : 'div'))

const cardClass = computed(() => {
  if (props.variant === 'prism') return 'prism-card rounded-[16px] bg-card p-6 sm:p-8'
  if (props.variant === 'atelier') return 'atelier-card rounded-[16px] bg-card p-6 sm:p-8'
  if (props.variant === 'vault') return 'p-7 shadow-[var(--shadow-lg)] sm:p-9'
  return 'theme-float rounded-[22px] bg-card p-6 sm:rounded-[28px] sm:p-9'
})

const headerClass = computed(() => {
  if (props.variant === 'vault') return 'mb-7 text-center'
  if (props.variant === 'classic') return 'mb-7'
  return 'mb-6 border-b pb-5'
})

const titleClass = computed(() => {
  if (props.variant === 'prism') return 'at-h1 mt-2.5'
  if (props.variant === 'atelier') return 'mt-2.5 text-[26px] font-bold leading-tight tracking-[-0.025em]'
  if (props.variant === 'vault') return 'mt-3 text-3xl font-extrabold'
  return 'mt-2 text-[28px] font-bold leading-tight tracking-tight'
})

const subtitleClass = computed(() => {
  if (props.variant === 'classic') return 'mt-2 text-sm text-muted-foreground'
  if (props.variant === 'vault') return 'mt-2 text-sm text-muted-foreground'
  return 'mt-1.5 text-sm text-muted-foreground'
})
</script>