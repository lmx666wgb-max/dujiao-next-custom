package integrationtest

import (
	"errors"
	"fmt"
	"testing"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

func TestTrackClickArchivesDuplicatesAndVisitorRateLimit(t *testing.T) {
	svc, db, _ := newStage3Service(t, true)
	promoter := createAffiliateTestUser(t, db, "stage3b-click@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "STG3BCLK", constants.AffiliateProfileStatusActive)

	first, err := svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: profile.AffiliateCode,
		VisitorKey:    "visitor-stage3b",
		LandingPath:   "/product/1?from=telegram",
		ClientIP:      "203.0.113.10",
	})
	if err != nil || !first {
		t.Fatalf("first click = %v, err = %v", first, err)
	}
	var firstRecord affiliatedomain.Click
	if err := db.Where("visitor_key = ?", "visitor-stage3b").Order("id ASC").First(&firstRecord).Error; err != nil {
		t.Fatalf("load first click: %v", err)
	}
	if firstRecord.LandingPath != "/product/1" {
		t.Fatalf("landing path = %q, want /product/1", firstRecord.LandingPath)
	}
	if firstRecord.Status != affiliatedomain.ClickStatusRecorded {
		t.Fatalf("first click status = %q, want recorded", firstRecord.Status)
	}
	duplicated, err := svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: profile.AffiliateCode,
		VisitorKey:    "visitor-stage3b",
		LandingPath:   "/product/1?from=other",
		ClientIP:      "203.0.113.10",
	})
	if err != nil || !duplicated {
		t.Fatalf("duplicate click = %v, err = %v", duplicated, err)
	}

	for i := 2; i <= 20; i++ {
		if _, err := svc.TrackClick(affiliateapp.TrackClickInput{
			AffiliateCode: profile.AffiliateCode,
			VisitorKey:    "visitor-stage3b",
			LandingPath:   fmt.Sprintf("/product/%d", i),
			ClientIP:      "203.0.113.10",
		}); err != nil {
			t.Fatalf("click %d: %v", i, err)
		}
	}
	if _, err := svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: profile.AffiliateCode,
		VisitorKey:    "visitor-stage3b",
		LandingPath:   "/product/limited",
		ClientIP:      "203.0.113.10",
	}); err != nil {
		t.Fatalf("rate limited click: %v", err)
	}

	var recorded, archived int64
	if err := db.Model(&affiliatedomain.Click{}).Where("status = ?", affiliatedomain.ClickStatusRecorded).Count(&recorded).Error; err != nil {
		t.Fatalf("count recorded: %v", err)
	}
	if err := db.Model(&affiliatedomain.Click{}).Where("status <> ?", affiliatedomain.ClickStatusRecorded).Count(&archived).Error; err != nil {
		t.Fatalf("count archived: %v", err)
	}
	if recorded != 20 {
		t.Fatalf("recorded = %d, want 20", recorded)
	}
	if archived < 2 {
		t.Fatalf("archived = %d, want >= 2", archived)
	}
}

type captureNotifier struct {
	events []string
	data   []map[string]interface{}
}

func (n *captureNotifier) Notify(eventType, bizType string, bizID uint, data map[string]interface{}) error {
	n.events = append(n.events, eventType)
	n.data = append(n.data, data)
	return nil
}

