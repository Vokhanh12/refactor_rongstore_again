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
	roleViewusecase   core.DispatcherUseCase
}

func NewHandler(mutateUc core.DispatcherUseCase, viewUc core.DispatcherUseCase) *Handler {
	return &Handler{
		roleMutateUsecase: mutateUc,
		roleViewusecase:   viewUc,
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

func (h *Handler) RoleView(
	ctx context.Context,
	req *authzv1rs.RoleViewRequest,
) (*comv1rs.ViewResponse, error) {

	return com.HandleView(
		ctx,
		req.Mutations,
		h.roleMutateUsecase,
		toMutateCommand,
		fromMutateResult,
	)
}
