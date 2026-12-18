<template>
  <div class="pb-28 lg:pb-10">
    <div class="prism-page-head flex flex-col gap-3 border-b pb-4 md:flex-row md:items-end md:justify-between">
      <div class="min-w-0">
        <RouterLink
          :to="backTo"
          class="mb-2 inline-flex items-center gap-1 text-xs font-semibold text-muted-foreground transition-colors hover:text-foreground lg:hidden"
        >
          <ChevronLeft class="h-4 w-4" aria-hidden="true" />
          {{ backLabel }}
        </RouterLink>
        <h1 class="text-[20px] font-bold leading-tight tracking-[-0.02em] text-foreground md:at-h1">{{ t('orderPickup.title') }}</h1>
        <p class="mt-1 text-xs text-muted-foreground md:text-sm">{{ t('orderPickup.subtitle') }}</p>
      </div>
      <div class="flex shrink-0 items-center gap-2">
        <Badge :variant="statusVariant(order.status)" size="sm">
          {{ statusLabel(order.status) }}
        </Badge>
        <button
          v-if="allCopyText"
          type="button"
          class="hidden h-9 items-center justify-center rounded-[10px] bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 md:inline-flex"
          @click="copyAll()"
        >
          {{ copiedKey === 'all' ? t('orderPickup.copied') : t('orderPickup.copyAll') }}
        </button>
      </div>
    </div>

    <!-- 没有可展示的发货分组 -->
    <div
      v-if="!hasDeliveredContent && pendingGroups.length === 0"
      class="prism-card prism-card-pad mt-4 rounded-[16px] bg-card text-center"
    >
      <div class="mx-auto max-w-md py-8">
        <div class="text-sm font-bold text-foreground">{{ t('orderPickup.emptyTitle') }}</div>
        <p class="mt-2 text-xs leading-relaxed text-muted-foreground">{{ t('orderPickup.emptyDescription') }}</p>
        <RouterLink
          :to="detailTo"
          class="mt-4 inline-flex h-9 items-center justify-center rounded-[10px] border bg-card px-4 text-xs font-semibold text-foreground transition-colors hover:border-primary/40"
        >
          {{ t('orderPickup.backToDetail') }}
        </RouterLink>
      </div>
    </div>

    <div v-else class="prism-stack mt-4">
      <!-- 部分发货进度 -->
      <section
        v-if="pendingQuantity > 0 && totalQuantity > 0"
        class="prism-card rounded-[16px] bg-card p-3.5 md:p-4"
      >
        <div class="flex items-start justify-between gap-3 text-xs text-foreground md:text-[13px]">
          <span>
            {{ t('orderPickup.partialBanner', { total: totalQuantity, delivered: deliveredQuantity, pending: pendingQuantity }) }}
          </span>
          <span class="shrink-0 font-bold tabular-nums">{{ deliveredQuantity }} / {{ totalQuantity }}</span>
        </div>
        <div class="mt-2.5 h-1.5 overflow-hidden rounded-full bg-secondary">
          <div
            class="h-full rounded-full bg-primary transition-[width] duration-300"
            :style="{ width: `${progressPercent}%` }"
          ></div>
        </div>
      </section>

      <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
        <div class="prism-stack min-w-0">
          <!-- 已发货内容卡片：自动 / 人工统一结构 -->
          <article
            v-for="group in deliveredGroups"
            :key="group.key"
            class="prism-card prism-card-pad rounded-[16px] bg-card"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="flex min-w-0 items-start gap-3">
                <div class="prism-order-thumb">
                  <img v-if="group.items[0]?.image" :src="group.items[0].image" :alt="group.title" />
                  <span v-else>{{ group.shipType === 'auto' ? t('orderPickup.autoShort') : t('orderPickup.manualShort') }}</span>
                </div>
                <div class="min-w-0">
                  <div
                    v-for="item in group.items"
                    :key="item.key"
                    class="break-words text-[13px] font-bold leading-snug text-foreground md:text-sm"
                  >
                    {{ item.title }}
                    <span v-if="item.quantity > 1" class="ml-1 font-mono text-[11px] font-medium text-muted-foreground">×{{ item.quantity }}</span>
                  </div>
                  <div class="mt-1.5 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground md:text-xs">
                    <Badge variant="success" size="xs">{{ t('orderPickup.deliveredBadge') }}</Badge>
                    <span>{{ group.shipTypeLabel }}</span>
                    <span aria-hidden="true">·</span>
                    <span>{{ t('orderPickup.contentCount', { count: group.blocks.length }) }}</span>
                  </div>
                </div>
              </div>
              <button
                v-if="group.blocks.length"
                type="button"
                class="hidden h-9 shrink-0 items-center justify-center rounded-[10px] border bg-card px-3 text-xs font-semibold text-foreground transition-colors hover:border-primary/40 md:inline-flex"
                @click="copyGroup(group)"
              >
                {{ copiedKey === `group:${group.key}` ? t('orderPickup.copied') : t('orderPickup.copyProduct') }}
              </button>
            </div>

            <div v-if="group.blocks.length" class="mt-3">
              <div class="prism-delivery-panel">
                <div v-for="block in group.blocks" :key="block.key" class="prism-delivery-block">
                  <div class="prism-delivery-block-head">
                    <span class="prism-delivery-label">{{ block.label }}</span>
                    <button
                      type="button"
                      class="prism-delivery-copy"
                      @click="copyBlock(block)"
                    >
                      {{ copiedKey === block.key ? t('orderPickup.copied') : t('orderPickup.copy') }}
                    </button>
                  </div>
                  <div class="prism-delivery-body">{{ block.text }}</div>
                </div>
              </div>

              <div
                v-if="group.truncated"
                class="mt-2.5 flex flex-wrap items-center justify-between gap-2 rounded-[10px] border border-amber-200 bg-amber-50 px-3 py-2 text-[11px] text-amber-800 dark:border-amber-900/40 dark:bg-amber-950/30 dark:text-amber-200"
              >
                <span>{{ t('orderPickup.truncatedHint') }}</span>
                <button
                  type="button"
                  class="font-semibold underline underline-offset-2 disabled:opacity-60"
                  :disabled="downloading"
                  @click="emit('download', order.order_no)"
                >
                  {{ downloading ? t('orderPickup.downloading') : t('orderPickup.download') }}
                </button>
              </div>
              <div v-else class="mt-2.5 text-[11px] text-muted-foreground">{{ t('orderPickup.completeHint') }}</div>
            </div>
          </article>

          <!-- 发货中分组 -->
          <article
            v-if="pendingGroups.length"
            class="prism-card overflow-hidden rounded-[16px] bg-secondary/30"
          >
            <div
              v-for="(group, index) in pendingGroups"
              :key="group.key"
              class="flex items-center gap-3 p-3.5 md:p-4"
              :class="index > 0 ? 'border-t' : ''"
            >
              <div class="prism-order-thumb">
                <img v-if="group.items[0]?.image" :src="group.items[0].image" :alt="group.title" />
                <span v-else>{{ group.shipType === 'auto' ? t('orderPickup.autoShort') : t('orderPickup.manualShort') }}</span>
              </div>
              <div class="min-w-0 flex-1">
                <div
                  v-for="item in group.items"
                  :key="item.key"
                  class="break-words text-[12.5px] font-bold leading-snug text-foreground"
                >
                  {{ item.title }}
                </div>
                <div class="mt-1 text-[11px] text-muted-foreground">
                  {{ group.shipTypeLabel }} · {{ t('orderPickup.pendingCount', { count: group.quantity }) }}
                </div>
              </div>
              <Badge variant="info" size="xs" class="shrink-0">{{ group.badgeLabel }}</Badge>
            </div>
          </article>

          <div class="px-1 text-[11.5px] text-muted-foreground md:text-xs">{{ t('orderPickup.instructionsHint') }}</div>
        </div>

        <aside class="prism-stack">
          <article class="prism-card prism-card-pad rounded-[16px] bg-card">
            <h2 class="mb-1.5 text-[13px] font-bold text-foreground">{{ t('orderPickup.orderInfo') }}</h2>
            <div class="prism-kv-row">
              <span class="k">{{ t('orderPickup.orderStatus') }}</span>
              <span class="v">
                <Badge :variant="statusVariant(order.status)" size="xs">{{ statusLabel(order.status) }}</Badge>
              </span>
            </div>
            <div class="prism-kv-row">
              <span class="k">{{ t('orderPickup.orderNo') }}</span>
              <span class="v font-mono text-[11px]">{{ order.order_no }}</span>
            </div>
            <div class="prism-kv-row">
              <span class="k">{{ t('orderPickup.createdAt') }}</span>
              <span class="v font-mono text-[11.5px]">{{ formatDate(order.created_at) }}</span>
            </div>
            <div v-if="order.paid_at" class="prism-kv-row">
              <span class="k">{{ t('orderPickup.paidAt') }}</span>
              <span class="v font-mono text-[11.5px]">{{ formatDate(order.paid_at) }}</span>
            </div>
            <div class="prism-kv-row">
              <span class="k">{{ t('orderPickup.totalAmount') }}</span>
              <span class="v text-[15px] font-extrabold tabular-nums">{{ formatMoney(order.total_amount, order.currency) }}</span>
            </div>
            <div v-if="order.guest_email" class="prism-kv-row">
              <span class="k">{{ t('orderPickup.email') }}</span>
              <span class="v">{{ order.guest_email }}</span>
            </div>
            <div class="mt-3 flex flex-col gap-2 border-t pt-3">
              <RouterLink
                :to="detailTo"
                class="inline-flex h-10 items-center justify-center rounded-[10px] border bg-card px-3 text-xs font-semibold text-foreground transition-colors hover:border-primary/40"
              >
                {{ t('orderPickup.viewDetails') }}
              </RouterLink>
              <RouterLink
                :to="backTo"
                class="inline-flex h-8 items-center justify-center px-2 text-xs font-semibold text-muted-foreground transition-colors hover:text-foreground"
              >
                {{ backLabel }}
              </RouterLink>
            </div>
          </article>

          <article class="prism-card prism-card-pad rounded-[16px] bg-card">
            <p class="text-[11.5px] leading-relaxed text-muted-foreground">{{ t('orderPickup.safetyTip') }}</p>
          </article>
        </aside>
      </div>
    </div>

    <!-- 手机端吸底一键复制 -->
    <div
      v-if="allCopyText"
      class="fixed inset-x-0 bottom-0 z-40 border-t bg-card/95 px-4 pb-[calc(12px+env(safe-area-inset-bottom,0px))] pt-3 backdrop-blur-xl lg:hidden"
    >
      <button
        type="button"
        class="inline-flex h-11 w-full items-center justify-center rounded-[12px] bg-primary px-4 text-sm font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90"
        @click="copyAll()"
      >
        {{ copiedKey === 'all' ? t('orderPickup.copied') : t('orderPickup.copyAll') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { ChevronLeft } from 'lucide-vue-next'
import { Badge } from '@/components/ui/badge'
import { useOrderDelivery } from '../../../../composables/useOrderDelivery'

const props = withDefaults(defineProps<{
  order: any
  backTo: string
  detailTo: string
  isGuest?: boolean
  downloading?: boolean
}>(), {
  isGuest: false,
  downloading: false,
})

const emit = defineEmits<{
  download: [orderNo: string]
}>()

const { t } = useI18n()
const orderRef = toRef(props, 'order')
const {
  deliveredGroups,
  pendingGroups,
  totalQuantity,
  deliveredQuantity,
  pendingQuantity,
  hasDeliveredContent,
  allCopyText,
  copiedKey,
  copyBlock,
  copyGroup,
  copyAll,
  statusLabel,
  statusVariant,
  formatDate,
  formatMoney,
} = useOrderDelivery(orderRef)

const backLabel = computed(() => props.isGuest ? t('orderPickup.backToSearch') : t('orderPickup.backToOrders'))
const progressPercent = computed(() => {
  if (totalQuantity.value <= 0) return 0
  return Math.min(100, Math.max(0, Math.round((deliveredQuantity.value / totalQuantity.value) * 100)))
})
</script>