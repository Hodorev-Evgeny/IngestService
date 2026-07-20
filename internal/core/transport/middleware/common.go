package core_middleware

import (
	"fmt"
	"log"
	"time"

	core_logger "github.com/Hodorev-Evgeny/IngestService/internal/core/logger"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type NewStream struct {
	grpc.ServerStream
	logger *core_logger.Logger
}

func LoggerStream(
	srv interface{},
	stream grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	requestId := uuid.NewString()

	log.Printf("requestId: %s", requestId)

	err := handler(srv, stream)

	log.Printf("Closed function stream request: %s", fmt.Sprintf("request_id: %s", requestId))

	return err
}

func PanicRecovery(srv interface{}, stream grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	before := time.Now()
	log.Printf("Recovered from panic: %v", before)

	err := handler(srv, stream)

	log.Printf("<< outgoing response: %s",
		fmt.Sprintf("latency: %d", time.Now().Sub(before)),
	)

	return err
}
