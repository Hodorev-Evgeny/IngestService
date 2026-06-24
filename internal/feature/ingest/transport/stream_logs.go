package feature_ingest_transport

import (
	"fmt"
	"io"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
)

func (c IngestCase) StreamLogs(stream pb.Ingest_StreamLogsServer) error {
	for {
		message, err := stream.Recv()
		if err == io.EOF {
			ans := &pb.ResponseEventSend{
				Message: "Stream closed.",
				Status:  pb.StatusSend_SUCCESSFULLY,
			}
			if err := stream.SendAndClose(ans); err != nil {
				return fmt.Errorf("stream send and close: %w", err)
			}
			return nil
		}
		if err != nil {
			ans := &pb.ResponseEventSend{
				Message: fmt.Sprintf("Stream closed with error: %d", err),
				Status:  pb.StatusSend_SERVER_ERROR,
			}
			if err := stream.SendAndClose(ans); err != nil {
				return fmt.Errorf("stream send and close: %w", err)
			}
		}

		fmt.Println(message)
	}
}
