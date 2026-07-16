package feature_ingest_service

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
)

func (s *IngestService) StreamMetrics(
	ctx context.Context,
	reqmetric []core_domain.MetricDomain,
) error {
	if err := s.repository.SendMetrics(ctx, reqmetric); err != nil {
		return fmt.Errorf("error during sending metrics: %w", err)
	}

	return nil
}
