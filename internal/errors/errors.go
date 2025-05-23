package errors

import (
	"fmt"
	"net/http"
)

// Error 自定義錯誤
type Error struct {
	Code    int    `json:"code"`    // 錯誤碼
	Message string `json:"message"` // 錯誤信息
	Err     error  `json:"-"`       // 原始錯誤
}

// Error 實現error接口
func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code: %d, message: %s, error: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("code: %d, message: %s", e.Code, e.Message)
}

// Unwrap 實現errors.Unwrap接口
func (e *Error) Unwrap() error {
	return e.Err
}

// New 創建錯誤
func New(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// Wrap 包裝錯誤
func Wrap(err error, code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// IsNotFound 是否為資源不存在錯誤
func IsNotFound(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == http.StatusNotFound
	}
	return false
}

// IsBadRequest 是否為請求參數錯誤
func IsBadRequest(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == http.StatusBadRequest
	}
	return false
}

// IsUnauthorized 是否為未授權錯誤
func IsUnauthorized(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == http.StatusUnauthorized
	}
	return false
}

// IsForbidden 是否為禁止訪問錯誤
func IsForbidden(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == http.StatusForbidden
	}
	return false
}

// IsInternalServer 是否為服務器內部錯誤
func IsInternalServer(err error) bool {
	if e, ok := err.(*Error); ok {
		return e.Code == http.StatusInternalServerError
	}
	return false
}

// BadRequest 創建 400 錯誤
func BadRequest(message string) *Error {
	return New(http.StatusBadRequest, message)
}

// Unauthorized 創建 401 錯誤
func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, message)
}

// Forbidden 創建 403 錯誤
func Forbidden(message string) *Error {
	return New(http.StatusForbidden, message)
}

// NotFound 創建 404 錯誤
func NotFound(message string) *Error {
	return New(http.StatusNotFound, message)
}

// InternalServer 創建 500 錯誤
func InternalServer(message string) *Error {
	return New(http.StatusInternalServerError, message)
}
