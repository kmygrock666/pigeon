package routes

import (
	"pigeon/internal/di"
	telegramservice "pigeon/internal/service/telegram_service"
	"pigeon/internal/util"

	"github.com/gin-gonic/gin"
)

type MerchantCallbackRequest struct {
	Account         string `json:"account" validate:"required"`
	Amount          int    `json:"amount" validate:"required"`
	FixAmount       string `json:"fixAmount" validate:"required"`
	ReceiveType     string `json:"receiveType" validate:"required"`
	SignedMsg       string `json:"signedMsg" validate:"required"`
	Status          string `json:"status" validate:"required"`
	StoreOrderCode  string `json:"storeOrderCode" validate:"required"`
	SystemOrderCode string `json:"systemOrderCode" validate:"required"`
}

// RegisterPublicRoutes 註冊公開路由
func RegisterPublicRoutes(r *gin.RouterGroup) {
	r.GET("/health", HealthCheck)
	r.POST("/callbackData", MerchantCallback)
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

// MerchantCallback 處理商家回調
// @Summary 處理商家回調
// @Description 處理商家回調
// @Tags 商家
// @Accept json
// @Produce json
// @Param request body MerchantCallbackRequest true "商家回調請求"
// @Success 200 {object} map[string]string
// @Router /callbackData [post]
func MerchantCallback(c *gin.Context) {
	var req MerchantCallbackRequest
	if err := util.Validate(c, &req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}

	container := di.GetGlobalContainer()
	telegramBot := container.GetServices(di.TelegramBots).(map[string]*telegramservice.TelegramBot)["pigeon"]
	merchantCallbackItem := telegramservice.MerchantCallbackItem{
		Account:         req.Account,
		Amount:          req.Amount,
		FixAmount:       req.FixAmount,
		ReceiveType:     req.ReceiveType,
		SignedMsg:       req.SignedMsg,
		Status:          req.Status,
		StoreOrderCode:  req.StoreOrderCode,
		SystemOrderCode: req.SystemOrderCode,
	}
	telegramBot.HandleCallback(merchantCallbackItem)

	util.Success(c, "success")
}