func TestWithdrawNotificationsAreEmitted(t *testing.T) {
	svc, db, _ := newStage3Service(t, true)
	if err := db.AutoMigrate(&affiliatedomain.WithdrawRequest{}); err != nil {
		t.Fatalf("migrate withdraw: %v", err)
	}
	promoter := createAffiliateTestUser(t, db, "stage3b-notify@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "STG3BNOTI", constants.AffiliateProfileStatusActive)
	commission := affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            701,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
		RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
		Status:             constants.AffiliateCommissionStatusAvailable,
	}
	if err := db.Create(&commission).Error; err != nil {
		t.Fatalf("seed commission: %v", err)
	}
	notifier := &captureNotifier{}
	svc.SetNotifier(notifier)

	withdraw, err := svc.ApplyWithdraw(promoter.ID, affiliateapp.WithdrawApplyInput{
		Amount:  decimal.NewFromInt(20),
		Channel: "usdt",
		Account: "acct",
	})
	if err != nil {
		t.Fatalf("apply withdraw: %v", err)
	}
	if len(notifier.events) != 1 || notifier.events[0] != constants.NotificationEventAffiliateWithdrawRequested {
		t.Fatalf("events after apply = %v", notifier.events)
	}
	if _, err := svc.ReviewWithdraw(1, withdraw.ID, constants.AffiliateWithdrawActionReject, "资料不完整"); err != nil {
		t.Fatalf("reject withdraw: %v", err)
	}
	if len(notifier.events) != 2 || notifier.events[1] != constants.NotificationEventAffiliateWithdrawReviewed {
		t.Fatalf("events after review = %v", notifier.events)
	}
	if notifier.data[1]["status"] != constants.AffiliateWithdrawStatusRejected || notifier.data[1]["reject_reason"] != "资料不完整" {
		t.Fatalf("review notification data = %+v", notifier.data[1])
	}
}

func TestWithdrawPaidIgnoresPendingRefund(t *testing.T) {
	svc, db, store := newStage3Service(t, true)
	if err := db.AutoMigrate(&affiliatedomain.WithdrawRequest{}); err != nil {
		t.Fatalf("migrate withdraw: %v", err)
	}
	promoter := createAffiliateTestUser(t, db, "stage3b-paid@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "STG3BPAY", constants.AffiliateProfileStatusActive)
	withdraw := affiliatedomain.WithdrawRequest{
		AffiliateProfileID: profile.ID,
		Amount:             money.FromDecimal(decimal.NewFromInt(20)),
		Channel:            "usdt",
		Account:            "acct",
		Status:             constants.AffiliateWithdrawStatusPendingReview,
	}
	if err := db.Create(&withdraw).Error; err != nil {
		t.Fatalf("seed withdraw: %v", err)
	}
	commission := affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            602,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
		RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
		Status:             constants.AffiliateCommissionStatusAvailable,
		WithdrawRequestID:  &withdraw.ID,
	}
	if err := db.Create(&commission).Error; err != nil {
		t.Fatalf("seed commission: %v", err)
	}
	order := &orderdomain.Order{
		ID:             602,
		Status:         constants.OrderStatusRefunded,
		TotalAmount:    money.FromDecimal(decimal.NewFromInt(100)),
		RefundedAmount: money.FromDecimal(decimal.NewFromInt(100)),
	}
	if err := svc.HandleOrderRefunded(store, order, decimal.NewFromInt(100), decimal.Zero, "stage3b_refund"); err != nil {
		t.Fatalf("HandleOrderRefunded: %v", err)
	}
	if _, err := svc.ReviewWithdraw(1, withdraw.ID, constants.AffiliateWithdrawActionPay, ""); err != nil {
		t.Fatalf("pay withdraw: %v", err)
	}
	var paid affiliatedomain.Commission
	if err := db.First(&paid, commission.ID).Error; err != nil {
		t.Fatalf("reload paid commission: %v", err)
	}
	if paid.Status != constants.AffiliateCommissionStatusWithdrawn || paid.CommissionAmount.String() != "20.00" {
		t.Fatalf("paid commission = %+v, want withdrawn with amount 20.00", paid)
	}
	if paid.PendingRefundAmount.String() != "0.00" || paid.PendingRefundBaseAmount.String() != "0.00" {
		t.Fatalf("pending refund not cleared after pay: amount=%s base=%s", paid.PendingRefundAmount.String(), paid.PendingRefundBaseAmount.String())
	}
}

