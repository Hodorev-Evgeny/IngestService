package feature_ingest_service

import (
	"context"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
)

type IngestRepository interface {
	SendLog(
		ctx context.Context,
		log []core_domain.LogDomain,
	) error

	SendMetrics(
		ctx context.Context,
		metrics []core_domain.MetricDomain,
	) error
}

type IngestService struct {
	repository IngestRepository
}

func NewIngestService(
	repository IngestRepository,
) *IngestService {
	return &IngestService{
		repository: repository,
	}
}
