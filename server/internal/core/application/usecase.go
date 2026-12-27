package application

import (
	"context"

	dp "github.com/vokhanh12/refactor-rongstore-again/server/internal/core/dispatcher"
)

type DispatcherUseCase interface {
	Execute(ctx context.Context, operation dp.Operation) (any, error)
}
