package transport

import (
	dp "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/dispatcher"
)

func toMutateCommand(m *authzrs.RoleMutateRequest_Mutation) (dp.Operation, error)

func fromMutateResult(operation dp.Operation, result any) (commonv1.MutateResult, error)

func toViewCommand()

func fromViewResult()
