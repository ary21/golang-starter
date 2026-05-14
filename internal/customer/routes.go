package customer

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	customers := router.Group("/customers")
	customers.Use(authMiddleware)
	{
		customers.GET("", handler.GetAll)
		customers.POST("", handler.Create)
		customers.GET("/:id", handler.GetByID)
		customers.PUT("/:id", handler.Update)
		customers.DELETE("/:id", handler.Delete)
	}
}
