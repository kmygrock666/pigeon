package log

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm/logger"
)

type GormLogger struct {
	Logger Logger
	level  logger.LogLevel
}

func NewGormLogger(l Logger, level logger.LogLevel) *GormLogger {
	return &GormLogger{
		Logger: l,
		level:  level,
	}
}

func (l *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
	newlogger := *l
	newlogger.level = level
	return &newlogger
}

// RequestIDFieldFromContext 從上下文中獲取請求 ID
func RequestIDFieldFromContext(ctx context.Context) Field {
	if ctx == nil {
		return zap.Skip()
	}

	// 從上下文中獲取請求 ID
	if requestID, ok := ctx.Value("request_id").(string); ok && requestID != "" {
		return zap.String("request_id", requestID)
	}

	return zap.Skip()
}

func (l *GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	traceField := TraceFieldFromContext(ctx)
	requestIDField := RequestIDFieldFromContext(ctx)
	l.Logger.Info(msg, append([]Field{traceField, requestIDField}, zap.Any("data", data))...)
}

func (l *GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	traceField := TraceFieldFromContext(ctx)
	requestIDField := RequestIDFieldFromContext(ctx)
	l.Logger.Warn(msg, append([]Field{traceField, requestIDField}, zap.Any("data", data))...)
}

func (l *GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	traceField := TraceFieldFromContext(ctx)
	requestIDField := RequestIDFieldFromContext(ctx)
	l.Logger.Error(msg, append([]Field{traceField, requestIDField}, zap.Any("data", data))...)
}

func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	traceField := TraceFieldFromContext(ctx)
	requestIDField := RequestIDFieldFromContext(ctx)
	fields := []Field{
		traceField,
		requestIDField,
		zap.String("sql", sql),
		zap.Int64("rows", rows),
		zap.Int64("elapsed", elapsed.Nanoseconds()),
	}
	if err != nil {
		l.Logger.Error("gorm trace error", append(fields, zap.Error(err))...)
	} else {
		l.Logger.Info("gorm trace", fields...)
	}
}
