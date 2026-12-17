package fulfillmenthttp

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes 注册后台发货路由。
func RegisterAdminRoutes(authorized gin.IRoutes, handler *AdminHandler) {
	if authorized == nil || handler == nil {
		panic("fulfillment admin routes: required dependency is nil")
	}
	authorized.GET("/orders/:id/fulfillment/download", handler.AdminDownloadFulfillment)
	authorized.GET("/orders/:id/fulfillment/revisions", handler.AdminListFulfillmentRevisions)
	authorized.PUT("/orders/:id/fulfillment", handler.AdminUpdateFulfillment)
	authorized.POST("/fulfillments", handler.AdminCreateFulfillment)

	authorized.GET("/delivery-templates", handler.AdminListDeliveryTemplates)
	authorized.GET("/delivery-templates/:id", handler.AdminGetDeliveryTemplate)
	authorized.POST("/delivery-templates", handler.AdminCreateDeliveryTemplate)
	authorized.PUT("/delivery-templates/:id", handler.AdminUpdateDeliveryTemplate)
	authorized.DELETE("/delivery-templates/:id", handler.AdminDeleteDeliveryTemplate)
	authorized.POST("/delivery-templates/preview", handler.AdminPreviewDeliveryTemplate)
}
