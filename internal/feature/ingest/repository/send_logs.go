package feature_ingest_repository

import (
	"context"
	"fmt"
	"time"

	core_domain "github.com/Hodorev-Evgeny/IngestService/internal/core/domain"
	"github.com/golang/protobuf/proto"
)

func (r *IngestRepository) SendLog(
	ctx context.Context,
	log []core_domain.LogDomain,
) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	for _, item := range log {
		prt := core_domain.DomainToProto(item)
		resp, err := proto.Marshal(prt)
		if err != nil {
			return fmt.Errorf("could not marshal log entry: %w", err)
		}

		if err := r.producer.Produce("event.log", resp); err != nil {
			return fmt.Errorf("could not produce log: %w", err)
		}
	}

	return nil
}
