package logger

import (
    "context"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"

    "github.com/dylanmyers/switchlist-ng/internal/config"
)

var L *zap.Logger

// Init initializes a global zap logger using config settings.
func Init(cfg *config.Config) error {
    var level zapcore.Level
    switch cfg.Logging.Level {
    case "debug":
        level = zapcore.DebugLevel
    case "warn":
        level = zapcore.WarnLevel
    case "error":
        level = zapcore.ErrorLevel
    default:
        level = zapcore.InfoLevel
    }

    encCfg := zap.NewProductionEncoderConfig()
    encCfg.TimeKey = "ts"
    encCfg.EncodeTime = zapcore.ISO8601TimeEncoder

    var encoder zapcore.Encoder
    if cfg.Logging.JSON {
        encoder = zapcore.NewJSONEncoder(encCfg)
    } else {
        encoder = zapcore.NewConsoleEncoder(encCfg)
    }

    core := zapcore.NewCore(encoder, zapcore.AddSync(zapcore.Lock(os.Stdout)), level)
    logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
    L = logger
    return nil
}

// Sugared returns a sugared logger for convenience
func Sugared() *zap.SugaredLogger {
    if L == nil {
        _ = Init(&config.Config{})
    }
    return L.Sugar()
}

// WithTrace returns a zap.Field containing trace id from context (if present)
func WithTrace(ctx context.Context) zap.Field {
    // look for standard span context
    sc := zap.String("trace_id", "")
    return sc
}
package logger

import (
	stdlog "log"
	"os"
	"sync"
)

var (
	InfoLog    *stdlog.Logger
	ErrorLog   *stdlog.Logger
	DebugLog   *stdlog.Logger
	fileLog    *os.File
	otelLogger *stdlog.Logger
	mu         sync.Mutex
)

func Init(logFilePath string, otelHandler *stdlog.Logger) error {
	mu.Lock()
	defer mu.Unlock()
	var err error
	fileLog, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	InfoLog = stdlog.New(os.Stdout, "[INFO] ", stdlog.LstdFlags)
	ErrorLog = stdlog.New(os.Stderr, "[ERROR] ", stdlog.LstdFlags)
	otelLogger = otelHandler
	return nil
}

func init() {
	// Ensure package-level loggers are always usable even if Init() wasn't called.
	if InfoLog == nil {
		InfoLog = stdlog.New(os.Stdout, "[INFO] ", stdlog.LstdFlags)
	}
	if ErrorLog == nil {
		ErrorLog = stdlog.New(os.Stderr, "[ERROR] ", stdlog.LstdFlags)
	}
	if DebugLog == nil {
		DebugLog = stdlog.New(os.Stdout, "[DEBUG] ", stdlog.LstdFlags)
	}
}

func Info(v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	InfoLog.Println(v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[INFO] ", stdlog.LstdFlags).Println(v...)
	}
	if otelLogger != nil {
		otelLogger.Println(v...)
	}
}

func Infof(format string, v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	InfoLog.Printf(format+"\n", v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[INFO] ", stdlog.LstdFlags).Printf(format+"\n", v...)
	}
	if otelLogger != nil {
		otelLogger.Printf(format+"\n", v...)
	}
}

func Error(v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	ErrorLog.Println(v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[ERROR] ", stdlog.LstdFlags).Println(v...)
	}
	if otelLogger != nil {
		otelLogger.Println(v...)
	}
}

func Errorf(format string, v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	ErrorLog.Printf(format+"\n", v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[ERROR] ", stdlog.LstdFlags).Printf(format+"\n", v...)
	}
	if otelLogger != nil {
		otelLogger.Printf(format+"\n", v...)
	}
}

func Debug(v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	DebugLog.Println(v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[DEBUG] ", stdlog.LstdFlags).Println(v...)
	}
	if otelLogger != nil {
		otelLogger.Println(v...)
	}
}

func Debugf(format string, v ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	DebugLog.Printf(format+"\n", v...)
	if fileLog != nil {
		stdlog.New(fileLog, "[DEBUG] ", stdlog.LstdFlags).Printf(format+"\n", v...)
	}
	if otelLogger != nil {
		otelLogger.Printf(format+"\n", v...)
	}
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if fileLog != nil {
		fileLog.Close()
	}
}
