package transport

import (
	"context"

	authzv1rs "github.com/vokhanh12/refactor-rongstore-again/server/gen/proto/iam/authz/v1/resources"
	app "github.com/vokhanh12/refactor-rongstore-again/server/internal/iam/authz/application"
)

type Handler struct {
	roleMutateUsecase app.RoleMutateUsecase
}

func NewHandler(mutateUc app.RoleMutateUsecase) *Handler {
	return &Handler{
		roleMutateUsecase: mutateUc,
	}
}

func (a *Handler) RoleMutate(
	ctx context.Context,
	req *authzv1rs.RoleMutateRequest,
) (*commonv1.MutateResponse, error) {

	results := make([]*commonv1.MutateResult, 0, len(req.Mutations))
	var batchErr dp.BatchErrors

	for _, mutation := range req.Mutations {
		op, err := im.ToMutateRoleCommand(mutation)
		if err != nil {
			return nil, err
		}

		result, err := a.roleMutateUsecase.Execute(
			ctx,
			op.Action,
			op.Payload,
		)
		if err != nil {
			batchErr.Add(op.OpID, err)
			continue
		}

		mapped, err := im.FromMutateRoleResult(op, result)
		if err != nil {
			batchErr.Add(op.OpID, err)
			continue
		}

		results = append(results, &mapped)
	}

	// Không có lỗi nào thì truyền nil để bên BuildMutateResponse biết là full success
	if !batchErr.HasErrors() {
		return cm.BuildMutateResponse(ctx, results, nil)
	}

	return cm.BuildMutateResponse(ctx, results, &batchErr)
}
