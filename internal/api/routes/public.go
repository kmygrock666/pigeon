package routes

import (
	"github.com/gin-gonic/gin"
)

// RegisterPublicRoutes 註冊公開路由
func RegisterPublicRoutes(r *gin.RouterGroup) {
	r.GET("/health", HealthCheck)
}

// HealthCheck 健康檢查
// @Summary 健康檢查
// @Description 檢查服務是否正常運行
// @Tags 系統
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "ok",
	})
}
