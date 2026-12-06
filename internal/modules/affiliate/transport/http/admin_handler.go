package affiliatehttp

import (
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	"github.com/dujiao-next/internal/modules/withdrawal"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// AdminService 是后台推广返利管理端口。
type AdminService interface {
	GetAdminOverview(from, to *time.Time) (affiliateapp.AdminOverview, error)
	ListAdminUsers(filter affiliateapp.AdminProfileListFilter) ([]affiliateapp.AdminUserItem, int64, error)
	ListAdminCommissions(filter affiliateapp.AdminCommissionListFilter) ([]affiliatedomain.Commission, int64, error)
	ListAdminWithdraws(filter affiliateapp.AdminWithdrawListFilter) ([]affiliatedomain.WithdrawRequest, int64, error)
	UpdateAffiliateProfileStatus(profileID uint, status string) (*affiliatedomain.Profile, error)
	BatchUpdateAffiliateProfileStatus(profileIDs []uint, status string) (int64, error)
	GetWithdrawRiskDetail(profileID uint) (*affiliateapp.WithdrawRiskDetail, error)
	UnlockWithdrawRisk(profileID uint) error
	ReviewWithdraw(adminID, withdrawID uint, action, reason string, payout ...affiliateapp.WithdrawPayout) (*affiliatedomain.WithdrawRequest, error)
}

type profileStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type batchProfileStatusRequest struct {
	ProfileIDs []uint `json:"profile_ids" binding:"required"`
	Status     string `json:"status" binding:"required"`
}

type reviewWithdrawRequest struct {
	Reason          string `json:"reason"`
	PayoutTxID      string `json:"payout_txid"`
	PayoutReference string `json:"payout_reference"`
}

// AdminHandler 处理后台推广返利管理请求。
type AdminHandler struct {
	svc AdminService
}

func NewAdminHandler(svc AdminService) *AdminHandler {
	if svc == nil {
		panic("affiliate admin handler: service is nil")
	}
	return &AdminHandler{svc: svc}
}

// GetAffiliateOverview 管理端推广概览
func (h *AdminHandler) GetAffiliateOverview(c *gin.Context) {
	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	overview, err := h.svc.GetAdminOverview(createdFrom, createdTo)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.Success(c, overview)
}

// ListAffiliateUsers 管理端推广用户列表
func (h *AdminHandler) ListAffiliateUsers(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	userID, _ := ginutil.ParseQueryUint(c.Query("user_id"), false)

	rows, total, err := h.svc.ListAdminUsers(affiliateapp.AdminProfileListFilter{
		Page:     page,
		PageSize: pageSize,
		UserID:   userID,
		Status:   strings.TrimSpace(c.Query("status")),
		Code:     strings.TrimSpace(c.Query("code")),
		Keyword:  strings.TrimSpace(c.Query("keyword")),
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// ListAffiliateCommissions 管理端佣金列表
func (h *AdminHandler) ListAffiliateCommissions(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)
	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	rows, total, err := h.svc.ListAdminCommissions(affiliateapp.AdminCommissionListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profileID,
		OrderNo:            strings.TrimSpace(c.Query("order_no")),
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		CreatedFrom:        createdFrom,
		CreatedTo:          createdTo,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// ExportAffiliateCommissions 导出佣金记录 CSV。
func (h *AdminHandler) ExportAffiliateCommissions(c *gin.Context) {
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)
	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	rows, _, err := h.svc.ListAdminCommissions(affiliateapp.AdminCommissionListFilter{
		Page:               1,
		PageSize:           10000,
		AffiliateProfileID: profileID,
		OrderNo:            strings.TrimSpace(c.Query("order_no")),
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		CreatedFrom:        createdFrom,
		CreatedTo:          createdTo,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="affiliate-commissions.csv"`)
	_, _ = c.Writer.WriteString("\ufeff")
	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"ID", "推广用户ID", "联盟ID", "用户邮箱", "订单号", "基数", "比例(%)", "佣金", "待冲销佣金", "状态", "确认时间", "可提现时间", "创建时间"})
	for _, row := range rows {
		_ = writer.Write([]string{
			fmt.Sprintf("%d", row.ID),
			fmt.Sprintf("%d", row.AffiliateProfileID),
			row.AffiliateProfile.AffiliateCode,
			row.AffiliateProfile.User.Email,
			row.Order.OrderNo,
			row.BaseAmount.String(),
			row.RatePercent.String(),
			row.CommissionAmount.String(),
			row.PendingRefundAmount.String(),
			row.Status,
			formatCSVTime(row.ConfirmAt),
			formatCSVTime(row.AvailableAt),
			row.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

// ExportAffiliateWithdraws 导出提现申请 CSV。
func (h *AdminHandler) ExportAffiliateWithdraws(c *gin.Context) {
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)
	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	rows, _, err := h.svc.ListAdminWithdraws(affiliateapp.AdminWithdrawListFilter{
		Page:               1,
		PageSize:           10000,
		AffiliateProfileID: profileID,
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		CreatedFrom:        createdFrom,
		CreatedTo:          createdTo,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="affiliate-withdraws.csv"`)
	_, _ = c.Writer.WriteString("\ufeff")
	writer := csv.NewWriter(c.Writer)
	_ = writer.Write([]string{"ID", "推广用户ID", "联盟ID", "用户邮箱", "金额", "渠道", "账号", "状态", "拒绝原因", "退款关联", "待冲销佣金", "关联订单", "审核人", "审核时间", "创建时间"})
	for _, row := range rows {
		processor := ""
		if row.Processor != nil {
			processor = row.Processor.Username
		}
		orderNos := make([]string, 0, len(row.RelatedOrders))
		for _, order := range row.RelatedOrders {
			orderNos = append(orderNos, order.OrderNo)
		}
		_ = writer.Write([]string{
			fmt.Sprintf("%d", row.ID),
			fmt.Sprintf("%d", row.AffiliateProfileID),
			row.AffiliateProfile.AffiliateCode,
			row.AffiliateProfile.User.Email,
			row.Amount.String(),
			row.Channel,
			row.Account,
			row.Status,
			row.RejectReason,
			boolLabel(row.HasRefundedOrders),
			row.RefundedCommissionAmount.String(),
			strings.Join(orderNos, " | "),
			processor,
			formatCSVTime(row.ProcessedAt),
			row.CreatedAt.Format(time.RFC3339),
		})
	}
	writer.Flush()
}

func formatCSVTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

func boolLabel(value bool) string {
	if value {
		return "是"
	}
	return "否"
}

// ListAffiliateWithdraws 管理端提现审核列表
func (h *AdminHandler) ListAffiliateWithdraws(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	profileID, _ := ginutil.ParseQueryUint(c.Query("affiliate_profile_id"), false)
	createdFrom, createdTo, err := ginutil.ParseQueryTimeRange(c, "created_from", "created_to")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	rows, total, err := h.svc.ListAdminWithdraws(affiliateapp.AdminWithdrawListFilter{
		Page:               page,
		PageSize:           pageSize,
		AffiliateProfileID: profileID,
		Status:             strings.TrimSpace(c.Query("status")),
		Keyword:            strings.TrimSpace(c.Query("keyword")),
		CreatedFrom:        createdFrom,
		CreatedTo:          createdTo,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.SuccessWithPage(c, rows, response.BuildPagination(page, pageSize, total))
}

// UpdateAffiliateUserStatus 管理端更新返利用户状态
func (h *AdminHandler) UpdateAffiliateUserStatus(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	var req profileStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	row, err := h.svc.UpdateAffiliateProfileStatus(id, strings.TrimSpace(req.Status))
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrProfileStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}

// GetAffiliateWithdrawRisk 管理端查看返利用户提现风控详情。
func (h *AdminHandler) GetAffiliateWithdrawRisk(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	detail, err := h.svc.GetWithdrawRiskDetail(id)
	if err != nil {
		if errors.Is(err, affiliateapp.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.user_fetch_failed", err)
		return
	}
	response.Success(c, detail)
}

// UnlockAffiliateWithdrawRisk 管理端解除返利用户提现限制。
func (h *AdminHandler) UnlockAffiliateWithdrawRisk(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	if err := h.svc.UnlockWithdrawRisk(id); err != nil {
		if errors.Is(err, affiliateapp.ErrNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		return
	}
	response.Success(c, gin.H{"ok": true})
}

// BatchUpdateAffiliateUserStatus 管理端批量更新返利用户状态
func (h *AdminHandler) BatchUpdateAffiliateUserStatus(c *gin.Context) {
	var req batchProfileStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if len(req.ProfileIDs) == 0 {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	updated, err := h.svc.BatchUpdateAffiliateProfileStatus(req.ProfileIDs, strings.TrimSpace(req.Status))
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrProfileStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, gin.H{"updated": updated})
}

// RejectAffiliateWithdraw 拒绝提现申请
func (h *AdminHandler) RejectAffiliateWithdraw(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}

	var req reviewWithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	row, err := h.svc.ReviewWithdraw(adminID, id, constants.AffiliateWithdrawActionReject, req.Reason)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawRejectReasonRequired):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}

// PayAffiliateWithdraw 标记提现已支付
func (h *AdminHandler) PayAffiliateWithdraw(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	var req reviewWithdrawRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			ginutil.RespondBindError(c, err)
			return
		}
	}
	row, err := h.svc.ReviewWithdraw(
		adminID, id, constants.AffiliateWithdrawActionPay, "",
		affiliateapp.WithdrawPayout{TxID: req.PayoutTxID, Reference: req.PayoutReference},
	)
	if err != nil {
		switch {
		case errors.Is(err, affiliateapp.ErrNotFound):
			ginutil.RespondError(c, response.CodeNotFound, "error.bad_request", nil)
		case errors.Is(err, affiliateapp.ErrWithdrawStatusInvalid):
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		case errors.Is(err, withdrawal.ErrTxIDInvalid),
			errors.Is(err, withdrawal.ErrPayoutRefRequired),
			errors.Is(err, withdrawal.ErrTxIDAlreadyUsed):
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, err.Error(), nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.save_failed", err)
		}
		return
	}
	response.Success(c, row)
}
