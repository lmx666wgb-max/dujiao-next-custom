package http

import (
	"errors"
	"strconv"
	"strings"

	"github.com/dujiao-next/internal/i18n"
	"github.com/dujiao-next/internal/modules/arrivalreminder/application"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Enable(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	email := strings.TrimSpace(c.GetString("user_email"))
	if err := h.service.Enable(c.Request.Context(), userID, productID, email, i18n.ResolveLocale(c)); err != nil {
		h.fail(c, err)
		return
	}
	response.Success(c, gin.H{"subscribed": true})
}

func (h *Handler) Disable(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	productID, ok := parseProductID(c)
	if !ok {
		return
	}
	if err := h.service.Disable(c.Request.Context(), userID, productID); err != nil {
		h.fail(c, err)
		return
	}
	response.Success(c, gin.H{"subscribed": false})
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	raw := strings.TrimSpace(c.Query("product_ids"))
	if raw == "" {
		response.Success(c, gin.H{"product_ids": []uint{}})
		return
	}
	seen := make(map[uint]struct{})
	ids := make([]uint, 0, 16)
	for _, piece := range strings.Split(raw, ",") {
		value, err := strconv.ParseUint(strings.TrimSpace(piece), 10, 64)
		if err != nil || value == 0 {
			continue
		}
		id := uint(value)
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		if len(ids) >= 100 {
			break
		}
	}
	subscribed, err := h.service.ListSubscribedProductIDs(c.Request.Context(), userID, ids)
	if err != nil {
		h.fail(c, err)
		return
	}
	response.Success(c, gin.H{"product_ids": subscribed})
}

func (h *Handler) fail(c *gin.Context, err error) {
	locale := i18n.ResolveLocale(c)
	switch {
	case errors.Is(err, application.ErrProductNotFound):
		response.Error(c, 404, i18n.T(locale, "error.arrival_reminder_product_not_found"))
	case errors.Is(err, application.ErrProductInStock):
		response.Error(c, 409, i18n.T(locale, "error.arrival_reminder_product_in_stock"))
	case errors.Is(err, application.ErrEmailMissing):
		response.Error(c, 400, i18n.T(locale, "error.arrival_reminder_email_missing"))
	case errors.Is(err, application.ErrInvalidEmail):
		response.ErrorWithCode(c, 400, i18n.T(locale, "error.email_invalid"), "error.email_invalid")
	case errors.Is(err, application.ErrEmailDomainNotAllowed):
		response.ErrorWithCode(c, 400, i18n.T(locale, "error.email_domain_not_allowed"), "error.email_domain_not_allowed")
	case errors.Is(err, application.ErrInvalidInput):
		response.Error(c, 400, i18n.T(locale, "error.bad_request"))
	default:
		response.Error(c, 500, i18n.T(locale, "error.arrival_reminder_failed"))
	}
}

func currentUserID(c *gin.Context) (uint, bool) {
	userID := c.GetUint("user_id")
	if userID == 0 {
		response.Error(c, 401, i18n.T(i18n.ResolveLocale(c), "error.token_invalid"))
		return 0, false
	}
	return userID, true
}

func parseProductID(c *gin.Context) (uint, bool) {
	value, err := strconv.ParseUint(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || value == 0 {
		response.Error(c, 400, i18n.T(i18n.ResolveLocale(c), "error.bad_request"))
		return 0, false
	}
	return uint(value), true
}
