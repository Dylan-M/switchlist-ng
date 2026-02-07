package logger

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	cfgpkg "github.com/Dylan-M/switchlist-ng/internal/config"
	"go.opentelemetry.io/otel/trace"
)

// LogLevel represents the severity level of log messages
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	// exported logger variables used by tests and other packages
	InfoLog    *log.Logger
	ErrorLog   *log.Logger
	DebugLog   *log.Logger
	fileHandle *os.File
	mu         sync.Mutex
	// serviceName is set during Init from config and included in WithTrace output
	serviceName string
	// currentLevel controls which messages are logged
	currentLevel LogLevel = LevelInfo
	// enableSemanticConventions controls whether to include trace context in logs
	enableSemanticConventions bool = true
)

// parseLevel converts a string log level to LogLevel
func parseLevel(levelStr string) LogLevel {
	switch strings.ToLower(levelStr) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	default:
		return LevelInfo // default to info
	}
}

// shouldLog returns true if a message at the given level should be logged
func shouldLog(level LogLevel) bool {
	return level >= currentLevel
}

// Init initializes simple stdlib loggers according to the provided config.
func Init(cfg *cfgpkg.Config) error {
	mu.Lock()
	defer mu.Unlock()
	if cfg == nil {
		cfg = &cfgpkg.Config{}
	}
	// capture configured service name for semantic convention inclusion
	if cfg.OTel.ServiceName != "" {
		serviceName = cfg.OTel.ServiceName
	} else {
		serviceName = "switchlist-ng"
	}
	// Set log level from config
	if cfg.Logging.Level != "" {
		currentLevel = parseLevel(cfg.Logging.Level)
	}
	InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	DebugLog = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
	if cfg.Logging.File != "" {
		f, err := os.OpenFile(cfg.Logging.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return err
		}
		fileHandle = f
	}
	return nil
}

// Info logs an info-level message.
func Info(v ...interface{}) {
	if !shouldLog(LevelInfo) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if InfoLog == nil {
		InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	}
	InfoLog.Println(v...)
	if fileHandle != nil {
		log.New(fileHandle, "[INFO] ", log.LstdFlags).Println(v...)
	}
}

// Infof logs a formatted info message.
func Infof(format string, v ...interface{}) {
	if !shouldLog(LevelInfo) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if InfoLog == nil {
		InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	}
	InfoLog.Printf(format+"\n", v...)
	if fileHandle != nil {
		log.New(fileHandle, "[INFO] ", log.LstdFlags).Printf(format+"\n", v...)
	}
}

// InfoWithContext logs an info message with OTel semantic conventions from context.
func InfoWithContext(ctx context.Context, v ...interface{}) {
	if !shouldLog(LevelInfo) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if InfoLog == nil {
		InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	}
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		InfoLog.Println(append(v, " ["+traceCtx+"]")...)
		if fileHandle != nil {
			log.New(fileHandle, "[INFO] ", log.LstdFlags).Println(append(v, " ["+traceCtx+"]")...)
		}
	} else {
		InfoLog.Println(v...)
		if fileHandle != nil {
			log.New(fileHandle, "[INFO] ", log.LstdFlags).Println(v...)
		}
	}
}

// InfofWithContext logs a formatted info message with OTel semantic conventions from context.
func InfofWithContext(ctx context.Context, format string, v ...interface{}) {
	if !shouldLog(LevelInfo) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if InfoLog == nil {
		InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
	}
	msg := fmt.Sprintf(format, v...)
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		msg = msg + " [" + traceCtx + "]"
	}
	InfoLog.Println(msg)
	if fileHandle != nil {
		log.New(fileHandle, "[INFO] ", log.LstdFlags).Println(msg)
	}
}

// Error logs an error-level message.
func Error(v ...interface{}) {
	if !shouldLog(LevelError) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if ErrorLog == nil {
		ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	}
	ErrorLog.Println(v...)
	if fileHandle != nil {
		log.New(fileHandle, "[ERROR] ", log.LstdFlags).Println(v...)
	}
}

