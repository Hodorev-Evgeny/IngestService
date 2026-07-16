package core_domain

import (
	"time"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MetricDomain struct {
	ServerID        int64
	UsageCPU        float32
	UsageMem        float32
	CountGoroutines int64
	Uptime          time.Duration
	CountRequests   int64
	CountErrors     int64
	TimeEvent       time.Time
}

func MetricsRequestToDomain(req *pb.RequestMetric) MetricDomain {
	if req == nil {
		return MetricDomain{}
	}
	return MetricDomain{
		ServerID:        req.ServerId,
		UsageCPU:        req.UsageCpu,
		UsageMem:        req.UsageMemory,
		CountGoroutines: req.CountGoroutines,
		Uptime:          req.Uptime.AsDuration(),
		CountRequests:   req.CountRequest,
		CountErrors:     req.CountError,
		TimeEvent:       req.TemeEvent.AsTime(),
	}
}

func MetricDomainToProto(res MetricDomain) *pb.RequestMetric {
	return &pb.RequestMetric{
		ServerId:        res.ServerID,
		UsageCpu:        res.UsageCPU,
		UsageMemory:     res.UsageMem,
		CountGoroutines: res.CountGoroutines,
		Uptime:          durationpb.New(res.Uptime),
		CountRequest:    res.CountRequests,
		CountError:      res.CountErrors,
		TemeEvent:       timestamppb.New(res.TimeEvent),
	}
}
