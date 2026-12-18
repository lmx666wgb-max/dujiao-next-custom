<template>
  <div class="prism-stack">
    <!-- 已发货内容 C 位入口 -->
    <article
      v-if="pickupAvailable"
      class="prism-card prism-card-accent prism-card-pad rounded-[16px] bg-card"
    >
      <div class="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
        <div class="flex min-w-0 items-center gap-3">
          <div class="grid h-10 w-10 shrink-0 place-items-center rounded-[11px] border border-primary/20 bg-primary/10 text-[12px] font-extrabold text-primary">
            {{ t('orderPickup.summaryBadge') }}
          </div>
          <div class="min-w-0">
            <div class="text-[13px] font-bold text-foreground">{{ t('orderPickup.pickupReviewTitle') }}</div>
            <div class="mt-0.5 text-[11px] text-muted-foreground">
              {{ pendingQuantity > 0
                ? t('orderPickup.pickupReviewSubPending', { blocks: deliveredBlockCount, pending: pendingQuantity })
                : t('orderPickup.pickupReviewSub', { blocks: deliveredBlockCount }) }}
            </div>
          </div>
        </div>
        <RouterLink
          :to="pickupTo"
          class="inline-flex h-10 w-full shrink-0 items-center justify-center rounded-[10px] bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-xs transition-opacity hover:opacity-90 md:w-auto"
        >
          {{ t('orderPickup.viewDelivered') }}
        </RouterLink>
      </div>
    </article>

    <div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,1fr)_300px]">
      <div class="prism-stack min-w-0">
        <!-- 商品与发货 -->
        <article class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="prism-section-head">
            <h2 class="prism-section-title">{{ t('orderPickup.productsSection') }}</h2>
            <span class="text-[11.5px] text-muted-foreground">{{ t('orderPickup.productCount', { count: totalQuantity }) }}</span>
          </div>

          <div v-if="productRows.length">
            <div v-for="row in productRows" :key="row.key" class="prism-order-item-row">
              <div class="prism-order-thumb">
                <img v-if="row.image" :src="row.image" :alt="row.title" />
                <span v-else>{{ row.shipType === 'auto' ? t('orderPickup.autoShort') : t('orderPickup.manualShort') }}</span>
              </div>
              <div class="min-w-0 flex-1">
                <div class="break-words text-[12.5px] font-bold leading-snug text-foreground md:text-[13px]">{{ row.title }}</div>
                <div class="mt-1 flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                  <span>{{ fulfillmentTypeLabelText(row.shipType) }}</span>
                  <span aria-hidden="true">·</span>
                  <span>×{{ row.quantity }}</span>
                  <span aria-hidden="true">·</span>
                  <Badge :variant="row.delivered ? 'success' : 'info'" size="xs">{{ row.badgeLabel }}</Badge>
                </div>
                <div v-if="row.skuText" class="mt-1 break-words text-[11px] text-muted-foreground">{{ row.skuText }}</div>
                <div
                  v-if="row.isChild || (row.delivered && row.blockCount)"
                  class="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] text-muted-foreground"
                >
                  <template v-if="row.isChild">
                    <span>{{ t('orderPickup.childOrder') }}</span>
                    <span class="font-mono">{{ row.groupOrderNo }}</span>
                  </template>
                  <template v-if="row.delivered && row.blockCount">
                    <span v-if="row.isChild" aria-hidden="true">·</span>
                    <span>{{ t('orderPickup.blockCount', { count: row.blockCount }) }}</span>
                  </template>
                  <RouterLink
                    v-if="row.delivered"
                    :to="pickupTo"
                    class="font-semibold text-primary hover:underline"
                  >
                    {{ t('orderPickup.viewDelivered') }}
                  </RouterLink>
                </div>
              </div>
              <div class="shrink-0 font-mono text-[12px] font-semibold tabular-nums text-foreground">{{ row.priceText }}</div>
            </div>
          </div>
          <div v-else class="text-xs text-muted-foreground">{{ t('orderDetail.noItems') }}</div>
        </article>

        <!-- 费用明细 -->
        <article class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="prism-section-head">
            <h2 class="prism-section-title">{{ t('orderPickup.feeSection') }}</h2>
          </div>
          <div class="prism-fee-row">
            <span>{{ t('orderPickup.originalAmount') }}</span>
            <span class="font-mono">{{ formatMoney(order.original_amount || order.total_amount, order.currency) }}</span>
          </div>
          <div v-if="hasDiscountAmount(order.discount_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountDiscount') }}</span>
            <span class="neg font-mono">{{ formatDiscountMoney(order.discount_amount, order.currency) }}</span>
          </div>
          <div v-if="hasDiscountAmount(order.promotion_discount_amount)" class="prism-fee-row">
            <span>{{ t('orderPickup.promotionDiscount') }}</span>
            <span class="neg font-mono">{{ formatDiscountMoney(order.promotion_discount_amount, order.currency) }}</span>
          </div>
          <div v-if="hasDiscountAmount(order.member_discount_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountMemberDiscount') }}</span>
            <span class="neg font-mono">{{ formatDiscountMoney(order.member_discount_amount, order.currency) }}</span>
          </div>
          <div v-if="hasDiscountAmount(order.wholesale_discount_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountWholesaleDiscount') }}</span>
            <span class="neg font-mono">{{ formatDiscountMoney(order.wholesale_discount_amount, order.currency) }}</span>
          </div>
          <div v-if="hasAmount(order.wallet_paid_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountWalletPaid') }}</span>
            <span class="font-mono">{{ formatMoney(order.wallet_paid_amount, order.currency) }}</span>
          </div>
          <div v-if="hasAmount(order.online_paid_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountOnlinePaid') }}</span>
            <span class="font-mono">{{ formatMoney(order.online_paid_amount, order.currency) }}</span>
          </div>
          <div v-if="hasAmount(order.refunded_amount)" class="prism-fee-row">
            <span>{{ t('orderDetail.amountRefunded') }}</span>
            <span class="neg font-mono">{{ formatMoney(order.refunded_amount, order.currency) }}</span>
          </div>
          <div class="prism-fee-row is-total">
            <span>{{ t('orderDetail.amountTotal') }}</span>
            <span class="font-mono">{{ formatMoney(order.total_amount, order.currency) }}</span>
          </div>
        </article>

        <!-- 提交信息（仅在存在手动表单内容时展示） -->
        <article v-if="manualRows.length" class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="prism-section-head">
            <h2 class="prism-section-title">{{ t('orderPickup.manualSubmissionSection') }}</h2>
          </div>
          <div v-for="row in manualRows" :key="row.key" class="prism-kv-row">
            <span class="k">{{ row.label }}</span>
            <span class="v whitespace-pre-line">{{ row.value }}</span>
          </div>
        </article>

        <!-- 退款记录 -->
        <article v-if="showRefundRecordsCard && refundRecords.length" class="prism-card prism-card-pad rounded-[16px] bg-card">
          <div class="prism-section-head">
            <h2 class="prism-section-title">{{ t('orderPickup.refundRecords') }}</h2>
          </div>
          <div v-for="(record, index) in refundRecords" :key="index" class="py-2.5 text-xs" :class="index > 0 ? 'border-t' : ''">
            <div class="flex items-center justify-between gap-3">
              <span class="font-mono text-[11px] text-muted-foreground">{{ formatDate(record.created_at) }}</span>
              <span class="font-mono font-semibold text-foreground">{{ formatMoney(record.amount, record.currency || order.currency) }}</span>
            </div>
            <div v-if="record.remark" class="mt-1 text-[11px] text-muted-foreground">
              {{ t('orderDetail.refundRecordReason') }}：{{ refundReasonText(record.remark) }}
            </div>
          </div>
        </article>
      </div>

      <aside class="prism-stack">
        <!-- 订单进度 -->
        <article class="prism-card prism-card-pad rounded-[16px] bg-card">
          <h2 class="mb-3 text-[13px] font-bold text-foreground">{{ t('orderPickup.timeline') }}</h2>
          <div v-for="step in timelineSteps" :key="step.key" class="prism-timeline-item">
            <span class="prism-timeline-dot" :class="`prism-timeline-dot--${step.tone}`"></span>
            <div class="min-w-0">
              <div
                class="text-[12px] font-semibold leading-snug"
                :class="step.tone === 'pending' ? 'text-muted-foreground' : 'text-foreground'"
              >
                {{ step.title }}
              </div>
              <div v-if="step.time" class="mt-1 font-mono text-[11px] text-muted-foreground">{{ step.time }}</div>
              <div v-else-if="step.description" class="mt-1 text-[11px] leading-relaxed text-muted-foreground">{{ step.description }}</div>
            </div>
          </div>
        </article>

        <!-- 订单信息 -->
        <article class="prism-card prism-card-pad rounded-[16px] bg-card">
          <h2 class="mb-1.5 text-[13px] font-bold text-foreground">{{ t('orderPickup.orderInfo') }}</h2>
          <div v-if="order.guest_email" class="prism-kv-row">
            <span class="k">{{ t('orderPickup.email') }}</span>
            <span class="v">{{ order.guest_email }}</span>
          </div>
          <div class="prism-kv-row">
            <span class="k">{{ t('orderPickup.paymentMethod') }}</span>
            <span class="v">{{ paymentMethodText }}</span>
          </div>
          <div class="prism-kv-row">
            <span class="k">{{ t('orderPickup.itemCount') }}</span>
            <span class="v">{{ totalItemCountText }}</span>
          </div>
        </article>
      </aside>
    </div>
  </div>
</template>

<script setup lang="ts">
import { toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { Badge } from '@/components/ui/badge'
import { useOrderDelivery } from '../../../../composables/useOrderDelivery'

const props = withDefaults(defineProps<{
  order: any
  pickupTo: string
  isGuest?: boolean
}>(), {
  isGuest: false,
})

const { t } = useI18n()
const orderRef = toRef(props, 'order')
const {
  productRows,
  manualRows,
  timelineSteps,
  totalQuantity,
  pendingQuantity,
  deliveredBlockCount,
  pickupAvailable,
  paymentMethodText,
  totalItemCountText,
  fulfillmentTypeLabelText,
  formatDate,
  formatMoney,
  formatDiscountMoney,
  hasDiscountAmount,
  hasAmount,
  refundReasonText,
  showRefundRecordsCard,
  refundRecords,
} = useOrderDelivery(orderRef)
</script>