// Errorf logs a formatted error message.
func Errorf(format string, v ...interface{}) {
	if !shouldLog(LevelError) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if ErrorLog == nil {
		ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	}
	ErrorLog.Printf(format+"\n", v...)
	if fileHandle != nil {
		log.New(fileHandle, "[ERROR] ", log.LstdFlags).Printf(format+"\n", v...)
	}
}

// ErrorWithContext logs an error message with OTel semantic conventions from context.
func ErrorWithContext(ctx context.Context, v ...interface{}) {
	if !shouldLog(LevelError) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if ErrorLog == nil {
		ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	}
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		ErrorLog.Println(append(v, " ["+traceCtx+"]")...)
		if fileHandle != nil {
			log.New(fileHandle, "[ERROR] ", log.LstdFlags).Println(append(v, " ["+traceCtx+"]")...)
		}
	} else {
		ErrorLog.Println(v...)
		if fileHandle != nil {
			log.New(fileHandle, "[ERROR] ", log.LstdFlags).Println(v...)
		}
	}
}

// ErrorfWithContext logs a formatted error message with OTel semantic conventions from context.
func ErrorfWithContext(ctx context.Context, format string, v ...interface{}) {
	if !shouldLog(LevelError) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if ErrorLog == nil {
		ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
	}
	msg := fmt.Sprintf(format, v...)
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		msg = msg + " [" + traceCtx + "]"
	}
	ErrorLog.Println(msg)
	if fileHandle != nil {
		log.New(fileHandle, "[ERROR] ", log.LstdFlags).Println(msg)
	}
}

// Debug logs a debug-level message.
func Debug(v ...interface{}) {
	if !shouldLog(LevelDebug) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if DebugLog == nil {
		DebugLog = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
	}
	DebugLog.Println(v...)
	if fileHandle != nil {
		log.New(fileHandle, "[DEBUG] ", log.LstdFlags).Println(v...)
	}
}

// Debugf logs a formatted debug message.
func Debugf(format string, v ...interface{}) {
	if !shouldLog(LevelDebug) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if DebugLog == nil {
		DebugLog = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
	}
	DebugLog.Printf(format+"\n", v...)
	if fileHandle != nil {
		log.New(fileHandle, "[DEBUG] ", log.LstdFlags).Printf(format+"\n", v...)
	}
}

// DebugWithContext logs a debug message with OTel semantic conventions from context.
func DebugWithContext(ctx context.Context, v ...interface{}) {
	if !shouldLog(LevelDebug) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if DebugLog == nil {
		DebugLog = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
	}
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		DebugLog.Println(append(v, " ["+traceCtx+"]")...)
		if fileHandle != nil {
			log.New(fileHandle, "[DEBUG] ", log.LstdFlags).Println(append(v, " ["+traceCtx+"]")...)
		}
	} else {
		DebugLog.Println(v...)
		if fileHandle != nil {
			log.New(fileHandle, "[DEBUG] ", log.LstdFlags).Println(v...)
		}
	}
}

// DebugfWithContext logs a formatted debug message with OTel semantic conventions from context.
func DebugfWithContext(ctx context.Context, format string, v ...interface{}) {
	if !shouldLog(LevelDebug) {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if DebugLog == nil {
		DebugLog = log.New(os.Stdout, "[DEBUG] ", log.LstdFlags)
	}
	msg := fmt.Sprintf(format, v...)
	traceCtx := ""
	if enableSemanticConventions && ctx != nil {
		traceCtx = WithTrace(ctx)
	}
	if traceCtx != "" {
		msg = msg + " [" + traceCtx + "]"
	}
	DebugLog.Println(msg)
	if fileHandle != nil {
		log.New(fileHandle, "[DEBUG] ", log.LstdFlags).Println(msg)
	}
}

// WithTrace is a stub that would extract trace metadata from context when using OTel.
func WithTrace(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return ""
	}
	// Emit commonly-used OTel semantic convention fields for logs.
	// Example: trace_id=..., span_id=..., service.name=...
	return fmt.Sprintf("trace_id=%s span_id=%s service.name=%s", sc.TraceID().String(), sc.SpanID().String(), serviceName)
}

// Close flushes and closes any file handles.
func Close() {
	mu.Lock()
	defer mu.Unlock()
	if fileHandle != nil {
		fileHandle.Close()
		fileHandle = nil
	}
}
