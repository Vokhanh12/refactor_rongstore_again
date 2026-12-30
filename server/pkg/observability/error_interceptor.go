package observability

import (
	"context"
	"errors"

	"github.com/golang/protobuf/proto"
	comv1rs "github.com/vokhanh12/refactor-rongstore-again/server/gen/proto/core/common/v1/resources"
	errsp "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/errorspec"
	"github.com/vokhanh12/refactor-rongstore-again/server/pkg/observability/grpc"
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

		// Mutate, view engine
		var batchErr *errsp.BatchErrors //  in apperr, error
		if errors.As(err, &batchErr) {
			return handleDispatcherError(resp, batchErr)
		}

		// Base
		var appErr *errsp.AppError // in apperror
		if errors.As(err, &appErr) {
			return handleCustomeError(resp, appErr)
		}

		// Base // in orgin error
		return resp, status.Error(
			codes.Internal,
			"internal server error",
		)

	}
}

func handleDispatcherError(
	resp any,
	batchErr *errsp.BatchErrors,
) (any, error) {

	if batchErr == nil || batchErr.Empty() {
		return resp, nil
	}

	message := make([]proto.Message, 0, len(batchErr.Items)+1)

	for _, opfail := range batchErr.Items {

		if opfail == nil {
			continue
		}

		metadata := &comv1rs.MetadataReponse{}

		// 1. HANDLE CUSTOM ERROR
		// 2. HANDLE ORGIN ERROR
		// 3. CUSTOM BASE REPONSE FOR CUSTOME AND ORGIN IN TRANSPORT

		var aerr *errsp.AppError
		if errors.As(opfail.Cause, &aerr) {

			violations := make([]*comv1rs.Violation, 0, len(aerr.Violations))

			for _, vio := range violations {
				violations = append(violations, &comv1rs.Violation{
					Field:   vio.Field,
					Message: vio.Message,
					Reason:  vio.Reason,
					Hint:    vio.Hint,
				})
			}

			status, err := grpc.ToStatus(aerr.Code, aerr.Message, &comv1rs.ErrorDetailnfo{
				Metadata:   metadata,
				Reason:     aerr.Code,
				Domain:     aerr.Domain,
				Layer:      aerr.Layer,
				Message:    aerr.Message,
				Violations: violations,
			})

			if err != nil {

			}

			message = append(message, status)

			continue
		}

		message = append(
			message,
			mapper.ToAppErrorInfo(
				&opErr.OpID,
				&apperrors.INTERNAL_FALLBACK,
			),
		)

	}

}

func handleCustomeError(resp any, aerr *errsp.AppError) {
}

func handleError()

func handleViolcation()
