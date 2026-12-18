<template>
  <Teleport to="body">
    <template v-if="!hidden">
      <SupportLauncher
        v-if="!open"
        :unread="0"
        :style="launcherStyle"
        :data-desktop-off="desktop.enabled ? '0' : '1'"
        :data-mobile-off="mobile.enabled ? '0' : '1'"
        @open="openSupport"
      />
      <SupportPanel v-else-if="isAuthenticated" :style="panelStyle" @close="closeSupport" />
      <SupportLoginDialog
        v-else
        @close="closeSupport"
        @login="goLogin"
        @register="goRegister"
      />
    </template>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserAuthStore } from '../../stores/userAuth'
import { useAppStore } from '../../stores/app'
import SupportLauncher from './SupportLauncher.vue'
import SupportLoginDialog from './SupportLoginDialog.vue'
import SupportPanel from './SupportPanel.vue'
import { supportOpenSignal } from './supportBus'
import {
  backToTopLift,
  launcherEdgeVars,
  panelEdgeVars,
  resolveSupportWidgetConfig,
} from './supportConfig'
import { unlockSupportAudio } from './support.utils'
import './support.css'

const route = useRoute()
const router = useRouter()
const userAuthStore = useUserAuthStore()
const appStore = useAppStore()

const LAUNCHER_HEIGHT_DESKTOP = 42
const LAUNCHER_HEIGHT_MOBILE = 48

const open = ref(false)
const isAuthenticated = computed(() => userAuthStore.isAuthenticated)
const hidden = computed(() => {
  return appStore.config?.support_available !== true
    || route.path.startsWith('/auth/')
    || route.path.startsWith('/admin')
    || route.meta.resellerConsole === true
})

const supportConfig = computed(() => resolveSupportWidgetConfig(appStore.config?.support_widget_config))
const desktop = computed(() => supportConfig.value.desktop)
const mobile = computed(() => supportConfig.value.mobile)

const launcherStyle = computed(() => ({
  ...launcherEdgeVars(desktop.value),
  ...launcherEdgeVars(mobile.value, '-m'),
}))

const panelStyle = computed(() => panelEdgeVars(desktop.value))

watchEffect(() => {
  const root = document.documentElement
  root.style.setProperty('--dj-back-top-lift', `${backToTopLift(desktop.value, LAUNCHER_HEIGHT_DESKTOP)}px`)
  root.style.setProperty('--dj-back-top-lift-m', `${backToTopLift(mobile.value, LAUNCHER_HEIGHT_MOBILE)}px`)
})

onUnmounted(() => {
  const root = document.documentElement
  root.style.removeProperty('--dj-back-top-lift')
  root.style.removeProperty('--dj-back-top-lift-m')
})

function openSupport(): void {
  if (hidden.value) return
  unlockSupportAudio()
  open.value = true
}

function closeSupport(): void {
  open.value = false
}

function supportRedirect(): string {
  const url = new URL(window.location.href)
  url.searchParams.set('support', '1')
  return `${url.pathname}${url.search}${url.hash}`
}

function goLogin(): void {
  const redirect = supportRedirect()
  open.value = false
  void router.push(`/auth/login?redirect=${encodeURIComponent(redirect)}`)
}

function goRegister(): void {
  const redirect = supportRedirect()
  open.value = false
  void router.push(`/auth/register?redirect=${encodeURIComponent(redirect)}`)
}

function clearSupportQuery(): void {
  if (route.query.support !== '1') return
  const query = { ...route.query }
  delete query.support
  void router.replace({ path: route.path, query, hash: route.hash })
}

watch(
  () => route.query.support,
  (value) => {
    if (value !== '1') return
    open.value = true
    unlockSupportAudio()
    void nextTick(clearSupportQuery)
  },
  { immediate: true },
)

watch(supportOpenSignal, () => {
  openSupport()
})

watch(isAuthenticated, (value) => {
  if (!value) open.value = false
})

watch(hidden, (value) => {
  if (value) open.value = false
})
</script>