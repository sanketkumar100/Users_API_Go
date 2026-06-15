package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	instance *zap.Logger
	once     sync.Once
)

// Init initialises the global Zap logger. Call once at startup.
func Init(env string) {
	once.Do(func() {
		var core zapcore.Core

		encoderCfg := zap.NewProductionEncoderConfig()
		encoderCfg.TimeKey = "timestamp"
		encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder

		if env == "production" {
			core = zapcore.NewCore(
				zapcore.NewJSONEncoder(encoderCfg),
				zapcore.AddSync(os.Stdout),
				zapcore.InfoLevel,
			)
		} else {
			encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
			core = zapcore.NewCore(
				zapcore.NewConsoleEncoder(encoderCfg),
				zapcore.AddSync(os.Stdout),
				zapcore.DebugLevel,
			)
		}

		instance = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	})
}

// Get returns the global logger, falling back to development config if not yet initialised.
func Get() *zap.Logger {
	if instance == nil {
		Init("development")
	}
	return instance
}

// Sync flushes any buffered log entries. Call on graceful shutdown.
func Sync() {
	if instance != nil {
		_ = instance.Sync()
	}
}