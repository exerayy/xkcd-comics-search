package auth

import (
	"context"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	authpb "github.com/exerayy/xkcd-comics-search/search-services/proto/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client struct {
	log    *slog.Logger
	client authpb.AuthServiceClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		client: authpb.NewAuthServiceClient(conn),
		log:    log,
	}, nil
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	return err
}

func (c Client) Login(ctx context.Context, name, password string) (string, error) {
	resp, err := c.client.Login(ctx, &authpb.LoginRequest{
		Name:     name,
		Password: password,
	})
	if err != nil {
		return "", err
	}
	return resp.Token, nil
}

func (c Client) Verify(ctx context.Context, token string, requiredRole core.Role) (core.Claims, error) {
	resp, err := c.client.Verify(ctx, &authpb.VerifyRequest{
		Token:        token,
		RequiredRole: string(requiredRole),
	})
	if err != nil {
		return core.Claims{}, err
	}

	return core.Claims{
		Name: resp.UserName,
		Role: resp.UserRole,
	}, nil
}

func (c Client) Register(ctx context.Context, name, password string, role core.Role) error {
	_, err := c.client.Register(ctx, &authpb.RegisterRequest{
		Name:     name,
		Password: password,
		Role:     string(role),
	})
	return err
}
