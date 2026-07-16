package feature_ingest_transport

import (
	"context"
	"fmt"
	"io"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
)

func (c IngestCase) StreamMetrics(ctx context.Context, stream pb.Ingest_StreamMetricsServer) error {
	dataToSend := make([]core_domain.MetricDomain, 0)
	for {
		message, err := stream.Recv()

		if err == io.EOF {
			ans := &pb.ResponseEventSend{}
			if e := c.service.StreamMetrics(ctx, dataToSend); e != nil {
				ans = &pb.ResponseEventSend{
					Message: fmt.Sprintf("Stream metrics error: %v", e),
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

		if err := stream.Context().Err(); err != nil {
			return err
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

		metric_domain := core_domain.MetricsRequestToDomain(message)
		dataToSend = append(dataToSend, metric_domain)
	}
}
