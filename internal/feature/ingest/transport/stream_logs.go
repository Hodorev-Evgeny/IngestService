package feature_ingest_transport

import (
	"context"
	"fmt"
	"io"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
)

func (c IngestCase) StreamLogs(ctx context.Context, stream pb.Ingest_StreamLogsServer) error {
	dataToSend := make([]core_domain.LogDomain, 0)
	for {
		message, err := stream.Recv()
		log_domain := core_domain.RequestToDomain(message)
		dataToSend = append(dataToSend, log_domain)

		if err := stream.Context().Err(); err != nil {
			return err
		}

		if err == io.EOF {
			ans := &pb.ResponseEventSend{}
			if e := c.service.StreamLogs(ctx, dataToSend); e != nil {
				ans = &pb.ResponseEventSend{
					Message: fmt.Sprintf("Stream logs error: %v", e),
					Status:  pb.StatusSend_SERVER_ERROR,
				}
			} else {
				ans = &pb.ResponseEventSend{
					Message: "Stream closed.",
					Status:  pb.StatusSend_SUCCESSFULLY,
				}
			}
			if err := stream.SendAndClose(ans); err != nil {
				return fmt.Errorf("stream send and close: %w", err)
			}
			return nil
		}
		if err != nil {
			// дожидаться окончания функции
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
