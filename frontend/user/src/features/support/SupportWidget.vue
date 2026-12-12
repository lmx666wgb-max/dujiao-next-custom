<template>
  <Teleport to="body">
    <template v-if="!hidden">
      <SupportLauncher v-if="!open" @open="openSupport" />
      <SupportPanel v-else-if="isAuthenticated" @close="closeSupport" />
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
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserAuthStore } from '../../stores/userAuth'
import SupportLauncher from './SupportLauncher.vue'
import SupportLoginDialog from './SupportLoginDialog.vue'
import SupportPanel from './SupportPanel.vue'
import { unlockSupportAudio } from './support.utils'
import './support.css'

const route = useRoute()
const router = useRouter()
const userAuthStore = useUserAuthStore()

const open = ref(false)
const isAuthenticated = computed(() => userAuthStore.isAuthenticated)
const hidden = computed(() => {
  return route.path.startsWith('/auth/')
    || route.path.startsWith('/admin')
    || route.meta.resellerConsole === true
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

watch(isAuthenticated, (value) => {
  if (!value) open.value = false
})

watch(hidden, (value) => {
  if (value) open.value = false
})
</script>
