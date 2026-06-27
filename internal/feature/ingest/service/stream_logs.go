package feature_ingest_service

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
)

func (s *IngestService) StreamLogs(
	ctx context.Context,
	reqlog []core_domain.LogDomain,
) error {
	// валидация
	if err := s.repository.SendLog(ctx, reqlog); err != nil {
		return fmt.Errorf("error during sending logs: %w", err)
	}

	return nil
}
