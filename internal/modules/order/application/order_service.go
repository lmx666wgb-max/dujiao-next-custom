package application

import (
	"errors"
	"strings"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	couponcontract "github.com/dujiao-next/internal/modules/coupon/contract"
	coupondomain "github.com/dujiao-next/internal/modules/coupon/domain"
	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	memberlevelapp "github.com/dujiao-next/internal/modules/memberlevel/application"
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	orderriskcontract "github.com/dujiao-next/internal/modules/orderrisk/contract"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	walletapp "github.com/dujiao-next/internal/modules/wallet/application"
	walletcontract "github.com/dujiao-next/internal/modules/wallet/contract"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/jsonslice"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/dujiao-next/internal/shared/serial"

	"github.com/shopspring/decimal"
)

// OrderService 订单服务
type OrderService struct {
	orderStore              ordercontract.Store
	userRepo                usercontract.Store
	productRepo             productcontract.Repository
	productSKURepo          productcontract.SKURepository
	couponRepo              couponcontract.Repository
	couponUsageRepo         couponcontract.UsageRepository
	promotionRepo           promotioncontract.Repository
	queueClient             ordercontract.Queue
	settingService          *settingsapp.Service
	defaultEmailConfig      config.EmailConfig
	walletService           *walletapp.Service
	affiliateSvc            AffiliateOrderLifecycle
	memberLevelService      OrderMemberLevelService
	resellerPricingResolver *ResellerPricingResolver
	resellerAccounting      resellerAccountingTransactions
	riskControlSvc          orderriskcontract.Controller
	productMappingService   upstreamStockEnsurer
	cardSecretStock         autoStockCounter
	expireMinutes           int
}

type OrderMemberLevelService interface {
	ResolveMemberPrice(levelID, productID, skuID uint, basePrice decimal.Decimal) (decimal.Decimal, decimal.Decimal)
	LoadUserPriceBook(userID uint) (memberlevelapp.UserPriceBook, error)
	OnOrderPaid(userID uint, amount decimal.Decimal) error
}

// AffiliateOrderLifecycle 是订单域调用推广返利用例的最小端口。
type AffiliateOrderLifecycle interface {
	ResolveOrderAffiliateSnapshot(userID uint, rawCode, rawVisitorKey string) (*uint, string, error)
	ResolveBoundAffiliate(userID uint) (*uint, string, error)
	HandleOrderPaid(orderID uint) error
	HandleOrderCanceled(orderID uint, reason string) error
}

// resellerAccountingTransactions 是订单事务内调用分销账务用例的最小端口。
type resellerAccountingTransactions interface {
	PostOrderProfitForOrder(store resellercontract.AccountingLedgerStore, order *orderdomain.Order) error
	HandleRefundDeduct(
		store resellercontract.AccountingLedgerStore,
		order *orderdomain.Order,
		refundRecord *orderdomain.OrderRefundRecord,
		refundedBefore decimal.Decimal,
	) error
}

// upstreamStockEnsurer 是下单校验依赖的最小 Catalog Mapping 用例端口。
type upstreamStockEnsurer interface {
	EnsureUpstreamStockForOrder(localSKUID uint, quantity int) error
}

// autoStockCounter 是自动发货卡密可用量查询端口。预览和下单前只读校验，
// 真正的扣减仍由创建订单事务内的 Reserve 完成。
type autoStockCounter interface {
	CountAvailable(productID, skuID uint) (int64, error)
}

// OrderServiceOptions 订单服务构造参数
type OrderServiceOptions struct {
	OrderStore              ordercontract.Store
	UserStore               usercontract.Store
	ProductStore            productcontract.Repository
	ProductSKUStore         productcontract.SKURepository
	CouponStore             couponcontract.Repository
	CouponUsageStore        couponcontract.UsageRepository
	PromotionRepo           promotioncontract.Repository
	Queue                   ordercontract.Queue
	SettingService          *settingsapp.Service
	DefaultEmailConfig      config.EmailConfig
	WalletService           *walletapp.Service
	AffiliateService        AffiliateOrderLifecycle
	MemberLevelService      OrderMemberLevelService
	ResellerPricingResolver *ResellerPricingResolver
	ResellerAccounting      resellerAccountingTransactions
	RiskControlService      orderriskcontract.Controller
	ProductMappingService   upstreamStockEnsurer
	CardSecretStock         autoStockCounter
	ExpireMinutes           int
}

// SetProductMappingService 注入商品映射服务（用于下单前上游库存兜底校验）。
// 由 provider 在 ProductMappingService 构造之后调用，避免构造顺序耦合。
func (s *OrderService) SetProductMappingService(svc upstreamStockEnsurer) {
	if s == nil {
		return
	}
	s.productMappingService = svc
}

