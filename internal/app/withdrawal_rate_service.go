package app

import (
	"context"

	withdrawalapp "github.com/dujiao-next/internal/modules/withdrawal"
)

// withdrawalRateService 只负责在后台预热并定时刷新提现汇率，让用户读路径始终命中内存快照。
type withdrawalRateService struct {
	withdrawal *withdrawalapp.Service
}

func NewWithdrawalRateService(withdrawal *withdrawalapp.Service) Service {
	return &withdrawalRateService{withdrawal: withdrawal}
}

func (s *withdrawalRateService) Name() string {
	return "withdrawal-rate"
}

func (s *withdrawalRateService) Start(ctx context.Context) error {
	if s == nil || s.withdrawal == nil {
		<-ctx.Done()
		return nil
	}
	s.withdrawal.StartRateRefresh(ctx)
	<-ctx.Done()
	return nil
}

func (s *withdrawalRateService) Stop(ctx context.Context) error {
	return nil
}
