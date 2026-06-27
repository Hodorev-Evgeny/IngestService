package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	core_logger "github.com/Hodorev-Evgeny/IngestService/internal/core/logger"
	core_kafka "github.com/Hodorev-Evgeny/IngestService/internal/core/repository/kafka"
	core_server "github.com/Hodorev-Evgeny/IngestService/internal/core/transport/server"
	feature_ingest_repository "github.com/Hodorev-Evgeny/IngestService/internal/feature/ingest/repository"
	feature_ingest_service "github.com/Hodorev-Evgeny/IngestService/internal/feature/ingest/service"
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

	kafkaConfig := core_kafka.MustProducerKafkaConfig()
	producer, errkafka := core_kafka.NewKafkaProducer(kafkaConfig)
	if errkafka != nil {
		logger.Fatal("error creating kafka producer", zap.Error(errkafka))
		return
	}

	ingestRepository := feature_ingest_repository.CreateIngestRepository(producer)
	ingestService := feature_ingest_service.NewIngestService(ingestRepository)
	ingestCase := feature_ingest_transport.NewIngestCase(ingestService)
	server := core_server.NewServer(serverconfig, ingestCase)

	logger.Info("starting server")
	if err := server.Start(ctx); err != nil {
		logger.Error("error starting server", zap.Error(err))
	}
}
