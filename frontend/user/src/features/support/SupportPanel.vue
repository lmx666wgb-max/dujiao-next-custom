<template>
  <div
    ref="panelEl"
    v-bind="$attrs"
    class="dj-support dj-support-panel"
    :class="{ 'is-mobile-sheet': isMobile, 'is-closing': closing, 'is-keyboard-open': keyboardOpen }"
    role="dialog"
    :aria-modal="isMobile ? 'true' : undefined"
    aria-label="在线客服"
  >
    <header class="dj-support-head">
      <button type="button" class="dj-support-icon-btn dj-support-back-btn" aria-label="返回" @click="requestClose">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="m15 18-6-6 6-6" />
        </svg>
      </button>

      <div class="dj-support-avatar">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path fill="currentColor" d="M7.9 20A9 9 0 1 0 4 16.1L2 22 7.9 20Z" />
          <circle cx="8.2" cy="11.6" r="1.15" fill="#4f46e5" />
          <circle cx="12" cy="11.6" r="1.15" fill="#4f46e5" />
          <circle cx="15.8" cy="11.6" r="1.15" fill="#4f46e5" />
        </svg>
        <span class="dj-support-avatar-dot" :class="{ 'is-online': serviceReady }"></span>
      </div>

      <div class="dj-support-title-wrap">
        <div class="dj-support-title">在线客服</div>
        <div class="dj-support-mobile-status" :class="{ 'is-online': serviceReady }">
          <span class="dj-support-status-dot"></span>{{ serviceReady ? '在线' : '离线' }}
        </div>
      </div>

      <div class="dj-support-head-actions">
        <button type="button" class="dj-support-icon-btn dj-support-close-btn" aria-label="关闭" @click="requestClose">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
            <path d="M6 6l12 12M18 6 6 18" />
          </svg>
        </button>
      </div>
    </header>

    <div v-if="loading" class="dj-support-skeleton" aria-label="加载中">
      <span></span><span></span><span></span>
    </div>

    <div v-else-if="loadError" class="dj-support-state">
      <div class="dj-support-state-icon">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
          <circle cx="12" cy="12" r="9" />
          <path d="M12 7.5v5.5M12 16.5v.2" />
        </svg>
      </div>
      <div class="dj-support-state-text">{{ loadError }}</div>
      <button type="button" @click="initialize">重试</button>
    </div>

    <div v-else ref="bodyEl" class="dj-support-body" aria-live="polite">
      <div v-if="messages.length === 0" class="dj-support-time">今天</div>

      <div v-if="messages.length === 0" class="dj-support-row dj-support-welcome" role="status">
        <div class="dj-support-bubble">
          您好，欢迎来到喵喵小店！<br />
          有问题请直接留言，客服看到后会尽快回复；回复稍慢时，还请您耐心等待，感谢理解。
        </div>
      </div>

      <template v-for="(message, index) in messages" :key="message.uuid">
        <div v-if="showDivider(index)" class="dj-support-time">{{ formatMessageTime(message.created_at) }}</div>

        <div class="dj-support-row" :class="{ 'is-own': isOwnMessage(message) }">
          <template v-if="visibleImages(message).length > 0">
            <button
              v-for="(attachment, imageIndex) in visibleImages(message)"
              :key="attachment.uuid || imageIndex"
              type="button"
              class="dj-support-image"
              :aria-label="attachment.name || '图片'"
              @click="previewImage = normalizeAttachmentURL(attachment.url || attachment.thumbnail_url)"
            >
              <img
                :src="normalizeAttachmentURL(attachment.thumbnail_url || attachment.url)"
                :alt="attachment.name || '图片'"
                decoding="async"
                @load="handleImageLoad"
              />
            </button>
          </template>

          <div
            v-if="messageHtml(message)"
            class="dj-support-bubble is-html"
            v-html="messageHtml(message)"
          ></div>
          <div v-else-if="messageText(message)" class="dj-support-bubble">{{ messageText(message) }}</div>

          <button
            v-for="attachment in nonImageAttachments(message)"
            :key="attachment.uuid || attachment.name"
            type="button"
            class="dj-support-file"
            @click="downloadAttachment(attachment)"
          >
            <svg viewBox="0 0 24 24" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
              <path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9Z" />
              <path d="M14 3v6h6" />
            </svg>
            {{ attachment.name || '附件' }}
          </button>
        </div>
      </template>

      <div v-if="agentTyping" class="dj-support-typing" aria-label="客服正在输入">
        <span></span><span></span><span></span>
      </div>
    </div>

    <div v-if="!loading && !loadError" class="dj-support-composer">
      <div v-if="previewUrl" class="dj-support-preview">
        <div class="dj-support-preview-thumb">
          <img :src="previewUrl" alt="" />
          <button type="button" class="dj-support-preview-remove" aria-label="移除图片" @click="clearPendingFile">×</button>
        </div>
      </div>

      <SupportEmojiPicker
        v-if="emojiOpen"
        @select="insertEmoji"
        @close="emojiOpen = false"
      />

      <div class="dj-support-input-row">
        <button
          type="button"
          class="dj-support-tool"
          aria-label="发送图片"
          :class="{ 'is-active': preparingImage }"
          @click="chooseImage"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <rect x="3" y="4" width="18" height="16" rx="3" />
            <circle cx="8.5" cy="9" r="1.4" />
            <path d="m4 17 5-5 4 4 2-2 5 5" />
          </svg>
        </button>

        <button
          type="button"
          class="dj-support-tool dj-support-emoji-btn"
          aria-label="表情"
          :class="{ 'is-active': emojiOpen }"
          @click="toggleEmoji"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
            <circle cx="12" cy="12" r="9" />
            <path d="M8.5 14.5a4.5 4.5 0 0 0 7 0" />
            <circle cx="9" cy="9.5" r="0.8" fill="currentColor" stroke="none" />
            <circle cx="15" cy="9.5" r="0.8" fill="currentColor" stroke="none" />
          </svg>
        </button>

        <textarea
          ref="textareaEl"
          v-model="draft"
          class="dj-support-input"
          rows="1"
          placeholder="输入消息"
          enterkeyhint="send"
          @input="handleInput"
          @focus="handleComposerFocus"
          @blur="handleComposerBlur"
          @select="rememberSelection"
          @click="rememberSelection"
          @keydown="handleKeydown"
        ></textarea>

        <button
          type="button"
          class="dj-support-send"
          aria-label="发送"
          :disabled="!canSend"
          @mousedown.prevent
          @pointerdown="handleSendPointerDown"
          @click="send"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="m4 4 16 8-16 8 4-8-4-8Z" />
            <path d="M8 12h12" />
          </svg>
        </button>
      </div>

      <div v-if="notice" class="dj-support-notice" role="status">{{ notice }}</div>

      <input
        ref="fileInputEl"
        type="file"
        accept="image/jpeg,image/png,image/gif,image/webp"
        hidden
        @change="handleFileChange"
      />
    </div>

    <Teleport to="body">
      <div
        v-if="isMobile"
        class="dj-support-sheet-backdrop"
        :class="{ 'is-closing': closing }"
        aria-hidden="true"
        @pointerdown="onBackdropPointerDown"
        @pointerup="onBackdropPointerUp"
        @pointercancel="onBackdropPointerCancel"
      ></div>
      <div v-if="previewImage" class="dj-support dj-support-lightbox" @click="previewImage = ''">
        <img :src="previewImage" alt="" />
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import SupportEmojiPicker from './SupportEmojiPicker.vue'
import {
  SUPPORT_HISTORY_MARKER,
  SUPPORT_MOBILE_MAX_WIDTH,
  resolveSupportSheetLayout,
} from './supportSheet'
import {
  createSupportSession,
  getConversation,
  initConversation,
  listConversations,
  sendTextMessage,
  updateLastSeen,
  uploadImage,
  SupportApiError,
} from './support.api'
import { SupportSocket } from './support.socket'
import { sanitizeSupportHtml } from './support.html'
import type {
  SupportAttachment,
  SupportConversation,
  SupportMessage,
  SupportSession,
} from './support.types'
import {
  formatMessageTime,
  imageAttachments,
  isHtmlMessage,
  isNearBottom,
  isOwnMessage,
  mergeMessages,
  messageAttachments,
  messageText,
  normalizeAttachmentURL,
  playSupportChime,
  prepareImage,
  scrollToBottom,
  shouldShowTimeDivider,
  unlockSupportAudio,
} from './support.utils'

