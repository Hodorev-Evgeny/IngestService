package core_middleware

import (
	"context"

	"google.golang.org/grpc"
)

type ServerMiddlewareStream func(
	srv interface{},
	stream grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error

type ServerMiddlewareUnary func(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp interface{}, err error)
