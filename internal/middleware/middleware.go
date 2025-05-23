package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"pigeon/internal/di"
	"pigeon/internal/errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

// bodyLogWriter 是一個自定義的 ResponseWriter，用於捕獲回應內容
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Logger 請求日誌中間件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = di.GenerateRequestID()
			c.Header("X-Request-ID", requestID)
		}

		// 捕獲請求內容
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		// 捕獲回應內容
		blw := &bodyLogWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		cost := time.Since(start)
		container := di.FromContext(c.Request.Context())
		if container == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code":       http.StatusInternalServerError,
				"message":    "Container not found",
				"request_id": requestID,
			})
			return
		}

		logger := container.GetLogger()

		// 構建日誌字段
		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.String("method", c.Request.Method),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("cost", cost),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("context_id", fmt.Sprintf("%p", c.Request.Context())),
			zap.String("container_id", fmt.Sprintf("%p", container)),
		}

		// 添加請求內容
		if len(requestBody) > 0 {
			fields = append(fields, zap.String("request_body", string(json.RawMessage(requestBody))))
		}

		// 添加回應內容
		if blw.body.Len() > 0 {
			fields = append(fields, zap.String("response_body", string(json.RawMessage(blw.body.String()))))
		}

		if len(c.Errors) > 0 {
			logger.Error("request error",
				append(fields, zap.String("error", c.Errors.String()))...,
			)
			return
		}

		logger.Info("request completed", fields...)
	}
}

// Recovery 錯誤恢復中間件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				container := di.FromContext(c.Request.Context())
				if container == nil {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"code":       http.StatusInternalServerError,
						"message":    "Container not found",
						"request_id": c.GetHeader("X-Request-ID"),
					})
					return
				}

				logger := container.GetLogger()
				stack := di.GetStack()
				// 格式化stack trace,每行添加換行符
				formattedStack := strings.Join(strings.Split(stack, "\n"), "\n\t")
				logger.Error("panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.String("request_id", c.GetHeader("X-Request-ID")),
					zap.String("stack", "\n\t"+formattedStack),
				)

				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"code":       http.StatusInternalServerError,
					"message":    "Internal Server Error",
					"request_id": c.GetHeader("X-Request-ID"),
				})
			}
		}()
		c.Next()
	}
}

// CORS 跨域中間件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Request-ID")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// RateLimit 限流中間件
func RateLimit(limit int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(limit), limit)
	return func(c *gin.Context) {
		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code":       http.StatusTooManyRequests,
				"message":    "Too Many Requests",
				"request_id": c.GetHeader("X-Request-ID"),
			})
			return
		}
		c.Next()
	}
}

// Auth 認證中間件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// token := c.GetHeader("Authorization")
		// if token == "" {
		// 	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		// 		"code":       http.StatusUnauthorized,
		// 		"message":    "Unauthorized",
		// 		"request_id": c.GetHeader("X-Request-ID"),
		// 	})
		// 	return
		// }

		// // TODO: 實現 token 驗證邏輯
		// // 這裡只是示例，實際應該根據業務需求實現
		// if token != "valid-token" {
		// 	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		// 		"code":       http.StatusUnauthorized,
		// 		"message":    "Invalid Token",
		// 		"request_id": c.GetHeader("X-Request-ID"),
		// 	})
		// 	return
		// }

		c.Next()
	}
}

// ErrorHandler 錯誤處理中間件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			switch e := err.(type) {
			case *errors.Error:
				c.JSON(e.Code, gin.H{
					"code":       e.Code,
					"message":    e.Message,
					"request_id": c.GetHeader("X-Request-ID"),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":       http.StatusInternalServerError,
					"message":    "Internal Server Error",
					"request_id": c.GetHeader("X-Request-ID"),
				})
			}
		}
	}
}

// RequestID 請求ID中間件
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = di.GenerateRequestID()
		}
		c.Header("X-Request-ID", requestID)

		// 將請求 ID 添加到 context 中
		ctx := context.WithValue(c.Request.Context(), "request_id", requestID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// Timeout 超時中間件
func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		done := make(chan struct{})
		go func() {
			c.Next()
			close(done)
		}()

		select {
		case <-done:
			return
		case <-ctx.Done():
			c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{
				"code":       http.StatusGatewayTimeout,
				"message":    "Request Timeout",
				"request_id": c.GetHeader("X-Request-ID"),
			})
		}
	}
}

// Container 依賴注入容器中間件
func Container() gin.HandlerFunc {
	return func(c *gin.Context) {
		container := di.FromContext(c.Request.Context())
		if container == nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"code":       http.StatusInternalServerError,
				"message":    "Container not found",
				"request_id": c.GetHeader("X-Request-ID"),
			})
			return
		}
		c.Set("container", container)
		c.Next()
	}
}
