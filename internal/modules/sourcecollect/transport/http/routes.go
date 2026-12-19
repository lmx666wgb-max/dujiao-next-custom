package http

import "github.com/gin-gonic/gin"

// RegisterAdminRoutes 注册后台货源采集路由。
func RegisterAdminRoutes(admin gin.IRoutes, handler *Handler) {
	admin.GET("/source-sites", handler.ListSites)
	admin.POST("/source-sites", handler.CreateSite)
	admin.POST("/source-sites/test", handler.TestSiteDraft)
	admin.PUT("/source-sites/:id", handler.UpdateSite)
	admin.POST("/source-sites/:id/test", handler.TestSite)
	admin.POST("/source-sites/:id/sync", handler.SyncSite)

	admin.GET("/source-goods/categories", handler.ListCategories)
	admin.GET("/source-goods", handler.ListGoods)
	admin.GET("/source-goods/:id", handler.GetGoods)

	admin.GET("/source-import-settings", handler.GetImportSettings)
	admin.PUT("/source-import-settings", handler.UpdateImportSettings)
	admin.POST("/source-import-settings/reset", handler.ResetImportSettings)

	admin.GET("/source-bindings/products", handler.ListBindingProducts)
	admin.GET("/source-bindings/product/:id", handler.GetProductBindingView)
	admin.GET("/source-bindings/upstream-links", handler.ListUpstreamLinks)
	admin.POST("/source-bindings", handler.CreateBinding)
	admin.POST("/source-bindings/batch", handler.BatchBind)
	admin.PUT("/source-bindings/:id/enabled", handler.SetBindingEnabled)
	admin.POST("/source-bindings/sku/:id/enabled-all", handler.SetSKUBindingsEnabled)
	admin.DELETE("/source-bindings/:id", handler.DeleteBinding)
	admin.POST("/source-bindings/:id/sync", handler.SyncBinding)
	admin.POST("/source-bindings/sku/:id/sync", handler.SyncSKU)
	admin.POST("/source-bindings/product/:id/sync", handler.SyncProduct)
	admin.POST("/source-bindings/:id/apply-title", handler.ApplyUpstreamTitle)
}
