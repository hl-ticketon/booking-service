package grpc

import (
	"log/slog"
	"net"

	"google.golang.org/grpc"
)

type Server struct {
	log      *slog.Logger
	Srv      *grpc.Server
	listener net.Listener
}

func NewServer(port string, log *slog.Logger) (*Server, error) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Error("failed to listen on port", slog.String("error", err.Error()))
		return nil, err
	}

	return &Server{
		log:      log,
		Srv:      grpc.NewServer(),
		listener: listener,
	}, nil
}

func (s *Server) Start() error {
	s.log.Info("gRPC server starting on port " + s.listener.Addr().String())
	if err := s.Srv.Serve(s.listener); err != nil {
		s.log.Error("gRPC server failed to serve", slog.String("error", err.Error()))
		return err
	}
	return nil
}

func (s *Server) Stop() {
	s.Srv.GracefulStop()
	if err := s.listener.Close(); err != nil {
		s.log.Error("failed to close listener", slog.String("error", err.Error()))
	}
}
