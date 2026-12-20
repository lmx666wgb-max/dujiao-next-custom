package supporthttp

import (
	"errors"

	"github.com/dujiao-next/internal/i18n"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/modules/support"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// Handler exposes the storefront support session endpoint.
type Handler struct {
	service *support.Service
}

// NewHandler builds the visitor session HTTP handler.
func NewHandler(service *support.Service) *Handler {
	return &Handler{service: service}
}

// RegisterUserRoutes mounts support routes inside the signed-in storefront group.
func (h *Handler) RegisterUserRoutes(group *gin.RouterGroup, rateLimit gin.HandlerFunc) {
	if h == nil || h.service == nil {
		return
	}
	handlers := []gin.HandlerFunc{}
	if rateLimit != nil {
		handlers = append(handlers, rateLimit)
	}
	handlers = append(handlers, h.CreateSession)
	group.POST("/support/session", handlers...)
}

// CreateSession returns a short-lived Libredesk session token for the current user.
func (h *Handler) CreateSession(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	locale := i18n.ResolveLocale(c)

	userID := c.GetUint("user_id")
	if userID == 0 {
		response.Unauthorized(c, i18n.T(locale, "error.token_invalid"))
		return
	}

	session, err := h.service.CreateSession(c.Request.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, support.ErrDisabled):
			response.Error(c, response.CodeForbidden, i18n.T(locale, "error.support_disabled"))
		case errors.Is(err, support.ErrEmailRequired):
			response.Error(c, response.CodeBadRequest, i18n.T(locale, "error.support_email_required"))
		case errors.Is(err, support.ErrNotConfigured):
			logger.Errorw("support_service_not_configured", "error", err)
			response.Error(c, response.CodeServiceUnavailable, i18n.T(locale, "error.support_unavailable"))
		case errors.Is(err, support.ErrUpstreamRejected):
			logger.Warnw("support_exchange_rejected", "error", err)
			response.Error(c, response.CodeServiceUnavailable, i18n.T(locale, "error.support_unavailable"))
		case errors.Is(err, support.ErrUpstreamUnavailable):
			logger.Warnw("support_exchange_unavailable", "error", err)
			response.Error(c, response.CodeServiceUnavailable, i18n.T(locale, "error.support_unavailable"))
		default:
			logger.Errorw("support_session_failed", "error", err)
			response.Error(c, response.CodeInternal, i18n.T(locale, "error.support_session_failed"))
		}
		return
	}

	response.Success(c, session)
}
