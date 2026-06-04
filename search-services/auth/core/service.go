package core

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/xkcd-comics-search/search-services/auth/config"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const dummyHash = "$2a$10$eFQAs73roRak25GxqdLR5OCBYzPVCnqbF/WphXtnwwCs7bPn0DT1a"

// Authentication, Authorization, Accounting
type AAA struct {
	db          DB
	tokenTTL    time.Duration
	secretKey   string
	tokenIssuer string
	log         *slog.Logger
}

func New(log *slog.Logger, adminCfg config.AdminConfig, jwtCfg config.JWTConfig, tokenTTL time.Duration, db DB) (*AAA, error) {
	if jwtCfg.SecretKey == "" {
		return nil, errors.New("JWT_SECRET_KEY is required")
	}
	if adminCfg.Password == "" {
		return nil, errors.New("ADMIN_PASSWORD are required")
	}

	aaa := &AAA{
		db:          db,
		tokenTTL:    tokenTTL,
		secretKey:   jwtCfg.SecretKey,
		tokenIssuer: jwtCfg.Issuer,
		log:         log,
	}

	err := aaa.Register(context.Background(), adminCfg.Username, adminCfg.Password, AdminRole)
	if err != nil && !errors.Is(err, ErrUserAlreadyExists) {
		return nil, err
	}

	return aaa, nil
}

func (a *AAA) Login(ctx context.Context, name, password string) (string, error) {
	user, exists, err := a.db.GetUser(ctx, name)
	if err != nil {
		a.log.Error("failed to get user", "name", name, "error", err)
		return "", err
	}
	// Защита от timing attack
	hash := dummyHash
	if exists {
		hash = user.HashedPassword
	}

	err = checkPasswordHash(hash, password)
	if !exists {
		a.log.Warn("login attempt failed", "name", name)
		return "", ErrUserNotFound
	}
	if err != nil {
		a.log.Warn("login attempt failed", "name", name)
		return "", ErrInvalidCredentials
	}

	tokenString, err := generateToken(name, user.Role, a.tokenIssuer, a.secretKey, a.tokenTTL)
	if err != nil {
		a.log.Error("failed to generate token", "error", err)
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	a.log.Info("user logged in successfully", "name", name)
	return tokenString, nil
}

func (a *AAA) Verify(ctx context.Context, tokenString, requiredRole string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(a.secretKey), nil
	},
		jwt.WithIssuer(a.tokenIssuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		a.log.Error("failed to parse token", "error", err)
		return nil, ErrInvalidToken
	}

	if !token.Valid {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return nil, ErrInvalidToken
	}

	subject, err := claims.GetSubject()
	if err != nil {
		a.log.Error("token has invalid subject", "subject", subject, "error", err)
		return nil, ErrInvalidToken
	}

	if !validateRole(requiredRole) {
		a.log.Warn("invalid required role", "required_role", requiredRole)
		return nil, fmt.Errorf("%w: invalid required role", ErrInvalidCredentials)
	}
	if subject != requiredRole {
		if subject != AdminRole {
			a.log.Warn("insufficient privileges", "role", subject, "expected_role", requiredRole)
			return nil, ErrInsufficientPrivileges
		}
	}

	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil || exp.Before(time.Now()) {
		a.log.Warn("token expired", "exp", exp, "error", err)
		return nil, ErrTokenExpired
	}

	return claims, nil
}

func (a *AAA) Register(ctx context.Context, name, password, role string) error {
	if name == "" || password == "" {
		a.log.Warn("username or password is empty")
		return fmt.Errorf("%w: name and password cannot be empty", ErrInvalidCredentials)
	}

	if !validateRole(role) {
		a.log.Warn("invalid role", "role", role)
		return fmt.Errorf("%w: invalid role", ErrInvalidCredentials)
	}

	_, exists, err := a.db.GetUser(ctx, name)
	if exists {
		a.log.Warn(ErrUserAlreadyExists.Error(), "name", name)
		return ErrUserAlreadyExists
	}
	if err != nil {
		a.log.Error("failed to get user", "name", name, "error", err)
		return err
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		a.log.Error("failed to hash password", "error", err)
		return fmt.Errorf("failed to hash password: %w", err)
	}

	err = a.db.CreateUser(ctx, UserDB{
		Name:           name,
		HashedPassword: hashedPassword,
		Role:           role,
	})
	if err != nil {
		a.log.Error("failed to create user", "error", err)
		return fmt.Errorf("failed to create user: %w", err)
	}

	a.log.Info("user added", "name", name)
	return nil
}

func validateRole(role string) bool {
	switch role {
	case AdminRole:
		return true
	case UserRole:
		return true
	default:
		return false
	}
}

func generateToken(name, role, issuer, secretKey string, tokenTTL time.Duration) (string, error) {
	claims := Claims{
		Name: name,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   role,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
