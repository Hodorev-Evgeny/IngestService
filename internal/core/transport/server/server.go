package core_server

import (
	"context"
	"fmt"
	"log"
	"net"

	core_logger "github.com/Hodorev-Evgeny/IngestService/internal/core/logger"
	core_middleware "github.com/Hodorev-Evgeny/IngestService/internal/core/transport/middleware"
	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type IngestTransport interface {
	StreamMetrics(
		ctx context.Context,
		stream pb.Ingest_StreamMetricsServer,
	) error

	StreamLogs(
		ctx context.Context,
		stream pb.Ingest_StreamLogsServer,
	) error
}

type Server struct {
	pb.UnimplementedIngestServer
	ingestcase IngestTransport
	config     ServerConfig
	log        core_logger.Logger
}

func NewServer(
	config ServerConfig,
	ingestcase IngestTransport,
) *Server {
	return &Server{
		config:     config,
		ingestcase: ingestcase,
	}
}

func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%s", s.config.ADDR))
	if err != nil {
		return err
	}

	opts := []grpc.ServerOption{
		grpc.ChainStreamInterceptor(
			core_middleware.LoggerStream,
			core_middleware.PanicRecovery,
		),
	}
	grpcServer := grpc.NewServer(opts...)
	pb.RegisterIngestServer(grpcServer, s)
	reflection.Register(grpcServer) /// убрать на продакшене

	ch := make(chan error)
	go func() {
		defer close(ch)

		if err := grpcServer.Serve(lis); err != nil {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		return err
	case <-ctx.Done():
		grpcServer.Stop()
		log.Println("grpc server stopped")
		return nil
	}
	return nil
}
