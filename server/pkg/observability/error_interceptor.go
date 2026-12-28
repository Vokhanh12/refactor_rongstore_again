package observability

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ErrorUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		if err == nil {
			return resp, nil
		}

		var multipleErr *dp.MultipleError
		if errors.As(err, &multipleErr) {
			return dispatcherErrors(resp, multipleErr)
		}

		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			return appError(resp, appErr)
		}

		return resp, status.Error(
			codes.Internal,
			"internal server error",
		)

	}
}

func handleDispatcherError() {

}

func handleCustomeError() {

}