defineOptions({ inheritAttrs: false })
const emit = defineEmits<{ close: [] }>()

const isMobile = ref(false)
const closing = ref(false)
const keyboardOpen = ref(false)
const panelEl = ref<HTMLElement | null>(null)
const session = ref<SupportSession | null>(null)
const conversation = ref<SupportConversation | null>(null)
const messages = ref<SupportMessage[]>([])
const loading = ref(true)
const loadError = ref('')
const draft = ref('')
const pendingFile = ref<File | null>(null)
const previewUrl = ref('')
const preparingImage = ref(false)
const sending = ref(false)
const emojiOpen = ref(false)
const agentTyping = ref(false)
const notice = ref('')
const previewImage = ref('')
const bodyEl = ref<HTMLElement | null>(null)
const textareaEl = ref<HTMLTextAreaElement | null>(null)
const fileInputEl = ref<HTMLInputElement | null>(null)
const selectionStart = ref(0)
const selectionEnd = ref(0)

let socket: SupportSocket | null = null
let typingTimer: number | undefined
let noticeTimer: number | undefined
let markSeenTimer: number | undefined
let previousBodyOverflow = ''
let bodyLocked = false
let mobileMedia: MediaQueryList | null = null
let layerOpen = false
let layerHistoryActive = false
let layerHref = ''
let savedScrollY = 0
let restoreScrollOnUnmount = true
let viewportBaseline = 0
let closeTimer: number | undefined
let backdropPressed = false
let backdropStartX = 0
let backdropStartY = 0
let closeRequested = false
let composerFocusedOnSend = false

