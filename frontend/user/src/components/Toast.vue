<template>
  <Teleport to="body">
    <!-- 移动端固定在悬浮导航上方（购物车凸起之上），桌面端回到右上角，避免遮挡底部卡片 -->
    <div
      class="fixed z-[100] pointer-events-none bottom-[calc(6.5rem+env(safe-area-inset-bottom,0px))] left-1/2 w-[calc(100vw-1.5rem)] -translate-x-1/2 md:bottom-auto md:top-6 md:w-auto flex flex-col items-center"
    >
      <TransitionGroup
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="opacity-0 translate-y-2 scale-95"
        enter-to-class="opacity-100 translate-y-0 scale-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="opacity-100 translate-y-0 scale-100"
        leave-to-class="opacity-0 translate-y-2 scale-95"
      >
        <div
          v-for="item in toasts"
          :key="item.id"
          role="alert"
          class="toast-item pointer-events-auto mb-2 flex w-fit max-w-[min(344px,calc(100vw-1.5rem))] items-center gap-2.5 rounded-[14px] border border-border bg-card px-3 py-2.5 text-card-foreground shadow-[0_18px_36px_-18px_rgba(2,6,23,0.55)]"
          :class="item.variant === 'arrival' && 'toast-arrival px-3.5'"
        >
          <template v-if="item.variant === 'arrival'">
            <span class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-emerald-500/15 text-emerald-500 ring-1 ring-emerald-500/25 dark:text-emerald-400 dark:ring-emerald-400/30">
              <Check class="h-3 w-3" :stroke-width="3" />
            </span>
            <span class="min-w-0 flex-1 whitespace-nowrap text-[13px] font-semibold leading-none tracking-[-0.01em]">{{ item.message }}</span>
            <Mail class="h-4 w-4 shrink-0 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
          </template>
          <template v-else>
            <span
              class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full"
              :class="iconWrapClass(item.type)"
            >
              <Check v-if="item.type === 'success'" class="h-3.5 w-3.5" />
              <X v-else-if="item.type === 'error'" class="h-3.5 w-3.5" />
              <Info v-else class="h-3.5 w-3.5" />
            </span>
            <span class="min-w-0 text-[13.5px] font-semibold leading-[1.35]">{{ item.message }}</span>
            <button
              v-if="item.action"
              class="ml-0.5 h-[30px] shrink-0 rounded-full bg-primary px-3 text-xs font-bold text-primary-foreground transition-opacity hover:opacity-90 active:opacity-80"
              @click="handleAction(item)"
            >
              {{ item.action.label }}
            </button>
          </template>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { Check, Mail, X, Info } from 'lucide-vue-next'
import { useToast, type ToastItem } from '../composables/useToast'

const { toasts, removeToast } = useToast()

const iconWrapClass = (type: string) => {
  switch (type) {
    case 'success':
      return 'bg-success/10 text-success'
    case 'error':
      return 'bg-destructive/10 text-destructive'
    default:
      return 'bg-primary/10 text-primary'
  }
}

const handleAction = (item: ToastItem) => {
  item.action?.onClick()
  removeToast(item.id)
}
</script>
