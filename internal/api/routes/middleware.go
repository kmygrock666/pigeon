package routes

import (
	"pigeon/internal/middleware"

	"github.com/gin-gonic/gin"
)

// PublicMiddleware 公開路由中間件
func PublicMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.Recovery(),
		middleware.Logger(),
		middleware.CORS(),
		middleware.RequestID(),
		middleware.ErrorHandler(),
	}
}

// AuthMiddleware 需要認證的路由中間件
func AuthMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		middleware.Recovery(),
		middleware.Logger(),
		middleware.CORS(),
		middleware.RequestID(),
		middleware.ErrorHandler(),
		middleware.Auth(), // 認證中間件
	}
}
