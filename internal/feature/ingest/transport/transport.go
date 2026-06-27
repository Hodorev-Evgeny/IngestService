package feature_ingest_transport

import (
	"context"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
)

type IngestService interface {
	StreamLogs(
		ctx context.Context,
		reqlog []core_domain.LogDomain,
	) error
}

type IngestCase struct {
	service IngestService
}

func NewIngestCase(
	service IngestService,
) IngestCase {
	return IngestCase{
		service: service,
	}
}
