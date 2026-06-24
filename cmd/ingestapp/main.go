package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	core_logger "github.com/Hodorev-Evgeny/IngestService/internal/core/logger"
	core_server "github.com/Hodorev-Evgeny/IngestService/internal/core/transport/server"
	feature_ingest_transport "github.com/Hodorev-Evgeny/IngestService/internal/feature/ingest/transport"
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

	ingestCase := feature_ingest_transport.NewIngestCase(nil)
	server := core_server.NewServer(serverconfig, ingestCase)

	logger.Info("starting server")
	if err := server.Start(ctx); err != nil {
		logger.Error("error starting server", zap.Error(err))
	}
}
