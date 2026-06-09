package logging

import (
    "fmt"
    "log"
    "os"
    "runtime"
    "path/filepath"
    "my-gin-example/pkg/file"
)

type Level int

const (
    DEBUG Level = iota
    INFO
    WARN
    ERROR
    FATAL
)

var (
    logFile *os.File
    logger  *log.Logger
)

func Setup() {
    var err error
    logFile, err = file.MustOpen(getLogFileName(), getLogFilePath())
    if err != nil {
        log.Fatalf("logging.Setup: %v", err)
    }
    logger = log.New(logFile, "", log.LstdFlags)
}

func mark(level Level) string {
    _, file, line, ok := runtime.Caller(2)
    if !ok {
        return ""
    }
    return fmt.Sprintf("[%s] %s:%d", levelStr(level), filepath.Base(file), line)
}

func levelStr(level Level) string {
    return [...]string{"DEBUG", "INFO", "WARN", "ERROR", "FATAL"}[level]
}

func Debug(v ...interface{}) {
    logger.Println(append([]interface{}{mark(DEBUG)}, v...)...)
}

func Info(v ...interface{}) {
    logger.Println(append([]interface{}{mark(INFO)}, v...)...)
}

func Warn(v ...interface{}) {
    logger.Println(append([]interface{}{mark(WARN)}, v...)...)
}

func Error(v ...interface{}) {
    logger.Println(append([]interface{}{mark(ERROR)}, v...)...)
}

func Fatal(v ...interface{}) {
    logger.Println(append([]interface{}{mark(FATAL)}, v...)...)
}