package monitoring

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger is a wrapper around zap.Logger with additional convenience methods
type Logger struct {
	*zap.Logger
}

// Config holds logging configuration
type LogConfig struct {
	Level       string `yaml:"level" env:"LOG_LEVEL" env-default:"info"`
	Encoding    string `yaml:"encoding" env:"LOG_ENCODING" env-default:"console"`
	OutputPath  string `yaml:"output_path" env:"LOG_OUTPUT_PATH" env-default:"stdout"`
	ErrorPath   string `yaml:"error_path" env:"LOG_ERROR_PATH" env-default:"stderr"`
	Development bool   `yaml:"development" env:"LOG_DEVELOPMENT" env-default:"false"`
}

// NewLogger creates a new configured logger
func NewLogger(cfg *LogConfig) (*Logger, error) {
	var zapConfig zap.Config

	if cfg.Development {
		zapConfig = zap.NewDevelopmentConfig()
	} else {
		zapConfig = zap.NewProductionConfig()
	}

	// Set log level
	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		level = zapcore.InfoLevel
	}
	zapConfig.Level = zap.NewAtomicLevelAt(level)

	// Set encoding
	zapConfig.Encoding = cfg.Encoding

	// Set output paths
	zapConfig.OutputPaths = []string{cfg.OutputPath}
	zapConfig.ErrorOutputPaths = []string{cfg.ErrorPath}

	// Customize encoder config
	zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapConfig.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	zapConfig.EncoderConfig.EncodeDuration = zapcore.StringDurationEncoder
	zapConfig.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	zapConfig.EncoderConfig.TimeKey = "timestamp"
	zapConfig.EncoderConfig.LevelKey = "level"
	zapConfig.EncoderConfig.NameKey = "logger"
	zapConfig.EncoderConfig.CallerKey = "caller"
	zapConfig.EncoderConfig.MessageKey = "message"
	zapConfig.EncoderConfig.StacktraceKey = "stacktrace"

	// Build logger
	zapLogger, err := zapConfig.Build()
	if err != nil {
		return nil, err
	}

	return &Logger{zapLogger}, nil
}

// NewDefaultLogger creates a logger with default configuration
func NewDefaultLogger() (*Logger, error) {
	cfg := &LogConfig{
		Level:       "info",
		Encoding:    "console",
		OutputPath:  "stdout",
		ErrorPath:   "stderr",
		Development: os.Getenv("APP_ENV") == "development",
	}
	return NewLogger(cfg)
}

// WithFields creates a new logger with additional fields
func (l *Logger) WithFields(fields ...zap.Field) *Logger {
	return &Logger{l.Logger.With(fields...)}
}

// WithComponent adds a component field to the logger
func (l *Logger) WithComponent(component string) *Logger {
	return l.WithFields(zap.String("component", component))
}

// WithRequestID adds a request ID field to the logger
func (l *Logger) WithRequestID(requestID string) *Logger {
	return l.WithFields(zap.String("request_id", requestID))
}

// WithError adds an error field to the logger
func (l *Logger) WithError(err error) *Logger {
	return l.WithFields(zap.Error(err))
}

// Debug logs a debug message with fields
func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.Logger.Debug(msg, fields...)
}

// Info logs an info message with fields
func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.Logger.Info(msg, fields...)
}

// Warn logs a warning message with fields
func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.Logger.Warn(msg, fields...)
}

// Error logs an error message with fields
func (l *Logger) Error(msg string, fields ...zap.Field) {
	l.Logger.Error(msg, fields...)
}

// Fatal logs a fatal message with fields and exits
func (l *Logger) Fatal(msg string, fields ...zap.Field) {
	l.Logger.Fatal(msg, fields...)
}

// Panic logs a panic message with fields and panics
func (l *Logger) Panic(msg string, fields ...zap.Field) {
	l.Logger.Panic(msg, fields...)
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// LoggingMiddleware provides common logging fields for HTTP requests
type LoggingMiddleware struct {
	logger *Logger
}

// NewLoggingMiddleware creates a new logging middleware
func NewLoggingMiddleware(logger *Logger) *LoggingMiddleware {
	return &LoggingMiddleware{logger: logger}
}

// RequestFields returns common fields for HTTP request logging
func (lm *LoggingMiddleware) RequestFields(method, path, remoteAddr, userAgent string) []zap.Field {
	return []zap.Field{
		zap.String("method", method),
		zap.String("path", path),
		zap.String("remote_addr", remoteAddr),
		zap.String("user_agent", userAgent),
		zap.Time("timestamp", time.Now()),
	}
}

// ResponseFields returns common fields for HTTP response logging
func (lm *LoggingMiddleware) ResponseFields(statusCode int, duration time.Duration) []zap.Field {
	return []zap.Field{
		zap.Int("status_code", statusCode),
		zap.Duration("duration", duration),
	}
}

// Structured logging helpers for common operations

// LogIndexingEvent logs an indexing event
func (l *Logger) LogIndexingEvent(blockNumber int64, txHash string, eventCount int, network string) {
	l.Info("Indexed block",
		zap.Int64("block_number", blockNumber),
		zap.String("transaction_hash", txHash),
		zap.Int("event_count", eventCount),
		zap.String("network", network),
		zap.Time("timestamp", time.Now()),
	)
}

// LogDatabaseOperation logs a database operation
func (l *Logger) LogDatabaseOperation(operation string, table string, duration time.Duration, rowsAffected int64) {
	l.Debug("Database operation",
		zap.String("operation", operation),
		zap.String("table", table),
		zap.Duration("duration", duration),
		zap.Int64("rows_affected", rowsAffected),
		zap.Time("timestamp", time.Now()),
	)
}

// LogAPIRequest logs an API request
func (l *Logger) LogAPIRequest(method, path string, statusCode int, duration time.Duration, clientIP, userAgent string) {
	fields := []zap.Field{
		zap.String("method", method),
		zap.String("path", path),
		zap.Int("status_code", statusCode),
		zap.Duration("duration", duration),
		zap.Time("timestamp", time.Now()),
	}

	if clientIP != "" {
		fields = append(fields, zap.String("client_ip", clientIP))
	}

	if userAgent != "" {
		fields = append(fields, zap.String("user_agent", userAgent))
	}

	l.Info("API request", fields...)
}

// LogErrorWithContext logs an error with context
func (l *Logger) LogErrorWithContext(err error, context string, fields ...zap.Field) {
	allFields := append([]zap.Field{
		zap.Error(err),
		zap.String("context", context),
		zap.Time("timestamp", time.Now()),
	}, fields...)

	l.Error("Operation failed", allFields...)
}

// LogStartup logs application startup
func (l *Logger) LogStartup(service string, version string, pid int) {
	l.Info("Service starting",
		zap.String("service", service),
		zap.String("version", version),
		zap.Int("pid", pid),
		zap.Time("timestamp", time.Now()),
	)
}

// LogShutdown logs application shutdown
func (l *Logger) LogShutdown(service string, reason string) {
	l.Info("Service shutting down",
		zap.String("service", service),
		zap.String("reason", reason),
		zap.Time("timestamp", time.Now()),
	)
}

// LogHealthCheck logs a health check result
func (l *Logger) LogHealthCheck(component string, status string, duration time.Duration, details map[string]interface{}) {
	fields := []zap.Field{
		zap.String("component", component),
		zap.String("status", status),
		zap.Duration("duration", duration),
		zap.Time("timestamp", time.Now()),
	}

	for key, value := range details {
		fields = append(fields, zap.Any(key, value))
	}

	l.Debug("Health check", fields...)
}
