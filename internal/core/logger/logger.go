package core_logger

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
	file *os.File
}

func CreateLogger(config LoggerConfig) (*Logger, error) {
	zapLevel := zap.NewAtomicLevel()
	if err := zapLevel.UnmarshalText([]byte(config.LEVEL)); err != nil {
		return nil, fmt.Errorf("failed to parse level: %w", err)
	}

	if err := os.MkdirAll(config.FOLDER, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	timeset := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	loggerFilePath := filepath.Join(
		config.FOLDER,
		timeset+".log",
	)

	logFile, err := os.OpenFile(loggerFilePath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02T15:04:05.000Z")

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(zapEncoder, logFile, zapLevel),
		zapcore.NewCore(zapEncoder, os.Stdout, zapLevel))

	logger := zap.New(core, zap.AddCaller())

	return &Logger{
		logger,
		logFile,
	}, nil
}

func (l *Logger) Close() {
	if err := l.file.Close(); err != nil {
		fmt.Printf("failed to close log file: %v", err)
	}
}
