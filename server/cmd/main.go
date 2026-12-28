package main

import (
	"context"
	"log"
	"net"

	"github.com/vokhanh12/refactor-rongstore-again/server/pkg/config"
	obs "github.com/vokhanh12/refactor-rongstore-again/server/pkg/observability"
	"google.golang.org/grpc"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	deps := wire.InitializeIamHandler(ctx, cfg)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(

			obs.RecoveryUnaryInterceptor(),
			obs.LoggingUnaryInterceptor(),
			obs.AuthUnaryInterceptor(),
			obs.AuthzUnaryInterceptor(),
			obs.ErrorUnaryInterceptor(),

			obs_grpc.AuthUnaryInterceptor(
				deps.RedisSessionStore,
				auth.DefaultGrpcRules(),
			),
		),
	)
}
