import { reactive } from 'vue'

export type EmailNotAllowedDialogMode = 'default' | 'google'

interface EmailNotAllowedDialogState {
  open: boolean
  mode: EmailNotAllowedDialogMode
  email: string
  onPrimary?: () => void
  onSecondary?: () => void
}

const state = reactive<EmailNotAllowedDialogState>({
  open: false,
  mode: 'default',
  email: '',
  onPrimary: undefined,
  onSecondary: undefined,
})

export function useEmailNotAllowedDialog() {
  const closeEmailNotAllowed = () => {
    state.open = false
    state.onPrimary = undefined
    state.onSecondary = undefined
  }

  const openEmailNotAllowed = (options: { email?: string; onRetry?: () => void } = {}) => {
    state.mode = 'default'
    state.email = String(options.email || '').trim()
    state.onPrimary = options.onRetry
    state.onSecondary = undefined
    state.open = true
  }

  const openGoogleEmailNotAllowed = (options: {
    email?: string
    onSwitchAccount?: () => void
    onBackLogin?: () => void
  } = {}) => {
    state.mode = 'google'
    state.email = String(options.email || '').trim()
    state.onPrimary = options.onSwitchAccount
    state.onSecondary = options.onBackLogin
    state.open = true
  }

  const triggerPrimary = () => {
    const callback = state.onPrimary
    closeEmailNotAllowed()
    callback?.()
  }

  const triggerSecondary = () => {
    const callback = state.onSecondary
    closeEmailNotAllowed()
    callback?.()
  }

  return {
    emailNotAllowedState: state,
    openEmailNotAllowed,
    openGoogleEmailNotAllowed,
    closeEmailNotAllowed,
    triggerEmailNotAllowedPrimary: triggerPrimary,
    triggerEmailNotAllowedSecondary: triggerSecondary,
  }
}