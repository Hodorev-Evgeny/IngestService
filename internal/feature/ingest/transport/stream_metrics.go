package feature_ingest_transport

import (
	"fmt"
	"io"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
)

func (c IngestCase) StreamMetrics(stream pb.Ingest_StreamMetricsServer) error {
	for {
		message, err := stream.Recv()
		if err == io.EOF {
			ans := &pb.ResponseEventSend{
				Message: "stream close",
				Status:  pb.StatusSend_SUCCESSFULLY,
			}
			if err := stream.SendAndClose(ans); err != nil {
				return fmt.Errorf("stream send and close: %w", err)
			}
			return nil
		}
		if err != nil {
			return fmt.Errorf("receive failed: %w", err)
		}

		fmt.Printf(message.String())
	}
}
