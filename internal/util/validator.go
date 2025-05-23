package util

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// Validate 驗證請求參數
func Validate(c *gin.Context, obj interface{}) error {
	if err := c.ShouldBindJSON(obj); err != nil {
		return NewBadRequestError(err.Error())
	}

	if err := validate.Struct(obj); err != nil {
		// 將驗證錯誤轉換為友好的錯誤信息
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			var errMsgs []string
			for _, e := range validationErrors {
				errMsgs = append(errMsgs, formatValidationError(e))
			}
			return NewBadRequestError(strings.Join(errMsgs, "; "))
		}
		return NewInternalServerError(err.Error())
	}

	return nil
}

// formatValidationError 格式化驗證錯誤
func formatValidationError(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return err.Field() + " is required"
	case "email":
		return err.Field() + " must be a valid email address"
	case "min":
		return err.Field() + " must be at least " + err.Param() + " characters"
	case "max":
		return err.Field() + " must be at most " + err.Param() + " characters"
	case "oneof":
		return err.Field() + " must be one of [" + err.Param() + "]"
	default:
		return err.Field() + " failed validation: " + err.Tag()
	}
}
