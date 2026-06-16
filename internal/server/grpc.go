package server

import (
	"context"
	"fmt"
	"net"

	"github.com/valenrio66/try-grpc/internal/config"
	"github.com/valenrio66/try-grpc/internal/service"
	"github.com/valenrio66/try-grpc/pb"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func StartGRPCServer(lc fx.Lifecycle, cfg *config.Config, log *zap.Logger, userService *service.UserService) {
	grpcServer := grpc.NewServer()

	// Add service here
	pb.RegisterUserServiceServer(grpcServer, userService)
	// End of service

	// Server Reflection
	reflection.Register(grpcServer)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.AppPort))
			if err != nil {
				log.Fatal("Failed to listen on port", zap.Error(err))
				return err
			}

			log.Info("gRPC server is starting", zap.String("port", cfg.AppPort))

			go func() {
				if err := grpcServer.Serve(lis); err != nil {
					log.Fatal("gRPC server crashed", zap.Error(err))
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Gracefully stopping gRPC server...")
			grpcServer.GracefulStop()
			return nil
		},
	})
}
