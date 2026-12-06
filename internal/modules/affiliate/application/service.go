package application

import (
	"time"

	"github.com/dujiao-next/internal/logger"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	"github.com/dujiao-next/internal/modules/withdrawal"
)

const (
	affiliateCodeLength        = 8
	affiliateSplitTypePrefix   = "sp"
	affiliateAttributionWindow = 30 * 24 * time.Hour
	affiliateClickDedupeWindow = 10 * time.Minute
	affiliateClickRateWindow   = 10 * time.Minute
	affiliateIPClickLimit      = 30
	affiliateVisitorClickLimit = 20
)

// Notifier 是推广返利关键事件的通知端口，便于容器注入通知中心。
type Notifier interface {
	Notify(eventType, bizType string, bizID uint, data map[string]interface{}) error
}

// Service 推广返利业务服务
type Service struct {
	repo        affiliatecontract.Store
	userRepo    usercontract.Store
	orderRepo   affiliatecontract.OrderReader
	productRepo affiliatecontract.ProductReader
	skuRepo     affiliatecontract.SKUReader
	settings    affiliatecontract.SettingsReader
	notifier    Notifier
	withdrawals *withdrawal.Service
}

// NewService 创建推广返利服务
func NewService(
	repo affiliatecontract.Store,
	userRepo usercontract.Store,
	orderRepo affiliatecontract.OrderReader,
	productRepo affiliatecontract.ProductReader,
	skuRepo affiliatecontract.SKUReader,
	settings affiliatecontract.SettingsReader,
) *Service {
	return &Service{
		repo:        repo,
		userRepo:    userRepo,
		orderRepo:   orderRepo,
		productRepo: productRepo,
		skuRepo:     skuRepo,
		settings:    settings,
	}
}

// SetNotifier 注入通知端口；未注入时关键事件静默跳过。
func (s *Service) SetNotifier(notifier Notifier) {
	if s != nil {
		s.notifier = notifier
	}
}

// SetWithdrawalService 注入统一提现策略；未注入时保留旧版推广设置行为。
func (s *Service) SetWithdrawalService(service *withdrawal.Service) {
	if s != nil && service != nil {
		s.withdrawals = service
	}
}

func (s *Service) notify(eventType, bizType string, bizID uint, data map[string]interface{}) {
	if s == nil || s.notifier == nil {
		return
	}
	if err := s.notifier.Notify(eventType, bizType, bizID, data); err != nil {
		logger.Warnw("affiliate_notify_failed", "event_type", eventType, "biz_id", bizID, "error", err)
	}
}