func TestWithdrawPendingRefundSettlesOnReject(t *testing.T) {
	testCases := []struct {
		name           string
		refundAmount   int64
		wantCommission string
		wantBase       string
		wantStatus     string
		wantPending    string
	}{
		{name: "partial_refund", refundAmount: 40, wantCommission: "12.00", wantBase: "60.00", wantStatus: constants.AffiliateCommissionStatusAvailable, wantPending: "8.00"},
		{name: "full_refund", refundAmount: 100, wantCommission: "0.00", wantBase: "0.00", wantStatus: constants.AffiliateCommissionStatusRejected, wantPending: "20.00"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			svc, db, store := newStage3Service(t, true)
			if err := db.AutoMigrate(&affiliatedomain.WithdrawRequest{}); err != nil {
				t.Fatalf("migrate withdraw: %v", err)
			}
			promoter := createAffiliateTestUser(t, db, "stage3b-refund-"+tc.name+"@example.com")
			profile := createAffiliateTestProfile(t, db, promoter.ID, "STG3B"+tc.name, constants.AffiliateProfileStatusActive)

			withdraw := affiliatedomain.WithdrawRequest{
				AffiliateProfileID: profile.ID,
				Amount:             money.FromDecimal(decimal.NewFromInt(20)),
				Channel:            "usdt",
				Account:            "acct",
				Status:             constants.AffiliateWithdrawStatusPendingReview,
			}
			if err := db.Create(&withdraw).Error; err != nil {
				t.Fatalf("seed withdraw: %v", err)
			}
			commission := affiliatedomain.Commission{
				AffiliateProfileID: profile.ID,
				OrderID:            601,
				CommissionType:     constants.AffiliateCommissionTypeOrder,
				BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
				RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
				CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
				Status:             constants.AffiliateCommissionStatusAvailable,
				WithdrawRequestID:  &withdraw.ID,
			}
			if err := db.Create(&commission).Error; err != nil {
				t.Fatalf("seed commission: %v", err)
			}

			order := &orderdomain.Order{
				ID:             601,
				Status:         constants.OrderStatusRefunded,
				TotalAmount:    money.FromDecimal(decimal.NewFromInt(100)),
				RefundedAmount: money.FromDecimal(decimal.NewFromInt(tc.refundAmount)),
			}
			if err := svc.HandleOrderRefunded(store, order, decimal.NewFromInt(tc.refundAmount), decimal.Zero, "stage3b_refund"); err != nil {
				t.Fatalf("HandleOrderRefunded: %v", err)
			}

			var pending affiliatedomain.Commission
			if err := db.First(&pending, commission.ID).Error; err != nil {
				t.Fatalf("reload pending commission: %v", err)
			}
			if pending.PendingRefundAmount.String() != tc.wantPending {
				t.Fatalf("pending refund = %s, want %s", pending.PendingRefundAmount.String(), tc.wantPending)
			}

			if _, err := svc.ReviewWithdraw(1, withdraw.ID, constants.AffiliateWithdrawActionReject, ""); !errors.Is(err, affiliateapp.ErrWithdrawRejectReasonRequired) {
				t.Fatalf("empty reject reason err = %v, want ErrWithdrawRejectReasonRequired", err)
			}

			if _, err := svc.ReviewWithdraw(1, withdraw.ID, constants.AffiliateWithdrawActionReject, "订单退款，拒绝提现"); err != nil {
				t.Fatalf("reject withdraw: %v", err)
			}

			var settled affiliatedomain.Commission
			if err := db.First(&settled, commission.ID).Error; err != nil {
				t.Fatalf("reload settled commission: %v", err)
			}
			if settled.CommissionAmount.String() != tc.wantCommission || settled.BaseAmount.String() != tc.wantBase {
				t.Fatalf("settled amount=%s base=%s, want amount=%s base=%s", settled.CommissionAmount.String(), settled.BaseAmount.String(), tc.wantCommission, tc.wantBase)
			}
			if settled.Status != tc.wantStatus {
				t.Fatalf("settled status = %s, want %s", settled.Status, tc.wantStatus)
			}
			if settled.PendingRefundAmount.String() != "0.00" || settled.PendingRefundBaseAmount.String() != "0.00" {
				t.Fatalf("pending refund not cleared: amount=%s base=%s", settled.PendingRefundAmount.String(), settled.PendingRefundBaseAmount.String())
			}
			if settled.WithdrawRequestID != nil {
				t.Fatalf("withdraw link not cleared: %v", settled.WithdrawRequestID)
			}
		})
	}
}

