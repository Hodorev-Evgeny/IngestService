package feature_ingest_repository

import (
	core_kafka "github.com/Hodorev-Evgeny/IngestService/internal/core/repository/kafka"
)

type IngestRepository struct {
	producer core_kafka.Producer
}

func CreateIngestRepository(
	producer core_kafka.Producer,
) *IngestRepository {
	return &IngestRepository{
		producer: producer,
	}
}
