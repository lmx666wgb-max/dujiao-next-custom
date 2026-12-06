package application

import (
	"context"
	"errors"
	"strings"
	"time"

	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/withdrawal"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// ApplyWithdraw 用户提交提现申请
func (s *Service) ApplyWithdraw(userID uint, input WithdrawApplyInput) (*affiliatedomain.WithdrawRequest, error) {
	if userID == 0 || s.repo == nil {
		return nil, ErrNotOpened
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return nil, err
	}
	if !setting.Enabled {
		return nil, ErrDisabled
	}

	profile, err := s.repo.GetProfileByUserID(userID)
	if err != nil {
		return nil, err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil, ErrNotOpened
	}
	if profile.WithdrawDisabled {
		return nil, ErrWithdrawRiskDisabled
	}
	// 提现金额必须是整数。非整数请求先计数，不做 Round，避免小数被静默吞掉。
	// 合法整数请求进入业务校验时清零连续计数（最低额、渠道、余额等失败不计为风控）。
	if !input.Amount.IsInteger() {
		risk, err := s.recordWithdrawRisk(profile, input.Amount)
		if err != nil {
			return nil, err
		}
		return nil, risk
	}
	if profile.WithdrawRiskStrikes > 0 {
		if err := s.resetWithdrawRisk(profile.ID); err != nil {
			return nil, err
		}
	}

	amount := input.Amount.Round(2)
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrWithdrawAmountInvalid
	}
	channel := strings.TrimSpace(input.Channel)
	account := strings.TrimSpace(input.Account)
	if channel == "" || account == "" {
		return nil, ErrWithdrawChannelInvalid
	}

	quote := withdrawal.Quote{
		Channel:       channel,
		GrossAmount:   amount,
		GrossCurrency: withdrawal.CurrencyCNY,
		FeeMode:       "legacy",
		FeeCurrency:   withdrawal.CurrencyCNY,
		NetAmount:     amount,
		NetCurrency:   withdrawal.CurrencyCNY,
		DebitAmount:   amount,
		DebitCurrency: withdrawal.CurrencyCNY,
		RateSource:    "legacy",
	}
	if s.withdrawals != nil {
		if err := withdrawal.ValidateAccount(channel, account); err != nil {
			return nil, ErrWithdrawChannelInvalid
		}
		value, err := s.withdrawals.Quote(context.Background(), channel, amount, withdrawal.CurrencyCNY)
		if err != nil {
			switch {
			case errors.Is(err, withdrawal.ErrChannelInvalid):
				return nil, ErrWithdrawChannelInvalid
			case errors.Is(err, withdrawal.ErrAmountBelowMin):
				return nil, ErrWithdrawAmountBelowMin
			case errors.Is(err, withdrawal.ErrAmountInvalid):
				return nil, ErrWithdrawAmountInvalid
			case errors.Is(err, withdrawal.ErrRateUnavailable):
				return nil, ErrWithdrawRateUnavailable
			default:
				return nil, ErrWithdrawAmountInvalid
			}
		}
		quote = value
		channel = value.Channel
	} else {
		minAmount := decimal.NewFromFloat(setting.MinWithdrawAmount).Round(2)
		if amount.LessThan(minAmount) {
			return nil, ErrWithdrawAmountBelowMin
		}
		if len(setting.WithdrawChannels) > 0 && !containsWithdrawChannel(setting.WithdrawChannels, channel) {
			return nil, ErrWithdrawChannelInvalid
		}
	}
	debitAmount := quote.DebitAmount.Round(2)
	if debitAmount.LessThanOrEqual(decimal.Zero) {
		return nil, ErrWithdrawAmountInvalid
	}
	if err := s.ConfirmDueCommissions(time.Now()); err != nil {
		return nil, err
	}

	var createdID uint
	err = s.repo.WithinTransaction(func(repoTx affiliatecontract.Store) error {
		profile, err := repoTx.GetProfileByUserID(userID)
		if err != nil {
			return err
		}
		if profile == nil {
			return ErrNotOpened
		}
		if strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
			return ErrNotOpened
		}
		if profile.WithdrawDisabled {
			return ErrWithdrawRiskDisabled
		}

		commissions, err := repoTx.ListAvailableCommissionsForUpdate(profile.ID)
		if err != nil {
			return err
		}

		remaining := debitAmount
		selectedIDs := make([]uint, 0)
		now := time.Now()
		for _, commission := range commissions {
			if remaining.LessThanOrEqual(decimal.Zero) {
				break
			}
			rowAmount := commission.CommissionAmount.Decimal.Round(2)
			if rowAmount.LessThanOrEqual(decimal.Zero) {
				continue
			}
			if rowAmount.LessThanOrEqual(remaining) {
				selectedIDs = append(selectedIDs, commission.ID)
				remaining = remaining.Sub(rowAmount).Round(2)
				continue
			}

			// 最后一条记录金额大于申请剩余金额时，拆分记录避免超额冻结。
			boundAmount := remaining.Round(2)
			remainAmount := rowAmount.Sub(boundAmount).Round(2)
			rowBase := commission.BaseAmount.Decimal.Round(2)
			boundBase := rowBase
			if rowAmount.GreaterThan(decimal.Zero) {
				boundBase = rowBase.Mul(boundAmount).Div(rowAmount).Round(2)
				if boundBase.GreaterThan(rowBase) {
					boundBase = rowBase
				}
				if boundBase.LessThan(decimal.Zero) {
					boundBase = decimal.Zero
				}
			}
			remainBase := rowBase.Sub(boundBase).Round(2)
			if remainBase.LessThan(decimal.Zero) {
				remainBase = decimal.Zero
			}
			commission.CommissionAmount = money.FromDecimal(boundAmount)
			commission.BaseAmount = money.FromDecimal(boundBase)
			commission.UpdatedAt = now
			if err := repoTx.UpdateCommission(&commission); err != nil {
				return err
			}

			remainCommission := commission
			remainCommission.ID = 0
			remainCommission.CommissionType = buildSplitCommissionType(commission.ID)
			remainCommission.CommissionAmount = money.FromDecimal(remainAmount)
			remainCommission.BaseAmount = money.FromDecimal(remainBase)
			remainCommission.PendingRefundAmount = money.FromDecimal(decimal.Zero)
			remainCommission.PendingRefundBaseAmount = money.FromDecimal(decimal.Zero)
			remainCommission.WithdrawRequestID = nil
			remainCommission.Status = constants.AffiliateCommissionStatusAvailable
			remainCommission.InvalidReason = ""
			remainCommission.CreatedAt = now
			remainCommission.UpdatedAt = now
			if err := repoTx.CreateCommission(&remainCommission); err != nil {
				return err
			}

			selectedIDs = append(selectedIDs, commission.ID)
			remaining = decimal.Zero
			break
		}
		if remaining.GreaterThan(decimal.Zero) {
			return ErrWithdrawInsufficient
		}

		req := &affiliatedomain.WithdrawRequest{
			AffiliateProfileID: profile.ID,
			Amount:             money.FromDecimal(quote.GrossAmount),
			Channel:            quote.Channel,
			Account:            account,
			GrossAmount:        money.FromDecimal(quote.GrossAmount),
			GrossCurrency:      quote.GrossCurrency,
			FeeMode:            quote.FeeMode,
			FeeRate:            quote.FeeRate.Round(4),
			FeeAmount:          money.FromDecimal(quote.FeeAmount),
			FeeCurrency:        quote.FeeCurrency,
			NetAmount:          money.FromDecimal(quote.NetAmount),
			NetCurrency:        quote.NetCurrency,
			DebitAmount:        money.FromDecimal(quote.DebitAmount),
			DebitCurrency:      quote.DebitCurrency,
			MarketRate:         quote.MarketRate.Round(8),
			MarkupRate:         quote.MarkupRate.Round(4),
			EffectiveRate:      quote.EffectiveRate.Round(8),
			RateSource:         quote.RateSource,
			RateFetchedAt:      nil,
			Network:            quote.Network,
			Status:             constants.AffiliateWithdrawStatusPendingReview,
			CreatedAt:          now,
			UpdatedAt:          now,
		}
		if !quote.RateFetchedAt.IsZero() {
			fetchedAt := quote.RateFetchedAt
			req.RateFetchedAt = &fetchedAt
		}
		if err := repoTx.CreateWithdraw(req); err != nil {
			return err
		}
		if err := repoTx.BatchUpdateCommissions(selectedIDs, map[string]interface{}{
			"withdraw_request_id": req.ID,
			"updated_at":          now,
		}); err != nil {
			return err
		}
		createdID = req.ID
		return nil
	})
	if err != nil {
		return nil, err
	}
	req, err := s.repo.GetWithdrawByID(createdID)
	if err != nil {
		return nil, err
	}
	if req != nil {
		s.notify(constants.NotificationEventAffiliateWithdrawRequested, "affiliate_withdraw", req.ID, map[string]interface{}{
			"withdraw_id":    req.ID,
			"affiliate_code": req.AffiliateProfile.AffiliateCode,
			"customer_email": req.AffiliateProfile.User.Email,
			"amount":         req.Amount.StringFixed(2),
			"channel":        req.Channel,
			"account":        req.Account,
		})
	}
	return req, nil
}

