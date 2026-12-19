package application

import (
	"encoding/json"
	"strings"
	"time"

	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// Service 活动价服务。
type Service struct {
	promotionRepo promotioncontract.Repository
}

// NewService 创建活动价服务。
func NewService(promotionRepo promotioncontract.Repository) *Service {
	return &Service{promotionRepo: promotionRepo}
}

func (s *Service) repo() promotioncontract.Repository {
	if s.promotionRepo == nil {
		return nil
	}
	return s.promotionRepo
}

func decodeScopeSKUIDs(raw string) map[uint]struct{} {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	var ids []uint
	if err := json.Unmarshal([]byte(trimmed), &ids); err != nil || len(ids) == 0 {
		return nil
	}
	out := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id > 0 {
			out[id] = struct{}{}
		}
	}
	return out
}

func promotionMatchesSKU(p *promotiondomain.Promotion, skuID uint) bool {
	ids := decodeScopeSKUIDs(p.ScopeSKUIDs)
	if len(ids) == 0 {
		return true
	}
	if skuID == 0 {
		return false
	}
	_, ok := ids[skuID]
	return ok
}

// GetProductPromotions 获取商品所有有效活动规则（用于前端展示）
func (s *Service) GetProductPromotions(productID uint) ([]promotiondomain.Promotion, error) {
	return s.repo().GetAllActiveByProduct(productID, time.Now())
}

// ApplyPromotion 应用活动价规则（支持阶梯匹配），兼容商品列表/详情等旧调用。
// 未指定规格时仅匹配不限制规格的活动，避免把指定规格的专享价误用到其他规格。
func (s *Service) ApplyPromotion(product *productdomain.Product, quantity int) (*promotiondomain.Promotion, money.Amount, error) {
	if product == nil {
		return nil, money.Amount{}, promotioncontract.ErrInvalid
	}
	return s.resolvePromotion(product, 0, quantity, 0, false, time.Now())
}

// ApplyPromotionForSKU 按指定规格计算展示/购物车活动价（不校验用户限购与名额）。
func (s *Service) ApplyPromotionForSKU(product *productdomain.Product, skuID uint, quantity int) (*promotiondomain.Promotion, money.Amount, error) {
	if product == nil {
		return nil, money.Amount{}, promotioncontract.ErrInvalid
	}
	return s.resolvePromotion(product, skuID, quantity, 0, false, time.Now())
}

// ResolvePromotion 按 SKU 与用户校验活动价；userID>0 时校验每日/累计限购，所有角色均校验每单/总名额。
// 返回的活动价可能为 nil（未命中）。命中规则超限返回 *QuotaError。
func (s *Service) ResolvePromotion(product *productdomain.Product, skuID uint, quantity int, userID uint, now time.Time) (*promotiondomain.Promotion, money.Amount, error) {
	if product == nil {
		return nil, money.Amount{}, promotioncontract.ErrInvalid
	}
	return s.resolvePromotion(product, skuID, quantity, userID, true, now)
}

func (s *Service) resolvePromotion(product *productdomain.Product, skuID uint, quantity int, userID uint, enforceLimits bool, now time.Time) (*promotiondomain.Promotion, money.Amount, error) {
	if product == nil || quantity <= 0 {
		return nil, money.Amount{}, promotioncontract.ErrInvalid
	}
	if s.repo() == nil {
		return nil, product.PriceAmount, nil
	}
	promotions, err := s.repo().GetAllActiveByProduct(product.ID, now)
	if err != nil {
		return nil, money.Amount{}, err
	}
	if len(promotions) == 0 {
		return nil, product.PriceAmount, nil
	}
	subtotal := product.PriceAmount.Decimal.Mul(decimal.NewFromInt(int64(quantity)))
	var matched *promotiondomain.Promotion
	for i := len(promotions) - 1; i >= 0; i-- {
		p := &promotions[i]
		if strings.ToLower(strings.TrimSpace(p.ScopeType)) != constants.ScopeTypeProduct {
			continue
		}
		if !promotionMatchesSKU(p, skuID) {
			continue
		}
		if p.MinAmount.Decimal.LessThanOrEqual(decimal.Zero) || subtotal.Cmp(p.MinAmount.Decimal) >= 0 {
			matched = p
			break
		}
	}
	if matched == nil {
		return nil, product.PriceAmount, nil
	}
	if enforceLimits {
		if matched.TotalQuota > 0 && matched.LockedQuantity+matched.SoldQuantity >= matched.TotalQuota {
			return nil, money.Amount{}, promotioncontract.NewSoldOut(matched, matched.LockedQuantity+matched.SoldQuantity)
		}
		if matched.PerOrderLimit > 0 && quantity > matched.PerOrderLimit {
			return nil, money.Amount{}, promotioncontract.NewLimitExceeded(matched, "per_order", matched.PerOrderLimit, 0)
		}
		if userID > 0 && s.repo() != nil {
			if matched.PerUserTotalLimit > 0 {
				used, err := s.repo().GetUserCounter(matched.ID, userID, promotiondomain.TotalPeriodKey())
				if err != nil {
					return nil, money.Amount{}, err
				}
				if used+quantity > matched.PerUserTotalLimit {
					return nil, money.Amount{}, promotioncontract.NewLimitExceeded(matched, "total_per_user", matched.PerUserTotalLimit, used)
				}
			}
			if matched.DailyLimit > 0 {
				used, err := s.repo().GetUserCounter(matched.ID, userID, promotiondomain.DailyPeriodKey(promotiondomain.StatDate(now)))
				if err != nil {
					return nil, money.Amount{}, err
				}
				if used+quantity > matched.DailyLimit {
					return nil, money.Amount{}, promotioncontract.NewLimitExceeded(matched, "daily", matched.DailyLimit, used)
				}
			}
		}
	}
	unitPrice, err := s.calculateUnitPrice(product.PriceAmount, matched)
	if err != nil {
		return nil, money.Amount{}, err
	}
	return matched, unitPrice, nil
}

func (s *Service) calculateUnitPrice(base money.Amount, promotion *promotiondomain.Promotion) (money.Amount, error) {
	value := promotion.Value.Decimal
	if value.LessThanOrEqual(decimal.Zero) {
		return money.Amount{}, promotioncontract.ErrInvalid
	}
	switch strings.ToLower(strings.TrimSpace(promotion.Type)) {
	case constants.PromotionTypeFixed:
		discounted := base.Decimal.Sub(value)
		if discounted.LessThan(decimal.Zero) {
			discounted = decimal.Zero
		}
		return money.FromDecimal(discounted), nil
	case constants.PromotionTypePercent:
		percent := decimal.NewFromInt(100).Sub(value)
		if percent.LessThan(decimal.Zero) {
			percent = decimal.Zero
		}
		discounted := base.Decimal.Mul(percent).Div(decimal.NewFromInt(100))
		return money.FromDecimal(discounted), nil
	case constants.PromotionTypeSpecialPrice:
		return money.FromDecimal(value), nil
	default:
		return money.Amount{}, promotioncontract.ErrInvalid
	}
}
