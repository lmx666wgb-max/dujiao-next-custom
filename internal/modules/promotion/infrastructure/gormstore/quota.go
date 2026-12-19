package gormstore

import (
	"fmt"
	"time"

	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// lockPromotionRow 在支持的数据库上锁定活动行，串行化同一活动的名额占用。
func (r *Store) lockPromotionRow(id uint) (*promotiondomain.Promotion, error) {
	q := r.db
	if r.db.Dialector.Name() != "sqlite" {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var p promotiondomain.Promotion
	if err := q.Where("deleted_at IS NULL").First(&p, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, promotioncontract.ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func quotaUsed(p *promotiondomain.Promotion) int {
	return p.LockedQuantity + p.SoldQuantity
}

func (r *Store) incrementCounter(promotionID, userID uint, periodKey string, qty int, limit int, now time.Time) error {
	if qty <= 0 || userID == 0 {
		return nil
	}
	var counter promotiondomain.PromotionUserCounter
	err := r.db.Where("promotion_id = ? AND user_id = ? AND period_key = ?", promotionID, userID, periodKey).First(&counter).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	if err == gorm.ErrRecordNotFound {
		counter = promotiondomain.PromotionUserCounter{PromotionID: promotionID, UserID: userID, PeriodKey: periodKey, Quantity: qty, UpdatedAt: now}
		if limit > 0 && qty > limit {
			return fmt.Errorf("counter limit exceeded")
		}
		return r.db.Create(&counter).Error
	}
	if limit > 0 && counter.Quantity+qty > limit {
		return fmt.Errorf("counter limit exceeded")
	}
	return r.db.Model(&promotiondomain.PromotionUserCounter{}).
		Where("id = ?", counter.ID).
		Updates(map[string]interface{}{"quantity": gorm.Expr("quantity + ?", qty), "updated_at": now}).Error
}

func (r *Store) decrementCounter(promotionID, userID uint, periodKey string, qty int, now time.Time) error {
	if qty <= 0 || userID == 0 {
		return nil
	}
	return r.db.Model(&promotiondomain.PromotionUserCounter{}).
		Where("promotion_id = ? AND user_id = ? AND period_key = ? AND quantity >= ?", promotionID, userID, periodKey, qty).
		Updates(map[string]interface{}{"quantity": gorm.Expr("quantity - ?", qty), "updated_at": now}).Error
}

// ReserveQuota 占用活动名额并记录用户日/累计用量。
func (r *Store) ReserveQuota(input promotioncontract.QuotaReserveInput) error {
	if input.PromotionID == 0 || input.Quantity <= 0 {
		return promotioncontract.ErrInvalid
	}
	now := input.Now
	if now.IsZero() {
		now = time.Now()
	}
	statDate := input.StatDate
	if statDate == "" {
		statDate = promotiondomain.StatDate(now)
	}
	p, err := r.lockPromotionRow(input.PromotionID)
	if err != nil {
		return err
	}
	if p.PerOrderLimit > 0 && input.Quantity > p.PerOrderLimit {
		return promotioncontract.NewLimitExceeded(p, "per_order", p.PerOrderLimit, 0)
	}
	if p.TotalQuota > 0 && quotaUsed(p)+input.Quantity > p.TotalQuota {
		return promotioncontract.NewSoldOut(p, quotaUsed(p))
	}
	if input.UserID == 0 {
		return promotioncontract.ErrInvalid
	}
	if p.DailyLimit > 0 || p.PerUserTotalLimit > 0 {
		daily, err := r.GetUserCounter(p.ID, input.UserID, promotiondomain.DailyPeriodKey(statDate))
		if err != nil {
			return err
		}
		if p.DailyLimit > 0 && daily+input.Quantity > p.DailyLimit {
			return promotioncontract.NewLimitExceeded(p, "daily", p.DailyLimit, daily)
		}
		total, err := r.GetUserCounter(p.ID, input.UserID, promotiondomain.TotalPeriodKey())
		if err != nil {
			return err
		}
		if p.PerUserTotalLimit > 0 && total+input.Quantity > p.PerUserTotalLimit {
			return promotioncontract.NewLimitExceeded(p, "total_per_user", p.PerUserTotalLimit, total)
		}
	}
	// 条件更新保证总名额在并发下仍不超卖。
	upd := r.db.Model(&promotiondomain.Promotion{}).
		Where("id = ? AND deleted_at IS NULL AND (total_quota = 0 OR sold_quantity + locked_quantity + ? <= total_quota)", p.ID, input.Quantity).
		Updates(map[string]interface{}{"locked_quantity": gorm.Expr("locked_quantity + ?", input.Quantity), "updated_at": now})
	if upd.Error != nil {
		return upd.Error
	}
	if upd.RowsAffected == 0 {
		latest, _ := r.GetByID(p.ID)
		if latest == nil {
			latest = p
		}
		return promotioncontract.NewSoldOut(latest, quotaUsed(latest))
	}
	if p.DailyLimit > 0 {
		if err := r.incrementCounter(p.ID, input.UserID, promotiondomain.DailyPeriodKey(statDate), input.Quantity, p.DailyLimit, now); err != nil {
			return promotioncontract.NewLimitExceeded(p, "daily", p.DailyLimit, 0)
		}
	} else if err := r.incrementCounter(p.ID, input.UserID, promotiondomain.DailyPeriodKey(statDate), input.Quantity, 0, now); err != nil {
		return err
	}
	if p.PerUserTotalLimit > 0 {
		if err := r.incrementCounter(p.ID, input.UserID, promotiondomain.TotalPeriodKey(), input.Quantity, p.PerUserTotalLimit, now); err != nil {
			return promotioncontract.NewLimitExceeded(p, "total_per_user", p.PerUserTotalLimit, 0)
		}
	} else if err := r.incrementCounter(p.ID, input.UserID, promotiondomain.TotalPeriodKey(), input.Quantity, 0, now); err != nil {
		return err
	}
	usage := &promotiondomain.PromotionOrderUsage{
		PromotionID: p.ID,
		UserID:      input.UserID,
		OrderID:     input.OrderID,
		OrderItemID: input.OrderItemID,
		Quantity:    input.Quantity,
		StatDate:    statDate,
		Status:      promotiondomain.PromotionUsageStatusLocked,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	return r.db.Create(usage).Error
}

// ConsumeByOrder 支付成功后消耗占用；重复回调不会重复计数。
func (r *Store) ConsumeByOrder(orderID uint, now time.Time) error {
	if orderID == 0 {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	var usages []promotiondomain.PromotionOrderUsage
	if err := r.db.Where("order_id = ? AND status = ?", orderID, promotiondomain.PromotionUsageStatusLocked).Find(&usages).Error; err != nil {
		return err
	}
	for _, u := range usages {
		res := r.db.Model(&promotiondomain.PromotionOrderUsage{}).
			Where("id = ? AND status = ?", u.ID, promotiondomain.PromotionUsageStatusLocked).
			Updates(map[string]interface{}{"status": promotiondomain.PromotionUsageStatusConsumed, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue
		}
		if _, err := r.lockPromotionRow(u.PromotionID); err != nil {
			return err
		}
		if err := r.db.Model(&promotiondomain.Promotion{}).Where("id = ?", u.PromotionID).Updates(map[string]interface{}{
			"locked_quantity": gorm.Expr("CASE WHEN locked_quantity >= ? THEN locked_quantity - ? ELSE 0 END", u.Quantity, u.Quantity),
			"sold_quantity":   gorm.Expr("sold_quantity + ?", u.Quantity),
			"updated_at":      now,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// ReleaseByOrder 取消/超时后释放待支付占用并回退用户计数器；已消耗/已释放记录不受影响。
func (r *Store) ReleaseByOrder(orderID uint, now time.Time) error {
	if orderID == 0 {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	var usages []promotiondomain.PromotionOrderUsage
	if err := r.db.Where("order_id = ? AND status = ?", orderID, promotiondomain.PromotionUsageStatusLocked).Find(&usages).Error; err != nil {
		return err
	}
	for _, u := range usages {
		res := r.db.Model(&promotiondomain.PromotionOrderUsage{}).
			Where("id = ? AND status = ?", u.ID, promotiondomain.PromotionUsageStatusLocked).
			Updates(map[string]interface{}{"status": promotiondomain.PromotionUsageStatusReleased, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			continue
		}
		if _, err := r.lockPromotionRow(u.PromotionID); err != nil {
			return err
		}
		if err := r.db.Model(&promotiondomain.Promotion{}).Where("id = ?", u.PromotionID).Updates(map[string]interface{}{
			"locked_quantity": gorm.Expr("CASE WHEN locked_quantity >= ? THEN locked_quantity - ? ELSE 0 END", u.Quantity, u.Quantity),
			"updated_at":      now,
		}).Error; err != nil {
			return err
		}
		if err := r.decrementCounter(u.PromotionID, u.UserID, promotiondomain.DailyPeriodKey(u.StatDate), u.Quantity, now); err != nil {
			return err
		}
		if err := r.decrementCounter(u.PromotionID, u.UserID, promotiondomain.TotalPeriodKey(), u.Quantity, now); err != nil {
			return err
		}
	}
	return nil
}

// GetUserCounter 查询用户活动用量（占用+已消耗）。
func (r *Store) GetUserCounter(promotionID, userID uint, periodKey string) (int, error) {
	if promotionID == 0 || userID == 0 || periodKey == "" {
		return 0, nil
	}
	var counter promotiondomain.PromotionUserCounter
	err := r.db.Where("promotion_id = ? AND user_id = ? AND period_key = ?", promotionID, userID, periodKey).First(&counter).Error
	if err == gorm.ErrRecordNotFound {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return counter.Quantity, nil
}

// CountUsages 统计活动未释放数量。
func (r *Store) CountUsages(promotionID uint) (int64, error) {
	var total int64
	err := r.db.Model(&promotiondomain.PromotionOrderUsage{}).
		Select("COALESCE(SUM(quantity), 0)").
		Where("promotion_id = ? AND status IN ?", promotionID, []string{promotiondomain.PromotionUsageStatusLocked, promotiondomain.PromotionUsageStatusConsumed}).
		Scan(&total).Error
	if err != nil {
		return 0, err
	}
	return total, nil
}

// ListUsages 分页查询活动使用记录。
func (r *Store) ListUsages(filter promotioncontract.UsageListFilter) ([]promotiondomain.PromotionOrderUsage, int64, error) {
	q := r.db.Model(&promotiondomain.PromotionOrderUsage{})
	if filter.PromotionID > 0 {
		q = q.Where("promotion_id = ?", filter.PromotionID)
	}
	if filter.UserID > 0 {
		q = q.Where("user_id = ?", filter.UserID)
	}
	if filter.OrderID > 0 {
		q = q.Where("order_id = ?", filter.OrderID)
	}
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.DateFrom != "" {
		q = q.Where("stat_date >= ?", filter.DateFrom)
	}
	if filter.DateTo != "" {
		q = q.Where("stat_date <= ?", filter.DateTo)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	var rows []promotiondomain.PromotionOrderUsage
	if err := q.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}