// NewOrderService 创建订单服务
func NewOrderService(opts OrderServiceOptions) *OrderService {
	return &OrderService{
		orderStore:              opts.OrderStore,
		userRepo:                opts.UserStore,
		productRepo:             opts.ProductStore,
		productSKURepo:          opts.ProductSKUStore,
		couponRepo:              opts.CouponStore,
		couponUsageRepo:         opts.CouponUsageStore,
		promotionRepo:           opts.PromotionRepo,
		queueClient:             opts.Queue,
		settingService:          opts.SettingService,
		defaultEmailConfig:      opts.DefaultEmailConfig,
		walletService:           opts.WalletService,
		affiliateSvc:            opts.AffiliateService,
		memberLevelService:      opts.MemberLevelService,
		resellerPricingResolver: opts.ResellerPricingResolver,
		resellerAccounting:      opts.ResellerAccounting,
		riskControlSvc:          opts.RiskControlService,
		productMappingService:   opts.ProductMappingService,
		cardSecretStock:         opts.CardSecretStock,
		expireMinutes:           opts.ExpireMinutes,
	}
}

// CreateOrderInput 创建订单输入
type CreateOrderInput struct {
	UserID              uint
	Tenant              resellercontract.TenantContext
	Items               []CreateOrderItem
	CouponCode          string
	PriceMode           string
	AffiliateCode       string
	AffiliateVisitorKey string
	ClientIP            string
	ManualFormData      map[string]jsonmap.JSON
	SkipRiskControl     bool // 完全跳过风控（下游订单）
	SkipIPRiskControl   bool // 跳过 IP 维度风控（渠道/Bot 订单）
}

const (
	PriceModeStandard = "standard"
	PriceModeOriginal = "original"
)

func normalizePriceMode(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), PriceModeOriginal) {
		return PriceModeOriginal
	}
	return PriceModeStandard
}

// CreateGuestOrderInput 游客创建订单输入
type CreateGuestOrderInput struct {
	Email               string
	OrderPassword       string
	Locale              string
	Tenant              resellercontract.TenantContext
	Items               []CreateOrderItem
	CouponCode          string
	PriceMode           string
	AffiliateCode       string
	AffiliateVisitorKey string
	ClientIP            string
	ManualFormData      map[string]jsonmap.JSON
}

// CreateOrderItem 创建订单项输入
type CreateOrderItem struct {
	ProductID       uint
	SKUID           uint
	Quantity        int
	FulfillmentType string
}

// childOrderPlan 子订单计划数据
type childOrderPlan struct {
	Product            *productdomain.Product
	SKU                *productdomain.ProductSKU
	Item               orderdomain.OrderItem
	TotalAmount        decimal.Decimal
	MemberDiscount     decimal.Decimal
	PromotionDiscount  decimal.Decimal
	WholesaleDiscount  decimal.Decimal
	CouponDiscount     decimal.Decimal
	Currency           string
	CouponStackBlocked bool
}

