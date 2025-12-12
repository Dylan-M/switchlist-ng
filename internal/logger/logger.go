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
