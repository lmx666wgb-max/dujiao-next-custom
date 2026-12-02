<template>
  <div
    data-empty-state
    class="rounded-[18px] border border-border bg-secondary/40 text-foreground"
    :class="containerClass"
  >
    <div v-if="size === 'inline'" class="flex w-full items-center gap-3">
      <div class="grid shrink-0 place-items-center bg-primary/10 text-primary" :class="iconTileClass">
        <slot name="icon">
          <component :is="resolvedIcon" :class="iconClass" aria-hidden="true" />
        </slot>
      </div>
      <div class="min-w-0 flex-1 text-left">
        <p v-if="title" class="font-semibold" :class="titleClass">{{ title }}</p>
        <p v-if="description" class="text-muted-foreground" :class="descriptionClass">{{ description }}</p>
      </div>
      <div v-if="hasAction" class="ml-auto shrink-0">
        <slot name="action">
          <Button v-if="actionTo" as-child variant="link" class="h-auto p-0 text-[13px] font-semibold">
            <RouterLink :to="actionTo">{{ actionLabel }}</RouterLink>
          </Button>
          <Button
            v-else-if="actionLabel"
            type="button"
            variant="link"
            class="h-auto p-0 text-[13px] font-semibold"
            :disabled="actionDisabled"
            @click="$emit('action')"
          >
            {{ actionLabel }}
          </Button>
        </slot>
      </div>
    </div>

    <div v-else class="mx-auto flex flex-col items-center text-center">
      <div class="grid place-items-center bg-primary/10 text-primary" :class="iconTileClass">
        <slot name="icon">
          <component :is="resolvedIcon" :class="iconClass" aria-hidden="true" />
        </slot>
      </div>
      <p v-if="title" class="font-semibold" :class="[titleClass, 'mt-4']">{{ title }}</p>
      <p v-if="description" class="text-muted-foreground" :class="[descriptionClass, 'mt-1.5']">
        {{ description }}
      </p>
      <div v-if="hasAction" :class="size === 'page' ? 'mt-6' : 'mt-5'">
        <slot name="action">
          <Button v-if="actionTo" as-child class="h-10 rounded-[10px] px-4">
            <RouterLink :to="actionTo">{{ actionLabel }}</RouterLink>
          </Button>
          <Button
            v-else-if="actionLabel"
            type="button"
            class="h-10 rounded-[10px] px-4"
            :disabled="actionDisabled"
            @click="$emit('action')"
          >
            {{ actionLabel }}
          </Button>
        </slot>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { AlertCircle, ClipboardList, Inbox, Package, Search, ShoppingCart } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

type IconName = 'package' | 'cart' | 'order' | 'search' | 'inbox' | 'alert'
type Size = 'page' | 'card' | 'inline'

const props = withDefaults(
  defineProps<{
    icon?: IconName
    title?: string
    description?: string
    actionLabel?: string
    actionTo?: RouteLocationRaw
    actionDisabled?: boolean
    size?: Size
  }>(),
  {
    icon: 'inbox',
    size: 'card',
  },
)

defineEmits<{ action: [] }>()

const slots = useSlots()
const hasAction = computed(() => !!slots.action || !!props.actionTo || !!props.actionLabel)

const containerClass = computed(() => {
  switch (props.size) {
    case 'page':
      return 'min-h-[280px] px-8 py-10 sm:px-12'
    case 'inline':
      return 'min-h-[68px] px-4 py-3.5'
    default:
      return 'min-h-[176px] px-7 py-8'
  }
})

const iconTileClass = computed(() => {
  switch (props.size) {
    case 'page':
      return 'h-14 w-14 rounded-[16px]'
    case 'inline':
      return 'h-9 w-9 rounded-[10px]'
    default:
      return 'h-11 w-11 rounded-[13px]'
  }
})

const iconClass = computed(() => {
  switch (props.size) {
    case 'page':
      return 'h-7 w-7'
    case 'inline':
      return 'h-[18px] w-[18px]'
    default:
      return 'h-[22px] w-[22px]'
  }
})

const titleClass = computed(() => {
  switch (props.size) {
    case 'page':
      return 'text-base'
    case 'inline':
      return 'text-[13px]'
    default:
      return 'text-[15px]'
  }
})

const descriptionClass = computed(() => {
  switch (props.size) {
    case 'page':
      return 'max-w-md text-[13px] leading-5'
    case 'inline':
      return 'text-[12.5px] leading-[18px]'
    default:
      return 'max-w-sm text-[12.5px] leading-[19px]'
  }
})

const icons: Record<IconName, typeof Inbox> = {
  package: Package,
  cart: ShoppingCart,
  order: ClipboardList,
  search: Search,
  inbox: Inbox,
  alert: AlertCircle,
}

const resolvedIcon = computed(() => icons[props.icon] ?? Inbox)
</script>
