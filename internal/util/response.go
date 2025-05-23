package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 響應結構
type Response struct {
	// 狀態碼
	Code int `json:"code" example:"200"`
	// 訊息
	Message string `json:"message" example:"success"`
	// 資料
	Data interface{} `json:"data,omitempty"`
}

// Success 成功響應
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	})
}

// Error 錯誤響應
func Error(c *gin.Context, err error) {
	if appErr, ok := err.(*AppError); ok {
		c.JSON(appErr.Code, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
		return
	}

	// 處理未知錯誤
	c.JSON(http.StatusInternalServerError, Response{
		Code:    http.StatusInternalServerError,
		Message: "Internal Server Error",
	})
}

// BadRequest 400 錯誤響應
func BadRequest(c *gin.Context, message string) {
	Error(c, NewBadRequestError(message))
}

// Unauthorized 401 錯誤響應
func Unauthorized(c *gin.Context, message string) {
	Error(c, NewUnauthorizedError(message))
}

// Forbidden 403 錯誤響應
func Forbidden(c *gin.Context, message string) {
	Error(c, NewForbiddenError(message))
}

// NotFound 404 錯誤響應
func NotFound(c *gin.Context, message string) {
	Error(c, NewNotFoundError(message))
}

// InternalServerError 500 錯誤響應
func InternalServerError(c *gin.Context, message string) {
	Error(c, NewInternalServerError(message))
}
