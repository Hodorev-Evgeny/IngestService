package feature_ingest_repository

import (
	"context"
	"fmt"
	"time"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
	"github.com/golang/protobuf/proto"
)

func (r *IngestRepository) SendMetrics(
	ctx context.Context,
	metrics []core_domain.MetricDomain,
) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	for _, item := range metrics {
		prt := core_domain.MetricDomainToProto(item)
		resp, err := proto.Marshal(prt)
		if err != nil {
			return fmt.Errorf("could not marshal metrics entry: %w", err)
		}

		if err := r.producer.Produce("event.metrics", resp); err != nil {
			return fmt.Errorf("could not produce metrics: %w", err)
		}
	}

	return nil
}
