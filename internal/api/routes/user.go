package routes

import (
	"pigeon/internal/handler"

	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes 註冊用戶相關路由
func RegisterUserRoutes(r *gin.RouterGroup) {
	users := r.Group("/users")
	{
		users.POST("", handler.CreateUser)
		users.GET("", handler.ListUsers)
		users.GET("/:id", handler.GetUser)
		users.PUT("/:id", handler.UpdateUser)
		users.DELETE("/:id", handler.DeleteUser)
	}
}