const serviceReady = computed(() => !!session.value && !loadError.value)
const canSend = computed(() => {
  return !sending.value
    && !preparingImage.value
    && (draft.value.trim().length > 0 || (!!pendingFile.value && !!conversation.value))
})

function showNotice(message: string, duration = 4000): void {
  notice.value = message
  if (noticeTimer) window.clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => {
    notice.value = ''
    noticeTimer = undefined
  }, duration)
}

function errorMessage(error: unknown): string {
  if (error instanceof Error && error.message) return error.message
  return '客服服务暂时不可用，请稍后重试'
}

async function initialize(): Promise<void> {
  loading.value = true
  loadError.value = ''
  agentTyping.value = false
  disconnectSocket()
  try {
    const created = await createSupportSession()
    session.value = created
    const conversations = await listConversations(created)
    const active = pickActiveConversation(conversations)
    if (active) {
      await loadConversation(active.uuid, created)
      connectSocket(created, active)
    }
    loading.value = false
    await nextTick()
    scrollToBottom(bodyEl.value)
    if (active) scheduleMarkSeen()
    focusComposer()
  } catch (error) {
    loadError.value = errorMessage(error)
    loading.value = false
  }
}

function pickActiveConversation(conversations: SupportConversation[]): SupportConversation | null {
  if (!Array.isArray(conversations) || conversations.length === 0) return null
  const active = conversations.filter((item) => {
    const status = String(item.status || '').toLowerCase()
    return item.uuid && status !== 'resolved' && status !== 'closed'
  })
  const pool = active.length > 0 ? active : []
  if (pool.length === 0) return null
  const sorted = [...pool].sort((a, b) => {
    const left = new Date(a.last_message?.created_at || a.created_at || 0).getTime()
    const right = new Date(b.last_message?.created_at || b.created_at || 0).getTime()
    return (Number.isNaN(right) ? 0 : right) - (Number.isNaN(left) ? 0 : left)
  })
  return sorted[0] ?? null
}

async function loadConversation(uuid: string, activeSession = session.value): Promise<void> {
  if (!activeSession) return
  const detail = await getConversation(activeSession, uuid)
  if (detail?.conversation) {
    conversation.value = detail.conversation
  }
  messages.value = Array.isArray(detail?.messages) ? mergeMessages([], detail.messages) : []
}

