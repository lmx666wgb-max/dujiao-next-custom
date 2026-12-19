package migrations

import (
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/platform/database/gormdb"
	"github.com/dujiao-next/internal/shared/jsonslice"
	"gorm.io/gorm"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	apicredentialdomain "github.com/dujiao-next/internal/modules/apicredential/domain"
	arrivalreminderdomain "github.com/dujiao-next/internal/modules/arrivalreminder/domain"
	auditlogdomain "github.com/dujiao-next/internal/modules/auditlog/domain"
	cardsecretdomain "github.com/dujiao-next/internal/modules/cardsecret/domain"
	cartdomain "github.com/dujiao-next/internal/modules/cart/domain"
	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"
	mappingdomain "github.com/dujiao-next/internal/modules/catalog/mapping/domain"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	channelclientdomain "github.com/dujiao-next/internal/modules/channelclient/domain"
	contentdomain "github.com/dujiao-next/internal/modules/content/domain"
	coupondomain "github.com/dujiao-next/internal/modules/coupon/domain"
	downstreamcallbackdomain "github.com/dujiao-next/internal/modules/downstreamcallback/domain"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	giftcarddomain "github.com/dujiao-next/internal/modules/giftcard/domain"
	admindomain "github.com/dujiao-next/internal/modules/identity/admin/domain"
	adminapitokendomain "github.com/dujiao-next/internal/modules/identity/adminapitoken/domain"
	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	invitecodedomain "github.com/dujiao-next/internal/modules/identity/invitecode/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	memberleveldomain "github.com/dujiao-next/internal/modules/memberlevel/domain"
	notificationdomain "github.com/dujiao-next/internal/modules/notification/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	orderriskcontract "github.com/dujiao-next/internal/modules/orderrisk/contract"
	orderriskdomain "github.com/dujiao-next/internal/modules/orderrisk/domain"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	procurementdomain "github.com/dujiao-next/internal/modules/procurement/domain"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	reconciliationdomain "github.com/dujiao-next/internal/modules/reconciliation/domain"
	resellerdomain "github.com/dujiao-next/internal/modules/reseller/domain"
	resellerstore "github.com/dujiao-next/internal/modules/reseller/infrastructure/gormstore"
	settingsstore "github.com/dujiao-next/internal/modules/settings/infrastructure/gormstore"
	siteconnectiondomain "github.com/dujiao-next/internal/modules/siteconnection/domain"
	sourcecollectdomain "github.com/dujiao-next/internal/modules/sourcecollect/domain"
	broadcastdomain "github.com/dujiao-next/internal/modules/telegram/broadcast/domain"
	walletdomain "github.com/dujiao-next/internal/modules/wallet/domain"
)

