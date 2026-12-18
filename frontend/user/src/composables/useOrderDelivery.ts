import { computed, onUnmounted, ref, type Ref } from 'vue'
import { useOrderDisplayHelpers } from './useOrderDisplayHelpers'
import { copyText } from '../utils/clipboard'
import { toast } from './useToast'
import { useI18n } from 'vue-i18n'

export interface DeliveryContentBlock {
  key: string
  label: string
  text: string
  copyText: string
}

export interface DeliveryGroupItem {
  key: string
  title: string
  quantity: number
  image: string
  skuText: string
  shipType: string
  priceText: string
}

export interface DeliveryGroup {
  key: string
  orderNo: string
  isChild: boolean
  title: string
  items: DeliveryGroupItem[]
  quantity: number
  shipType: string
  shipTypeLabel: string
  status: 'delivered' | 'pending'
  isDelivered: boolean
  badgeLabel: string
  blocks: DeliveryContentBlock[]
  truncated: boolean
  totalLineCount: number
  deliveredAt?: string
}

export interface DeliveryProductRow extends DeliveryGroupItem {
  key: string
  groupKey: string
  groupOrderNo: string
  isChild: boolean
  delivered: boolean
  badgeLabel: string
  blockCount: number
}

export interface OrderTimelineStep {
  key: string
  title: string
  description?: string
  time?: string
  tone: 'done' | 'now' | 'pending' | 'danger'
}

export const canViewPickupByStatus = (status?: string): boolean => {
  const normalized = String(status || '').trim()
  return normalized === 'delivered' || normalized === 'completed' || normalized === 'partially_delivered'
}

const normalizeNewlines = (value: string): string => value.replace(/\r\n?/g, '\n')

/**
 * Split delivered text into visual blocks while keeping every block visually identical.
 * - Blank-line separated paragraphs become separate blocks (inner newlines preserved).
 * - Multiple token-like short lines (e.g. one card code per line) become one block per line.
 * - Long/sentence-like/multi-line descriptions stay together as one text block.
 */
const splitContentText = (raw: string): string[] => {
  const text = normalizeNewlines(raw).trim()
  if (!text) return []

  if (/\n\s*\n/.test(text)) {
    return text
      .split(/\n\s*\n+/)
      .map((part) => part.trim())
      .filter(Boolean)
  }

  const lines = text.split('\n')
  const nonEmptyLines = lines.map((line) => line.trim()).filter(Boolean)
  if (nonEmptyLines.length <= 1) return nonEmptyLines.length ? [text] : []

  const looksLikeSentence = /[。！？；，、.!?;,：:]/.test(text)
  const allTokenLike = !looksLikeSentence && nonEmptyLines.every((line) => line.length <= 64)
  if (allTokenLike) return nonEmptyLines
  return [text]
}

