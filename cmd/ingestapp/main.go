package main

import (
	core_logger "IngestService/internal/core/logger"
	core_server "IngestService/internal/core/transport/server"
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	serverconfig := core_server.MustNewServerConfig()
	time.Local = serverconfig.TIMEZONE

	conflogger := core_logger.MustNewLoggerConfig()
	logger, err := core_logger.CreateLogger(conflogger)
	if err != nil {
		fmt.Printf("error creating logger: %v\n", err)
	}

	server := core_server.NewServer(serverconfig)

	logger.Info("starting server")
	if err := server.Start(ctx); err != nil {
		logger.Error("error starting server", zap.Error(err))
	}
}
