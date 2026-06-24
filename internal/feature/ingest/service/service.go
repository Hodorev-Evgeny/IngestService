package feature_ingest_service

type IngestRepository interface {
}

type IngestService struct {
	repository IngestRepository
}

func NewIngestService(
	repository IngestRepository,
) IngestService {
	return IngestService{
		repository: repository,
	}
}
