package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hl-ticketon/common/connections"
	orgnaizationpb "github.com/hl-ticketon/common/proto/organization"
	pb "github.com/hl-ticketon/common/proto/user"

	"github.com/hl-ticketon/user-service/internal/application/organization"
	"github.com/hl-ticketon/user-service/internal/application/user"
	"github.com/hl-ticketon/user-service/internal/config"
	"github.com/hl-ticketon/user-service/internal/infrastructure/db/postgres"
	"github.com/hl-ticketon/user-service/internal/interfaces/grpc"
	"github.com/hl-ticketon/user-service/internal/rpc"
)

func main() {
	// Config
	cfg := config.Inst()

	// Logger
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug, AddSource: true}))
	ctx := context.Background()

	// Connections (DB, Cache, Message Broker, etc.)
	// Postgres
	postgresClient, err := connections.NewPostgresClient(ctx, cfg.DB.URL, log)
	if err != nil {
		log.Error("error occurred while preparing postgres database connection", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer postgresClient.Close()

	// Repositories
	userRepository := postgres.NewUserRepository(postgresClient)
	otpRepository := postgres.NewOTPRepository(postgresClient)
	organizationRepository := postgres.NewOrganizationRepository(postgresClient)

	// RPC Clients
	notificationSvcRPC := rpc.NewNotificationServiceRPC(cfg.RPC.NotificationServiceURL)

	// Services
	userService := user.NewService(log, userRepository, otpRepository, organizationRepository, notificationSvcRPC)
	organizationService := organization.NewService(log, organizationRepository)

	// Interfaces (GRPC, HTTP, etc.)
	userServer := grpc.NewUserServer(userService)
	organizationServer := grpc.NewOrganizationServer(organizationService)

	// gRPC Server
	grpcServer, err := grpc.NewServer(cfg.GRPC.Port, log)
	if err != nil {
		log.Error("failed to create gRPC server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	pb.RegisterUserServiceServer(grpcServer.Srv, userServer)
	orgnaizationpb.RegisterOrganizationServiceServer(grpcServer.Srv, organizationServer)

	go grpcServer.Start()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	done := make(chan bool, 1)
	go func() {
		grpcServer.Stop()
		done <- true
	}()

	select {
	case <-ctx.Done():
		log.Error("Server shutdown timed out")
		os.Exit(1)
	case <-done:
		log.Info("Server gracefully stopped")
		os.Exit(0)
	}
}
