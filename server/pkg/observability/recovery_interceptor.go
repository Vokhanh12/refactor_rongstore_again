package observability

import (
	"context"

	"google.golang.org/grpc"
)

func RecoveryUnaryInterceptor() grpc.UnaryServerInterceptor {

	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
	}
}
