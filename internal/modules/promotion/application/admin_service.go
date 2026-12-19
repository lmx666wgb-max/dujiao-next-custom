package application

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// AdminService 活动价管理服务。
type AdminService struct {
	repo promotioncontract.Repository
}

// NewAdminService 创建活动价管理服务。
func NewAdminService(repo promotioncontract.Repository) *AdminService {
	return &AdminService{repo: repo}
}

// CreatePromotionInput 创建活动价输入
type CreatePromotionInput struct {
	Name              string
	Type              string
	ScopeRefID        uint
	Value             money.Amount
	MinAmount         money.Amount
	StartsAt          *time.Time
	EndsAt            *time.Time
	IsActive          *bool
	ScopeSKUIDs       string
	PerOrderLimit     int
	DailyLimit        int
	PerUserTotalLimit int
	TotalQuota        int
	AllowCouponStack  *bool
}

// UpdatePromotionInput 更新活动价输入
type UpdatePromotionInput struct {
	Name              string
	Type              string
	ScopeRefID        uint
	Value             money.Amount
	MinAmount         money.Amount
	StartsAt          *time.Time
	EndsAt            *time.Time
	IsActive          *bool
	ScopeSKUIDs       string
	PerOrderLimit     int
	DailyLimit        int
	PerUserTotalLimit int
	TotalQuota        int
	AllowCouponStack  *bool
}

// Create 创建活动价
func (s *AdminService) Create(input CreatePromotionInput) (*promotiondomain.Promotion, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, promotioncontract.ErrInvalid
	}
	if input.ScopeRefID == 0 {
		return nil, promotioncontract.ErrInvalid
	}
	promotionType := strings.ToLower(strings.TrimSpace(input.Type))
	if promotionType != constants.PromotionTypeFixed && promotionType != constants.PromotionTypePercent && promotionType != constants.PromotionTypeSpecialPrice {
		return nil, promotioncontract.ErrInvalid
	}
	if input.Value.Decimal.LessThanOrEqual(decimal.Zero) {
		return nil, promotioncontract.ErrInvalid
	}
	if promotionType == constants.PromotionTypePercent && input.Value.Decimal.GreaterThan(decimal.NewFromInt(100)) {
		return nil, promotioncontract.ErrInvalid
	}
	if input.StartsAt != nil && input.EndsAt != nil && input.EndsAt.Before(*input.StartsAt) {
		return nil, promotioncontract.ErrInvalid
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	allowCouponStack := true
	if input.AllowCouponStack != nil {
		allowCouponStack = *input.AllowCouponStack
	}
	if input.PerOrderLimit < 0 || input.DailyLimit < 0 || input.PerUserTotalLimit < 0 || input.TotalQuota < 0 {
		return nil, promotioncontract.ErrPromotionQuotaInvalid
	}

	promotion := &promotiondomain.Promotion{
		Name:              name,
		ScopeType:         constants.ScopeTypeProduct,
		ScopeRefID:        input.ScopeRefID,
		Type:              promotionType,
		Value:             input.Value,
		MinAmount:         input.MinAmount,
		StartsAt:          input.StartsAt,
		EndsAt:            input.EndsAt,
		IsActive:          isActive,
		ScopeSKUIDs:       strings.TrimSpace(input.ScopeSKUIDs),
		PerOrderLimit:     input.PerOrderLimit,
		DailyLimit:        input.DailyLimit,
		PerUserTotalLimit: input.PerUserTotalLimit,
		TotalQuota:        input.TotalQuota,
		AllowCouponStack:  allowCouponStack,
	}

	if isActive && hasActivityLimits(promotion) {
		if err := s.ensureNoLimitOverlap(promotion, 0); err != nil {
			return nil, err
		}
	}

	if err := s.repo.Create(promotion); err != nil {
		return nil, err
	}
	return promotion, nil
}

