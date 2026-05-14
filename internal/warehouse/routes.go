package warehouse

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	warehouses := router.Group("/warehouses")
	warehouses.Use(authMiddleware)
	{
		warehouses.GET("", handler.GetAll)
		warehouses.POST("", handler.Create)
		warehouses.GET("/:id", handler.GetByID)
		warehouses.PUT("/:id", handler.Update)
		warehouses.DELETE("/:id", handler.Delete)
	}
}