function connectSocket(activeSession: SupportSession, activeConversation: SupportConversation): void {
  disconnectSocket()
  socket = new SupportSocket(activeSession, {
    onJoined: () => {
      agentTyping.value = false
    },
    onDisconnected: () => {
      agentTyping.value = false
    },
    onReconnected: () => {
      void refreshConversation()
    },
    onMessage: (data) => {
      const message = data as SupportMessage
      if (!message?.uuid || !activeConversation?.uuid) return
      if (message.conversation_uuid !== activeConversation.uuid) return
      const nearBottom = isNearBottom(bodyEl.value)
      messages.value = mergeMessages(messages.value, [message])
      if (!isOwnMessage(message)) {
        playSupportChime()
        if (document.visibilityState === 'visible') scheduleMarkSeen()
      }
      void nextTick(() => {
        if (nearBottom || isOwnMessage(message)) scrollToBottom(bodyEl.value)
      })
    },
    onTyping: (data) => {
      const payload = data as { conversation_uuid?: string; is_typing?: boolean }
      if (!activeConversation?.uuid || payload?.conversation_uuid !== activeConversation.uuid) return
      agentTyping.value = Boolean(payload.is_typing)
      if (typingTimer) window.clearTimeout(typingTimer)
      if (agentTyping.value) {
        typingTimer = window.setTimeout(() => {
          agentTyping.value = false
          typingTimer = undefined
        }, 5000)
        void nextTick(() => {
          if (isNearBottom(bodyEl.value)) scrollToBottom(bodyEl.value)
        })
      }
    },
    onConversationUpdate: (data) => {
      const payload = data as Partial<SupportConversation>
      if (!payload?.uuid || payload.uuid !== activeConversation?.uuid) return
      conversation.value = { ...activeConversation, ...payload }
    },
    onError: (message) => {
      if (message) showNotice(message)
    },
  })
  socket.connect()
}

function disconnectSocket(): void {
  socket?.disconnect()
  socket = null
}

async function refreshConversation(): Promise<void> {
  if (!session.value || !conversation.value) return
  try {
    const detail = await getConversation(session.value, conversation.value.uuid)
    if (detail?.conversation) conversation.value = detail.conversation
    if (Array.isArray(detail?.messages)) messages.value = mergeMessages([], detail.messages)
    await nextTick()
    scrollToBottom(bodyEl.value)
    scheduleMarkSeen()
  } catch {
    // 断线重连期间一次补拉失败不打断当前会话，下一次重连会继续补拉。
  }
}

function scheduleMarkSeen(): void {
  if (!session.value || !conversation.value) return
  if (markSeenTimer) window.clearTimeout(markSeenTimer)
  markSeenTimer = window.setTimeout(() => {
    markSeenTimer = undefined
    if (!session.value || !conversation.value) return
    void updateLastSeen(session.value, conversation.value.uuid).catch(() => {})
  }, 250)
}

function showDivider(index: number): boolean {
  if (index === 0) return true
  const current = messages.value[index]
  if (!current) return false
  return shouldShowTimeDivider(messages.value[index - 1] || null, current)
}

const htmlMessageCache = new WeakMap<SupportMessage, string>()

function messageHtml(message: SupportMessage): string {
  if (!isHtmlMessage(message)) return ''
  const cached = htmlMessageCache.get(message)
  if (cached !== undefined) return cached
  const html = sanitizeSupportHtml(String(message.content || ''))
  htmlMessageCache.set(message, html)
  return html
}

function visibleImages(message: SupportMessage): SupportAttachment[] {
  return imageAttachments(message)
}

function nonImageAttachments(message: SupportMessage): SupportAttachment[] {
  const images = new Set(imageAttachments(message).map((item) => item.uuid || item.url))
  return messageAttachments(message).filter((item) => item?.url && !images.has(item.uuid || item.url))
}

function rememberSelection(): void {
  const input = textareaEl.value
  if (!input) return
  selectionStart.value = input.selectionStart ?? input.value.length
  selectionEnd.value = input.selectionEnd ?? selectionStart.value
}

function handleInput(): void {
  rememberSelection()
  resizeInput()
}