// WithdrawPayout 审核打款凭证。
type WithdrawPayout struct {
	TxID      string
	Reference string
}

// ReviewWithdraw 管理端审核提现申请
func (s *Service) ReviewWithdraw(adminID, withdrawID uint, action, rejectReason string, payout ...WithdrawPayout) (*affiliatedomain.WithdrawRequest, error) {
	if withdrawID == 0 || s.repo == nil {
		return nil, ErrNotFound
	}
	act := strings.ToLower(strings.TrimSpace(action))
	if act != constants.AffiliateWithdrawActionReject && act != constants.AffiliateWithdrawActionPay {
		return nil, ErrWithdrawStatusInvalid
	}
	rejectReason = strings.TrimSpace(rejectReason)
	if act == constants.AffiliateWithdrawActionReject && rejectReason == "" {
		return nil, ErrWithdrawRejectReasonRequired
	}
	proof := WithdrawPayout{}
	if len(payout) > 0 {
		proof = payout[0]
	}

	err := s.repo.WithinTransaction(func(repoTx affiliatecontract.Store) error {
		req, err := repoTx.GetWithdrawByIDForUpdate(withdrawID)
		if err != nil {
			return err
		}
		if req == nil {
			return ErrNotFound
		}
		if req.Status != constants.AffiliateWithdrawStatusPendingReview {
			return ErrWithdrawStatusInvalid
		}

		commissions, err := repoTx.ListCommissionsByWithdrawIDForUpdate(withdrawID)
		if err != nil {
			return err
		}

		now := time.Now()
		req.ProcessedBy = &adminID
		req.ProcessedAt = &now
		req.UpdatedAt = now
		if act == constants.AffiliateWithdrawActionReject {
			req.Status = constants.AffiliateWithdrawStatusRejected
			req.RejectReason = rejectReason
			for i := range commissions {
				commission := commissions[i]
				if err := settleWithdrawRejectCommission(repoTx, &commission, now); err != nil {
					return err
				}
			}
		} else {
			if s.withdrawals != nil {
				if channel, channelErr := withdrawal.NormalizeChannel(req.Channel); channelErr == nil {
					if err := withdrawal.ValidatePayout(channel, proof.TxID, proof.Reference); err != nil {
						return err
					}
					if strings.TrimSpace(proof.TxID) != "" {
						used, err := repoTx.WithdrawTxIDExists(strings.TrimSpace(proof.TxID), req.ID)
						if err != nil {
							return err
						}
						if used {
							return withdrawal.ErrTxIDAlreadyUsed
						}
					}
				}
			}
			req.Status = constants.AffiliateWithdrawStatusPaid
			req.RejectReason = ""
			req.PayoutTxID = strings.TrimSpace(proof.TxID)
			req.PayoutReference = strings.TrimSpace(proof.Reference)
			ids := make([]uint, 0, len(commissions))
			for _, commission := range commissions {
				ids = append(ids, commission.ID)
			}
			// 已打款不追偿：审核期间的订单退款不再扣减佣金，待冲销标记随打款结束。
			if err := repoTx.BatchUpdateCommissions(ids, map[string]interface{}{
				"status":                     constants.AffiliateCommissionStatusWithdrawn,
				"pending_refund_amount":      decimal.Zero,
				"pending_refund_base_amount": decimal.Zero,
				"updated_at":                 now,
			}); err != nil {
				return err
			}
		}
		return repoTx.UpdateWithdraw(req)
	})
	if err != nil {
		return nil, err
	}
	req, err := s.repo.GetWithdrawByID(withdrawID)
	if err != nil {
		return nil, err
	}
	if req != nil {
		s.notify(constants.NotificationEventAffiliateWithdrawReviewed, "affiliate_withdraw", req.ID, map[string]interface{}{
			"withdraw_id":    req.ID,
			"affiliate_code": req.AffiliateProfile.AffiliateCode,
			"customer_email": req.AffiliateProfile.User.Email,
			"amount":         req.Amount.StringFixed(2),
			"status":         req.Status,
			"reject_reason":  req.RejectReason,
		})
	}
	return req, nil
}

