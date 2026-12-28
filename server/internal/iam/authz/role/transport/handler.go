package transport

import (
	"context"

	comv1rs "github.com/vokhanh12/refactor-rongstore-again/server/gen/proto/core/common/v1/resources"
	authzv1rs "github.com/vokhanh12/refactor-rongstore-again/server/gen/proto/iam/authz/v1/resources"
	core "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/application"
	com "github.com/vokhanh12/refactor-rongstore-again/server/pkg/common"
)

type Handler struct {
	roleMutateUsecase core.DispatcherUseCase
	roleQueryusecase  core.DispatcherUseCase
}

func NewHandler(mutateUc core.DispatcherUseCase, queryUc core.DispatcherUseCase) *Handler {
	return &Handler{
		roleMutateUsecase: mutateUc,
		roleQueryusecase:  queryUc,
	}
}

func (h *Handler) RoleMutate(
	ctx context.Context,
	req *authzv1rs.RoleMutateRequest,
) (*comv1rs.MutateResponse, error) {

	return com.HandleMutate(
		ctx,
		req.Mutations,
		h.roleMutateUsecase,
		toMutateCommand,
		fromMutateResult,
	)
}

func (h *Handler) RoleQuery(
	ctx context.Context,
	req *authzv1rs.RoleViewRequest,
) (*comv1rs.QueryResponse, error) {

	return com.HandleQuery(
		ctx,
		req.Queries,
		h.roleMutateUsecase,
		toMutateCommand,
		fromMutateResult,
	)
}
