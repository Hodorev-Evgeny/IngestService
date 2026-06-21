package core_server

import (
	core_logger "IngestService/internal/core/logger"
	"context"
	"fmt"
	"log"
	"net"
	"time"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedIngestServer
	config ServerConfig
	log    core_logger.Logger
}

func NewServer(
	config ServerConfig,
) *Server {
	return &Server{
		config: config,
	}
}

func (s *Server) Start(ctx context.Context) error {
	lis, err := net.Listen("tcp", fmt.Sprintf("localhost:%s", s.config.ADDR))
	if err != nil {
		return err
	}

	opts := []grpc.ServerOption{}
	grpcServer := grpc.NewServer(opts...)
	pb.RegisterIngestServer(grpcServer, s)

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
		stop := make(chan struct{})
		go func() {
			defer close(stop)
			grpcServer.GracefulStop()
		}()

		select {
		case <-stop:
			log.Println("grpc server stopped")
			return nil
		case <-time.After(s.config.TIMEOUT):
			log.Println("grpc server timeout")
			grpcServer.Stop()
		}
	}
	return nil
}
