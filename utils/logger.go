package utils

import (
	"fmt"
	"time"
)

type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

func Log(level LogLevel, message string) {
	var color string
	switch level {
	case LogLevelDebug:
		color = "\033[34m"
	case LogLevelInfo:
		color = "\033[32m"
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("%s[%s] [%s] \n[%s]\n%s", color, timestamp, level, message, "\033[0m")
}
