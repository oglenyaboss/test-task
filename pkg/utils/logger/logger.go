package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

// Init инициализирует логгер
func Init() {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)
	Log.SetFormatter(&logrus.JSONFormatter{})
	Log.SetLevel(logrus.InfoLevel)
}

// GetLogger возвращает экземпляр логгера
func GetLogger() *logrus.Logger {
	if Log == nil {
		Init()
	}
	return Log
}
