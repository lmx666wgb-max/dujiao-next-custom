package migrations

import (
	"strings"

	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	"gorm.io/gorm"
)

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