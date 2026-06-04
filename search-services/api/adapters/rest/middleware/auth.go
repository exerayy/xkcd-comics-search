package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/exerayy/xkcd-comics-search/search-services/api/adapters/rest"
	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
)

const (
	tokenPrefix = "Token"
)

func Auth(next http.HandlerFunc, verifier core.TokenVerifier, requiredRole core.Role) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, err := validateAuthHeader(r.Header.Get("Authorization"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		claims, err := verifier.Verify(ctx, token, requiredRole)
		if err != nil {
			http.Error(w, err.Error(), rest.GRPCErrorToHTTPStatus(err))
			return
		}

		ctx = context.WithValue(ctx, core.NameKey, claims.Name)
		ctx = context.WithValue(ctx, core.RoleUser, claims.Role)

		next(w, r.WithContext(ctx))
	}
}

func validateAuthHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", errors.New("authorization header required")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], tokenPrefix) {
		return "", fmt.Errorf("invalid Authorization header format. Expected: %s <token>", tokenPrefix)
	}

	token := parts[1]
	if token == "" {
		return "", errors.New("token is required")
	}

	return token, nil
}
