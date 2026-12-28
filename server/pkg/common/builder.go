package common

import (
	"context"
	"time"

	"github.com/golang/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"

	comv1rs "github.com/vokhanh12/refactor-rongstore-again/server/gen/proto/core/common/v1/resources"
	core "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/application"
	dp "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/dispatcher"
	errspec "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/errorspec"
)

func BuildSuccessResponse(
	ctx context.Context,
	data proto.Message,
) (*comv1rs.SuccessResponse, error) {

	requestctx := ctxutil.MustRequest(ctx)

	anyData, err := anypb.New(data)
	if err != nil {
		return nil, err
	}

	return &comv1rs.SuccessResponse{
		Metadata: &comv1rs.ResponseMetadata{
			TraceId:    requestctx.TraceID,
			RequestId:  requestctx.RequestID,
			Degraded:   false,
			ServerTime: time.Now().UnixMilli(),
		},
		Data: anyData,
	}, nil
}

// HandleMutate dùng chung cho mọi handler có mảng mutations gen từ proto
func HandleMutate[TMut any](
	ctx context.Context,
	mutations []TMut,
	uc core.DispatcherUseCase,
	toOp func(TMut) (dp.Operation, error),
	fromResult func(dp.Operation, any) (comv1rs.MutateResult, error),
) (*comv1rs.MutateResponse, error) {
	results := make([]*comv1rs.MutateResult, 0, len(mutations))
	var batchErrors *errspec.BatchErrors

	for _, mutation := range mutations {
		op, err := toOp(mutation)
		if err != nil {
			return nil, err
		}

		res, err := uc.Execute(ctx, op)
		if err != nil {
			batchErrors.Add(op.OpID, err)
			continue
		}

		mapped, err := fromResult(op, res)
		if err != nil {
			batchErrors.Add(op.OpID, err)
			continue
		}

		results = append(results, &mapped)
	}

	if batchErrors != nil && !batchErrors.Empty() {
		return &comv1rs.MutateResponse{
			MutateResults: results,
		}, batchErrors
	}

	return &comv1rs.MutateResponse{
		MutateResults: results,
	}, nil
}

// HandleMutate dùng chung cho mọi handler có mảng mutations gen từ proto
func HandleQuery[TQue any](
	ctx context.Context,
	queries []TQue,
	uc core.DispatcherUseCase,
	toOp func(TQue) (dp.Operation, error),
	fromResult func(dp.Operation, any) (comv1rs.QueryResult, error),
) (*comv1rs.QueryResponse, error) {
	results := make([]*comv1rs.QueryResult, 0, len(queries))
	var batchErrors *errspec.BatchErrors

	for _, query := range queries {
		op, err := toOp(query)
		if err != nil {
			return nil, err
		}

		res, err := uc.Execute(ctx, op)
		if err != nil {
			batchErrors.Add(op.OpID, err)
			continue
		}

		mapped, err := fromResult(op, res)
		if err != nil {
			batchErrors.Add(op.OpID, err)
			continue
		}

		results = append(results, &mapped)
	}

	if batchErrors != nil && !batchErrors.Empty() {
		return &comv1rs.QueryResponse{
			QueryResults: results,
		}, batchErrors
	}

	return &comv1rs.QueryResponse{
		QueryResults: results,
	}, nil
}