// AutoMigrate owns the application-wide schema registry and ordered data migrations.
func AutoMigrate() error {
	db := gormdb.DB
	if err := db.AutoMigrate(
		&admindomain.Admin{},
		&adminapitokendomain.Token{},
		&userdomain.User{},
		&externalidentitydomain.Identity{},
		&invitecodedomain.InviteCode{},
		&affiliatedomain.Profile{},
		&affiliatedomain.WithdrawRiskEvent{},
		&affiliatedomain.Click{},
		&affiliatedomain.Commission{},
		&affiliatedomain.WithdrawRequest{},
		&walletdomain.Account{},
		&walletdomain.Transaction{},
		&walletdomain.RechargeOrder{},
		&auditlogdomain.UserLoginLog{},
		&auditlogdomain.AuthzAuditLog{},
		&notificationdomain.NotificationLog{},
		&arrivalreminderdomain.Reminder{},
		&auditlogdomain.AdminLoginLog{},
		&emailverificationdomain.Code{},
		&orderdomain.Order{},
		&orderdomain.OrderItem{},
		&orderdomain.OrderRefundRecord{},
		&orderriskdomain.LockKey{},
		&cartdomain.Item{},
		&paymentdomain.PaymentChannel{},
		&paymentdomain.Payment{},
		&cardsecretdomain.Secret{},
		&cardsecretdomain.Batch{},
		&giftcarddomain.GiftCard{},
		&giftcarddomain.GiftCardBatch{},
		&fulfillmentdomain.Fulfillment{},
		&fulfillmentdomain.FulfillmentRevision{},
		&fulfillmentdomain.DeliveryTemplate{},
		&coupondomain.Coupon{},
		&coupondomain.CouponUsage{},
		&promotiondomain.Promotion{},
		&promotiondomain.PromotionOrderUsage{},
		&promotiondomain.PromotionUserCounter{},
		&categorydomain.Category{},
		&productdomain.Product{},
		&productdomain.ProductSKU{},
		&contentdomain.Post{},
		&contentdomain.PostProduct{},
		&contentdomain.PostCategory{},
		&contentdomain.Banner{},
		&settingsstore.SettingRecord{},
		&apicredentialdomain.ApiCredential{},
		&siteconnectiondomain.Connection{},
		&sourcecollectdomain.Site{},
		&sourcecollectdomain.Category{},
		&sourcecollectdomain.Goods{},
		&sourcecollectdomain.Binding{},
		&sourcecollectdomain.ImportSettings{},
		&mappingdomain.Mapping{},
		&mappingdomain.SKUMapping{},
		&procurementdomain.Order{},
		&downstreamcallbackdomain.OrderRef{},
		&reconciliationdomain.Job{},
		&reconciliationdomain.Item{},
		&channelclientdomain.Client{},
		&broadcastdomain.Broadcast{},
		&memberleveldomain.MemberLevel{},
		&memberleveldomain.MemberLevelPrice{},
		&memberleveldomain.UserProductPrice{},
		&contentdomain.Media{},
	); err != nil {
		return err
	}

	if err := ensureUserOAuthIdentityUserProviderUniqueIndex(); err != nil {
		return err
	}
	if err := backfillPendingOrderRiskIPs(db); err != nil {
		return err
	}
	if err := resellerstore.Migrate(db); err != nil {
		return err
	}
	if err := ensureWithdrawalQuoteBackfill(db); err != nil {
		return err
	}
	if err := ensureDefaultDeliveryTemplate(db); err != nil {
		return err
	}
	if err := migrateCartSKUUniqueIndex(); err != nil {
		return err
	}
	if err := ensureProductSKUMigration(); err != nil {
		return err
	}
	if err := ensureManualStockRemainingMigration(); err != nil {
		return err
	}
	if err := ensureCategoryParentMigration(); err != nil {
		return err
	}
	if err := ensurePaymentProviderBepusdtRenameMigration(); err != nil {
		return err
	}
	if err := ensurePaymentChannelBepusdtConfigMigration(); err != nil {
		return err
	}
	if err := ensurePaymentChannelFeeBearerMigration(); err != nil {
		return err
	}
	if err := ensurePaymentFeePolicyMigration(); err != nil {
		return err
	}
	if err := ensureOrderRefundPaymentFeeMigration(); err != nil {
		return err
	}
	if err := ensureOrderItemOriginalPriceMigration(); err != nil {
		return err
	}
	if err := ensurePromotionActivityDefaults(db); err != nil {
		return err
	}
	if err := ensureProductAffiliateRateMigration(); err != nil {
		return err
	}
	if err := ensureCartForeignKeyConstraints(); err != nil {
		return err
	}
	if err := ensureProcurementOrderForeignKeyConstraint(); err != nil {
		return err
	}
	if db.Migrator().HasColumn(&productdomain.Product{}, "price_currency") {
		if err := db.Migrator().DropColumn(&productdomain.Product{}, "price_currency"); err != nil {
			return err
		}
	}
	return nil
}

