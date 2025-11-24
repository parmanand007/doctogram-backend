package logger

import (
	"go.uber.org/zap"
)

type Logger struct {
	*zap.SugaredLogger
}

func New() *Logger {
	lg, _ := zap.NewProduction()
	return &Logger{lg.Sugar()}
}
