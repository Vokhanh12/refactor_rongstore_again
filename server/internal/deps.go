package wire

import (
	"context"
	"server/pkg/config"

	iamgrpc "github.com/vokhanh12/refactor-rongstore-system/server/internal/iam/adapter/grpc/handler"

	role "github.com/vokhanh12/refactor-rongstore-again/server/internal/iam/authz/role/application"
)

type IamDeps struct {
	AuthHandler  *iamgrpc.AuthHandler
	AuthzHandler *iamgrpc.AuthzHandler
}

type FnBDeps struct{}

type HrDeps struct{}

func InitializeIAM(
	ctx context.Context,
	cfg *config.Config,
	infra *Infra,
) IamDeps {

	// Auth usecase context

	loginUC := auth.NewLoginUsecase()

	handshakeUC := auth.NewHandshakeUsecase()

	// Authz usecase context

	roleMutateUc := role.NewMutateRoleUsecase()

	roleQueryUc := role.NewQueryRoleUsecase()

	authHandler := grpc.NewAuthHandler(
		loginUC,
		handshakeUC,
	)

	authzHandler := grpc.NewAuthzHandler(
		roleMutateUc,
		roleViewUc,
	)

	return IamDeps{
		AuthHandler:  authHandler,
		AuthzHandler: authzHandler,
	}
}

func InitializeHR(
	ctx context.Context,
	cfg *config.Config,
	infra *Infra,
) HrDeps {
	panic("none")
}

func InitializeFNB(
	ctx context.Context,
	cfg *config.Config,
	infra *Infra,
) FnBDeps {
	panic("none")
}
