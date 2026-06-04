package grpc

import (
	"context"
	"errors"

	"github.com/exerayy/xkcd-comics-search/search-services/auth/core"
	authpb "github.com/exerayy/xkcd-comics-search/search-services/proto/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	usernameMaxLen = 64
	passwordMaxLen = 64
)

func NewServer(service core.Auth) *Server {
	return &Server{service: service}
}

type Server struct {
	authpb.UnimplementedAuthServiceServer
	service core.Auth
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	token, err := s.service.Login(ctx, req.GetName(), req.GetPassword())
	if err != nil {
		switch {
		case errors.Is(err, core.ErrInvalidCredentials):
			return nil, status.Error(codes.Unauthenticated, core.ErrInvalidCredentials.Error())
		case errors.Is(err, core.ErrUserNotFound):
			return nil, status.Error(codes.Unauthenticated, core.ErrInvalidCredentials.Error()) // Не раскрываем детали, передаем "invalid credentials"
		default:
			return nil, status.Errorf(codes.Internal, "internal error: %v", err)
		}
	}

	return &authpb.LoginResponse{
		Token: token,
	}, nil
}

func (s *Server) Verify(ctx context.Context, req *authpb.VerifyRequest) (*authpb.VerifyResponse, error) {
	if req.GetToken() == "" {
		return nil, status.Error(codes.InvalidArgument, "token is required")
	}
	if req.GetRequiredRole() == "" {
		return nil, status.Error(codes.InvalidArgument, "required_role is required")
	}

	claims, err := s.service.Verify(ctx, req.GetToken(), req.GetRequiredRole())
	if err != nil {
		switch {
		case errors.Is(err, core.ErrInvalidToken):
			return nil, status.Error(codes.Unauthenticated, core.ErrInvalidToken.Error())
		case errors.Is(err, core.ErrTokenExpired):
			return nil, status.Error(codes.Unauthenticated, core.ErrTokenExpired.Error())
		case errors.Is(err, core.ErrInsufficientPrivileges):
			return nil, status.Error(codes.PermissionDenied, core.ErrInsufficientPrivileges.Error())
		default:
			return nil, status.Errorf(codes.Internal, "internal error: %v", err)
		}
	}

	role, _ := claims.GetSubject() //nolint:errcheck

	return &authpb.VerifyResponse{
		UserName: claims.Name,
		UserRole: role,
	}, nil
}

func (s *Server) Register(ctx context.Context, req *authpb.RegisterRequest) (*emptypb.Empty, error) {
	if len(req.GetName()) > usernameMaxLen {
		return nil, status.Error(codes.InvalidArgument, "name is too large")
	}
	if len(req.GetPassword()) > passwordMaxLen {
		return nil, status.Error(codes.InvalidArgument, "password is too large")
	}

	err := s.service.Register(ctx, req.GetName(), req.GetPassword(), req.GetRole())
	if err != nil {
		switch {
		case errors.Is(err, core.ErrInvalidCredentials):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, core.ErrUserAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, err.Error())
		default:
			return nil, status.Errorf(codes.Internal, "internal error: %v", err)
		}
	}

	return &emptypb.Empty{}, nil
}
