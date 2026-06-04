package auth

import (
	"context"
	"testing"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	authpb "github.com/exerayy/xkcd-comics-search/search-services/proto/auth"
	mock "github.com/exerayy/xkcd-comics-search/search-services/proto/auth/mocks"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestClient_Ping(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mock.MockAuthServiceClient)
		wantErr   bool
	}{
		{
			name: "Success",
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Ping(context.Background(), &emptypb.Empty{}).
					Return(&emptypb.Empty{}, nil)
			},
			wantErr: false,
		},
		{
			name: "Error",
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Ping(context.Background(), &emptypb.Empty{}).
					Return(nil, assert.AnError)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockAuthServiceClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			err := client.Ping(context.Background())

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestClient_Login(t *testing.T) {
	tests := []struct {
		name      string
		userName  string
		password  string
		mockSetup func(*mock.MockAuthServiceClient)
		wantToken string
		wantErr   bool
	}{
		{
			name:     "Success",
			userName: "admin",
			password: "secret",
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Login(context.Background(), &authpb.LoginRequest{
						Name:     "admin",
						Password: "secret",
					}).
					Return(&authpb.LoginResponse{Token: "valid-token-123"}, nil)
			},
			wantToken: "valid-token-123",
			wantErr:   false,
		},
		{
			name:     "Error_InvalidCredentials",
			userName: "admin",
			password: "wrong",
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Login(context.Background(), &authpb.LoginRequest{
						Name:     "admin",
						Password: "wrong",
					}).
					Return(nil, assert.AnError)
			},
			wantToken: "",
			wantErr:   true,
		},
		{
			name:     "Error_EmptyCredentials",
			userName: "",
			password: "",
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Login(context.Background(), &authpb.LoginRequest{
						Name:     "",
						Password: "",
					}).
					Return(nil, assert.AnError)
			},
			wantToken: "",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockAuthServiceClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			token, err := client.Login(context.Background(), tt.userName, tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantToken, token)
			}
		})
	}
}

func TestClient_Verify(t *testing.T) {
	tests := []struct {
		name         string
		token        string
		requiredRole core.Role
		mockSetup    func(*mock.MockAuthServiceClient)
		wantClaims   core.Claims
		wantErr      bool
	}{
		{
			name:         "Success",
			token:        "valid-token",
			requiredRole: core.RoleAdmin,
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Verify(context.Background(), &authpb.VerifyRequest{
						Token:        "valid-token",
						RequiredRole: string(core.RoleAdmin),
					}).
					Return(&authpb.VerifyResponse{
						UserName: "admin",
						UserRole: "admin",
					}, nil)
			},
			wantClaims: core.Claims{
				Name: "admin",
				Role: "admin",
			},
			wantErr: false,
		},
		{
			name:         "Success_DifferentRole",
			token:        "user-token",
			requiredRole: core.RoleUser,
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Verify(context.Background(), &authpb.VerifyRequest{
						Token:        "user-token",
						RequiredRole: string(core.RoleUser),
					}).
					Return(&authpb.VerifyResponse{
						UserName: "user1",
						UserRole: "user",
					}, nil)
			},
			wantClaims: core.Claims{
				Name: "user1",
				Role: "user",
			},
			wantErr: false,
		},
		{
			name:         "Error_InvalidToken",
			token:        "invalid-token",
			requiredRole: core.RoleUser,
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Verify(context.Background(), &authpb.VerifyRequest{
						Token:        "invalid-token",
						RequiredRole: string(core.RoleUser),
					}).
					Return(nil, assert.AnError)
			},
			wantClaims: core.Claims{},
			wantErr:    true,
		},
		{
			name:         "Error_EmptyToken",
			token:        "",
			requiredRole: core.RoleUser,
			mockSetup: func(m *mock.MockAuthServiceClient) {
				m.EXPECT().
					Verify(context.Background(), &authpb.VerifyRequest{
						Token:        "",
						RequiredRole: string(core.RoleUser),
					}).
					Return(nil, assert.AnError)
			},
			wantClaims: core.Claims{},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockClient := mock.NewMockAuthServiceClient(ctrl)
			tt.mockSetup(mockClient)

			client := &Client{client: mockClient}
			claims, err := client.Verify(context.Background(), tt.token, tt.requiredRole)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, core.Claims{}, claims)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantClaims, claims)
			}
		})
	}
}