function resizeInput(): void {
  const input = textareaEl.value
  if (!input) return
  input.style.height = 'auto'
  input.style.height = `${Math.min(input.scrollHeight, 96)}px`
  input.classList.toggle('is-overflowing', input.scrollHeight > 96)
}

function handleImageLoad(): void {
  if (isNearBottom(bodyEl.value, 200)) scrollToBottom(bodyEl.value)
}

function focusComposer(): void {
  if (!window.matchMedia(`(min-width: ${SUPPORT_MOBILE_MAX_WIDTH + 1}px)`).matches) return
  void nextTick(() => textareaEl.value?.focus())
}

function prefersReducedMotion(): boolean {
  return typeof window.matchMedia === 'function'
    && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function viewportSnapshot(): { layoutHeight: number; visualHeight: number; offsetTop: number } {
  const visualViewport = window.visualViewport
  const layoutHeight = window.innerHeight
  return {
    layoutHeight,
    visualHeight: visualViewport?.height ?? layoutHeight,
    offsetTop: visualViewport?.offsetTop ?? 0,
  }
}

function captureViewportBaseline(): void {
  const { visualHeight, offsetTop } = viewportSnapshot()
  viewportBaseline = visualHeight + offsetTop
}

function updateMobileViewport(): void {
  if (!isMobile.value || !panelEl.value) return
  const { layoutHeight, visualHeight, offsetTop } = viewportSnapshot()
  const editing = document.activeElement === textareaEl.value
  const layout = resolveSupportSheetLayout({
    layoutHeight,
    visualHeight,
    visualOffsetTop: offsetTop,
    baselineHeight: viewportBaseline || visualHeight + offsetTop,
    editing,
  })
  const wasKeyboardOpen = keyboardOpen.value
  const nearBottom = isNearBottom(bodyEl.value)
  keyboardOpen.value = layout.keyboardOpen
  panelEl.value.style.setProperty('--dj-sheet-top', `${layout.top}px`)
  panelEl.value.style.setProperty('--dj-sheet-bottom', `${layout.bottom}px`)
  if (layout.keyboardOpen !== wasKeyboardOpen || nearBottom) {
    void nextTick(() => {
      if (nearBottom) scrollToBottom(bodyEl.value)
    })
  }
}

function handleViewportChange(): void {
  updateMobileViewport()
}

function handleOrientationChange(): void {
  window.setTimeout(() => {
    if (!isMobile.value || !layerOpen) return
    if (document.activeElement !== textareaEl.value) captureViewportBaseline()
    updateMobileViewport()
  }, 280)
}

function handleComposerFocus(): void {
  if (!isMobile.value || !layerOpen) return
  captureViewportBaseline()
  updateMobileViewport()
}

function handleComposerBlur(): void {
  if (!isMobile.value) return
  window.setTimeout(() => {
    if (!isMobile.value) return
    updateMobileViewport()
  }, 120)
}

function handleSendPointerDown(): void {
  if (!isMobile.value) return
  composerFocusedOnSend = document.activeElement === textareaEl.value
}

function setupMobileLayer(): void {
  if (layerOpen || !isMobile.value) return
  layerOpen = true
  closeRequested = false
  closing.value = false
  restoreScrollOnUnmount = true
  layerHref = window.location.href
  savedScrollY = window.scrollY
  previousBodyOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'
  bodyLocked = true
  captureViewportBaseline()
  try {
    const baseState = window.history.state && typeof window.history.state === 'object'
      ? window.history.state
      : {}
    window.history.pushState({ ...baseState, [SUPPORT_HISTORY_MARKER]: true }, '', window.location.href)
    layerHistoryActive = true
  } catch {
    layerHistoryActive = false
  }
  window.addEventListener('popstate', handlePopState)
  window.addEventListener('resize', handleViewportChange)
  window.addEventListener('orientationchange', handleOrientationChange)
  window.visualViewport?.addEventListener('resize', handleViewportChange)
  window.visualViewport?.addEventListener('scroll', handleViewportChange)
  updateMobileViewport()
}

function teardownMobileLayer(options: { consumeHistory?: boolean } = {}): void {
  window.removeEventListener('popstate', handlePopState)
  window.removeEventListener('resize', handleViewportChange)
  window.removeEventListener('orientationchange', handleOrientationChange)
  window.visualViewport?.removeEventListener('resize', handleViewportChange)
  window.visualViewport?.removeEventListener('scroll', handleViewportChange)

  if (bodyLocked) {
    document.body.style.overflow = previousBodyOverflow
    bodyLocked = false
  }

  const shouldRestoreScroll = restoreScrollOnUnmount
    && savedScrollY >= 0
    && window.location.href === layerHref
  if (options.consumeHistory && layerHistoryActive && window.history.state?.[SUPPORT_HISTORY_MARKER]) {
    layerHistoryActive = false
    window.history.back()
  }
  layerOpen = false
  layerHistoryActive = false
  keyboardOpen.value = false

  if (shouldRestoreScroll) {
    window.scrollTo(0, savedScrollY)
    window.requestAnimationFrame(() => window.scrollTo(0, savedScrollY))
  }
}

function finishClose(): void {
  if (closing.value) return
  closing.value = true
  closeRequested = true
  keyboardOpen.value = false
  layerOpen = false
  layerHistoryActive = false
  const delay = prefersReducedMotion() ? 0 : 180
  closeTimer = window.setTimeout(() => {
    closeTimer = undefined
    emit('close')
  }, delay)
}

function requestClose(): void {
  if (closing.value || closeRequested) return
  if (!isMobile.value) {
    layerOpen = false
    closeRequested = true
    emit('close')
    return
  }
  if (layerOpen && layerHistoryActive) {
    layerOpen = false
    layerHistoryActive = false
    window.history.back()
  }
  finishClose()
}

function handlePopState(): void {
  if (!layerOpen) return
  layerOpen = false
  layerHistoryActive = false
  if (window.location.href !== layerHref) {
    restoreScrollOnUnmount = false
  }
  finishClose()
}

function handleMobileMediaChange(event: MediaQueryListEvent): void {
  if (event.matches === isMobile.value) return
  isMobile.value = event.matches
  if (event.matches) {
    setupMobileLayer()
  } else {
    teardownMobileLayer({ consumeHistory: true })
  }
}

function onBackdropPointerDown(event: PointerEvent): void {
  if (event.pointerType === 'mouse' && event.button !== 0) return
  backdropPressed = true
  backdropStartX = event.clientX
  backdropStartY = event.clientY
}

function onBackdropPointerUp(event: PointerEvent): void {
  if (!backdropPressed) return
  backdropPressed = false
  const moved = Math.hypot(event.clientX - backdropStartX, event.clientY - backdropStartY)
  if (moved <= 8) requestClose()
}

function onBackdropPointerCancel(): void {
  backdropPressed = false
}

function handleKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Enter' || event.shiftKey || event.isComposing) return
  event.preventDefault()
  void send()
}