func TestApplyWithdrawSplitsCommissionBase(t *testing.T) {
	svc, db, store := newStage3Service(t, true)
	if err := db.AutoMigrate(&affiliatedomain.WithdrawRequest{}); err != nil {
		t.Fatalf("migrate withdraw: %v", err)
	}
	promoter := createAffiliateTestUser(t, db, "stage3b-split@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "STG3BSPLIT", constants.AffiliateProfileStatusActive)
	commission := affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            801,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
		RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
		Status:             constants.AffiliateCommissionStatusAvailable,
	}
	if err := db.Create(&commission).Error; err != nil {
		t.Fatalf("seed commission: %v", err)
	}

	withdraw, err := svc.ApplyWithdraw(promoter.ID, affiliateapp.WithdrawApplyInput{
		Amount:  decimal.NewFromInt(10),
		Channel: "usdt",
		Account: "acct",
	})
	if err != nil {
		t.Fatalf("apply withdraw: %v", err)
	}

	var split []affiliatedomain.Commission
	if err := db.Where("affiliate_profile_id = ?", profile.ID).Order("id ASC").Find(&split).Error; err != nil {
		t.Fatalf("load split commissions: %v", err)
	}
	if len(split) != 2 {
		t.Fatalf("split rows = %d, want 2", len(split))
	}
	if split[0].CommissionAmount.String() != "10.00" || split[0].BaseAmount.String() != "50.00" ||
		split[1].CommissionAmount.String() != "10.00" || split[1].BaseAmount.String() != "50.00" {
		t.Fatalf("split amount/base = %s/%s and %s/%s, want 10.00/50.00 each",
			split[0].CommissionAmount.String(), split[0].BaseAmount.String(),
			split[1].CommissionAmount.String(), split[1].BaseAmount.String())
	}
	if total := split[0].BaseAmount.Decimal.Add(split[1].BaseAmount.Decimal).Round(2); !total.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("split base total = %s, want 100.00", total.String())
	}

	order := &orderdomain.Order{
		ID:             801,
		Status:         constants.OrderStatusPartiallyRefunded,
		TotalAmount:    money.FromDecimal(decimal.NewFromInt(100)),
		RefundedAmount: money.FromDecimal(decimal.NewFromInt(40)),
	}
	if err := svc.HandleOrderRefunded(store, order, decimal.NewFromInt(40), decimal.Zero, "stage3b_split_refund"); err != nil {
		t.Fatalf("HandleOrderRefunded: %v", err)
	}
	if _, err := svc.ReviewWithdraw(1, withdraw.ID, constants.AffiliateWithdrawActionReject, "订单退款，拒绝提现"); err != nil {
		t.Fatalf("reject withdraw: %v", err)
	}

	var settled []affiliatedomain.Commission
	if err := db.Where("affiliate_profile_id = ?", profile.ID).Order("id ASC").Find(&settled).Error; err != nil {
		t.Fatalf("load settled commissions: %v", err)
	}
	if len(settled) != 2 {
		t.Fatalf("settled rows = %d, want 2", len(settled))
	}
	totalCommission := decimal.Zero
	totalBase := decimal.Zero
	for _, row := range settled {
		totalCommission = totalCommission.Add(row.CommissionAmount.Decimal).Round(2)
		totalBase = totalBase.Add(row.BaseAmount.Decimal).Round(2)
		if row.WithdrawRequestID != nil {
			t.Fatalf("withdraw link not cleared on commission %d", row.ID)
		}
		if row.PendingRefundAmount.String() != "0.00" || row.PendingRefundBaseAmount.String() != "0.00" {
			t.Fatalf("pending refund not cleared on commission %d", row.ID)
		}
	}
	if !totalCommission.Equal(decimal.NewFromInt(12)) {
		t.Fatalf("settled commission total = %s, want 12.00", totalCommission.String())
	}
	if !totalBase.Equal(decimal.NewFromInt(60)) {
		t.Fatalf("settled base total = %s, want 60.00", totalBase.String())
	}
}
