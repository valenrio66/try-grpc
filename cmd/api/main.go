package main

import (
	"github.com/valenrio66/try-grpc/internal/auth"
	"github.com/valenrio66/try-grpc/internal/config"
	"github.com/valenrio66/try-grpc/internal/database"
	"github.com/valenrio66/try-grpc/internal/logger"
	"github.com/valenrio66/try-grpc/internal/repository"
	"github.com/valenrio66/try-grpc/internal/server"
	"github.com/valenrio66/try-grpc/internal/service"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		fx.Provide(
			config.LoadConfig,
			logger.NewLogger,
			database.NewPostgresConn,
			auth.NewJWTManager,

			// Repo
			repository.NewUserRepository,

			// Service
			service.NewUserService,
		),
		fx.Invoke(server.StartGRPCServer),
	).Run()
}
