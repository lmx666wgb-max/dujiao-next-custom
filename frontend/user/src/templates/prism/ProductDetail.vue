<template>
  <div class="min-h-screen pb-16 pt-[88px] text-foreground">
    <div class="at-container-reading mx-auto w-full px-4 sm:px-6">
      <!-- 骨架屏 -->
      <div v-if="loading" class="space-y-3 md:space-y-4" aria-hidden="true">
        <div class="mx-auto w-full max-w-[880px] space-y-3 md:space-y-4">
          <div class="h-5 w-48 rounded theme-skeleton"></div>
          <div class="h-44 rounded-[16px] theme-skeleton"></div>
          <div class="h-32 rounded-[16px] theme-skeleton"></div>
          <div class="h-20 rounded-[16px] theme-skeleton"></div>
          <div class="prism-card space-y-3 rounded-[16px] bg-card p-4 md:space-y-4 md:p-5">
            <div class="h-5 w-32 rounded theme-skeleton"></div>
            <div class="h-24 w-full rounded-[12px] theme-skeleton"></div>
            <div class="h-11 w-full rounded-[11px] theme-skeleton"></div>
          </div>
          <div class="h-40 rounded-[16px] theme-skeleton"></div>
        </div>
      </div>

      <!-- 商品主体：步骤式配置器（规格 → 数量 → 实时回执 → 详情） -->
      <div v-else-if="product">

        <div class="mx-auto w-full max-w-[880px]">
          <BreadcrumbNav
            class="mb-3 md:mb-4"
            size="sm"
            :items="[
              { label: t('nav.home'), to: '/' },
              { label: getLocalizedText(product.title) },
            ]"
          />

          <!-- 配置器流（头卡 + 画廊 + 步骤 01 SKU + 步骤 02 数量 + 实时回执 + 步骤 03 详情与关联文章） -->
          <div class="min-w-0 space-y-3 md:space-y-4">
            <!-- 商品概览头卡 -->
            <section class="prism-card prism-card-pad rounded-[16px] bg-card">
              <div class="flex flex-row items-start gap-3.5 sm:gap-5">
                <!-- 商品缩略/多图展台（移动端 92px 缩略图，桌面端 196px 保持不变） -->
                <div class="w-[92px] shrink-0 sm:w-[196px]">
                  <PrismProductStage
                    :images="images"
                    :current-image="currentImage"
                    :product-title="getLocalizedText(product.title)"
                    :product-id="product.id"
                    @update:current-image="currentImage = $event"
                  />
                </div>

                <!-- 标题与真实属性芯片：移动端标题在上、芯片在下；桌面端芯片在上、标题在下 -->
                <div class="flex min-w-0 flex-1 items-start gap-5">
                  <div class="flex min-w-0 flex-1 flex-col">
                    <div class="order-2 mt-2 flex flex-wrap items-center gap-[5px] sm:order-1 sm:mt-0 sm:gap-2">
                      <span
                        v-if="categoryName"
                        class="inline-flex h-5 max-w-[18rem] items-center rounded-[6px] border bg-secondary px-1.5 py-0.5 text-[10px] font-semibold text-muted-foreground sm:h-auto sm:px-2 sm:text-[12px]"
                      >
                        <span class="truncate">{{ categoryName }}</span>
                      </span>
                      <span
                        class="inline-flex h-5 items-center gap-1 rounded-[6px] border px-1.5 text-[10px] font-semibold sm:h-5.5 sm:gap-1.5 sm:px-2 sm:text-[12px]"
                        :class="product.fulfillment_type === 'auto'
                          ? 'border-success/30 bg-success-soft text-success'
                          : 'border-border bg-secondary text-muted-foreground'"
                      >
                        <span
                          class="h-1 w-1 rounded-full sm:h-1.5 sm:w-1.5"
                          :class="product.fulfillment_type === 'auto' ? 'bg-success' : 'bg-muted-foreground/60'"
                          aria-hidden="true"
                        ></span>
                        {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                      </span>
                      <span class="inline-flex h-5 items-center gap-1 rounded-[6px] border bg-secondary/70 px-1.5 text-[10px] font-medium text-muted-foreground sm:h-5.5 sm:px-2 sm:text-[12px]">
                        <UserPlus v-if="product.purchase_type === 'guest'" class="h-2.5 w-2.5 sm:h-3 sm:w-3" aria-hidden="true" />
                        <Lock v-else class="h-2.5 w-2.5 sm:h-3 sm:w-3" aria-hidden="true" />
                        {{ getPurchaseTypeLabel(product.purchase_type) }}
                      </span>
                      <!-- 移动端库存芯片：与标签同一行展示 -->
                      <span
                        class="inline-flex h-5 items-center rounded-[6px] border px-1.5 font-mono text-[10px] font-semibold sm:hidden"
                        :class="stockChipClass"
                      >
                        {{ getStockStatusLabel(product) }}
                      </span>
                      <!-- 移动端自定义标签 -->
                      <span
                        v-for="(tag, index) in product.tags || []"
                        :key="`mobile-${index}`"
                        class="inline-flex h-5 items-center rounded-[6px] border bg-secondary/50 px-1.5 text-[10px] font-medium text-muted-foreground sm:hidden"
                      >
                        {{ tag }}
                      </span>
                    </div>

                    <h1 class="order-1 line-clamp-2 text-[19px] font-bold leading-[1.35] tracking-[-0.02em] sm:order-2 sm:mt-2.5 sm:line-clamp-none sm:text-2xl sm:leading-snug">
                      {{ getLocalizedText(product.title) }}
                    </h1>

                    <p v-if="getLocalizedText(product.description)" class="order-3 mt-2 hidden text-sm leading-relaxed text-muted-foreground sm:block">
                      {{ getLocalizedText(product.description) }}
                    </p>

                    <!-- 桌面端：真实库存与标签（无自定义标签时桌面不再保留空行） -->
                    <div
                      class="order-4 mt-3.5 hidden flex-wrap items-center gap-1.5 sm:flex"
                      :class="product.tags?.length ? '' : 'lg:hidden'"
                    >
                      <span
                        class="inline-flex h-6 items-center rounded-[6px] border px-2 font-mono text-[12px] font-semibold lg:hidden"
                        :class="stockChipClass"
                      >
                        {{ getStockStatusLabel(product) }}
                      </span>
                      <span
                        v-for="(tag, index) in product.tags || []"
                        :key="`desktop-${index}`"
                        class="inline-flex h-6 items-center rounded-[6px] border bg-secondary/50 px-2 text-[12px] font-medium text-muted-foreground"
                      >
                        {{ tag }}
                      </span>
                    </div>
                  </div>

                  <!-- 桌面端价格前置：第一屏即可看到当前单价与库存 -->
                  <div class="hidden w-[126px] shrink-0 flex-col items-end gap-2.5 pt-0.5 lg:flex">
                    <div class="text-right">
                      <PrismPrice
                        :amount="price.final"
                        :currency="siteCurrency"
                        class="text-[26px] leading-none"
                        :class="price.tone || 'text-foreground'"
                      />
                      <p v-if="price.original" class="mt-1.5 font-mono text-[11px] text-muted-foreground line-through">
                        {{ formatPrice(price.original, siteCurrency) }}
                      </p>
                    </div>
                    <span class="inline-flex h-6 items-center gap-1.5 rounded-full border border-border bg-secondary/70 px-2.5 text-[11px] font-semibold text-muted-foreground">
                      <span class="h-1.5 w-1.5 rounded-full" :class="stockDotClass" aria-hidden="true"></span>
                      {{ getStockStatusLabel(product) }}
                    </span>
                    <p v-if="price.label" class="text-right text-[11px] font-semibold" :class="price.tone">
                      {{ price.label }}
                    </p>
                  </div>
                </div>
              </div>

              <!-- 移动端简介：紧贴芯片行下方，整行宽度 -->
              <p v-if="getLocalizedText(product.description)" class="mt-1.5 text-sm leading-relaxed text-muted-foreground sm:hidden">
                {{ getLocalizedText(product.description) }}
              </p>

              <!-- 真实阶梯批发价 -->
              <div v-if="selectedSkuWholesaleRules.length" class="mt-4 rounded-[12px] border border-success/25 bg-success-soft px-3.5 py-2.5">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <span class="text-xs font-semibold text-success">{{ t('products.wholesaleRulesTitle') }}</span>
                  <div class="flex flex-wrap gap-1.5">
                    <span
                      v-for="tier in selectedSkuWholesaleRules"
                      :key="`${tier.sku_id || tier.sku_code || 'all'}-${tier.min_quantity}`"
                      class="rounded-[6px] border border-success/20 bg-card px-2 py-0.5 font-mono text-xs font-semibold text-success"
                    >
                      {{ formatWholesaleTier(tier) }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- 固定高度活动摘要：是否存在活动按整个商品判断，切换规格时高度始终 38px 不顶动 SKU -->
              <PrismPromotionSummary
                :visible="hasAnyPromotionRules"
                :active="applicablePromotionRules.length > 0"
                :summary="promotionSummary"
              />
            </section>

            <!-- 步骤 01：真实 SKU 规格选择 -->
            <section v-if="activeSkus.length" class="prism-card prism-card-pad rounded-[16px] bg-card">
              <h2 class="mb-3.5 flex items-center gap-2 text-sm font-bold tracking-[-0.015em] text-foreground">
                <span class="prism-step-badge font-mono">01</span>
                <span>{{ t('prism.stepSku') }}</span>
                <span
                  class="ml-auto hidden h-5.5 items-center rounded-full border bg-secondary px-2 font-mono text-[12px] font-semibold text-muted-foreground sm:inline-flex"
                >
                  {{ skuCountLabel }}
                </span>
              </h2>

              <!-- 组合规格：按维度分组选择，仍以 sku_id 为唯一选中值 -->
              <PrismComboSkuPicker
                v-if="isComboProduct"
                v-model="selectedSkuId"
                :dimensions-source="product.spec_dimensions"
                :skus="activeSkus"
                :is-sku-purchasable="isSkuPurchasable"
                :stock-text="skuStockText"
                :price-text="comboSummaryPriceText"
              />

              <!-- 单 SKU 不展开网格：一行显示默认规格、库存与单价 -->
              <div
                v-else-if="activeSkus.length === 1"
                class="flex min-h-[56px] items-center justify-between gap-3 rounded-[12px] border border-border bg-secondary/40 px-4 py-3"
              >
                <div class="flex min-w-0 items-center gap-2.5">
                  <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="stockDotClass" aria-hidden="true"></span>
                  <span class="truncate text-[13.5px] font-semibold text-foreground">{{ skuDisplayText(activeSkus[0]) }}</span>
                  <span class="shrink-0 text-[12px] text-muted-foreground">· {{ skuStockText(activeSkus[0]) }}</span>
                </div>
                <span v-if="activeSkus[0]?.price_amount != null" class="shrink-0 font-mono text-[13px] font-bold text-foreground">
                  {{ formatPrice(activeSkus[0].price_amount, siteCurrency) }}
                </span>
              </div>

              <template v-else>
                <!-- 手机端两列紧凑卡；桌面端保持原网格与字号（sm: 起恢复原样式） -->
                <div class="grid grid-cols-2 gap-2 sm:gap-2.5" :class="skuGridClass">
                  <button
                    v-for="sku in visibleSkus"
                    :key="sku.id"
                    type="button"
                    :title="skuDisplayText(sku)"
                    :data-sku-id="normalizeSkuId(sku.id)"
                    class="relative flex min-h-[54px] flex-col items-start justify-center rounded-[11px] border-[1.5px] px-2.5 py-[7px] text-left transition-all focus-visible:outline-2 focus-visible:outline-primary sm:min-h-[66px] sm:justify-start sm:rounded-[12px] sm:px-3 sm:py-2.5"
                    :class="[
                      normalizeSkuId(sku.id) === selectedSkuId
                        ? 'border-primary bg-primary/10 shadow-xs'
                        : 'border-border bg-secondary/40 hover:border-primary/40 hover:bg-secondary/70',
                      !isSkuPurchasable(sku) && 'cursor-not-allowed opacity-45',
                    ]"
                    :disabled="!isSkuPurchasable(sku)"
                    :aria-pressed="normalizeSkuId(sku.id) === selectedSkuId"
                    @click="selectedSkuId = normalizeSkuId(sku.id)"
                  >
                    <div class="flex w-full items-start justify-between gap-1.5 sm:gap-2">
                      <span class="min-w-0 flex-1 line-clamp-1 text-[12.5px] font-semibold leading-[1.2] text-foreground sm:line-clamp-2 sm:text-[13.5px] sm:leading-snug">{{ skuDisplayText(sku) }}</span>
                      <span
                        v-if="sku.price_amount != null"
                        class="shrink-0 font-mono text-[12.5px] font-bold leading-[1.2] sm:text-xs sm:leading-normal"
                        :class="normalizeSkuId(sku.id) === selectedSkuId ? 'text-primary' : 'text-foreground/80'"
                      >
                        {{ formatPrice(sku.price_amount, siteCurrency) }}
                      </span>
                    </div>
                    <div class="mt-[3px] flex w-full items-center justify-between gap-2 sm:mt-1.5">
                      <span class="font-mono text-[10px] leading-none text-muted-foreground sm:text-[12px] sm:leading-normal">{{ skuStockText(sku) }}</span>
                      <span
                        v-if="normalizeSkuId(sku.id) === selectedSkuId"
                        class="grid h-3.5 w-3.5 place-items-center rounded-full bg-primary text-primary-foreground sm:h-4 sm:w-4"
                        aria-hidden="true"
                      >
                        <Check class="h-2 w-2 sm:h-2.5 sm:w-2.5" :stroke-width="3" />
                      </span>
                    </div>
                  </button>
                </div>
                <div v-if="hasSkuOverflow" class="mt-2 sm:mt-2.5">
                  <button
                    type="button"
                    class="flex h-[34px] w-full items-center justify-center gap-1.5 rounded-[9px] border bg-background text-xs font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground sm:h-9 sm:rounded-[10px]"
                    :aria-expanded="skuExpanded"
                    @click="toggleSkuExpanded"
                  >
                    <span>{{ skuExpanded ? t('productDetail.skuCollapse') : t('productDetail.skuExpandAll', { n: activeSkus.length }) }}</span>
                    <ChevronUp v-if="skuExpanded" class="h-3.5 w-3.5" aria-hidden="true" />
                    <ChevronDown v-else class="h-3.5 w-3.5" aria-hidden="true" />
                  </button>
                </div>
              </template>
              <p v-if="requiresSKUSelection" class="mt-2.5 text-xs font-medium text-warning">{{ t('productDetail.skuRequired') }}</p>
            </section>

            <!-- 步骤 02（无 SKU 时为 01）：数量配置 -->
            <section class="prism-card prism-card-pad flex flex-wrap items-center justify-between gap-4 rounded-[16px] bg-card">
              <h2 class="flex items-center text-sm font-bold tracking-[-0.015em] text-foreground">
                <span class="prism-step-badge mr-2 font-mono">{{ activeSkus.length ? '02' : '01' }}</span>
                <span>{{ t('prism.stepQty') }}</span>
              </h2>
              <div class="inline-flex items-center gap-1 rounded-[10px] border bg-secondary p-1">
                <button
                  type="button"
                  class="grid h-8 w-8 place-items-center rounded-[7px] bg-card text-foreground shadow-2xs transition-colors hover:bg-background disabled:opacity-35"
                  :aria-label="t('productDetail.decreaseQuantity')"
                  :disabled="quantity <= quantityEffectiveMin"
                  @click="quantity = Math.max(quantityEffectiveMin, quantity - 1)"
                >
                  <Minus class="h-3.5 w-3.5" :stroke-width="2.5" aria-hidden="true" />
                </button>
                <input
                  type="text"
                  inputmode="numeric"
                  class="h-8 w-11 bg-transparent text-center font-mono text-sm font-bold tabular-nums text-foreground outline-none"
                  :aria-label="t('productDetail.quantity')"
                  :value="quantity"
                  @change="handleQuantityInput($event)"
                  @keydown.enter.prevent="($event.target as HTMLInputElement)?.blur()"
                />
                <button
                  type="button"
                  class="grid h-8 w-8 place-items-center rounded-[7px] bg-card text-foreground shadow-2xs transition-colors hover:bg-background disabled:opacity-35"
                  :aria-label="t('productDetail.increaseQuantity')"
                  :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                  @click="quantity = quantity + 1"
                >
                  <Plus class="h-3.5 w-3.5" :stroke-width="2.5" aria-hidden="true" />
                </button>
              </div>
            </section>

            <!-- 实时订单回执：紧跟在数量配置之后，价格与购买动作先于详情出现 -->
            <section class="prism-card-accent prism-card-pad rounded-[16px] bg-card">
              <div class="flex items-center justify-between gap-2 border-b border-dashed pb-3.5">
                <span class="text-sm font-bold tracking-[-0.015em] text-foreground">{{ t('prism.receiptTitle') }}</span>
                <span
                  class="inline-flex h-5.5 items-center gap-1.5 rounded-[6px] border px-2 font-mono text-[12px] font-semibold"
                  :class="canPurchase || requiresLogin
                    ? 'border-success/35 bg-success-soft text-success'
                    : 'border-border bg-secondary text-muted-foreground'"
                >
                  <span
                    class="h-1.5 w-1.5 rounded-full"
                    :class="canPurchase || requiresLogin ? 'bg-success' : 'bg-muted-foreground/50'"
                    aria-hidden="true"
                  ></span>
                  {{ canPurchase || requiresLogin ? t('prism.receiptReady') : t('prism.receiptUnavailable') }}
                </span>
              </div>

              <!-- 真实明细行 -->
              <dl class="space-y-2.5 border-b border-dashed py-4 text-[13px]">
                <div class="flex items-start justify-between gap-4">
                  <dt class="shrink-0 text-muted-foreground">{{ t('prism.receiptProduct') }}</dt>
                  <dd class="line-clamp-2 text-right font-semibold text-foreground">{{ getLocalizedText(product.title) }}</dd>
                </div>

                <div v-if="selectedSku" class="flex items-start justify-between gap-4">
                  <dt class="shrink-0 text-muted-foreground">{{ t('prism.receiptSku') }}</dt>
                  <dd class="text-right font-medium text-foreground">{{ skuDisplayText(selectedSku) }}</dd>
                </div>

                <div class="flex items-center justify-between gap-4">
                  <dt class="shrink-0 text-muted-foreground">{{ t('prism.receiptDelivery') }}</dt>
                  <dd class="font-medium" :class="product.fulfillment_type === 'auto' ? 'text-success' : 'text-foreground'">
                    {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
                  </dd>
                </div>

                <div class="flex items-center justify-between gap-4">
                  <dt class="shrink-0 text-muted-foreground">{{ t('prism.receiptUnitQty') }}</dt>
                  <dd class="font-mono font-medium text-foreground">
                    {{ formatPrice(price.final, siteCurrency) }} × {{ quantity }}
                  </dd>
                </div>

                <div v-if="price.note" class="flex items-center justify-between gap-4">
                  <dt class="shrink-0 text-muted-foreground">{{ price.label }}</dt>
                  <dd class="text-right text-xs font-semibold" :class="price.tone">{{ price.note }}</dd>
                </div>
              </dl>

              <!-- 实时预计小计 -->
              <div class="py-4">
                <div class="flex flex-wrap items-baseline justify-between gap-2">
                  <span class="text-xs font-medium text-muted-foreground">{{ t('prism.receiptSubtotal') }}</span>
                  <div class="flex flex-wrap items-center gap-1.5">
                    <Badge v-if="(selectedSku && hasSkuPromotionPrice(selectedSku)) || (!selectedSku && hasPromotionPrice(product))" variant="danger" size="sm">
                      {{ activePromotionLabel }}
                    </Badge>
                    <Badge v-if="showSelectedSkuMemberBadge" variant="warning" size="sm">{{ t('products.memberPriceTag') }}</Badge>
                    <Badge v-if="hasSelectedSkuWholesalePrice" variant="success" size="sm">{{ t('products.wholesaleTag') }}</Badge>
                  </div>
                </div>

                <div class="mt-1.5 flex flex-wrap items-baseline justify-between gap-2 tabular-nums">
                  <span class="flex items-baseline font-mono" :class="price.tone || 'text-foreground'">
                    <span v-if="subtotalParts.prefix" class="mr-1 font-sans text-[18px] font-semibold text-muted-foreground">{{ subtotalParts.prefix }}</span>
                    <b class="text-[32px] font-extrabold leading-none tracking-[-0.035em]">{{ subtotalParts.amount }}</b>
                    <span v-if="subtotalParts.suffix" class="ml-1.5 font-sans text-xs font-semibold text-muted-foreground">{{ subtotalParts.suffix }}</span>
                  </span>
                  <span v-if="originalSubtotalDisplay" class="theme-price-original font-mono text-xs">
                    {{ originalSubtotalDisplay }}
                  </span>
                </div>
              </div>

              <!-- 购买操作区 -->
              <div ref="purchaseActionsRef" class="space-y-2.5">
                <Alert v-if="cannotPurchaseReason && !isOutOfStock" variant="destructive">
                  <AlertDescription class="font-semibold">{{ cannotPurchaseReason }}</AlertDescription>
                </Alert>
                <Alert v-if="purchaseWarning && !isOutOfStock" class="border-warning/40 text-warning">
                  <AlertDescription class="font-semibold text-warning">{{ purchaseWarning }}</AlertDescription>
                </Alert>

                <div v-if="isOutOfStock" class="rounded-[14px] border border-hairline-strong bg-secondary/40 px-4 py-4">
                  <div class="flex items-start gap-3">
                    <span class="grid h-9 w-9 shrink-0 place-items-center rounded-[10px] bg-card text-foreground/70">
                      <Bell class="h-4 w-4" aria-hidden="true" />
                    </span>
                    <div class="min-w-0 flex-1">
                      <p class="text-sm font-semibold text-foreground">{{ t('productDetail.restockTitle') }}</p>
                      <p class="mt-1 text-xs leading-relaxed text-muted-foreground">{{ t('productDetail.restockHint') }}</p>
                    </div>
                  </div>
                  <Button
                    v-if="arrivalReminderEnabled"
                    variant="secondary"
                    class="mt-3 h-10 w-full rounded-[10px] border border-hairline-strong bg-card font-semibold text-foreground hover:bg-secondary"
                    :disabled="isToggling(product.id)"
                    @click="toggleArrival(product)"
                  >
                    <Bell class="h-4 w-4" aria-hidden="true" />
                    {{ isSubscribed(product.id) ? t('arrivalReminder.disableAria') : t('arrivalReminder.enableAria') }}
                  </Button>
                  <div
                    v-if="arrivalReminderEnabled && arrivalEmailBlocked"
                    class="mt-3 flex items-center justify-between gap-3 rounded-[10px] border border-amber-200 bg-amber-50 px-3 py-2.5 text-xs font-semibold text-amber-800"
                  >
                    <span>{{ t('arrivalReminder.emailDomainRequired') }}</span>
                    <RouterLink to="/me/security" class="shrink-0 underline underline-offset-2">
                      {{ t('arrivalReminder.goChangeEmail') }}
                    </RouterLink>
                  </div>
                </div>

                <div v-else class="grid gap-2.5 sm:grid-cols-2">
                  <Button
                    v-if="requiresLogin"
                    class="h-11 w-full rounded-[11px] font-semibold shadow-sm sm:col-span-2"
                    @click="goLogin"
                  >
                    {{ t('productDetail.loginToBuy') }}
                  </Button>
                  <template v-else>
                    <Button
                      variant="secondary"
                      class="h-11 w-full rounded-[11px] border font-semibold"
                      :disabled="!canPurchase"
                      @click="addToCart"
                    >
                      <ShoppingCart class="h-4 w-4" />
                      <span>{{ t('productDetail.addToCart') }}</span>
                    </Button>
                    <Button
                      class="h-11 w-full rounded-[11px] font-semibold shadow-sm"
                      :disabled="!canPurchase"
                      @click="buyNow"
                    >
                      <span>{{ t('productDetail.buyNow') }}</span>
                      <ArrowRight class="h-4 w-4" />
                    </Button>
                  </template>
                </div>

                <div v-if="canShareAffiliateLink && !isOutOfStock" class="space-y-1">
                  <Button
                    variant="ghost"
                    class="h-10 w-full rounded-[11px] font-semibold"
                    @click="copyAffiliateLink"
                  >
                    <Link2 class="h-4 w-4" />
                    <span>{{ t('productDetail.copyAffiliateLink') }}</span>
                  </Button>
                  <p v-if="affiliateRateHint" class="text-center text-xs text-muted-foreground">
                    {{ affiliateRateHint }}
                  </p>
                </div>
              </div>

              <!-- 底部发货提示 -->
              <div class="mt-4 flex items-center gap-2 rounded-[10px] border bg-secondary/50 px-3 py-2.5 text-xs text-muted-foreground">
                <ShieldCheck class="h-4 w-4 shrink-0 text-success" aria-hidden="true" />
                <span>
                  {{ product.fulfillment_type === 'auto' ? t('prism.assurance.autoDesc') : t('prism.assurance.manualDesc') }}
                </span>
              </div>
            </section>

            <!-- 步骤 03：真实富文本商品详情 -->
            <section v-if="product.content" class="prism-card prism-card-pad rounded-[16px] bg-card">
              <h2 class="mb-4 flex items-center border-b pb-3.5 text-sm font-bold tracking-[-0.015em] text-foreground">
                <span class="prism-step-badge mr-2 font-mono">{{ activeSkus.length ? '03' : '02' }}</span>
                <span>{{ t('prism.stepDetail') }}</span>
              </h2>
              <div
                v-html="processHtmlForDisplay(getLocalizedText(product.content))"
                class="prose prose-gray max-w-[760px] theme-prose dark:prose-invert"
              ></div>
            </section>

            <!-- 真实关联文章 -->
            <section v-if="relatedPosts.length">
              <h2 class="mb-3.5 text-base font-bold tracking-[-0.02em]">{{ t('productDetail.relatedPosts') }}</h2>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <RouterLink
                  v-for="rp in relatedPosts"
                  :key="rp.id"
                  :to="`/blog/${rp.slug}`"
                  class="prism-card group flex flex-col overflow-hidden rounded-[16px] bg-card p-2 transition-all hover:-translate-y-0.5 hover:border-primary/40"
                >
                  <div v-if="rp.thumbnail" class="h-32 overflow-hidden rounded-[12px]">
                    <img
                      :src="getImageUrl(rp.thumbnail)"
                      :alt="getLocalizedText(rp.title)"
                      loading="lazy"
                      class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
                    />
                  </div>
                  <div class="flex flex-1 flex-col p-3">
                    <h3 class="mb-1.5 line-clamp-2 text-[14.5px] font-semibold group-hover:text-primary">{{ getLocalizedText(rp.title) }}</h3>
                    <p v-if="rp.summary" class="mb-3 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                      {{ getLocalizedText(rp.summary) }}
                    </p>
                    <time class="mt-auto font-mono text-[12px] text-muted-foreground">
                      {{ formatRelatedPostDate(rp.published_at) }}
                    </time>
                  </div>
                </RouterLink>
              </div>
            </section>
          </div>

          <div class="mt-8">
            <button
              type="button"
              class="theme-pill-link gap-1 pl-2.5 pr-3.5"
              @click="goBackToList"
            >
              <ArrowLeft class="h-3.5 w-3.5" aria-hidden="true" />
              {{ t('productDetail.backToProducts') }}
            </button>
          </div>
        </div>

        <ProductMobileBar
          :visible="showMobileBar && !!product && !loading"
          :requires-login="requiresLogin"
          :can-purchase="canPurchase"
          :show-member-price="mobileBarShowMemberPrice"
          :member-price-display="mobileBarMemberPriceDisplay"
          :show-sku-promotion-price="mobileBarShowSkuPromotionPrice"
          :sku-promotion-price-display="mobileBarSkuPromotionPriceDisplay"
          :show-sku-price="mobileBarShowSkuPrice"
          :sku-price-display="mobileBarSkuPriceDisplay"
          :show-product-promotion-price="mobileBarShowProductPromotionPrice"
          :product-promotion-price-display="mobileBarProductPromotionPriceDisplay"
          :product-price-display="mobileBarProductPriceDisplay"
          @add-to-cart="addToCart"
          @buy-now="buyNow"
          @go-login="goLogin"
        />
        <PrismProductBar
          :visible="showDesktopBar && !!product && !loading"
          :requires-login="requiresLogin"
          :can-purchase="canPurchase"
          :product-title="getLocalizedText(product.title)"
          :amount="price.final"
          :currency="siteCurrency"
          :price-tone="price.tone"
          :stock-label="getStockStatusLabel(product)"
          :stock-dot-class="stockDotClass"
          @add-to-cart="addToCart"
          @buy-now="buyNow"
          @go-login="goLogin"
        />
      </div>

      <!-- 错误空态 -->
      <div v-else>
        <h1 class="sr-only">{{ t('productDetail.notFound') }}</h1>
        <PrismEmptyState
          size="page"
          icon="alert"
          :title="t('productDetail.notFound')"
          :description="t('emptyState.productMissingHint')"
        >
          <template #action>
            <Button class="h-10 rounded-[10px]" @click="loadProduct">
              <RotateCw class="h-4 w-4" />
              {{ t('errorBoundary.retry') }}
            </Button>
            <Button variant="secondary" class="h-10 rounded-[10px]" @click="goBackToList">
              {{ t('productDetail.backToProducts') }}
            </Button>
          </template>
        </PrismEmptyState>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  ArrowLeft,
  ArrowRight,
  Bell,
  Check,
  ChevronDown,
  ChevronUp,
  Link2,
  Lock,
  Minus,
  Plus,
  RotateCw,
  ShieldCheck,
  ShoppingCart,
  UserPlus,
} from 'lucide-vue-next'
import { getImageUrl } from '../../utils/image'
import { processHtmlForDisplay } from '../../utils/content'
import { resolveDetailPrice } from '../../utils/detailPrice'
import { formatCurrencyParts } from '../../utils/currency'
import {
  getSkuGridClass,
  hasSkuOverflow as hasSkuOverflowForViewport,
  selectVisibleSkuRows,
} from '../../utils/skuSelection'
import { resolveComboDimensionsForSkus } from '../../utils/skuCombo'
import { pickPromotionRuleForSku, resolvePromotionLabel } from '../../utils/promotionLabel'
import { useProductDetail } from '../../composables/useProductDetail'
import { useArrivalReminder } from '../../features/arrival-reminder/useArrivalReminder'
import { useFeatureFlags } from '../../features/feature-flags/useFeatureFlags'
import { flyToCart as prismFlyToCart } from '../../features/fly-to-cart/useFlyToCart'
import PrismProductStage from './components/PrismProductStage.vue'
import PrismPrice from './components/PrismPrice.vue'
import PrismPromotionSummary from './components/PrismPromotionSummary.vue'
import PrismComboSkuPicker from './components/PrismComboSkuPicker.vue'
import PrismProductBar from './components/PrismProductBar.vue'
import ProductMobileBar from './components/product/ProductMobileBar.vue'
import BreadcrumbNav from './components/BreadcrumbNav.vue'
import PrismEmptyState from './components/PrismEmptyState.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const { t, locale } = useI18n()
const featureFlags = useFeatureFlags()
const arrivalReminderEnabled = computed(() => featureFlags.enabled('arrival_reminder'))
const flyToCartEnabled = computed(() => featureFlags.enabled('fly_to_cart'))
const detailFlyToCart = () => flyToCartEnabled.value && prismFlyToCart()

const purchaseActionsRef = ref<HTMLElement | null>(null)
const showMobileBar = ref(false)
let observer: IntersectionObserver | null = null

const setupMobileBarObserver = () => {
  if (observer) observer.disconnect()
  if (!purchaseActionsRef.value) return
  observer = new IntersectionObserver(
    (entries) => {
      const entry = entries[0]
      if (entry) showMobileBar.value = !entry.isIntersecting
    },
    { threshold: 0.1 }
  )
  observer.observe(purchaseActionsRef.value)
}

const {
  getLocalizedText, siteCurrency, formatPrice,
  getPurchaseTypeLabel, getFulfillmentTypeLabel, getStockStatusLabel,
  hasPromotionPrice, getPromotionPriceAmount, getPromotionSaveAmount,
  hasSkuPromotionPrice, getSkuPromotionSaveAmount,
  getPromotionRules,
  formatPromotionRule, formatWholesaleTier, formatRelatedPostDate, normalizeSkuId,
  loading, product, relatedPosts, currentImage, selectedSkuId, quantity, purchaseWarning,
  activeSkus, selectedSku,
  selectedSkuMemberPrice, hasMemberPrice,
  hasSelectedSkuWholesalePrice, selectedSkuWholesaleFinalIsMember, selectedSkuWholesaleFinalPrice,
  selectedSkuWholesaleRules,
  selectedSkuPromotionPrice, selectedSkuPromotionFinalIsMember, selectedSkuPromotionFinalPrice,
  showSelectedSkuMemberBadge,
  isSkuPurchasable, skuDisplayText, skuStockText,
  quantityEffectiveLimit, quantityEffectiveMin, handleQuantityInput,
  requiresLogin, requiresSKUSelection, canPurchase, cannotPurchaseReason,
  categoryName, images,
  goBackToList,
  addToCart, buyNow, goLogin, loadProduct,
  canShareAffiliateLink, copyAffiliateLink, affiliateRateHint,
  mobileBarShowMemberPrice, mobileBarMemberPriceDisplay,
  mobileBarShowSkuPromotionPrice, mobileBarSkuPromotionPriceDisplay,
  mobileBarShowSkuPrice, mobileBarSkuPriceDisplay,
  mobileBarShowProductPromotionPrice, mobileBarProductPromotionPriceDisplay, mobileBarProductPriceDisplay,
} = useProductDetail({ onLoaded: () => setupMobileBarObserver(), flyToCart: detailFlyToCart })

const { isSubscribed, isToggling, ensureStatus, emailBlocked: arrivalEmailBlocked, toggle: toggleArrival } = useArrivalReminder()
const isOutOfStock = computed(() => product.value?.stock_status === 'out_of_stock' || Boolean(product.value?.is_sold_out))
const scrolledPastHero = ref(false)
const footerInView = ref(false)
const showDesktopBar = computed(
  () => showMobileBar.value && scrolledPastHero.value && !isOutOfStock.value && !footerInView.value
)
const syncDesktopBarVisibility = () => {
  if (typeof window === 'undefined') return
  scrolledPastHero.value = window.scrollY > 360
  const footer = document.querySelector('footer')
  footerInView.value = footer
    ? footer.getBoundingClientRect().top < window.innerHeight - 96
    : false
}
watch(product, (value) => {
  if (arrivalReminderEnabled.value && value?.id) ensureStatus(value.id)
}, { immediate: true })

// 多规格折叠：
// - 桌面端（>=640px）保持原规则：每行最多 4 个，超过 8 个默认折叠两行；
// - 手机端（<640px）固定 2 列，最多显示 6 个；超过 6 个默认收起为前 4 个。
// 下一版组合 SKU 仍以唯一 sku_id 作为选中值，仅替换选项来源，复用这里的折叠/置顶规则。
const skuExpanded = ref(false)
const isSkuDesktopViewport = ref(
  typeof window !== 'undefined' && window.matchMedia('(min-width: 640px)').matches
)
let skuViewportQuery: MediaQueryList | null = null

const syncSkuViewport = (event?: MediaQueryListEvent) => {
  isSkuDesktopViewport.value = event
    ? event.matches
    : Boolean(window.matchMedia('(min-width: 640px)').matches)
}

onMounted(() => {
  skuViewportQuery = window.matchMedia('(min-width: 640px)')
  syncSkuViewport()
  skuViewportQuery.addEventListener('change', syncSkuViewport)
  syncDesktopBarVisibility()
  window.addEventListener('scroll', syncDesktopBarVisibility, { passive: true })
})

const hasSkuOverflow = computed(() => hasSkuOverflowForViewport(activeSkus.value.length, isSkuDesktopViewport.value))

const productPromotionRules = computed(() => getPromotionRules(product.value))

const hasAnyPromotionRules = computed(() => productPromotionRules.value.length > 0)

const applicablePromotionRules = computed(() => {
  const rules = productPromotionRules.value
  const skuId = normalizeSkuId(selectedSkuId.value)
  return rules.filter((rule: any) => {
    const scoped = Array.isArray(rule?.scope_sku_ids)
      ? rule.scope_sku_ids.map((id: any) => normalizeSkuId(id)).filter((id: number) => id > 0)
      : []
    return scoped.length === 0 || (skuId > 0 && scoped.includes(skuId))
  })
})

const applicablePromotionRuleTexts = computed(() => applicablePromotionRules.value.map((rule: any) => formatPromotionRule(rule)))

const activePromotionLabel = computed(() => {
  const sku = selectedSku.value
  const hasPromo = sku ? hasSkuPromotionPrice(sku) : Boolean(product.value && hasPromotionPrice(product.value))
  if (!hasPromo) return ''
  const rule = pickPromotionRuleForSku(product.value, sku, applicablePromotionRules.value)
  return resolvePromotionLabel(rule, t)
})

const promotionSummary = computed(() => {
  const rules = applicablePromotionRules.value
  if (!rules.length) return ''
  const sku = selectedSku.value
  const skuHasPromo = Boolean(sku && hasSkuPromotionPrice(sku))
  const productHasPromo = Boolean(!sku && product.value && hasPromotionPrice(product.value))
  const promoPrice = skuHasPromo
    ? (selectedSkuPromotionFinalPrice.value ?? selectedSkuPromotionPrice.value)
    : (productHasPromo ? getPromotionPriceAmount(product.value) : null)
  const saveAmount = skuHasPromo
    ? getSkuPromotionSaveAmount(sku)
    : (productHasPromo ? getPromotionSaveAmount(product.value) : null)
  if (promoPrice !== null && saveAmount !== null && Number(saveAmount) > 0) {
    const promoLabel = activePromotionLabel.value || t('products.promotionTag')
    return `${promoLabel} ${formatPrice(promoPrice, siteCurrency.value)} · ${t('products.saveAmount')} ${formatPrice(saveAmount, siteCurrency.value)}`
  }
  const firstText = applicablePromotionRuleTexts.value[0] || formatPromotionRule(rules[0])
  if (rules.length > 1) {
    return `${firstText} · ${t('products.promotionMoreRules', { n: rules.length - 1 })}`
  }
  return firstText
})

const comboDimensions = computed(() => resolveComboDimensionsForSkus(product.value?.spec_dimensions, activeSkus.value))
const isComboProduct = computed(() => comboDimensions.value.length > 0)

const visibleSkus = computed(() => selectVisibleSkuRows<any>(activeSkus.value, selectedSkuId.value, {
  isDesktop: isSkuDesktopViewport.value,
  expanded: skuExpanded.value,
}))

const skuGridClass = computed(() => getSkuGridClass(activeSkus.value.length))

const skuCountLabel = computed(() => {
  if (activeSkus.value.length === 1) return t('productDetail.skuSingle')
  if (hasSkuOverflow.value && !skuExpanded.value) {
    return t('productDetail.skuVisibleCount', {
      total: activeSkus.value.length,
      visible: visibleSkus.value.length,
    })
  }
  return t('productDetail.skuCount', { n: activeSkus.value.length })
})

const toggleSkuExpanded = () => {
  if (!hasSkuOverflow.value) return
  skuExpanded.value = !skuExpanded.value
}

watch(
  () => product.value?.id,
  () => {
    skuExpanded.value = false
  }
)

watch(
  [() => activeSkus.value.length, isSkuDesktopViewport],
  () => {
    if (!hasSkuOverflow.value) {
      skuExpanded.value = false
    }
  }
)

const TONE = {
  member: 'text-warning',
  wholesale: 'text-success',
  promotion: 'text-danger',
}

// 库存芯片配色：有货绿色、库存紧张琥珀、售罄中性灰，售罄不再用红色做主视觉
const stockChipClass = computed(() => {
  const status = product.value?.stock_status
  if (status === 'low_stock') return 'border-warning/35 bg-warning-soft text-warning'
  if (status === 'out_of_stock') return 'border-border bg-secondary text-muted-foreground'
  return 'border-success/30 bg-success-soft text-success'
})

const stockDotClass = computed(() => {
  const status = product.value?.stock_status
  if (status === 'low_stock') return 'bg-warning'
  if (status === 'out_of_stock') return 'bg-muted-foreground/50'
  return 'bg-success'
})

const price = computed(() => {
  const sku = selectedSku.value
  const item = product.value
  const resolved = resolveDetailPrice({
    skuPrice: sku?.price_amount,
    wholesale: sku && hasSelectedSkuWholesalePrice.value
      ? { final: selectedSkuWholesaleFinalPrice.value, isMember: selectedSkuWholesaleFinalIsMember.value }
      : undefined,
    skuPromotion: sku && hasSkuPromotionPrice(sku)
      ? {
          price: selectedSkuPromotionPrice.value,
          save: getSkuPromotionSaveAmount(sku),
          memberFinal: selectedSkuPromotionFinalIsMember.value ? selectedSkuPromotionFinalPrice.value : undefined,
        }
      : undefined,
    memberPrice: hasMemberPrice.value ? selectedSkuMemberPrice.value : undefined,
    productPrice: item?.price_amount,
    productPromotion: hasPromotionPrice(item)
      ? { price: getPromotionPriceAmount(item), save: getPromotionSaveAmount(item) }
      : undefined,
  })
  const saved = `${t('products.saveAmount')} ${formatPrice(resolved.saved, siteCurrency.value)}`
  const promotionLabel = activePromotionLabel.value || t('products.promotionTag')
  const kindLabel = resolved.kind
    ? {
        member: t('products.memberPriceTag'),
        wholesale: t('products.wholesaleTag'),
        promotion: promotionLabel,
      }[resolved.kind]
    : ''
  return {
    final: resolved.final,
    original: resolved.original,
    tone: resolved.kind ? TONE[resolved.kind] : '',
    label: kindLabel,
    note: resolved.kind ? saved : '',
  }
})

/** 实时预计小计（基于真实单价 × 当前数量，不编造任何额外费用） */
const comboSummaryPriceText = computed(() => {
  if (!selectedSku.value) return ''
  const finalPrice = price.value?.final ?? selectedSku.value.price_amount
  return finalPrice !== undefined && finalPrice !== null ? formatPrice(finalPrice, siteCurrency.value) : ''
})

const subtotalAmount = computed(() => {
  const unit = Number(price.value.final)
  const qty = Number(quantity.value) || 1
  if (!Number.isFinite(unit)) return price.value.final
  return (unit * qty).toFixed(2)
})

const subtotalParts = computed(() => formatCurrencyParts(subtotalAmount.value, siteCurrency.value, locale.value, featureFlags.enabled('currency_format')))

const originalSubtotalDisplay = computed(() => {
  if (!price.value.original) return ''
  const orig = Number(price.value.original)
  const qty = Number(quantity.value) || 1
  if (!Number.isFinite(orig)) return formatPrice(price.value.original, siteCurrency.value)
  return formatPrice((orig * qty).toFixed(2), siteCurrency.value)
})

onUnmounted(() => {
  if (observer) {
    observer.disconnect()
    observer = null
  }
  window.removeEventListener('scroll', syncDesktopBarVisibility)
  if (skuViewportQuery) {
    skuViewportQuery.removeEventListener('change', syncSkuViewport)
    skuViewportQuery = null
  }
})
</script>