function toggleEmoji(): void {
  emojiOpen.value = !emojiOpen.value
  if (emojiOpen.value) {
    unlockSupportAudio()
    rememberSelection()
  }
}

function insertEmoji(emoji: string): void {
  const value = draft.value
  const start = Math.min(selectionStart.value, value.length)
  const end = Math.min(Math.max(selectionEnd.value, start), value.length)
  draft.value = `${value.slice(0, start)}${emoji}${value.slice(end)}`
  selectionStart.value = start + emoji.length
  selectionEnd.value = selectionStart.value
  void nextTick(() => {
    resizeInput()
    const input = textareaEl.value
    if (!input) return
    if (document.activeElement === input) {
      input.setSelectionRange(selectionStart.value, selectionEnd.value)
    }
  })
}

function chooseImage(): void {
  unlockSupportAudio()
  if (sending.value) return
  if (!conversation.value) {
    showNotice('请先发送一条文字消息')
    textareaEl.value?.focus()
    return
  }
  if (preparingImage.value) return
  fileInputEl.value?.click()
}

async function handleFileChange(event: Event): Promise<void> {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || sending.value) return
  if (!conversation.value) {
    showNotice('请先发送一条文字消息')
    return
  }
  preparingImage.value = true
  try {
    const prepared = await prepareImage(file)
    clearPendingFile()
    pendingFile.value = prepared
    previewUrl.value = URL.createObjectURL(prepared)
    await nextTick()
    scrollToBottom(bodyEl.value)
  } catch (error) {
    showNotice(errorMessage(error))
  } finally {
    preparingImage.value = false
  }
}

