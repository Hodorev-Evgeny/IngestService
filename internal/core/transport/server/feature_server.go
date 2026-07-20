package core_server

import (
	"context"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
)

func (s *Server) RegisterServer(
	ctx context.Context,
	req *pb.RequestRegisterServer,
) (*pb.ResponseRegisterServer, error) {
	return &pb.ResponseRegisterServer{}, nil
}

func (s *Server) GiveHeartbeat(
	ctx context.Context,
	req *pb.RequestHeartbeat,
) (*pb.ResponseHeartbeat, error) {
	return &pb.ResponseHeartbeat{}, nil
}

func (s *Server) StreamMetrics(
	stream pb.Ingest_StreamMetricsServer,
) error {
	ctx, cancel := context.WithTimeout(stream.Context(), s.config.TIMEOUT)
	defer cancel()
	
	return s.ingestcase.StreamMetrics(ctx, stream)
}

func (s *Server) StreamLogs(
	stream pb.Ingest_StreamLogsServer,
) error {
	ctx, cancel := context.WithTimeout(stream.Context(), s.config.TIMEOUT)
	defer cancel()

	return s.ingestcase.StreamLogs(ctx, stream)
}
