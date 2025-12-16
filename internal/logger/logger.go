package logger

import (
	"context"
	"log"
	"os"
	"sync"

	cfgpkg "github.com/Dylan-M/switchlist-ng/internal/config"
)

var (
	// exported logger variables used by tests and other packages
	InfoLog    *log.Logger
	ErrorLog   *log.Logger
	DebugLog   *log.Logger
	fileHandle *os.File
	mu         sync.Mutex
)

// Init initializes simple stdlib loggers according to the provided config.
func Init(cfg *cfgpkg.Config) error {
	mu.Lock()
	defer mu.Unlock()
	if cfg == nil {
		cfg = &cfgpkg.Config{}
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

// Error logs an error-level message.
func Error(v ...interface{}) {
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

// Debug logs a debug-level message.
func Debug(v ...interface{}) {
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

// WithTrace is a stub that would extract trace metadata from context when using OTel.
func WithTrace(ctx context.Context) string {
	return ""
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
