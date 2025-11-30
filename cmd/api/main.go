package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hl-ticketon/common/connections"
	bookingpb "github.com/hl-ticketon/common/proto/booking"
	"github.com/hl-ticketon/common/rpc"

	"github.com/hl-ticketon/booking-service/internal/application/booking"
	"github.com/hl-ticketon/booking-service/internal/config"
	"github.com/hl-ticketon/booking-service/internal/infrastructure/db/postgres"
	"github.com/hl-ticketon/booking-service/internal/interfaces/grpc"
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
	bookingRepository := postgres.NewBookingRepository(postgresClient, cfg)

	// RPC Clients
	userServiceRPC, err := rpc.NewUserServiceClient(cfg.RPC.UserServiceURL)
	if err != nil {
		log.Error("failed to create user service RPC client", slog.String("error", err.Error()))
		os.Exit(1)
	}
	eventServiceRPC, err := rpc.NewEventServiceClient(cfg.RPC.EventServiceURL)
	if err != nil {
		log.Error("failed to create event service RPC client", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Services
	bookingService := booking.NewService(cfg, log, bookingRepository, userServiceRPC, eventServiceRPC)

	// Interfaces (GRPC, HTTP, etc.)
	bookingServer := grpc.NewBookingServer(bookingService)

	// gRPC Server
	grpcServer, err := grpc.NewServer(cfg.GRPC.Port, log)
	if err != nil {
		log.Error("failed to create gRPC server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	bookingpb.RegisterBookingServiceServer(grpcServer.Srv, bookingServer)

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
