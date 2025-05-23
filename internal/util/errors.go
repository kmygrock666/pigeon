package util

import "net/http"

// AppError 應用程式錯誤
type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

// NewError 創建新的錯誤
func NewError(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// NewBadRequestError 創建 400 錯誤
func NewBadRequestError(message string) *AppError {
	return NewError(http.StatusBadRequest, message)
}

// NewUnauthorizedError 創建 401 錯誤
func NewUnauthorizedError(message string) *AppError {
	return NewError(http.StatusUnauthorized, message)
}

// NewForbiddenError 創建 403 錯誤
func NewForbiddenError(message string) *AppError {
	return NewError(http.StatusForbidden, message)
}

// NewNotFoundError 創建 404 錯誤
func NewNotFoundError(message string) *AppError {
	return NewError(http.StatusNotFound, message)
}

// NewInternalServerError 創建 500 錯誤
func NewInternalServerError(message string) *AppError {
	return NewError(http.StatusInternalServerError, message)
}
