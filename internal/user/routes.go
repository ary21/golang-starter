package user

import (
	"github.com/ary21/golang-starter/internal/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.RouterGroup, handler *Handler, authMiddleware gin.HandlerFunc) {
	users := router.Group("/users")
	users.Use(authMiddleware)
	{
		users.GET("", handler.GetAll)
		users.POST("", middleware.Role(RoleSuperAdmin, RoleAdmin), handler.Create)
		users.GET("/:id", handler.GetByID)
		users.PUT("/:id", middleware.Role(RoleSuperAdmin, RoleAdmin), handler.Update)
		users.DELETE("/:id", middleware.Role(RoleSuperAdmin), handler.Delete)
	}
}
