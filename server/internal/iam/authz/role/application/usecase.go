package application

import (
	"context"

	core "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/application"
	dp "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/dispatcher"
)

var _ core.DispatcherUseCase = (*MutateRoleUsecase)(nil)

const (
	RoleCreate = "role.create"
	RoleUpdate = "role.update"
	RoleDelete = "role.delete"
)

type MutateRoleUsecase struct {
	dispatcher dp.Dispatcher
}

func NewMutateRoleUsecase()

func (u *MutateRoleUsecase) Execute(
	ctx context.Context,
	operation dp.Operation,
) (any, error) {

	return u.dispatcher.Dispatch(
		ctx,
		operation,
	)
}
