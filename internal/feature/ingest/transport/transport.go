package feature_ingest_transport

type IngestService interface {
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