// settleWithdrawRejectCommission 拒绝提现时先冲销审核期间已发生的订单退款，
// 再把剩余佣金释放回可提现，避免退款金额被管理员打款或重新申请提现。
func settleWithdrawRejectCommission(repoTx affiliatecontract.Store, commission *affiliatedomain.Commission, now time.Time) error {
	if commission == nil {
		return nil
	}
	pending := commission.PendingRefundAmount.Decimal.Round(2)
	pendingBase := commission.PendingRefundBaseAmount.Decimal.Round(2)
	if pending.GreaterThan(decimal.Zero) || pendingBase.GreaterThan(decimal.Zero) {
		currentCommission := commission.CommissionAmount.Decimal.Round(2)
		currentBase := commission.BaseAmount.Decimal.Round(2)
		nextCommission := currentCommission.Sub(pending).Round(2)
		if nextCommission.LessThan(decimal.Zero) {
			nextCommission = decimal.Zero
		}
		nextBase := currentBase.Sub(pendingBase).Round(2)
		if nextBase.LessThan(decimal.Zero) {
			nextBase = decimal.Zero
		}
		commission.CommissionAmount = money.FromDecimal(nextCommission)
		commission.BaseAmount = money.FromDecimal(nextBase)
		if nextCommission.LessThanOrEqual(decimal.Zero) || nextBase.LessThanOrEqual(decimal.Zero) {
			commission.Status = constants.AffiliateCommissionStatusRejected
			commission.InvalidReason = "order_refunded"
			commission.ConfirmAt = nil
			commission.AvailableAt = nil
		} else {
			commission.Status = constants.AffiliateCommissionStatusAvailable
			commission.InvalidReason = ""
		}
	}
	commission.WithdrawRequestID = nil
	commission.PendingRefundAmount = money.FromDecimal(decimal.Zero)
	commission.PendingRefundBaseAmount = money.FromDecimal(decimal.Zero)
	commission.UpdatedAt = now
	return repoTx.UpdateCommission(commission)
}

