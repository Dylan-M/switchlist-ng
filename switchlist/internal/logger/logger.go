package logger

import (
    "log"
    "os"
)

var (
    InfoLog  *log.Logger
    ErrorLog *log.Logger
)

func init() {
    InfoLog = log.New(os.Stdout, "[INFO] ", log.LstdFlags)
    ErrorLog = log.New(os.Stderr, "[ERROR] ", log.LstdFlags)
}

func Info(v ...interface{}) { InfoLog.Println(v...) }
func Infof(format string, v ...interface{}) { InfoLog.Printf(format+"\n", v...) }
func Error(v ...interface{}) { ErrorLog.Println(v...) }
func Errorf(format string, v ...interface{}) { ErrorLog.Printf(format+"\n", v...) }
