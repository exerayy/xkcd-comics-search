package core

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"

	"github.com/exerayy/xkcd-comics-search/search-services/auth/config"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNew(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validAdminCfg := config.AdminConfig{
		Username: "admin",
		Password: "admin123",
	}
	validJWTCfg := config.JWTConfig{
		SecretKey: "test-secret-key",
		Issuer:    "test-issuer",
	}

	tests := []struct {
		name        string
		adminCfg    config.AdminConfig
		jwtCfg      config.JWTConfig
		tokenTTL    time.Duration
		setupMock   func(*MockDB)
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful creation with new admin user",
			adminCfg: validAdminCfg,
			jwtCfg:   validJWTCfg,
			tokenTTL: time.Hour,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "admin").
					Return(UserDB{}, false, nil).
					Times(1)
				mockDB.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(nil).
					Times(1)
			},
		},
		{
			name:     "successful creation when admin already exists",
			adminCfg: validAdminCfg,
			jwtCfg:   validJWTCfg,
			tokenTTL: time.Hour,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "admin").
					Return(UserDB{Name: "admin", HashedPassword: "hash", Role: AdminRole}, true, nil).
					Times(1)
			},
		},
		{
			name:        "missing JWT secret key",
			adminCfg:    validAdminCfg,
			jwtCfg:      config.JWTConfig{SecretKey: "", Issuer: "test"},
			tokenTTL:    time.Hour,
			wantErr:     true,
			errContains: "JWT_SECRET_KEY is required",
		},
		{
			name:        "missing admin password",
			adminCfg:    config.AdminConfig{Username: "admin", Password: ""},
			jwtCfg:      validJWTCfg,
			tokenTTL:    time.Hour,
			wantErr:     true,
			errContains: "ADMIN_PASSWORD are required",
		},
		{
			name:     "error getting user during admin creation",
			adminCfg: validAdminCfg,
			jwtCfg:   validJWTCfg,
			tokenTTL: time.Hour,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "admin").
					Return(UserDB{}, false, errors.New("db error")).
					Times(1)
			},
			wantErr:     true,
			errContains: "db error",
		},
		{
			name:     "error creating admin user",
			adminCfg: validAdminCfg,
			jwtCfg:   validJWTCfg,
			tokenTTL: time.Hour,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "admin").
					Return(UserDB{}, false, nil).
					Times(1)
				mockDB.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(errors.New("create error")).
					Times(1)
			},
			wantErr:     true,
			errContains: "failed to create user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := NewMockDB(ctrl)
			if tt.setupMock != nil {
				tt.setupMock(mockDB)
			}

			logger := discardLogger()
			aaa, err := New(logger, tt.adminCfg, tt.jwtCfg, tt.tokenTTL, mockDB)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
				assert.Nil(t, aaa)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, aaa)
				assert.Equal(t, mockDB, aaa.db)
				assert.Equal(t, tt.tokenTTL, aaa.tokenTTL)
				assert.Equal(t, tt.jwtCfg.SecretKey, aaa.secretKey)
				assert.Equal(t, tt.jwtCfg.Issuer, aaa.tokenIssuer)
				assert.Equal(t, logger, aaa.log)
			}
		})
	}
}

func TestAAA_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validPassword := "correctPassword"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(validPassword), bcrypt.DefaultCost)
	validUser := UserDB{
		Name:           "testuser",
		HashedPassword: string(hashedPassword),
		Role:           UserRole,
	}

	tests := []struct {
		name        string
		userName    string
		password    string
		setupMock   func(*MockDB)
		secretKey   string
		tokenIssuer string
		tokenTTL    time.Duration
		expectedErr error
		errContains string
		expectToken bool
	}{
		{
			name:     "successful login",
			userName: "testuser",
			password: validPassword,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "testuser").
					Return(validUser, true, nil).
					Times(1)
			},
			secretKey:   "test-secret",
			tokenIssuer: "test-issuer",
			tokenTTL:    time.Hour,
			expectToken: true,
		},
		{
			name:     "user not found",
			userName: "nonexistent",
			password: "somepassword",
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "nonexistent").
					Return(UserDB{}, false, nil).
					Times(1)
			},
			secretKey:   "test-secret",
			tokenIssuer: "test-issuer",
			tokenTTL:    time.Hour,
			expectedErr: ErrUserNotFound,
		},
		{
			name:     "wrong password",
			userName: "testuser",
			password: "wrongpassword",
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "testuser").
					Return(validUser, true, nil).
					Times(1)
			},
			secretKey:   "test-secret",
			tokenIssuer: "test-issuer",
			tokenTTL:    time.Hour,
			expectedErr: ErrInvalidCredentials,
		},
		{
			name:     "db error during get user",
			userName: "testuser",
			password: "password",
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "testuser").
					Return(UserDB{}, false, errors.New("db connection error")).
					Times(1)
			},
			secretKey:   "test-secret",
			tokenIssuer: "test-issuer",
			tokenTTL:    time.Hour,
			expectedErr: errors.New("db connection error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := NewMockDB(ctrl)
			tt.setupMock(mockDB)

			aaa := &AAA{
				db:          mockDB,
				tokenTTL:    tt.tokenTTL,
				secretKey:   tt.secretKey,
				tokenIssuer: tt.tokenIssuer,
				log:         discardLogger(),
			}

			token, err := aaa.Login(context.Background(), tt.userName, tt.password)

			switch {
			case tt.expectedErr != nil:
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Empty(t, token)
			case tt.errContains != "":
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			default:
				assert.NoError(t, err)
				if tt.expectToken {
					assert.NotEmpty(t, token)
					claims, err := aaa.Verify(context.Background(), token, UserRole)
					assert.NoError(t, err)
					assert.NotNil(t, claims)
					assert.Equal(t, tt.userName, claims.Name)
				}
			}
		})
	}
}