export function useOrderDelivery(order: Ref<any>) {
  const { t } = useI18n()
  const helpers = useOrderDisplayHelpers(order)
  const {
    statusLabel,
    statusVariant,
    fulfillmentTypeLabelText,
    formatDate,
    getLocalizedText,
    formatMoney,
    formatDiscountMoney,
    hasDiscountAmount,
    hasAmount,
    formatItemPaidAmount,
    orderItemImage,
    orderItemSkuText,
    manualSubmissionRows,
    fulfillmentDeliveryLines,
    isFulfillmentTruncated,
    refundReasonText,
    showRefundRecordsCard,
    refundRecords,
  } = helpers

  const contentTextForFulfillment = (fulfillment: any): string => {
    if (!fulfillment) return ''
    const payload = String(fulfillment.payload || '').trim()
    if (payload) return normalizeNewlines(payload).trim()
    const lines = fulfillmentDeliveryLines(fulfillment)
    return normalizeNewlines(lines.join('\n')).trim()
  }

  const groups = computed<DeliveryGroup[]>(() => {
    const current = order.value
    if (!current) return []

    const source: Array<{ node: any; isChild: boolean }> = Array.isArray(current.children) && current.children.length > 0
      ? current.children.map((child: any) => ({ node: child, isChild: true }))
      : [{ node: current, isChild: false }]

    return source.map(({ node, isChild }, index) => {
      const fulfillment = node?.fulfillment || null
      const rawItems = Array.isArray(node?.items) ? node.items : []
      const normalizedShipType = String(fulfillment?.type || rawItems[0]?.fulfillment_type || 'manual').trim()
      const items: DeliveryGroupItem[] = rawItems.map((item: any, itemIndex: number) => ({
        key: `${node?.order_no || current.order_no || index}-item-${itemIndex}`,
        title: getLocalizedText(item?.title) || t('orderPickup.productFallback'),
        quantity: Number(item?.quantity || 1),
        image: orderItemImage(item),
        skuText: orderItemSkuText(item),
        shipType: String(item?.fulfillment_type || normalizedShipType || 'manual').trim(),
        priceText: formatItemPaidAmount(item, node?.currency || current.currency),
      }))

      if (items.length === 0) {
        const qty = Math.max(1, Number(fulfillment?.item_count || 1))
        items.push({
          key: `${node?.order_no || current.order_no || index}-fallback`,
          title: t('orderPickup.productFallback'),
          quantity: qty,
          image: '',
          skuText: '',
          shipType: normalizedShipType || 'manual',
          priceText: isChild
            ? formatMoney(node?.total_amount, node?.currency || current.currency)
            : formatMoney(current.total_amount, current.currency),
        })
      }

      const fulfillmentDelivered = String(fulfillment?.status || '').trim().toLowerCase() === 'delivered'
      const nodeStatus = String(node?.status || '').trim()
      const isDelivered = fulfillmentDelivered || ['delivered', 'completed'].includes(nodeStatus)

      const text = contentTextForFulfillment(fulfillment)
      const parts = splitContentText(text)
      const blocks: DeliveryContentBlock[] = parts.map((part, blockIndex) => ({
        key: `${node?.order_no || current.order_no || index}-block-${blockIndex}`,
        label: parts.length > 1
          ? t('orderPickup.deliveryContentIndexed', { index: blockIndex + 1 })
          : t('orderPickup.deliveryContent'),
        text: part,
        copyText: part,
      }))

      const quantity = items.reduce((total, item) => total + item.quantity, 0)
      const shipType = normalizedShipType || 'manual'
      const badgeLabel = isDelivered
        ? t('orderDetail.fulfillmentStatuses.delivered')
        : (current.status === 'pending_payment'
          ? statusLabel(current.status)
          : t('orderPickup.shipping'))

      return {
        key: `${node?.order_no || current.order_no || index}`,
        orderNo: String(node?.order_no || current.order_no || ''),
        isChild,
        title: items[0]?.title || t('orderPickup.productFallback'),
        items,
        quantity: Math.max(1, quantity),
        shipType,
        shipTypeLabel: fulfillmentTypeLabelText(shipType),
        status: isDelivered ? 'delivered' : 'pending',
        isDelivered,
        badgeLabel,
        blocks,
        truncated: isFulfillmentTruncated(fulfillment),
        totalLineCount: Number(fulfillment?.payload_line_count || 0),
        deliveredAt: fulfillment?.delivered_at || undefined,
      }
    })
  })

  const deliveredGroups = computed(() => groups.value.filter((group) => group.isDelivered))
  const pendingGroups = computed(() => groups.value.filter((group) => !group.isDelivered))
  const orderedGroups = computed(() => [...deliveredGroups.value, ...pendingGroups.value])

  const totalQuantity = computed(() => groups.value.reduce((total, group) => total + group.quantity, 0))
  const deliveredQuantity = computed(() => deliveredGroups.value.reduce((total, group) => total + group.quantity, 0))
  const pendingQuantity = computed(() => Math.max(0, totalQuantity.value - deliveredQuantity.value))
  const deliveredBlockCount = computed(() => deliveredGroups.value.reduce((total, group) => total + group.blocks.length, 0))
  const hasDeliveredContent = computed(() => deliveredBlockCount.value > 0)
  const hasPending = computed(() => pendingGroups.value.length > 0 || pendingQuantity.value > 0)
  const pickupAvailable = computed(() => {
    if (!order.value) return false
    if (hasDeliveredContent.value) return true
    return canViewPickupByStatus(order.value.status) && deliveredGroups.value.length > 0
  })
  const allCopyText = computed(() =>
    deliveredGroups.value
      .flatMap((group) => group.blocks.map((block) => block.copyText))
      .filter(Boolean)
      .join('\n\n'),
  )
  const hasTruncatedContent = computed(() => deliveredGroups.value.some((group) => group.truncated))

  const productRows = computed<DeliveryProductRow[]>(() => {
    const rows: DeliveryProductRow[] = []
    groups.value.forEach((group) => {
      group.items.forEach((item, index) => {
        rows.push({
          ...item,
          key: `${group.key}-row-${index}`,
          groupKey: group.key,
          groupOrderNo: group.orderNo,
          isChild: group.isChild,
          delivered: group.isDelivered,
          badgeLabel: group.badgeLabel,
          blockCount: group.blocks.length,
        })
      })
    })
    return rows
  })

  const manualRows = computed(() => {
    const rows: Array<{ key: string; label: string; value: string; productTitle: string }> = []
    const current = order.value
    if (!current) return rows
    const source = Array.isArray(current.children) && current.children.length > 0 ? current.children : [current]
    source.forEach((node: any, nodeIndex: number) => {
      const items = Array.isArray(node?.items) ? node.items : []
      items.forEach((item: any, itemIndex: number) => {
        const entries = manualSubmissionRows(item?.manual_form_submission, item?.manual_form_schema_snapshot)
        entries.forEach((row: { key: string; label: string; value: string }, rowIndex: number) => {
          rows.push({
            key: `${nodeIndex}-${itemIndex}-${rowIndex}-${row.key}`,
            label: row.label,
            value: row.value,
            productTitle: getLocalizedText(item?.title) || t('orderPickup.productFallback'),
          })
        })
      })
    })
    return rows
  })

  const paymentMethodText = computed(() => {
    const current = order.value
    if (!current) return '-'
    const online = hasAmount(current.online_paid_amount)
    const wallet = hasAmount(current.wallet_paid_amount)
    if (online && wallet) return t('orderPickup.paymentMixed')
    if (online) return t('orderPickup.paymentOnline')
    if (wallet) return t('orderPickup.paymentWallet')
    return '-'
  })

  const timelineSteps = computed<OrderTimelineStep[]>(() => {
    const current = order.value
    if (!current) return []
    const steps: OrderTimelineStep[] = [
      {
        key: 'created',
        title: t('orderPickup.timelineOrdered'),
        time: formatDate(current.created_at),
        tone: 'done',
      },
    ]

    if (current.paid_at) {
      steps.push({
        key: 'paid',
        title: t('orderPickup.timelinePaid'),
        time: formatDate(current.paid_at),
        tone: deliveredQuantity.value > 0 || pendingQuantity.value > 0 ? 'done' : 'now',
      })
    }

    if (deliveredQuantity.value > 0) {
      const deliveredTimes = deliveredGroups.value
        .map((group) => group.deliveredAt)
        .filter(Boolean)
        .map((value) => new Date(String(value)).getTime())
        .filter((value) => !Number.isNaN(value))
      const latestDeliveredAt = deliveredTimes.length ? new Date(Math.max(...deliveredTimes)).toISOString() : ''
      steps.push({
        key: 'delivered',
        title: pendingQuantity.value > 0
          ? t('orderPickup.timelinePartial', { delivered: deliveredQuantity.value, total: totalQuantity.value })
          : t('orderPickup.timelineShipped'),
        time: formatDate(latestDeliveredAt || current.paid_at || current.created_at),
        tone: pendingQuantity.value > 0 ? 'now' : 'done',
      })
    }

    if (pendingQuantity.value > 0 && current.status !== 'pending_payment') {
      steps.push({
        key: 'pending',
        title: t('orderPickup.timelineWaiting'),
        description: t('orderPickup.timelineWaitingDesc', { count: pendingQuantity.value }),
        tone: 'pending',
      })
    }

    if (current.canceled_at || current.status === 'canceled' || current.status === 'expired') {
      steps.push({
        key: 'canceled',
        title: t('orderPickup.timelineCanceled'),
        time: formatDate(current.canceled_at),
        tone: 'danger',
      })
    }

    if (current.status === 'refunded' || current.status === 'partially_refunded') {
      steps.push({
        key: 'refunded',
        title: t('orderPickup.timelineRefunded'),
        tone: 'danger',
      })
    }

    if (steps.length > 0 && steps.every((step) => step.tone === 'done')) {
      steps[steps.length - 1]!.tone = 'now'
    }
    if (current.status === 'pending_payment' && steps.length > 0) {
      steps[0]!.tone = 'now'
    }
    return steps
  })

  const totalItemCountText = computed(() => t('orderPickup.itemCountValue', { count: totalQuantity.value }))

  const copiedKey = ref('')
  let copiedTimer: ReturnType<typeof setTimeout> | null = null
  const markCopied = (key: string) => {
    copiedKey.value = key
    if (copiedTimer) clearTimeout(copiedTimer)
    copiedTimer = setTimeout(() => {
      if (copiedKey.value === key) copiedKey.value = ''
    }, 1500)
  }

  const copyBlock = async (block: DeliveryContentBlock) => {
    if (!block.copyText) return
    try {
      await copyText(block.copyText)
      markCopied(block.key)
      if (hasTruncatedContent.value) toast.info(t('orderPickup.copyTruncatedHint'))
      else toast.success(t('orderPickup.copySuccess'))
    } catch {
      toast.error(t('orderPickup.copyFailed'))
    }
  }

  const copyGroup = async (group: DeliveryGroup) => {
    const text = group.blocks.map((block) => block.copyText).filter(Boolean).join('\n\n')
    if (!text) return
    try {
      await copyText(text)
      markCopied(`group:${group.key}`)
      if (group.truncated) toast.info(t('orderPickup.copyTruncatedHint'))
      else toast.success(t('orderPickup.copySuccess'))
    } catch {
      toast.error(t('orderPickup.copyFailed'))
    }
  }

  const copyAll = async () => {
    if (!allCopyText.value) return
    try {
      await copyText(allCopyText.value)
      markCopied('all')
      if (hasTruncatedContent.value) toast.info(t('orderPickup.copyTruncatedHint'))
      else toast.success(t('orderPickup.copySuccess'))
    } catch {
      toast.error(t('orderPickup.copyFailed'))
    }
  }

  onUnmounted(() => {
    if (copiedTimer) clearTimeout(copiedTimer)
  })

  return {
    ...helpers,
    groups,
    deliveredGroups,
    pendingGroups,
    orderedGroups,
    productRows,
    manualRows,
    timelineSteps,
    totalQuantity,
    deliveredQuantity,
    pendingQuantity,
    deliveredBlockCount,
    hasDeliveredContent,
    hasPending,
    pickupAvailable,
    allCopyText,
    hasTruncatedContent,
    paymentMethodText,
    totalItemCountText,
    copiedKey,
    copyBlock,
    copyGroup,
    copyAll,
    statusLabel,
    statusVariant,
    formatDate,
    getLocalizedText,
    formatMoney,
    formatDiscountMoney,
    hasDiscountAmount,
    hasAmount,
    refundReasonText,
    showRefundRecordsCard,
    refundRecords,
  }
}