var allowedTransitions = map[string]map[string]bool{
	constants.OrderStatusPendingPayment: {
		constants.OrderStatusPaid:     true,
		constants.OrderStatusCanceled: true,
	},
	constants.OrderStatusPaid: {
		constants.OrderStatusFulfilling:         true,
		constants.OrderStatusPartiallyDelivered: true,
		constants.OrderStatusDelivered:          true,
		constants.OrderStatusPartiallyRefunded:  true,
		constants.OrderStatusRefunded:           true,
	},
	constants.OrderStatusFulfilling: {
		constants.OrderStatusPartiallyDelivered: true,
		constants.OrderStatusDelivered:          true,
		constants.OrderStatusPartiallyRefunded:  true,
		constants.OrderStatusRefunded:           true,
	},
	constants.OrderStatusPartiallyDelivered: {
		constants.OrderStatusDelivered:         true,
		constants.OrderStatusCompleted:         true,
		constants.OrderStatusPartiallyRefunded: true,
		constants.OrderStatusRefunded:          true,
	},
	constants.OrderStatusDelivered: {
		constants.OrderStatusCompleted:         true,
		constants.OrderStatusPartiallyRefunded: true,
		constants.OrderStatusRefunded:          true,
	},
	constants.OrderStatusCompleted: {
		constants.OrderStatusPartiallyRefunded: true,
		constants.OrderStatusRefunded:          true,
	},
	constants.OrderStatusPartiallyRefunded: {
		constants.OrderStatusRefunded: true,
	},
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(input CreateOrderInput) (*orderdomain.Order, error) {
	if input.UserID == 0 {
		return nil, ErrInvalidOrderItem
	}
	return s.createOrder(orderCreateParams{
		UserID:              input.UserID,
		Tenant:              input.Tenant,
		Items:               input.Items,
		CouponCode:          input.CouponCode,
		PriceMode:           input.PriceMode,
		AffiliateCode:       input.AffiliateCode,
		AffiliateVisitorKey: input.AffiliateVisitorKey,
		ClientIP:            input.ClientIP,
		ManualFormData:      input.ManualFormData,
		SkipRiskControl:     input.SkipRiskControl,
		SkipIPRiskControl:   input.SkipIPRiskControl,
	})
}

// CreateGuestOrder 游客创建订单
func (s *OrderService) CreateGuestOrder(input CreateGuestOrderInput) (*orderdomain.Order, error) {
	email, err := s.normalizeGuestEmail(input.Email)
	if err != nil {
		return nil, err
	}
	password := strings.TrimSpace(input.OrderPassword)
	passwordRequired := s.guestPasswordRequired()
	if passwordRequired {
		if err := validateGuestPassword(password); err != nil {
			return nil, err
		}
	} else {
		password = ""
	}
	locale := strings.TrimSpace(input.Locale)
	return s.createOrder(orderCreateParams{
		UserID:                0,
		GuestEmail:            email,
		GuestPassword:         password,
		GuestPasswordRequired: passwordRequired,
		GuestLocale:           locale,
		Tenant:                input.Tenant,
		Items:                 input.Items,
		CouponCode:            input.CouponCode,
		PriceMode:             input.PriceMode,
		AffiliateCode:         input.AffiliateCode,
		AffiliateVisitorKey:   input.AffiliateVisitorKey,
		ClientIP:              input.ClientIP,
		IsGuest:               true,
		ManualFormData:        input.ManualFormData,
	})
}

type orderCreateParams struct {
	UserID                   uint
	GuestEmail               string
	GuestPassword            string
	GuestPasswordRequired    bool
	GuestLocale              string
	Tenant                   resellercontract.TenantContext
	Items                    []CreateOrderItem
	CouponCode               string
	PriceMode                string
	AffiliateCode            string
	AffiliateVisitorKey      string
	ClientIP                 string
	RiskIP                   string
	RiskPaymentExpireMinutes int
	RiskCheckResult          orderriskcontract.CheckResult
	IsGuest                  bool
	ManualFormData           map[string]jsonmap.JSON
	SkipManualFormCheck      bool
	SkipRiskControl          bool
	SkipIPRiskControl        bool
}

// ActivityLimit 当前活动对用户的限购/名额状态。
type ActivityLimit struct {
	PromotionID uint   `json:"promotion_id"`
	Name        string `json:"name"`
	Period      string `json:"period"`
	Limit       int    `json:"limit"`
	Used        int    `json:"used"`
	Remaining   int    `json:"remaining"`
}

// OrderPreview 订单金额预览
type OrderPreview struct {
	Currency                 string             `json:"currency"`
	PricingMode              string             `json:"pricing_mode"`
	RequiresLoginForDiscount bool               `json:"requires_login_for_discount"`
	OriginalAmount           money.Amount       `json:"original_amount"`
	MemberDiscountAmount     money.Amount       `json:"member_discount_amount"`
	DiscountAmount           money.Amount       `json:"discount_amount"`
	PromotionDiscountAmount  money.Amount       `json:"promotion_discount_amount"`
	WholesaleDiscountAmount  money.Amount       `json:"wholesale_discount_amount"`
	TotalAmount              money.Amount       `json:"total_amount"`
	CouponStackBlocked       bool               `json:"coupon_stack_blocked,omitempty"`
	ActivityLimits           []ActivityLimit    `json:"activity_limits,omitempty"`
	Items                    []OrderPreviewItem `json:"items"`
}

// OrderPreviewItem 订单项金额预览
type OrderPreviewItem struct {
	ProductID                  uint              `json:"product_id"`
	SKUID                      uint              `json:"sku_id"`
	TitleJSON                  jsonmap.JSON      `json:"title"`
	SKUSnapshotJSON            jsonmap.JSON      `json:"sku_snapshot"`
	Tags                       jsonslice.Strings `json:"tags"`
	OriginalUnitPrice          money.Amount      `json:"original_unit_price"`
	UnitPrice                  money.Amount      `json:"unit_price"`
	Quantity                   int               `json:"quantity"`
	OriginalTotalPrice         money.Amount      `json:"original_total_price"`
	TotalPrice                 money.Amount      `json:"total_price"`
	MemberDiscount             money.Amount      `json:"member_discount_amount"`
	CouponDiscount             money.Amount      `json:"coupon_discount_amount"`
	PromotionDiscount          money.Amount      `json:"promotion_discount_amount"`
	WholesaleDiscount          money.Amount      `json:"wholesale_discount_amount"`
	PromotionID                *uint             `json:"promotion_id,omitempty"`
	PromotionName              string            `json:"promotion_name,omitempty"`
	PromotionType              string            `json:"promotion_type,omitempty"`
	PromotionPerOrderLimit     int               `json:"promotion_per_order_limit,omitempty"`
	PromotionDailyLimit        int               `json:"promotion_daily_limit,omitempty"`
	PromotionPerUserTotalLimit int               `json:"promotion_per_user_total_limit,omitempty"`
	PromotionTotalQuota        int               `json:"promotion_total_quota,omitempty"`
	FulfillmentType            string            `json:"fulfillment_type"`
}

type orderBuildResult struct {
	Plans                    []childOrderPlan
	OrderItems               []orderdomain.OrderItem
	OriginalAmount           decimal.Decimal
	MemberDiscountAmount     decimal.Decimal
	PromotionDiscountAmount  decimal.Decimal
	WholesaleDiscountAmount  decimal.Decimal
	DiscountAmount           decimal.Decimal
	TotalAmount              decimal.Decimal
	Currency                 string
	OrderPromotionID         *uint
	MemberLevelID            *uint
	AppliedCoupon            *coupondomain.Coupon
	PricingMode              string
	RequiresLoginForDiscount bool
	CouponStackBlocked       bool
	ActivityLimits           []ActivityLimit
}

// PreviewOrder 用户订单金额预览
func (s *OrderService) PreviewOrder(input CreateOrderInput) (*OrderPreview, error) {
	if input.UserID == 0 {
		return nil, ErrInvalidOrderItem
	}
	params := orderCreateParams{
		UserID:              input.UserID,
		Tenant:              input.Tenant,
		Items:               input.Items,
		CouponCode:          input.CouponCode,
		PriceMode:           input.PriceMode,
		AffiliateCode:       input.AffiliateCode,
		AffiliateVisitorKey: input.AffiliateVisitorKey,
		ClientIP:            input.ClientIP,
		ManualFormData:      input.ManualFormData,
		SkipManualFormCheck: true,
	}
	if err := s.checkOrderRisk(&params, false); err != nil {
		return nil, err
	}
	return s.previewOrder(params)
}

// PreviewGuestOrder 游客订单金额预览
func (s *OrderService) PreviewGuestOrder(input CreateGuestOrderInput) (*OrderPreview, error) {
	email, err := s.normalizeGuestEmail(input.Email)
	if err != nil {
		return nil, err
	}
	password := strings.TrimSpace(input.OrderPassword)
	passwordRequired := s.guestPasswordRequired()
	if passwordRequired {
		if err := validateGuestPassword(password); err != nil {
			return nil, err
		}
	} else {
		password = ""
	}
	params := orderCreateParams{
		GuestEmail:            email,
		GuestPassword:         password,
		GuestPasswordRequired: passwordRequired,
		GuestLocale:           input.Locale,
		Tenant:                input.Tenant,
		Items:                 input.Items,
		CouponCode:            input.CouponCode,
		PriceMode:             input.PriceMode,
		AffiliateCode:         input.AffiliateCode,
		AffiliateVisitorKey:   input.AffiliateVisitorKey,
		ClientIP:              input.ClientIP,
		IsGuest:               true,
		ManualFormData:        input.ManualFormData,
		SkipManualFormCheck:   true,
	}
	if err := s.checkOrderRisk(&params, false); err != nil {
		return nil, err
	}
	return s.previewOrder(params)
}

func (s *OrderService) previewOrder(input orderCreateParams) (*OrderPreview, error) {
	result, err := s.buildOrderResult(input)
	if err != nil {
		return nil, err
	}
	if s.resellerPricingResolver != nil {
		if _, err := s.resellerPricingResolver.ApplyToOrderBuildResult(input.Tenant, input.UserID, result); err != nil {
			return nil, err
		}
	} else if isResellerOrderContext(input.Tenant) {
		return nil, ErrResellerProductNotListed
	}
	items := make([]OrderPreviewItem, 0, len(result.Plans))
	for _, plan := range result.Plans {
		item := plan.Item
		var (
			promotionType       string
			promotionPerOrder   int
			promotionDaily      int
			promotionPerUser    int
			promotionTotalQuota int
		)
		if item.PromotionID != nil && *item.PromotionID != 0 && s.promotionRepo != nil {
			if promotion, err := s.promotionRepo.GetByID(*item.PromotionID); err == nil && promotion != nil {
				promotionType = strings.TrimSpace(promotion.Type)
				promotionPerOrder = promotion.PerOrderLimit
				promotionDaily = promotion.DailyLimit
				promotionPerUser = promotion.PerUserTotalLimit
				promotionTotalQuota = promotion.TotalQuota
			}
		}
		items = append(items, OrderPreviewItem{
			ProductID:                  item.ProductID,
			SKUID:                      item.SKUID,
			TitleJSON:                  item.TitleJSON,
			SKUSnapshotJSON:            item.SKUSnapshotJSON,
			Tags:                       item.Tags,
			OriginalUnitPrice:          item.OriginalUnitPrice,
			UnitPrice:                  item.UnitPrice,
			Quantity:                   item.Quantity,
			OriginalTotalPrice:         item.OriginalTotalPrice,
			TotalPrice:                 item.TotalPrice,
			MemberDiscount:             item.MemberDiscount,
			CouponDiscount:             item.CouponDiscount,
			PromotionDiscount:          item.PromotionDiscount,
			WholesaleDiscount:          item.WholesaleDiscount,
			PromotionID:                item.PromotionID,
			PromotionName:              item.PromotionNameSnapshot,
			PromotionType:              promotionType,
			PromotionPerOrderLimit:     promotionPerOrder,
			PromotionDailyLimit:        promotionDaily,
			PromotionPerUserTotalLimit: promotionPerUser,
			PromotionTotalQuota:        promotionTotalQuota,
			FulfillmentType:            item.FulfillmentType,
		})
	}
	return &OrderPreview{
		Currency:                 result.Currency,
		PricingMode:              result.PricingMode,
		RequiresLoginForDiscount: result.RequiresLoginForDiscount,
		OriginalAmount:           money.FromDecimal(result.OriginalAmount),
		MemberDiscountAmount:     money.FromDecimal(result.MemberDiscountAmount),
		DiscountAmount:           money.FromDecimal(result.DiscountAmount),
		PromotionDiscountAmount:  money.FromDecimal(result.PromotionDiscountAmount),
		WholesaleDiscountAmount:  money.FromDecimal(result.WholesaleDiscountAmount),
		TotalAmount:              money.FromDecimal(result.TotalAmount),
		CouponStackBlocked:       result.CouponStackBlocked,
		ActivityLimits:           result.ActivityLimits,
		Items:                    items,
	}, nil
}

// GetOrderByID 按主键读取订单（含子单），用于支付成功后刷新响应快照。
func (s *OrderService) GetOrderByID(orderID uint) (*orderdomain.Order, error) {
	if s == nil || s.orderStore == nil {
		return nil, ErrOrderNotFound
	}
	return s.orderStore.GetByID(orderID)
}

func (s *OrderService) createOrder(input orderCreateParams) (*orderdomain.Order, error) {
	if s.queueClient == nil || !s.queueClient.Enabled() {
		return nil, ErrQueueUnavailable
	}

	if err := s.checkOrderRisk(&input, true); err != nil {
		return nil, err
	}

	result, err := s.buildOrderResult(input)
	if err != nil {
		return nil, err
	}
	if input.IsGuest && result.RequiresLoginForDiscount {
		return nil, ErrLoginRequiredForDiscount
	}
	var pricingCtx *resellercontract.OrderPricingContext
	if s.resellerPricingResolver != nil {
		pricingCtx, err = s.resellerPricingResolver.ApplyToOrderBuildResult(input.Tenant, input.UserID, result)
		if err != nil {
			return nil, err
		}
	} else if isResellerOrderContext(input.Tenant) {
		return nil, ErrResellerProductNotListed
	}

	// 仅允许钱包余额支付时，在创建订单（锁库存）前预校验余额是否充足
	if s.settingService != nil && s.settingService.GetWalletOnlyPayment() {
		if input.UserID == 0 {
			// 游客无钱包，wallet-only 模式下不允许下单
			return nil, walletcontract.ErrOnlyPaymentRequired
		}
		if s.walletService == nil {
			return nil, walletcontract.ErrOnlyPaymentRequired
		}
		account, accErr := s.walletService.GetAccount(input.UserID)
		if accErr != nil {
			return nil, walletcontract.ErrOnlyPaymentRequired
		}
		if account.Balance.Decimal.LessThan(result.TotalAmount) {
			return nil, walletcontract.ErrInsufficientBalance
		}
	}

	affiliateCode := affiliatedomain.NormalizeCode(input.AffiliateCode)
	affiliateVisitorKey := strings.TrimSpace(input.AffiliateVisitorKey)
	var affiliateProfileID *uint
	if pricingCtx != nil {
		affiliateCode = ""
		affiliateVisitorKey = ""
	} else if s.affiliateSvc != nil {
		if input.IsGuest {
			// 推广链接带来的访客不能游客下单：先按点击/推广码检测归因，
			// 有归因就要求登录或注册，佣金只认注册时建立的长期绑定。
			resolvedID, resolvedCode, resolveErr := s.affiliateSvc.ResolveOrderAffiliateSnapshot(0, affiliateCode, affiliateVisitorKey)
			if resolveErr != nil {
				return nil, resolveErr
			}
			if resolvedID != nil {
				return nil, ErrAffiliateLoginRequired
			}
			affiliateCode = resolvedCode
		} else {
			resolvedID, resolvedCode, resolveErr := s.affiliateSvc.ResolveBoundAffiliate(input.UserID)
			if resolveErr != nil {
				return nil, resolveErr
			}
			affiliateProfileID = resolvedID
			affiliateCode = resolvedCode
		}
	}

	if len(input.Items) == 0 {
		return nil, ErrInvalidOrderItem
	}
	if s.productSKURepo == nil {
		return nil, ErrProductSKUInvalid
	}
	if input.IsGuest && input.GuestEmail == "" {
		return nil, ErrGuestEmailRequired
	}
	if input.IsGuest {
		if input.GuestPasswordRequired {
			if err := validateGuestPassword(input.GuestPassword); err != nil {
				return nil, err
			}
		}
	}

	expireMinutes := s.resolveExpireMinutes()
	if input.RiskPaymentExpireMinutes > 0 {
		expireMinutes = input.RiskPaymentExpireMinutes
	}
	now := time.Now()
	expiresAt := now.Add(time.Duration(expireMinutes) * time.Minute)
	order := &orderdomain.Order{
		OrderNo:                 generateOrderNo(),
		UserID:                  input.UserID,
		GuestEmail:              input.GuestEmail,
		GuestPassword:           input.GuestPassword,
		GuestLocale:             input.GuestLocale,
		Status:                  constants.OrderStatusPendingPayment,
		Currency:                result.Currency,
		PricingMode:             result.PricingMode,
		OriginalAmount:          money.FromDecimal(result.OriginalAmount),
		MemberDiscountAmount:    money.FromDecimal(result.MemberDiscountAmount),
		DiscountAmount:          money.FromDecimal(result.DiscountAmount),
		PromotionDiscountAmount: money.FromDecimal(result.PromotionDiscountAmount),
		WholesaleDiscountAmount: money.FromDecimal(result.WholesaleDiscountAmount),
		TotalAmount:             money.FromDecimal(result.TotalAmount),
		WalletPaidAmount:        money.FromDecimal(decimal.Zero),
		OnlinePaidAmount:        money.FromDecimal(result.TotalAmount),
		RefundedAmount:          money.FromDecimal(decimal.Zero),
		MemberLevelID:           result.MemberLevelID,
		CouponID:                nil,
		PromotionID:             result.OrderPromotionID,
		AffiliateProfileID:      affiliateProfileID,
		AffiliateCode:           affiliateCode,
		ExpiresAt:               &expiresAt,
		ClientIP:                strings.TrimSpace(input.ClientIP),
		RiskIP:                  input.RiskIP,
		CreatedAt:               now,
		UpdatedAt:               now,
	}
	if pricingCtx != nil {
		resellerID := pricingCtx.ResellerID
		order.ResellerID = &resellerID
		order.ResellerDomain = pricingCtx.Domain
		order.ResellerProfitAmount = money.FromDecimal(pricingCtx.EffectiveProfit)
	}

	if result.AppliedCoupon != nil {
		order.CouponID = &result.AppliedCoupon.ID
	}

	err = s.orderStore.WithinTransaction(func(tx ordercontract.Transaction) error {
		orderStore := tx.Orders()
		productSKURepo := tx.ProductSKUs()
		if s.riskControlSvc != nil && !input.SkipRiskControl {
			if err := s.riskControlSvc.CheckPendingOrderAllowed(buildRiskCheckInput(input, false), input.RiskCheckResult, orderStore); err != nil {
				return err
			}
		}
		if err := orderStore.Create(order, nil); err != nil {
			return err
		}

		for idx := range result.Plans {
			plan := result.Plans[idx]
			childProfit := decimal.Zero
			if pricingCtx != nil && idx < len(pricingCtx.Items) && pricingCtx.ProfitEligible {
				childProfit = pricingCtx.Items[idx].ProfitAmount
			}
			childOrder := &orderdomain.Order{
				OrderNo:                 buildChildOrderNo(order.OrderNo, idx+1),
				ParentID:                &order.ID,
				UserID:                  order.UserID,
				GuestEmail:              order.GuestEmail,
				GuestPassword:           input.GuestPassword,
				GuestLocale:             order.GuestLocale,
				Status:                  constants.OrderStatusPendingPayment,
				Currency:                plan.Currency,
				OriginalAmount:          money.FromDecimal(plan.TotalAmount),
				MemberDiscountAmount:    money.FromDecimal(plan.MemberDiscount),
				DiscountAmount:          money.FromDecimal(plan.CouponDiscount),
				PromotionDiscountAmount: money.FromDecimal(plan.PromotionDiscount),
				WholesaleDiscountAmount: money.FromDecimal(plan.WholesaleDiscount),
				TotalAmount:             money.FromDecimal(normalizeOrderAmount(plan.TotalAmount.Sub(plan.CouponDiscount))),
				WalletPaidAmount:        money.FromDecimal(decimal.Zero),
				OnlinePaidAmount:        money.FromDecimal(normalizeOrderAmount(plan.TotalAmount.Sub(plan.CouponDiscount))),
				RefundedAmount:          money.FromDecimal(decimal.Zero),
				CouponID:                nil,
				PromotionID:             plan.Item.PromotionID,
				AffiliateProfileID:      affiliateProfileID,
				AffiliateCode:           affiliateCode,
				ExpiresAt:               &expiresAt,
				ClientIP:                order.ClientIP,
				RiskIP:                  order.RiskIP,
				CreatedAt:               now,
				UpdatedAt:               now,
			}
			if pricingCtx != nil {
				resellerID := pricingCtx.ResellerID
				childOrder.ResellerID = &resellerID
				childOrder.ResellerDomain = pricingCtx.Domain
				childOrder.ResellerProfitAmount = money.FromDecimal(childProfit)
			}
			if result.AppliedCoupon != nil && plan.CouponDiscount.GreaterThan(decimal.Zero) {
				childOrder.CouponID = &result.AppliedCoupon.ID
			}
			items := []orderdomain.OrderItem{plan.Item}
			if err := orderStore.Create(childOrder, items); err != nil {
				return err
			}
			if len(items) > 0 {
				result.Plans[idx].Item = items[0]
				plan.Item = items[0]
				if pricingCtx != nil {
					pricingCtx.BindCreatedOrderItem(idx, childOrder.ID, items[0].ID)
				}
			}

			if err := reservePromotionQuota(tx, order.ID, input.UserID, plan.Item, now); err != nil {
				return err
			}
			if strings.TrimSpace(plan.Item.FulfillmentType) == constants.FulfillmentTypeAuto {
				secretRepo := tx.CardSecrets()
				rows, err := secretRepo.ListAvailableByProductForUpdate(plan.Item.ProductID, plan.Item.SKUID, plan.Item.Quantity)
				if err != nil {
					return err
				}
				if len(rows) < plan.Item.Quantity {
					return ErrCardSecretInsufficient
				}
				ids := make([]uint, 0, len(rows))
				for _, row := range rows {
					ids = append(ids, row.ID)
				}
				affected, err := secretRepo.Reserve(ids, childOrder.ID, now)
				if err != nil {
					return err
				}
				if int(affected) != len(ids) {
					return ErrCardSecretInsufficient
				}
			}
			if strings.TrimSpace(plan.Item.FulfillmentType) == constants.FulfillmentTypeManual &&
				plan.SKU != nil &&
				productdomain.ShouldEnforceManualSKUStock(plan.Product, plan.SKU) {
				affected, err := productSKURepo.ReserveManualStock(plan.Item.SKUID, plan.Item.Quantity)
				if err != nil {
					return err
				}
				if affected == 0 {
					return ErrManualStockInsufficient
				}
			}
		}

		if result.AppliedCoupon != nil {
			couponRepo := tx.Coupons()
			usageRepo := tx.CouponUsages()
			lockedCoupon, err := couponRepo.GetByIDForUpdate(result.AppliedCoupon.ID)
			if err != nil {
				return err
			}
			if lockedCoupon == nil {
				return couponcontract.ErrNotFound
			}
			if lockedCoupon.UsageLimit > 0 && lockedCoupon.UsedCount >= lockedCoupon.UsageLimit {
				return couponcontract.ErrUsageLimit
			}
			if lockedCoupon.PerUserLimit > 0 && input.UserID != 0 {
				count, err := usageRepo.CountByUser(lockedCoupon.ID, input.UserID)
				if err != nil {
					return err
				}
				if int(count) >= lockedCoupon.PerUserLimit {
					return couponcontract.ErrPerUserLimit
				}
			}
			usage := &coupondomain.CouponUsage{
				CouponID:       result.AppliedCoupon.ID,
				UserID:         input.UserID,
				OrderID:        order.ID,
				DiscountAmount: money.FromDecimal(result.DiscountAmount),
				CreatedAt:      now,
			}
			if err := usageRepo.Create(usage); err != nil {
				return err
			}
			if err := couponRepo.IncrementUsedCount(result.AppliedCoupon.ID, 1); err != nil {
				return err
			}
		}
		if pricingCtx != nil {
			resellerRepo := tx.ResellerOrders()
			if err := resellerRepo.CreateOrderSnapshot(pricingCtx.BuildSnapshot(order.ID, now)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		for _, promoErr := range []error{
			ErrLoginRequiredForDiscount,
			ErrActivityLimitExceeded,
			ErrActivitySoldOut,
			ErrPromotionStackNotAllowed,
		} {
			if errors.Is(err, promoErr) {
				return nil, err
			}
		}
		var quotaErr *promotioncontract.QuotaError
		if errors.As(err, &quotaErr) {
			return nil, err
		}
		for _, couponErr := range []error{
			couponcontract.ErrNotFound,
			couponcontract.ErrUsageLimit,
			couponcontract.ErrPerUserLimit,
		} {
			if errors.Is(err, couponErr) {
				return nil, err
			}
		}
		for _, riskErr := range []error{
			orderriskcontract.ErrClientIPUnavailable,
			orderriskcontract.ErrTooManyPendingOrders,
			orderriskcontract.ErrProductQuantityLimit,
			orderriskcontract.ErrPendingProductQuantityLimit,
			orderriskcontract.ErrOrderRateLimited,
		} {
			if errors.Is(err, riskErr) {
				return nil, err
			}
		}
		if errors.Is(err, ErrCardSecretInsufficient) {
			return nil, ErrCardSecretInsufficient
		}
		if errors.Is(err, ErrManualStockInsufficient) {
			return nil, ErrManualStockInsufficient
		}
		return nil, ErrOrderCreateFailed
	}

	if s.queueClient != nil {
		if err := s.queueClient.EnqueueTimeoutCancel(order.ID, time.Duration(expireMinutes)*time.Minute); err != nil {
			logger.Errorw("order_enqueue_timeout_cancel_failed",
				"order_id", order.ID,
				"order_no", order.OrderNo,
				"error", err,
			)
			full, fetchErr := s.orderStore.GetByID(order.ID)
			if fetchErr != nil {
				logger.Errorw("order_fetch_for_timeout_rollback_failed",
					"order_id", order.ID,
					"order_no", order.OrderNo,
					"error", fetchErr,
				)
			} else if full != nil {
				if cancelErr := s.cancelOrderWithChildren(full, true); cancelErr != nil {
					logger.Errorw("order_timeout_rollback_cancel_failed",
						"order_id", order.ID,
						"order_no", order.OrderNo,
						"error", cancelErr,
					)
				}
			}
			return nil, ErrQueueUnavailable
		}
	}

	full, err := s.orderStore.GetByID(order.ID)
	if err == nil && full != nil {
		FillOrderItemsFromChildren(full)
		return full, nil
	}
	FillOrderItemsFromChildren(order)
	return order, nil
}

func (s *OrderService) checkOrderRisk(input *orderCreateParams, consumeRateLimit bool) error {
	if input == nil {
		return nil
	}
	input.ClientIP = strings.TrimSpace(input.ClientIP)
	input.RiskIP = orderriskcontract.NormalizeRiskIP(input.ClientIP)
	input.RiskPaymentExpireMinutes = 0
	input.RiskCheckResult = orderriskcontract.CheckResult{}
	if s.riskControlSvc == nil || input.SkipRiskControl {
		return nil
	}
	result, err := s.riskControlSvc.CheckOrderAllowed(buildRiskCheckInput(*input, consumeRateLimit))
	if err != nil {
		return err
	}
	input.RiskIP = result.RiskIP
	input.RiskPaymentExpireMinutes = result.PaymentExpireMinutes
	input.RiskCheckResult = result
	return nil
}

func buildRiskCheckInput(input orderCreateParams, consumeRateLimit bool) orderriskcontract.CheckInput {
	items := make([]orderriskcontract.OrderItem, 0, len(input.Items))
	for _, item := range input.Items {
		items = append(items, orderriskcontract.OrderItem{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	return orderriskcontract.CheckInput{
		UserID:           input.UserID,
		ClientIP:         input.ClientIP,
		RiskIP:           input.RiskIP,
		IsGuest:          input.IsGuest,
		SkipIPCheck:      input.SkipIPRiskControl,
		ConsumeRateLimit: consumeRateLimit,
		Items:            items,
	}
}

func generateOrderNo() string {
	return serial.Generate("DJ")
}

// guestPasswordMinLength 游客订单密码最小长度
const guestPasswordMinLength = 6

// guestPasswordRequired 返回后台游客订单密码开关；读取失败时按默认关闭处理。
func (s *OrderService) guestPasswordRequired() bool {
	return s != nil && s.settingService != nil && s.settingService.GetGuestOrderPasswordRequired()
}

func validateGuestPassword(password string) error {
	password = strings.TrimSpace(password)
	if password == "" {
		return ErrGuestPasswordRequired
	}
	if len([]rune(password)) < guestPasswordMinLength {
		return ErrGuestPasswordTooShort
	}
	return nil
}

// reservePromotionQuota 在订单事务内占用活动名额；仅登录用户可享活动价，故 userID 必为登录用户。
func reservePromotionQuota(tx ordercontract.Transaction, orderID, userID uint, item orderdomain.OrderItem, now time.Time) error {
	if item.PromotionID == nil || *item.PromotionID == 0 || item.Quantity <= 0 {
		return nil
	}
	pt, ok := tx.(ordercontract.PromotionTransaction)
	if !ok || pt.Promotions() == nil {
		return nil
	}
	return pt.Promotions().ReserveQuota(promotioncontract.QuotaReserveInput{
		PromotionID: *item.PromotionID,
		UserID:      userID,
		OrderID:     orderID,
		OrderItemID: item.ID,
		Quantity:    item.Quantity,
		StatDate:    promotiondomain.StatDate(now),
		Now:         now,
	})
}

func releasePromotionQuota(tx ordercontract.Transaction, orderID uint, now time.Time) error {
	if orderID == 0 {
		return nil
	}
	if pt, ok := tx.(ordercontract.PromotionTransaction); ok && pt.Promotions() != nil {
		err := pt.Promotions().ReleaseByOrder(orderID, now)
		if err != nil && strings.Contains(strings.ToLower(err.Error()), "no such table") {
			return nil
		}
		return err
	}
	return nil
}

// ConsumePromotionQuota 支付成功后将活动占用转为已消耗（幂等）。
func ConsumePromotionQuota(tx ordercontract.Transaction, orderID uint, now time.Time) error {
	err := consumePromotionQuota(tx, orderID, now)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "no such table") {
		return nil
	}
	return err
}

func consumePromotionQuota(tx ordercontract.Transaction, orderID uint, now time.Time) error {
	if orderID == 0 {
		return nil
	}
	if pt, ok := tx.(ordercontract.PromotionTransaction); ok && pt.Promotions() != nil {
		return pt.Promotions().ConsumeByOrder(orderID, now)
	}
	return nil
}