func containsWithdrawChannel(channels []string, channel string) bool {
	target := strings.ToLower(strings.TrimSpace(channel))
	if target == "" {
		return false
	}
	for _, item := range channels {
		if strings.ToLower(strings.TrimSpace(item)) == target {
			return true
		}
	}
	return false
}

const withdrawRiskMaxStrikes = 3

// recordWithdrawRisk 记录一次非整数金额提交，达到 3 次时禁用提现。
func (s *Service) recordWithdrawRisk(profile *affiliatedomain.Profile, rawAmount decimal.Decimal) (*WithdrawRiskError, error) {
	if profile == nil || profile.ID == 0 {
		return nil, ErrNotOpened
	}
	risk := &WithdrawRiskError{}
	err := s.repo.WithinTransaction(func(repoTx affiliatecontract.Store) error {
		current, err := repoTx.GetProfileByIDForUpdate(profile.ID)
		if err != nil {
			return err
		}
		if current == nil {
			return ErrNotOpened
		}
		strikes := current.WithdrawRiskStrikes + 1
		disabled := strikes >= withdrawRiskMaxStrikes
		now := time.Now()
		current.WithdrawRiskStrikes = strikes
		current.UpdatedAt = now
		if disabled {
			current.WithdrawDisabled = true
			current.WithdrawDisabledAt = &now
		}
		if err := repoTx.UpdateProfile(current); err != nil {
			return err
		}
		if err := repoTx.CreateWithdrawRiskEvent(&affiliatedomain.WithdrawRiskEvent{
			AffiliateProfileID: current.ID,
			UserID:             current.UserID,
			RawAmount:          rawAmount.String(),
			StrikeNo:           strikes,
			Disabled:           disabled,
			Reason:             "amount_not_integer",
			CreatedAt:          now,
		}); err != nil {
			return err
		}
		risk.Strikes = strikes
		risk.Remaining = withdrawRiskMaxStrikes - strikes
		if risk.Remaining < 0 {
			risk.Remaining = 0
		}
		risk.Disabled = disabled
		return nil
	})
	if err != nil {
		return nil, err
	}
	return risk, nil
}

