package grpcserver

import (
	"context"
	"errors"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "auth/auth/v1"
	"auth/internal/domain"
	"auth/internal/service"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	service *service.Service
	logger  *slog.Logger
}

func New(service *service.Service, logger *slog.Logger) *Server {
	return &Server{service: service, logger: logger}
}

func (s *Server) Register(ctx context.Context, request *authv1.RegisterRequest) (*authv1.RegisterResponse, error) {
	user, err := s.service.Register(ctx, domain.Credentials{Username: request.GetUsername(), Password: request.GetPassword()})
	if err != nil {
		return nil, s.toStatus("Register", err)
	}
	return &authv1.RegisterResponse{Id: user.ID, Username: user.Username}, nil
}

func (s *Server) Login(ctx context.Context, request *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	token, err := s.service.Login(ctx, domain.Credentials{Username: request.GetUsername(), Password: request.GetPassword()})
	if err != nil {
		return nil, s.toStatus("Login", err)
	}
	return &authv1.LoginResponse{Token: token}, nil
}

func (s *Server) toStatus(method string, err error) error {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrUserExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	default:
		s.logger.Error("request failed", "method", method, "error", err.Error())
		return status.Error(codes.Internal, err.Error())
	}
}