func TestAAA_Verify(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validSecret := "test-secret-key"
	validIssuer := "test-issuer"

	tests := []struct {
		name           string
		setupToken     func() string
		requiredRole   string
		expectedErr    error
		expectedClaims *Claims
	}{
		{
			name: "successful verification",
			setupToken: func() string {
				token, _ := generateToken("testuser", AdminRole, validIssuer, validSecret, time.Hour)
				return token
			},
			requiredRole: AdminRole,
			expectedClaims: &Claims{
				Name: "testuser",
			},
		},
		{
			name: "invalid token format",
			setupToken: func() string {
				return "invalid.token.string"
			},
			requiredRole: AdminRole,
			expectedErr:  ErrInvalidToken,
		},
		{
			name: "token with wrong issuer",
			setupToken: func() string {
				token, _ := generateToken("testuser", AdminRole, "wrong-issuer", validSecret, time.Hour)
				return token
			},
			requiredRole: AdminRole,
			expectedErr:  ErrInvalidToken,
		},
		{
			name: "token with wrong secret",
			setupToken: func() string {
				token, _ := generateToken("testuser", AdminRole, validIssuer, "wrong-secret", time.Hour)
				return token
			},
			requiredRole: AdminRole,
			expectedErr:  ErrInvalidToken,
		},
		{
			name: "insufficient privileges",
			setupToken: func() string {
				token, _ := generateToken("testuser", UserRole, validIssuer, validSecret, time.Hour)
				return token
			},
			requiredRole: AdminRole,
			expectedErr:  ErrInsufficientPrivileges,
		},
		{
			name: "expired token by time",
			setupToken: func() string {
				// Создаем токен с ExpiresAt в прошлом, но без использования jwt.WithExpirationRequired
				// при создании, чтобы он прошел парсинг в Verify
				claims := Claims{
					Name: "testuser",
					RegisteredClaims: jwt.RegisteredClaims{
						Issuer:    validIssuer,
						Subject:   AdminRole,
						ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
						IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
					},
				}
				token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
				tokenString, _ := token.SignedString([]byte(validSecret))
				return tokenString
			},
			requiredRole: AdminRole,
			expectedErr:  ErrInvalidToken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := NewMockDB(ctrl)

			aaa := &AAA{
				db:          mockDB,
				tokenTTL:    time.Hour,
				secretKey:   validSecret,
				tokenIssuer: validIssuer,
				log:         discardLogger(),
			}

			tokenString := tt.setupToken()
			claims, err := aaa.Verify(context.Background(), tokenString, tt.requiredRole)

			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Nil(t, claims)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, claims)
				if tt.expectedClaims != nil {
					assert.Equal(t, tt.expectedClaims.Name, claims.Name)
				}
			}
		})
	}
}

func TestAAA_Verify_TokenExpired(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validSecret := "test-secret-key"
	validIssuer := "test-issuer"

	mockDB := NewMockDB(ctrl)

	aaa := &AAA{
		db:          mockDB,
		tokenTTL:    time.Hour,
		secretKey:   validSecret,
		tokenIssuer: validIssuer,
		log:         discardLogger(),
	}

	token, _ := generateToken("testuser", AdminRole, validIssuer, validSecret, time.Nanosecond)

	time.Sleep(time.Millisecond * 10)

	claims, err := aaa.Verify(context.Background(), token, AdminRole)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
	assert.Nil(t, claims)
}

