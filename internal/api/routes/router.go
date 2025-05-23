package routes

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes 註冊所有路由
func RegisterRoutes(r *gin.RouterGroup) {
	// 註冊公開路由
	public := r.Group("")
	public.Use(PublicMiddleware()...)
	RegisterPublicRoutes(public)

	// 註冊需要認證的路由
	auth := r.Group("")
	auth.Use(AuthMiddleware()...)
	RegisterUserRoutes(auth)
}