// Update 更新活动价
func (s *AdminService) Update(id uint, input UpdatePromotionInput) (*promotiondomain.Promotion, error) {
	if id == 0 {
		return nil, promotioncontract.ErrInvalid
	}
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, promotioncontract.ErrNotFound
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, promotioncontract.ErrInvalid
	}
	if input.ScopeRefID == 0 {
		return nil, promotioncontract.ErrInvalid
	}
	promotionType := strings.ToLower(strings.TrimSpace(input.Type))
	if promotionType != constants.PromotionTypeFixed && promotionType != constants.PromotionTypePercent && promotionType != constants.PromotionTypeSpecialPrice {
		return nil, promotioncontract.ErrInvalid
	}
	if input.Value.Decimal.LessThanOrEqual(decimal.Zero) {
		return nil, promotioncontract.ErrInvalid
	}
	if promotionType == constants.PromotionTypePercent && input.Value.Decimal.GreaterThan(decimal.NewFromInt(100)) {
		return nil, promotioncontract.ErrInvalid
	}
	if input.StartsAt != nil && input.EndsAt != nil && input.EndsAt.Before(*input.StartsAt) {
		return nil, promotioncontract.ErrInvalid
	}

	isActive := existing.IsActive
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	existing.Name = name
	existing.ScopeType = constants.ScopeTypeProduct
	existing.ScopeRefID = input.ScopeRefID
	existing.Type = promotionType
	existing.Value = input.Value
	existing.MinAmount = input.MinAmount
	existing.StartsAt = input.StartsAt
	existing.EndsAt = input.EndsAt
	existing.IsActive = isActive
	if input.PerOrderLimit < 0 || input.DailyLimit < 0 || input.PerUserTotalLimit < 0 || input.TotalQuota < 0 {
		return nil, promotioncontract.ErrPromotionQuotaInvalid
	}
	if input.TotalQuota > 0 && input.TotalQuota < existing.LockedQuantity+existing.SoldQuantity {
		return nil, promotioncontract.ErrPromotionQuotaInvalid
	}
	existing.ScopeSKUIDs = strings.TrimSpace(input.ScopeSKUIDs)
	existing.PerOrderLimit = input.PerOrderLimit
	existing.DailyLimit = input.DailyLimit
	existing.PerUserTotalLimit = input.PerUserTotalLimit
	existing.TotalQuota = input.TotalQuota
	if input.AllowCouponStack != nil {
		existing.AllowCouponStack = *input.AllowCouponStack
	}

	if existing.IsActive && hasActivityLimits(existing) {
		if err := s.ensureNoLimitOverlap(existing, existing.ID); err != nil {
			return nil, err
		}
	}

	if err := s.repo.Update(existing); err != nil {
		return nil, promotioncontract.ErrUpdateFailed
	}
	return existing, nil
}

// Delete 删除活动价
func (s *AdminService) Delete(id uint) error {
	if id == 0 {
		return promotioncontract.ErrInvalid
	}
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}
	if existing == nil {
		return promotioncontract.ErrNotFound
	}
	if err := s.repo.Delete(id); err != nil {
		return promotioncontract.ErrDeleteFailed
	}
	return nil
}

// List 获取活动价列表
func (s *AdminService) List(filter promotioncontract.ListFilter) ([]promotiondomain.Promotion, int64, error) {
	return s.repo.List(filter)
}

// ListUsages 查询活动使用记录。
func (s *AdminService) ListUsages(filter promotioncontract.UsageListFilter) ([]promotiondomain.PromotionOrderUsage, int64, error) {
	return s.repo.ListUsages(filter)
}

// GetByID 查询活动详情。
func (s *AdminService) GetByID(id uint) (*promotiondomain.Promotion, error) {
	return s.repo.GetByID(id)
}

func hasActivityLimits(p *promotiondomain.Promotion) bool {
	return p != nil && (p.PerOrderLimit > 0 || p.DailyLimit > 0 || p.PerUserTotalLimit > 0 || p.TotalQuota > 0)
}

func rangesOverlap(aStart, aEnd, bStart, bEnd *time.Time) bool {
	if aEnd != nil && bStart != nil && aEnd.Before(*bStart) {
		return false
	}
	if bEnd != nil && aStart != nil && bEnd.Before(*aStart) {
		return false
	}
	return true
}

func skuScopesOverlap(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" || a == b {
		return true
	}
	var as, bs []uint
	if json.Unmarshal([]byte(a), &as) != nil || json.Unmarshal([]byte(b), &bs) != nil {
		return true
	}
	set := make(map[uint]struct{}, len(as))
	for _, id := range as {
		set[id] = struct{}{}
	}
	for _, id := range bs {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

func (s *AdminService) ensureNoLimitOverlap(candidate *promotiondomain.Promotion, excludeID uint) error {
	if s.repo == nil || candidate == nil {
		return nil
	}
	all, _, err := s.repo.List(promotioncontract.ListFilter{ScopeRefID: candidate.ScopeRefID, Page: 1, PageSize: 1000})
	if err != nil {
		return err
	}
	for i := range all {
		other := &all[i]
		if other.ID == excludeID || other.ID == 0 || !other.IsActive || !hasActivityLimits(other) {
			continue
		}
		if !skuScopesOverlap(candidate.ScopeSKUIDs, other.ScopeSKUIDs) {
			continue
		}
		if rangesOverlap(candidate.StartsAt, candidate.EndsAt, other.StartsAt, other.EndsAt) {
			return promotioncontract.ErrPromotionTimeOverlap
		}
	}
	return nil
}