// backfillPendingOrderRiskIPs 只迁移仍可能占用库存的在途订单，避免启动时扫描全部历史订单。
func backfillPendingOrderRiskIPs(db *gorm.DB) error {
	type orderIPRow struct {
		ID       uint
		ClientIP string
	}
	var rows []orderIPRow
	if err := db.Model(&orderdomain.Order{}).
		Select("id", "client_ip").
		Where("deleted_at IS NULL AND status = ? AND (risk_ip IS NULL OR risk_ip = '') AND client_ip <> ''", constants.OrderStatusPendingPayment).
		Find(&rows).Error; err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, row := range rows {
			riskIP := orderriskcontract.NormalizeRiskIP(row.ClientIP)
			if riskIP == "" {
				continue
			}
			if err := tx.Model(&orderdomain.Order{}).
				Where("id = ? AND (risk_ip IS NULL OR risk_ip = '')", row.ID).
				UpdateColumn("risk_ip", riskIP).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ensureWithdrawalQuoteBackfill 给统一提现改造前的历史申请补齐展示字段。
// 历史记录没有手续费和汇率，按原金额到账、原币种扣减处理，避免后台出现空值。
func ensureWithdrawalQuoteBackfill(db *gorm.DB) error {
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("gross_amount = 0 OR gross_amount IS NULL").
		UpdateColumn("gross_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("net_amount = 0 OR net_amount IS NULL").
		UpdateColumn("net_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("debit_amount = 0 OR debit_amount IS NULL").
		UpdateColumn("debit_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	// 历史推广提现的币种按原渠道回填：USDT 渠道是 USDT 金额，其余按 CNY。
	// 不能统一写 CNY，否则旧 USDT 申请会在后台显示成人民币。
	// 同时修正已经被旧版本错误回填成 CNY 的 USDT 历史记录。
	affiliateUSDTChannel := "LOWER(COALESCE(channel, '')) IN ('usdt', 'trc20', 'usdt-trc20', 'usdt_trc20')"
	affiliateCurrency := gorm.Expr(
		"CASE WHEN " + affiliateUSDTChannel + " THEN 'USDT' ELSE 'CNY' END",
	)
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("gross_currency = '' OR gross_currency IS NULL OR (gross_currency = 'CNY' AND "+affiliateUSDTChannel+")").
		UpdateColumn("gross_currency", affiliateCurrency).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("fee_currency = '' OR fee_currency IS NULL OR (fee_currency = 'CNY' AND "+affiliateUSDTChannel+")").
		UpdateColumn("fee_currency", affiliateCurrency).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("net_currency = '' OR net_currency IS NULL OR (net_currency = 'CNY' AND "+affiliateUSDTChannel+")").
		UpdateColumn("net_currency", affiliateCurrency).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("debit_currency = '' OR debit_currency IS NULL OR (debit_currency = 'CNY' AND "+affiliateUSDTChannel+")").
		UpdateColumn("debit_currency", affiliateCurrency).Error; err != nil {
		return err
	}
	if err := db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("rate_source = '' OR rate_source IS NULL").
		UpdateColumn("rate_source", "legacy").Error; err != nil {
		return err
	}

	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("gross_amount = 0 OR gross_amount IS NULL").
		UpdateColumn("gross_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("net_amount = 0 OR net_amount IS NULL").
		UpdateColumn("net_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("debit_amount = 0 OR debit_amount IS NULL").
		UpdateColumn("debit_amount", gorm.Expr("amount")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("gross_currency = '' OR gross_currency IS NULL").
		UpdateColumn("gross_currency", gorm.Expr("currency")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("fee_currency = '' OR fee_currency IS NULL").
		UpdateColumn("fee_currency", gorm.Expr("currency")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("net_currency = '' OR net_currency IS NULL").
		UpdateColumn("net_currency", gorm.Expr("currency")).Error; err != nil {
		return err
	}
	if err := db.Model(&resellerdomain.WithdrawRequest{}).
		Where("debit_currency = '' OR debit_currency IS NULL").
		UpdateColumn("debit_currency", gorm.Expr("currency")).Error; err != nil {
		return err
	}
	return db.Model(&resellerdomain.WithdrawRequest{}).
		Where("rate_source = '' OR rate_source IS NULL").
		UpdateColumn("rate_source", "legacy").Error
}

// ensureDefaultDeliveryTemplate 保证系统始终有一个默认发货模板。
// 内容只有 {{cards}}，不改变未配置模板时的自动发货结果。
func ensureDefaultDeliveryTemplate(db *gorm.DB) error {
	// 兼容旧版本已落库的默认模板名称，统一使用“发货”文案。
	if err := db.Model(&fulfillmentdomain.DeliveryTemplate{}).
		Where("deleted_at IS NULL AND is_default = ? AND name = ?", true, "系统默认交付").
		Update("name", "系统默认发货").Error; err != nil {
		return err
	}
	var count int64
	if err := db.Model(&fulfillmentdomain.DeliveryTemplate{}).
		Where("deleted_at IS NULL AND is_default = ?", true).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	now := time.Now()
	template := &fulfillmentdomain.DeliveryTemplate{
		Name:          "系统默认发货",
		ScopeType:     fulfillmentdomain.TemplateScopeAll,
		DeliveryTypes: jsonslice.Strings{"auto", "manual", "upstream"},
		Content:       "{{cards}}",
		IsDefault:     true,
		Enabled:       true,
		Version:       1,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	return db.Create(template).Error
}

// ensurePromotionActivityDefaults 为历史活动补齐新增列的安全默认值，并归一化旧优惠券角色。
// 仅修改空值/旧角色，不覆盖运营已经配置过的限购、名额与开关。
func ensurePromotionActivityDefaults(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	if err := db.Model(&promotiondomain.Promotion{}).
		Where("deleted_at IS NULL AND allow_coupon_stack = ?", false).
		Where("per_order_limit = 0 AND daily_limit = 0 AND per_user_total_limit = 0 AND total_quota = 0 AND (scope_sku_ids IS NULL OR scope_sku_ids = '')").
		Update("allow_coupon_stack", true).Error; err != nil {
		return err
	}
	if err := db.Table("orders").Where("pricing_mode IS NULL OR pricing_mode = ''").Update("pricing_mode", "standard").Error; err != nil {
		return err
	}
	return normalizeLegacyGuestCouponRoles(db)
}

func normalizeLegacyGuestCouponRoles(db *gorm.DB) error {
	type couponRoleRow struct {
		ID           uint
		PaymentRoles string
	}
	var rows []couponRoleRow
	if err := db.Table("coupons").Select("id, payment_roles").Where("payment_roles LIKE ?", "%guest%").Find(&rows).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such column") {
			return nil
		}
		return err
	}
	for _, row := range rows {
		// 历史仅游客券和双角色券统一归一为登录用户可用（空数组表示不限制登录角色）。
		if err := db.Table("coupons").Where("id = ?", row.ID).Update("payment_roles", "[]").Error; err != nil {
			return err
		}
	}
	return nil
}
