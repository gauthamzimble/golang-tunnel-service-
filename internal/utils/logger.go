package utils

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Log is the global, structured Zap logger
var Log *zap.Logger = zap.NewNop() // default to a safe Nop logger to prevent panics

// Automatically initialize the logger when the package is loaded
func init() {
	InitLogger()
}

// InitLogger configures the pure Zap Logger (not SugaredLogger) for structured logging
func InitLogger() {
	encoderConfig := zap.NewProductionEncoderConfig()
	// Use readable timestamps instead of epoch seconds
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // Colored output for console

	// For development/terminal visibility, we use a console encoder.
	// In production, you would swap this to zapcore.NewJSONEncoder(encoderConfig)
	encoder := zapcore.NewConsoleEncoder(encoderConfig)

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(os.Stdout),
		zap.DebugLevel,
	)

	Log = zap.New(core)
	zap.ReplaceGlobals(Log) // Optional: replace global zap logger
}

// Sync flushes any buffered log entries
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
