package gormstore

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Store GORM 推广返利仓储
type Store struct {
	db *gorm.DB
}

// New 创建推广返利仓储
func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (r *Store) WithinTransaction(fn func(affiliatecontract.Store) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(New(tx))
	})
}

// GetProfileByID 按ID获取推广档案
func (r *Store) GetProfileByID(id uint) (*affiliatedomain.Profile, error) {
	if id == 0 {
		return nil, nil
	}
	var profile affiliatedomain.Profile
	if err := r.db.Where("affiliate_profiles.deleted_at IS NULL").Preload("User", "deleted_at IS NULL").First(&profile, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// UpdateProfileStatus 更新推广档案状态
func (r *Store) UpdateProfileStatus(id uint, status string, updatedAt time.Time) error {
	if id == 0 {
		return nil
	}
	return r.db.Model(&affiliatedomain.Profile{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]interface{}{
			"status":     strings.TrimSpace(status),
			"updated_at": updatedAt,
		}).Error
}

// BatchUpdateProfileStatus 批量更新推广档案状态
func (r *Store) BatchUpdateProfileStatus(ids []uint, status string, updatedAt time.Time) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	result := r.db.Model(&affiliatedomain.Profile{}).
		Where("id IN ? AND deleted_at IS NULL", ids).
		Updates(map[string]interface{}{
			"status":     strings.TrimSpace(status),
			"updated_at": updatedAt,
		})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// GetProfileByUserID 按用户ID获取推广档案
func (r *Store) GetProfileByUserID(userID uint) (*affiliatedomain.Profile, error) {
	if userID == 0 {
		return nil, nil
	}
	var profile affiliatedomain.Profile
	if err := r.db.Preload("User", "deleted_at IS NULL").Where("user_id = ? AND affiliate_profiles.deleted_at IS NULL", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// GetProfileByIDForUpdate 按ID锁定推广档案，用于提现风控计数。
func (r *Store) GetProfileByIDForUpdate(id uint) (*affiliatedomain.Profile, error) {
	if id == 0 {
		return nil, nil
	}
	var profile affiliatedomain.Profile
	if err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// UpdateProfile 保存推广档案全部字段。
func (r *Store) UpdateProfile(profile *affiliatedomain.Profile) error {
	if profile == nil || profile.ID == 0 {
		return nil
	}
	return r.db.Save(profile).Error
}

// ResetProfileWithdrawRisk 清零提现风控状态，显式写入 NULL 解除禁用时间。
func (r *Store) ResetProfileWithdrawRisk(id uint, updatedAt time.Time) error {
	if id == 0 {
		return nil
	}
	return r.db.Model(&affiliatedomain.Profile{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]interface{}{
			"withdraw_risk_strikes": 0,
			"withdraw_disabled":     false,
			"withdraw_disabled_at":  gorm.Expr("NULL"),
			"updated_at":            updatedAt,
		}).Error
}

// CreateWithdrawRiskEvent 记录一次提现金额风控事件。
func (r *Store) CreateWithdrawRiskEvent(event *affiliatedomain.WithdrawRiskEvent) error {
	if event == nil {
		return nil
	}
	return r.db.Create(event).Error
}

// ListWithdrawRiskEvents 按时间倒序读取指定推广档案的风控事件。
func (r *Store) ListWithdrawRiskEvents(profileID uint, limit int) ([]affiliatedomain.WithdrawRiskEvent, error) {
	if profileID == 0 {
		return []affiliatedomain.WithdrawRiskEvent{}, nil
	}
	if limit <= 0 || limit > 20 {
		limit = 3
	}
	var events []affiliatedomain.WithdrawRiskEvent
	if err := r.db.Where("affiliate_profile_id = ?", profileID).
		Order("id DESC").
		Limit(limit).
		Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

// GetProfileByCode 按联盟ID获取推广档案
func (r *Store) GetProfileByCode(code string) (*affiliatedomain.Profile, error) {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	if normalized == "" {
		return nil, nil
	}
	var profile affiliatedomain.Profile
	if err := r.db.Preload("User", "deleted_at IS NULL").Where("affiliate_code = ? AND affiliate_profiles.deleted_at IS NULL", normalized).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// CreateProfile 创建推广档案
func (r *Store) CreateProfile(profile *affiliatedomain.Profile) error {
	return r.db.Create(profile).Error
}

// ListProfiles 查询推广档案列表
func (r *Store) ListProfiles(filter affiliatecontract.ProfileListFilter) ([]affiliatedomain.Profile, int64, error) {
	query := r.db.Model(&affiliatedomain.Profile{}).Where("affiliate_profiles.deleted_at IS NULL").Preload("User", "deleted_at IS NULL")
	if filter.UserID != 0 {
		query = query.Where("affiliate_profiles.user_id = ?", filter.UserID)
	}
	if code := strings.TrimSpace(filter.Code); code != "" {
		query = query.Where("affiliate_profiles.affiliate_code = ?", strings.ToUpper(code))
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("affiliate_profiles.status = ?", status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.
			Joins("LEFT JOIN users ON users.id = affiliate_profiles.user_id").
			Where("(users.email LIKE ? OR users.display_name LIKE ? OR affiliate_profiles.affiliate_code LIKE ?)", like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, filter.Page, filter.PageSize)

	var rows []affiliatedomain.Profile
	if err := query.Order("affiliate_profiles.id desc").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// CreateClick 创建推广点击记录
func (r *Store) CreateClick(click *affiliatedomain.Click) error {
	return r.db.Create(click).Error
}

// HasRecentClick 查询是否存在近期重复点击记录
func (r *Store) HasRecentClick(profileID uint, visitorKey, landingPath string, since time.Time) (bool, error) {
	if profileID == 0 || strings.TrimSpace(visitorKey) == "" {
		return false, nil
	}
	query := r.db.Model(&affiliatedomain.Click{}).
		Where("affiliate_profile_id = ? AND visitor_key = ? AND created_at >= ? AND (status = ? OR status = '')",
			profileID,
			strings.TrimSpace(visitorKey),
			since,
			affiliatedomain.ClickStatusRecorded,
		)
	if path := strings.TrimSpace(landingPath); path != "" {
		query = query.Where("landing_path = ?", path)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

// HasRecentArchivedClick 查询近期是否已归档过同类风控点击，避免重复刷归档记录。
func (r *Store) HasRecentArchivedClick(profileID uint, visitorKey, landingPath, reason string, since time.Time) (bool, error) {
	if profileID == 0 || strings.TrimSpace(visitorKey) == "" {
		return false, nil
	}
	query := r.db.Model(&affiliatedomain.Click{}).
		Where("affiliate_profile_id = ? AND visitor_key = ? AND created_at >= ? AND status <> ? AND risk_reason = ?",
			profileID,
			strings.TrimSpace(visitorKey),
			since,
			affiliatedomain.ClickStatusRecorded,
			strings.TrimSpace(reason),
		)
	if path := strings.TrimSpace(landingPath); path != "" {
		query = query.Where("landing_path = ?", path)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return false, err
	}
	return total > 0, nil
}

// CountClicksByIPSince 统计 IP 在窗口内的有效点击数。
func (r *Store) CountClicksByIPSince(clientIP string, since time.Time) (int64, error) {
	ip := strings.TrimSpace(clientIP)
	if ip == "" {
		return 0, nil
	}
	var total int64
	if err := r.db.Model(&affiliatedomain.Click{}).
		Where("client_ip = ? AND created_at >= ? AND (status = ? OR status = '')", ip, since, affiliatedomain.ClickStatusRecorded).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// CountClicksByVisitorSince 统计访客在窗口内的有效点击数。
func (r *Store) CountClicksByVisitorSince(visitorKey string, since time.Time) (int64, error) {
	key := strings.TrimSpace(visitorKey)
	if key == "" {
		return 0, nil
	}
	var total int64
	if err := r.db.Model(&affiliatedomain.Click{}).
		Where("visitor_key = ? AND created_at >= ? AND (status = ? OR status = '')", key, since, affiliatedomain.ClickStatusRecorded).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// GetLatestActiveProfileByVisitorKey 查询访客最近一次有效点击对应的推广用户
func (r *Store) GetLatestActiveProfileByVisitorKey(visitorKey string, since time.Time) (*affiliatedomain.Profile, error) {
	key := strings.TrimSpace(visitorKey)
	if key == "" {
		return nil, nil
	}

	var profile affiliatedomain.Profile
	err := r.db.Model(&affiliatedomain.Profile{}).
		Joins("JOIN affiliate_clicks ac ON ac.affiliate_profile_id = affiliate_profiles.id").
		Where("ac.visitor_key = ? AND ac.created_at >= ? AND (ac.status = ? OR ac.status = '') AND affiliate_profiles.status = ? AND affiliate_profiles.deleted_at IS NULL",
			key,
			since,
			affiliatedomain.ClickStatusRecorded,
			constants.AffiliateProfileStatusActive,
		).
		Order("ac.created_at DESC, ac.id DESC").
		Limit(1).
		Preload("User", "deleted_at IS NULL").
		First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

// CountClicksByProfile 统计推广点击数
func (r *Store) CountClicksByProfile(profileID uint) (int64, error) {
	if profileID == 0 {
		return 0, nil
	}
	var total int64
	if err := r.db.Model(&affiliatedomain.Click{}).
		Where("affiliate_profile_id = ? AND (status = ? OR status = '')", profileID, affiliatedomain.ClickStatusRecorded).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// GetCommissionByOrderAndProfile 按订单和推广人查询佣金
func (r *Store) GetCommissionByOrderAndProfile(orderID, profileID uint, commissionType string) (*affiliatedomain.Commission, error) {
	if orderID == 0 || profileID == 0 {
		return nil, nil
	}
	ctype := strings.TrimSpace(commissionType)
	if ctype == "" {
		ctype = constants.AffiliateCommissionTypeOrder
	}
	var commission affiliatedomain.Commission
	if err := r.db.Where("order_id = ? AND affiliate_profile_id = ? AND commission_type = ? AND deleted_at IS NULL", orderID, profileID, ctype).
		First(&commission).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &commission, nil
}

// CreateCommission 创建佣金记录
func (r *Store) CreateCommission(commission *affiliatedomain.Commission) error {
	return r.db.Create(commission).Error
}

// UpdateCommission 更新佣金记录
func (r *Store) UpdateCommission(commission *affiliatedomain.Commission) error {
	if commission == nil || commission.ID == 0 {
		return nil
	}
	return r.db.Model(&affiliatedomain.Commission{}).
		Where("id = ? AND deleted_at IS NULL", commission.ID).
		Select("*").
		Updates(commission).Error
}

// ListCommissions 查询佣金记录
func (r *Store) ListCommissions(filter affiliatecontract.CommissionListFilter) ([]affiliatedomain.Commission, int64, error) {
	query := r.db.Model(&affiliatedomain.Commission{}).
		Where("affiliate_commissions.deleted_at IS NULL").
		Preload("AffiliateProfile", "deleted_at IS NULL").
		Preload("AffiliateProfile.User", "deleted_at IS NULL").
		Preload("Order", "deleted_at IS NULL")
	if filter.AffiliateProfileID != 0 {
		query = query.Where("affiliate_commissions.affiliate_profile_id = ?", filter.AffiliateProfileID)
	}
	if filter.OrderID != 0 {
		query = query.Where("affiliate_commissions.order_id = ?", filter.OrderID)
	}
	if orderNo := strings.TrimSpace(filter.OrderNo); orderNo != "" {
		query = query.Joins("LEFT JOIN orders ON orders.id = affiliate_commissions.order_id AND orders.deleted_at IS NULL").
			Where("orders.order_no LIKE ?", "%"+orderNo+"%")
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("affiliate_commissions.status = ?", status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.
			Joins("LEFT JOIN affiliate_profiles ap ON ap.id = affiliate_commissions.affiliate_profile_id").
			Joins("LEFT JOIN users u ON u.id = ap.user_id").
			Where("(u.email LIKE ? OR u.display_name LIKE ? OR ap.affiliate_code LIKE ?)", like, like, like)
	}
	if filter.CreatedFrom != nil {
		query = query.Where("affiliate_commissions.created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		query = query.Where("affiliate_commissions.created_at <= ?", *filter.CreatedTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, filter.Page, filter.PageSize)

	var rows []affiliatedomain.Commission
	if err := query.Order("affiliate_commissions.id desc").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// ListCommissionsByOrder 按订单查询佣金记录
func (r *Store) ListCommissionsByOrder(orderID uint, statuses []string) ([]affiliatedomain.Commission, error) {
	if orderID == 0 {
		return []affiliatedomain.Commission{}, nil
	}
	query := r.db.Model(&affiliatedomain.Commission{}).Where("order_id = ? AND deleted_at IS NULL", orderID)
	if len(statuses) > 0 {
		query = query.Where("status IN ?", statuses)
	}
	var rows []affiliatedomain.Commission
	if err := query.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ListCommissionsByOrderForUpdate 按订单查询佣金并加锁
func (r *Store) ListCommissionsByOrderForUpdate(orderID uint, statuses []string) ([]affiliatedomain.Commission, error) {
	if orderID == 0 {
		return []affiliatedomain.Commission{}, nil
	}
	query := r.db.Model(&affiliatedomain.Commission{}).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("order_id = ? AND deleted_at IS NULL", orderID)
	if len(statuses) > 0 {
		query = query.Where("status IN ?", statuses)
	}
	var rows []affiliatedomain.Commission
	if err := query.Order("id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ListCommissionsByWithdrawID 按提现单查询佣金记录（只读）
func (r *Store) ListCommissionsByWithdrawID(withdrawID uint) ([]affiliatedomain.Commission, error) {
	if withdrawID == 0 {
		return []affiliatedomain.Commission{}, nil
	}
	var rows []affiliatedomain.Commission
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Where("withdraw_request_id = ? AND deleted_at IS NULL", withdrawID).
		Order("id asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ListCommissionsByWithdrawIDForUpdate 按提现单查询并锁定佣金记录
func (r *Store) ListCommissionsByWithdrawIDForUpdate(withdrawID uint) ([]affiliatedomain.Commission, error) {
	if withdrawID == 0 {
		return []affiliatedomain.Commission{}, nil
	}
	var rows []affiliatedomain.Commission
	if err := r.db.Model(&affiliatedomain.Commission{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("withdraw_request_id = ? AND deleted_at IS NULL", withdrawID).
		Order("id asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// MarkPendingCommissionsAvailable 批量将待确认佣金转可提现
func (r *Store) MarkPendingCommissionsAvailable(before, now time.Time) (int64, error) {
	result := r.db.Model(&affiliatedomain.Commission{}).
		Where("status = ? AND confirm_at IS NOT NULL AND confirm_at <= ? AND withdraw_request_id IS NULL AND deleted_at IS NULL",
			constants.AffiliateCommissionStatusPendingConfirm, before).
		Updates(map[string]interface{}{
			"status":       constants.AffiliateCommissionStatusAvailable,
			"available_at": now,
			"updated_at":   now,
		})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

// CountValidOrdersByProfile 统计有效订单数
func (r *Store) CountValidOrdersByProfile(profileID uint) (int64, error) {
	if profileID == 0 {
		return 0, nil
	}
	var total int64
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Where("affiliate_profile_id = ? AND status <> ? AND deleted_at IS NULL", profileID, constants.AffiliateCommissionStatusRejected).
		Distinct("order_id").
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// SumCommissionByProfile 汇总指定状态佣金金额
func (r *Store) SumCommissionByProfile(profileID uint, statuses []string, unboundOnly bool) (decimal.Decimal, error) {
	if profileID == 0 || len(statuses) == 0 {
		return decimal.Zero, nil
	}
	query := r.db.Model(&affiliatedomain.Commission{}).
		Where("affiliate_profile_id = ? AND status IN ? AND deleted_at IS NULL", profileID, statuses)
	if unboundOnly {
		query = query.Where("withdraw_request_id IS NULL")
	}

	var row struct {
		Total decimal.Decimal `gorm:"column:total"`
	}
	if err := query.Select("COALESCE(SUM(commission_amount), 0) AS total").Scan(&row).Error; err != nil {
		return decimal.Zero, err
	}
	return row.Total.Round(2), nil
}

// ListAvailableCommissionsForUpdate 查询并锁定可提现佣金
func (r *Store) ListAvailableCommissionsForUpdate(profileID uint) ([]affiliatedomain.Commission, error) {
	if profileID == 0 {
		return []affiliatedomain.Commission{}, nil
	}
	var rows []affiliatedomain.Commission
	if err := r.db.Model(&affiliatedomain.Commission{}).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("affiliate_profile_id = ? AND status = ? AND withdraw_request_id IS NULL AND deleted_at IS NULL",
			profileID, constants.AffiliateCommissionStatusAvailable).
		Order("id asc").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// BatchUpdateCommissions 批量更新佣金记录
func (r *Store) BatchUpdateCommissions(ids []uint, updates map[string]interface{}) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.Model(&affiliatedomain.Commission{}).Where("id IN ? AND deleted_at IS NULL", ids).Updates(updates).Error
}

// CreateWithdraw 创建提现申请
func (r *Store) CreateWithdraw(req *affiliatedomain.WithdrawRequest) error {
	return r.db.Create(req).Error
}

// UpdateWithdraw 更新提现申请
func (r *Store) UpdateWithdraw(req *affiliatedomain.WithdrawRequest) error {
	if req == nil || req.ID == 0 {
		return nil
	}
	return r.db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("id = ? AND deleted_at IS NULL", req.ID).
		Select("*").
		Updates(req).Error
}

// GetWithdrawByID 按ID查询提现申请
func (r *Store) GetWithdrawByID(id uint) (*affiliatedomain.WithdrawRequest, error) {
	if id == 0 {
		return nil, nil
	}
	var row affiliatedomain.WithdrawRequest
	if err := r.db.Where("affiliate_withdraw_requests.deleted_at IS NULL").Preload("AffiliateProfile", "deleted_at IS NULL").Preload("AffiliateProfile.User", "deleted_at IS NULL").Preload("Processor", "deleted_at IS NULL").First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

// GetWithdrawByIDForUpdate 按ID锁定查询提现申请
func (r *Store) GetWithdrawByIDForUpdate(id uint) (*affiliatedomain.WithdrawRequest, error) {
	if id == 0 {
		return nil, nil
	}
	var row affiliatedomain.WithdrawRequest
	if err := r.db.Where("affiliate_withdraw_requests.deleted_at IS NULL").Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

// WithdrawTxIDExists 检查 TxID 是否已被其他提现单使用。
func (r *Store) WithdrawTxIDExists(txID string, excludeID uint) (bool, error) {
	txID = strings.TrimSpace(txID)
	if txID == "" {
		return false, nil
	}
	query := r.db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("payout_txid = ? AND deleted_at IS NULL", txID)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ListWithdraws 查询提现申请列表
func (r *Store) ListWithdraws(filter affiliatecontract.WithdrawListFilter) ([]affiliatedomain.WithdrawRequest, int64, error) {
	query := r.db.Model(&affiliatedomain.WithdrawRequest{}).
		Where("affiliate_withdraw_requests.deleted_at IS NULL").
		Preload("AffiliateProfile", "deleted_at IS NULL").
		Preload("AffiliateProfile.User", "deleted_at IS NULL").
		Preload("Processor", "deleted_at IS NULL")

	if filter.AffiliateProfileID != 0 {
		query = query.Where("affiliate_withdraw_requests.affiliate_profile_id = ?", filter.AffiliateProfileID)
	}
	if status := strings.TrimSpace(filter.Status); status != "" {
		query = query.Where("affiliate_withdraw_requests.status = ?", status)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.
			Joins("LEFT JOIN affiliate_profiles ap ON ap.id = affiliate_withdraw_requests.affiliate_profile_id").
			Joins("LEFT JOIN users u ON u.id = ap.user_id").
			Where("(u.email LIKE ? OR u.display_name LIKE ? OR ap.affiliate_code LIKE ? OR affiliate_withdraw_requests.account LIKE ?)",
				like, like, like, like)
	}
	if filter.CreatedFrom != nil {
		query = query.Where("affiliate_withdraw_requests.created_at >= ?", *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		query = query.Where("affiliate_withdraw_requests.created_at <= ?", *filter.CreatedTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	query = applyPagination(query, filter.Page, filter.PageSize)

	var rows []affiliatedomain.WithdrawRequest
	if err := query.Order("affiliate_withdraw_requests.id desc").Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// GetAdminOverview 查询后台推广概览聚合数据。
func (r *Store) GetAdminOverview(from, to *time.Time) (affiliatecontract.AdminOverviewSnapshot, error) {
	var snapshot affiliatecontract.AdminOverviewSnapshot
	applyRange := func(query *gorm.DB) *gorm.DB {
		if from != nil {
			query = query.Where("created_at >= ?", *from)
		}
		if to != nil {
			query = query.Where("created_at <= ?", *to)
		}
		return query
	}

	if err := applyRange(r.db.Model(&affiliatedomain.Profile{}).Where("deleted_at IS NULL")).Count(&snapshot.TotalProfiles).Error; err != nil {
		return snapshot, err
	}
	if err := applyRange(r.db.Model(&affiliatedomain.Profile{}).
		Where("deleted_at IS NULL AND status = ?", constants.AffiliateProfileStatusActive)).
		Count(&snapshot.ActiveProfiles).Error; err != nil {
		return snapshot, err
	}

	var commissionRows []struct {
		Status string
		Total  decimal.Decimal
	}
	if err := applyRange(r.db.Model(&affiliatedomain.Commission{}).Where("deleted_at IS NULL")).
		Select("status, COALESCE(SUM(commission_amount), 0) AS total").
		Group("status").
		Scan(&commissionRows).Error; err != nil {
		return snapshot, err
	}
	for _, row := range commissionRows {
		total := row.Total.Round(2)
		if row.Status != constants.AffiliateCommissionStatusRejected {
			snapshot.TotalCommission = snapshot.TotalCommission.Add(total)
		}
		switch row.Status {
		case constants.AffiliateCommissionStatusPendingConfirm:
			snapshot.PendingCommission = snapshot.PendingCommission.Add(total)
		case constants.AffiliateCommissionStatusAvailable:
			snapshot.AvailableCommission = snapshot.AvailableCommission.Add(total)
		case constants.AffiliateCommissionStatusWithdrawn:
			snapshot.WithdrawnCommission = snapshot.WithdrawnCommission.Add(total)
		}
	}

	// 已绑定待审核提现的 available 佣金已被冻结，不能再次算作可提现。
	var boundAvailable struct {
		Total decimal.Decimal
	}
	if err := applyRange(r.db.Model(&affiliatedomain.Commission{}).
		Where("deleted_at IS NULL AND status = ? AND withdraw_request_id IS NOT NULL",
			constants.AffiliateCommissionStatusAvailable)).
		Select("COALESCE(SUM(commission_amount), 0) AS total").
		Scan(&boundAvailable).Error; err != nil {
		return snapshot, err
	}
	snapshot.AvailableCommission = snapshot.AvailableCommission.Sub(boundAvailable.Total).Round(2)
	if snapshot.AvailableCommission.LessThan(decimal.Zero) {
		snapshot.AvailableCommission = decimal.Zero
	}

	var pendingRefundRow struct {
		Total decimal.Decimal
	}
	if err := applyRange(r.db.Model(&affiliatedomain.Commission{}).
		Where("deleted_at IS NULL AND pending_refund_amount > 0")).
		Select("COALESCE(SUM(pending_refund_amount), 0) AS total").
		Scan(&pendingRefundRow).Error; err != nil {
		return snapshot, err
	}
	snapshot.PendingRefundAmount = pendingRefundRow.Total.Round(2)
	if err := applyRange(r.db.Model(&affiliatedomain.Commission{}).
		Where("deleted_at IS NULL AND pending_refund_amount > 0")).
		Distinct("withdraw_request_id").
		Count(&snapshot.PendingRefundCount).Error; err != nil {
		return snapshot, err
	}

	var withdrawRows []struct {
		Status string
		Total  decimal.Decimal
		Count  int64
	}
	if err := applyRange(r.db.Model(&affiliatedomain.WithdrawRequest{}).Where("deleted_at IS NULL")).
		Select("status, COALESCE(SUM(CASE WHEN debit_amount > 0 THEN debit_amount ELSE amount END), 0) AS total, COUNT(*) AS count").
		Group("status").
		Scan(&withdrawRows).Error; err != nil {
		return snapshot, err
	}
	for _, row := range withdrawRows {
		switch row.Status {
		case constants.AffiliateWithdrawStatusPendingReview:
			snapshot.PendingWithdrawAmount = row.Total.Round(2)
			snapshot.PendingWithdrawCount = row.Count
		case constants.AffiliateWithdrawStatusPaid:
			snapshot.PaidWithdrawAmount = row.Total.Round(2)
		}
	}

	if err := applyRange(r.db.Model(&affiliatedomain.Click{}).
		Where("status = ? OR status = ''", affiliatedomain.ClickStatusRecorded)).
		Count(&snapshot.ClickCount).Error; err != nil {
		return snapshot, err
	}
	if err := applyRange(r.db.Model(&affiliatedomain.Commission{}).
		Where("deleted_at IS NULL AND status <> ?", constants.AffiliateCommissionStatusRejected)).
		Distinct("order_id").
		Count(&snapshot.ValidOrderCount).Error; err != nil {
		return snapshot, err
	}
	snapshot.TotalCommission = snapshot.TotalCommission.Round(2)
	return snapshot, nil
}

// GetProfileStatsBatch 批量汇总推广用户统计
func (r *Store) GetProfileStatsBatch(profileIDs []uint) (map[uint]affiliatecontract.ProfileStatsAggregate, error) {
	result := make(map[uint]affiliatecontract.ProfileStatsAggregate, len(profileIDs))
	if len(profileIDs) == 0 {
		return result, nil
	}

	for _, id := range profileIDs {
		if id == 0 {
			continue
		}
		result[id] = affiliatecontract.ProfileStatsAggregate{
			PendingCommission:   decimal.Zero,
			AvailableCommission: decimal.Zero,
			WithdrawnCommission: decimal.Zero,
		}
	}

	var clickRows []struct {
		AffiliateProfileID uint  `gorm:"column:affiliate_profile_id"`
		Total              int64 `gorm:"column:total"`
	}
	if err := r.db.Model(&affiliatedomain.Click{}).
		Select("affiliate_profile_id, COUNT(*) AS total").
		Where("affiliate_profile_id IN ? AND (status = ? OR status = '')",
			profileIDs, affiliatedomain.ClickStatusRecorded).
		Group("affiliate_profile_id").
		Scan(&clickRows).Error; err != nil {
		return nil, err
	}
	for _, row := range clickRows {
		item := result[row.AffiliateProfileID]
		item.ClickCount = row.Total
		result[row.AffiliateProfileID] = item
	}

	var validRows []struct {
		AffiliateProfileID uint  `gorm:"column:affiliate_profile_id"`
		Total              int64 `gorm:"column:total"`
	}
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Select("affiliate_profile_id, COUNT(DISTINCT order_id) AS total").
		Where("affiliate_profile_id IN ? AND status <> ? AND deleted_at IS NULL", profileIDs, constants.AffiliateCommissionStatusRejected).
		Group("affiliate_profile_id").
		Scan(&validRows).Error; err != nil {
		return nil, err
	}
	for _, row := range validRows {
		item := result[row.AffiliateProfileID]
		item.ValidOrderCount = row.Total
		result[row.AffiliateProfileID] = item
	}

	var pendingRows []struct {
		AffiliateProfileID uint            `gorm:"column:affiliate_profile_id"`
		Total              decimal.Decimal `gorm:"column:total"`
	}
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Select("affiliate_profile_id, COALESCE(SUM(commission_amount), 0) AS total").
		Where("affiliate_profile_id IN ? AND status = ? AND deleted_at IS NULL", profileIDs, constants.AffiliateCommissionStatusPendingConfirm).
		Group("affiliate_profile_id").
		Scan(&pendingRows).Error; err != nil {
		return nil, err
	}
	for _, row := range pendingRows {
		item := result[row.AffiliateProfileID]
		item.PendingCommission = row.Total.Round(2)
		result[row.AffiliateProfileID] = item
	}

	var availableRows []struct {
		AffiliateProfileID uint            `gorm:"column:affiliate_profile_id"`
		Total              decimal.Decimal `gorm:"column:total"`
	}
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Select("affiliate_profile_id, COALESCE(SUM(commission_amount), 0) AS total").
		Where("affiliate_profile_id IN ? AND status = ? AND withdraw_request_id IS NULL AND deleted_at IS NULL",
			profileIDs,
			constants.AffiliateCommissionStatusAvailable,
		).
		Group("affiliate_profile_id").
		Scan(&availableRows).Error; err != nil {
		return nil, err
	}
	for _, row := range availableRows {
		item := result[row.AffiliateProfileID]
		item.AvailableCommission = row.Total.Round(2)
		result[row.AffiliateProfileID] = item
	}

	var withdrawnRows []struct {
		AffiliateProfileID uint            `gorm:"column:affiliate_profile_id"`
		Total              decimal.Decimal `gorm:"column:total"`
	}
	if err := r.db.Model(&affiliatedomain.Commission{}).
		Select("affiliate_profile_id, COALESCE(SUM(commission_amount), 0) AS total").
		Where("affiliate_profile_id IN ? AND status = ? AND deleted_at IS NULL", profileIDs, constants.AffiliateCommissionStatusWithdrawn).
		Group("affiliate_profile_id").
		Scan(&withdrawnRows).Error; err != nil {
		return nil, err
	}
	for _, row := range withdrawnRows {
		item := result[row.AffiliateProfileID]
		item.WithdrawnCommission = row.Total.Round(2)
		result[row.AffiliateProfileID] = item
	}

	return result, nil
}

func applyPagination(query *gorm.DB, page, pageSize int) *gorm.DB {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return query.Offset((page - 1) * pageSize).Limit(pageSize)
}

var _ affiliatecontract.Store = (*Store)(nil)