func TestCheckTokenExpiration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	validSecret := "test-secret-key"
	validIssuer := "test-issuer"

	mockDB := NewMockDB(ctrl)

	aaa := &AAA{
		db:          mockDB,
		tokenTTL:    time.Hour,
		secretKey:   validSecret,
		tokenIssuer: validIssuer,
		log:         discardLogger(),
	}

	t.Run("token with nil expiration", func(t *testing.T) {
		claims := Claims{
			Name: "testuser",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:  validIssuer,
				Subject: AdminRole,
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte(validSecret))

		_, err := aaa.Verify(context.Background(), tokenString, AdminRole)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidToken, err)
	})

	t.Run("token with past expiration", func(t *testing.T) {
		claims := Claims{
			Name: "testuser",
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    validIssuer,
				Subject:   AdminRole,
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, _ := token.SignedString([]byte(validSecret))

		_, err := aaa.Verify(context.Background(), tokenString, AdminRole)
		assert.Error(t, err)
		assert.Equal(t, ErrInvalidToken, err)
	})
}

func TestAAA_AddUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	tests := []struct {
		name        string
		userName    string
		password    string
		role        string
		setupMock   func(*MockDB)
		wantErr     bool
		expectedErr error
		errContains string
	}{
		{
			name:     "successful add user",
			userName: "newuser",
			password: "password123",
			role:     UserRole,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "newuser").
					Return(UserDB{}, false, nil).
					Times(1)
				mockDB.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(nil).
					Times(1)
			},
		},
		{
			name:        "empty name",
			userName:    "",
			password:    "password",
			role:        UserRole,
			wantErr:     true,
			errContains: "name and password cannot be empty",
		},
		{
			name:        "empty password",
			userName:    "username",
			password:    "",
			role:        UserRole,
			wantErr:     true,
			errContains: "name and password cannot be empty",
		},
		{
			name:     "user already exists",
			userName: "existinguser",
			password: "password",
			role:     UserRole,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "existinguser").
					Return(UserDB{Name: "existinguser"}, true, nil).
					Times(1)
			},
			wantErr:     true,
			expectedErr: ErrUserAlreadyExists,
		},
		{
			name:     "db error on get user",
			userName: "testuser",
			password: "password",
			role:     UserRole,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "testuser").
					Return(UserDB{}, false, errors.New("db error")).
					Times(1)
			},
			wantErr:     true,
			errContains: "db error",
		},
		{
			name:     "db error on create user",
			userName: "newuser",
			password: "password",
			role:     UserRole,
			setupMock: func(mockDB *MockDB) {
				mockDB.EXPECT().
					GetUser(gomock.Any(), "newuser").
					Return(UserDB{}, false, nil).
					Times(1)
				mockDB.EXPECT().
					CreateUser(gomock.Any(), gomock.Any()).
					Return(errors.New("create error")).
					Times(1)
			},
			wantErr:     true,
			errContains: "failed to create user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := NewMockDB(ctrl)
			if tt.setupMock != nil {
				tt.setupMock(mockDB)
			}

			aaa := &AAA{
				db:  mockDB,
				log: discardLogger(),
			}

			err := aaa.Register(context.Background(), tt.userName, tt.password, tt.role)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != nil {
					assert.Equal(t, tt.expectedErr, err)
				} else {
					assert.Contains(t, err.Error(), tt.errContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name      string
		userName  string
		role      string
		issuer    string
		secretKey string
		ttl       time.Duration
		wantErr   bool
	}{
		{
			name:      "generate valid token",
			userName:  "testuser",
			role:      AdminRole,
			issuer:    "test-issuer",
			secretKey: "test-secret",
			ttl:       time.Hour,
		},
		{
			name:      "generate token with empty name",
			userName:  "",
			role:      UserRole,
			issuer:    "test-issuer",
			secretKey: "test-secret",
			ttl:       time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := generateToken(tt.userName, tt.role, tt.issuer, tt.secretKey, tt.ttl)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				parsedToken, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (interface{}, error) {
					return []byte(tt.secretKey), nil
				})
				assert.NoError(t, err)
				assert.True(t, parsedToken.Valid)

				claims, ok := parsedToken.Claims.(*Claims)
				assert.True(t, ok)
				assert.Equal(t, tt.userName, claims.Name)
				assert.Equal(t, tt.role, claims.Subject)
				assert.Equal(t, tt.issuer, claims.Issuer)
			}
		})
	}
}
