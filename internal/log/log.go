package log

import (
	"context"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger 介面
// 支援 GCP Logging 標準欄位
// severity: debug/info/warning/error/critical
// trace: 可串接 GCP TraceId
// labels: 其他自定義欄位

type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	With(fields ...Field) Logger
}

type Field = zap.Field

type zapLogger struct {
	z *zap.Logger
}

// Config 日誌配置
type Config struct {
	Level      string
	TimeFormat func(time.Time, zapcore.PrimitiveArrayEncoder)
	CallerSkip int
}

// TraceFieldFromContext 從上下文中獲取追蹤欄位
func TraceFieldFromContext(ctx context.Context) Field {
	if ctx == nil {
		return zap.Skip()
	}

	// 從上下文中獲取追蹤 ID
	if traceID, ok := ctx.Value("trace_id").(string); ok && traceID != "" {
		return zap.String("trace", traceID)
	}

	return zap.Skip()
}

// New 建立符合 GCP Logging 的 json logger
func New(cfg *Config) Logger {
	if cfg == nil {
		cfg = &Config{
			Level:      "info",
			TimeFormat: zapcore.RFC3339NanoTimeEncoder,
			CallerSkip: 1,
		}
	}

	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "severity",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "message",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    gcpLevelEncoder,
		EncodeTime:     cfg.TimeFormat,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	lvl := zapcore.InfoLevel
	switch cfg.Level {
	case "debug":
		lvl = zapcore.DebugLevel
	case "warn":
		lvl = zapcore.WarnLevel
	case "error":
		lvl = zapcore.ErrorLevel
	case "fatal":
		lvl = zapcore.FatalLevel
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderCfg),
		zapcore.AddSync(os.Stdout),
		lvl,
	)
	z := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(cfg.CallerSkip), zap.AddStacktrace(zapcore.ErrorLevel))
	return &zapLogger{z: z}
}

// GCP severity 對應
func gcpLevelEncoder(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	switch l {
	case zapcore.DebugLevel:
		enc.AppendString("DEBUG")
	case zapcore.InfoLevel:
		enc.AppendString("INFO")
	case zapcore.WarnLevel:
		enc.AppendString("WARNING")
	case zapcore.ErrorLevel:
		enc.AppendString("ERROR")
	case zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel:
		enc.AppendString("CRITICAL")
	default:
		enc.AppendString("DEFAULT")
	}
}

func (l *zapLogger) Debug(msg string, fields ...Field) { l.z.Debug(msg, fields...) }
func (l *zapLogger) Info(msg string, fields ...Field)  { l.z.Info(msg, fields...) }
func (l *zapLogger) Warn(msg string, fields ...Field)  { l.z.Warn(msg, fields...) }
func (l *zapLogger) Error(msg string, fields ...Field) { l.z.Error(msg, fields...) }
func (l *zapLogger) Fatal(msg string, fields ...Field) { l.z.Fatal(msg, fields...) }
func (l *zapLogger) With(fields ...Field) Logger       { return &zapLogger{z: l.z.With(fields...)} }
