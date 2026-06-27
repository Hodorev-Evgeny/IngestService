package core_domain

import (
	"time"

	pb "github.com/Hodorev-Evgeny/mini-observability-platform-api/api/ingest"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type LogDomain struct {
	ServerID       int64
	LogInformation string
	TimeEvent      time.Time
	ServiceID      int64
	ProjectID      int64
	InstanceID     int64
}

func RequestToDomain(req *pb.RequestLogs) LogDomain {
	if req == nil {
		return LogDomain{}
	}
	return LogDomain{
		ServerID:       req.ServerId,
		LogInformation: req.Log,
		TimeEvent:      req.TimeEvent.AsTime(),
		ServiceID:      req.ServiceId,
		ProjectID:      req.ProjectId,
		InstanceID:     req.InstanceId,
	}
}

func DomainToProto(domain LogDomain) *pb.RequestLogs {
	return &pb.RequestLogs{
		ServerId:   domain.ServerID,
		Log:        domain.LogInformation,
		TimeEvent:  timestamppb.New(domain.TimeEvent),
		ServiceId:  domain.ServiceID,
		ProjectId:  domain.ProjectID,
		InstanceId: domain.InstanceID,
	}
}

//дописать валидацию