// resetWithdrawRisk 合法整数请求进入业务校验时清零连续计数。
func (s *Service) resetWithdrawRisk(profileID uint) error {
	if profileID == 0 {
		return nil
	}
	return s.repo.WithinTransaction(func(repoTx affiliatecontract.Store) error {
		current, err := repoTx.GetProfileByIDForUpdate(profileID)
		if err != nil {
			return err
		}
		if current == nil || current.WithdrawRiskStrikes == 0 {
			return nil
		}
		current.WithdrawRiskStrikes = 0
		current.UpdatedAt = time.Now()
		return repoTx.UpdateProfile(current)
	})
}

// GetWithdrawRiskDetail 读取后台返利用户提现风控详情与最近三次记录。
func (s *Service) GetWithdrawRiskDetail(profileID uint) (*WithdrawRiskDetail, error) {
	profile, err := s.repo.GetProfileByID(profileID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, ErrNotFound
	}
	events, err := s.repo.ListWithdrawRiskEvents(profileID, 3)
	if err != nil {
		return nil, err
	}
	return &WithdrawRiskDetail{
		ProfileID:           profile.ID,
		UserID:              profile.UserID,
		WithdrawRiskStrikes: profile.WithdrawRiskStrikes,
		WithdrawDisabled:    profile.WithdrawDisabled,
		WithdrawDisabledAt:  profile.WithdrawDisabledAt,
		Events:              events,
	}, nil
}

// UnlockWithdrawRisk 管理员解除提现限制，同时清零连续计数并留痕。
func (s *Service) UnlockWithdrawRisk(profileID uint) error {
	if profileID == 0 {
		return ErrNotFound
	}
	return s.repo.WithinTransaction(func(repoTx affiliatecontract.Store) error {
		current, err := repoTx.GetProfileByIDForUpdate(profileID)
		if err != nil {
			return err
		}
		if current == nil {
			return ErrNotFound
		}
		now := time.Now()
		current.WithdrawRiskStrikes = 0
		current.WithdrawDisabled = false
		current.WithdrawDisabledAt = nil
		current.UpdatedAt = now
		if err := repoTx.ResetProfileWithdrawRisk(current.ID, now); err != nil {
			return err
		}
		return repoTx.CreateWithdrawRiskEvent(&affiliatedomain.WithdrawRiskEvent{
			AffiliateProfileID: current.ID,
			UserID:             current.UserID,
			RawAmount:          "",
			StrikeNo:           0,
			Disabled:           false,
			Reason:             "admin_unlock",
			CreatedAt:          now,
		})
	})
}