function clearPendingFile(): void {
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = ''
  }
  pendingFile.value = null
}

async function downloadAttachment(attachment: SupportAttachment): Promise<void> {
  const url = normalizeAttachmentURL(attachment.url)
  if (!url) return
  try {
    const response = await fetch(url, { credentials: 'omit' })
    if (!response.ok) throw new Error('download failed')
    const blob = await response.blob()
    const objectURL = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = objectURL
    link.download = attachment.name || '附件'
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(objectURL)
  } catch {
    showNotice('附件下载失败')
  }
}

async function send(): Promise<void> {
  const activeSession = session.value
  const keepComposerKeyboard = isMobile.value
    && (composerFocusedOnSend || document.activeElement === textareaEl.value)
  composerFocusedOnSend = false
  if (!canSend.value || !activeSession) return
  const text = draft.value.trim()
  const file = pendingFile.value
  if (!text && !file) return
  if (!text && !conversation.value) {
    showNotice('请先发送一条文字消息')
    return
  }

  if (keepComposerKeyboard) {
    textareaEl.value?.focus({ preventScroll: true })
  }
  unlockSupportAudio()
  sending.value = true
  notice.value = ''
  try {
    let activeConversation = conversation.value
    if (!activeConversation) {
      const detail = await initConversation(activeSession, text)
      activeConversation = detail.conversation
      conversation.value = detail.conversation
      messages.value = mergeMessages([], Array.isArray(detail.messages) ? detail.messages : [])
      draft.value = ''
      emojiOpen.value = false
      connectSocket(activeSession, activeConversation)
      await nextTick()
      resizeInput()
      scrollToBottom(bodyEl.value)
    } else if (text) {
      const sent = await sendTextMessage(activeSession, activeConversation.uuid, text)
      messages.value = mergeMessages(messages.value, [sent])
      draft.value = ''
      emojiOpen.value = false
      await nextTick()
      resizeInput()
      scrollToBottom(bodyEl.value)
    }

    if (file && conversation.value) {
      const sent = await uploadImage(activeSession, conversation.value.uuid, file)
      messages.value = mergeMessages(messages.value, [sent])
      clearPendingFile()
      await nextTick()
      scrollToBottom(bodyEl.value)
    }

    scheduleMarkSeen()
  } catch (error) {
    if (error instanceof SupportApiError && error.status === 401) {
      showNotice('会话已过期，请重新打开客服')
    } else {
      showNotice(errorMessage(error))
    }
  } finally {
    sending.value = false
    if (keepComposerKeyboard && isMobile.value && layerOpen) {
      textareaEl.value?.focus({ preventScroll: true })
    }
  }
}

function onKeydown(event: KeyboardEvent): void {
  if (event.key !== 'Escape' || previewImage.value) return
  requestClose()
}

onMounted(() => {
  previousBodyOverflow = document.body.style.overflow
  mobileMedia = window.matchMedia(`(max-width: ${SUPPORT_MOBILE_MAX_WIDTH}px)`)
  isMobile.value = mobileMedia.matches
  mobileMedia.addEventListener('change', handleMobileMediaChange)
  if (isMobile.value) setupMobileLayer()
  window.addEventListener('keydown', onKeydown)
  unlockSupportAudio()
  void initialize()
})

onBeforeUnmount(() => {
  disconnectSocket()
  if (typingTimer) window.clearTimeout(typingTimer)
  if (noticeTimer) window.clearTimeout(noticeTimer)
  if (markSeenTimer) window.clearTimeout(markSeenTimer)
  if (closeTimer) window.clearTimeout(closeTimer)
  if (previewUrl.value) URL.revokeObjectURL(previewUrl.value)
  if (mobileMedia) {
    mobileMedia.removeEventListener('change', handleMobileMediaChange)
    mobileMedia = null
  }
  teardownMobileLayer()
  window.removeEventListener('keydown', onKeydown)
})

watch(draft, () => {
  void nextTick(resizeInput)
})
</script>
