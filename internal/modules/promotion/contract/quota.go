package contract

import (
	"fmt"

	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
)

// QuotaError 携带限购/名额冲突上下文，供 HTTP 层输出机器可读错误码与提示。
type QuotaError struct {
	Kind        error
	PromotionID uint
	Name        string
	Period      string
	Limit       int
	Used        int
	Remaining   int
	ProductID   uint
	SKUID       uint
}

func (e *QuotaError) Error() string {
	if e == nil {
		return ""
	}
	return fmt.Sprintf("%s: promotion=%d period=%s limit=%d used=%d remaining=%d", e.Kind, e.PromotionID, e.Period, e.Limit, e.Used, e.Remaining)
}

func (e *QuotaError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Kind
}

func NewLimitExceeded(p *promotiondomain.Promotion, period string, limit, used int) error {
	remaining := limit - used
	if remaining < 0 {
		remaining = 0
	}
	return &QuotaError{Kind: ErrActivityLimitExceeded, PromotionID: p.ID, Name: p.Name, Period: period, Limit: limit, Used: used, Remaining: remaining}
}

func NewSoldOut(p *promotiondomain.Promotion, used int) error {
	remaining := 0
	if p.TotalQuota > 0 {
		if r := p.TotalQuota - used; r > 0 {
			remaining = r
		}
	}
	return &QuotaError{Kind: ErrActivitySoldOut, PromotionID: p.ID, Name: p.Name, Period: "total", Limit: p.TotalQuota, Used: used, Remaining: remaining}
}
