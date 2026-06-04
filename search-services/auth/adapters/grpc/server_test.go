package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/exerayy/xkcd-comics-search/search-services/auth/core"
	authpb "github.com/exerayy/xkcd-comics-search/search-services/proto/auth"
	"github.com/golang-jwt/jwt/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestAuthNewServer(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	assert.NotNil(t, server)
	assert.Equal(t, mockService, server.service)
}

func TestAuthServer_Ping(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	resp, err := server.Ping(context.Background(), &emptypb.Empty{})

	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.IsType(t, &emptypb.Empty{}, resp)
}

func TestServer_Login_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	expectedToken := "valid-token-123"

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Login(context.Background(), "testuser", "password123").
		Return(expectedToken, nil)

	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "testuser",
		Password: "password123",
	}

	resp, err := server.Login(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, expectedToken, resp.Token)
}

func TestServer_Login_InvalidCredentials(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Login(context.Background(), "testuser", "wrongpassword").
		Return("", core.ErrInvalidCredentials)

	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "testuser",
		Password: "wrongpassword",
	}

	resp, err := server.Login(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())
}

func TestServer_Login_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Login(context.Background(), "nonexistent", "password").
		Return("", core.ErrUserNotFound)

	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "nonexistent",
		Password: "password",
	}

	resp, err := server.Login(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Contains(t, st.Message(), "invalid credentials")
}

func TestServer_Login_EmptyName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "",
		Password: "password123",
	}

	resp, err := server.Login(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "name is required", st.Message())
}

func TestServer_Login_EmptyPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "testuser",
		Password: "",
	}

	resp, err := server.Login(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "password is required", st.Message())
}

func TestServer_Login_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("database connection error")

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Login(context.Background(), "testuser", "password123").
		Return("", someErr)

	server := NewServer(mockService)

	req := &authpb.LoginRequest{
		Name:     "testuser",
		Password: "password123",
	}

	resp, err := server.Login(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "internal error")
	assert.Contains(t, st.Message(), "database connection error")
}

func TestServer_Verify_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	claims := &core.Claims{
		Name: "testuser",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user",
		},
	}

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Verify(context.Background(), "valid-token", "user").
		Return(claims, nil)

	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "valid-token",
		RequiredRole: "user",
	}

	resp, err := server.Verify(context.Background(), req)

	require.NoError(t, err)
	assert.Equal(t, "testuser", resp.UserName)
	assert.Equal(t, "user", resp.UserRole)
}

func TestServer_Verify_EmptyToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "",
		RequiredRole: "user",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "token is required", st.Message())
}

func TestServer_Verify_EmptyRequiredRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "valid-token",
		RequiredRole: "",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.InvalidArgument, st.Code())
	assert.Equal(t, "required_role is required", st.Message())
}

func TestServer_Verify_InvalidToken(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Verify(context.Background(), "invalid-token", "user").
		Return(nil, core.ErrInvalidToken)

	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "invalid-token",
		RequiredRole: "user",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Contains(t, st.Message(), "invalid token")
}

func TestServer_Verify_TokenExpired(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Verify(context.Background(), "expired-token", "user").
		Return(nil, core.ErrTokenExpired)

	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "expired-token",
		RequiredRole: "user",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Unauthenticated, st.Code())
	assert.Contains(t, st.Message(), "token expired")
}

func TestServer_Verify_InsufficientPrivileges(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Verify(context.Background(), "user-token", "admin").
		Return(nil, core.ErrInsufficientPrivileges)

	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "user-token",
		RequiredRole: "admin",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.PermissionDenied, st.Code())
	assert.Contains(t, st.Message(), "insufficient privileges")
}

func TestServer_Verify_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	someErr := errors.New("verification service error")

	mockService := core.NewMockAuth(ctrl)
	mockService.EXPECT().
		Verify(context.Background(), "valid-token", "user").
		Return(nil, someErr)

	server := NewServer(mockService)

	req := &authpb.VerifyRequest{
		Token:        "valid-token",
		RequiredRole: "user",
	}

	resp, err := server.Verify(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, resp)

	st, ok := status.FromError(err)
	require.True(t, ok)
	assert.Equal(t, codes.Internal, st.Code())
	assert.Contains(t, st.Message(), "internal error")
	assert.Contains(t, st.Message(), "verification service error")
}
