package rest

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
)

// LoginRequest запрос на аутентификацию
type LoginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// NewLoginHandler создает обработчик для аутентификации пользователя
// @Summary Аутентификация пользователя
// @Description Проверяет учетные данные и выдает JWT токен для доступа к защищенным эндпоинтам
// @Tags auth
// @Accept json
// @Produce plain
// @Param request body LoginRequest true "Учетные данные пользователя"
// @Success 200 {object} string "JWT токен для авторизации"
// @Failure 400 {string} string "Invalid request body или отсутствуют name/password"
// @Failure 401 {string} string "Invalid credentials - неверное имя пользователя или пароль"
// @Router /api/login [post]
func NewLoginHandler(log *slog.Logger, auth core.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Error("failed to decode login request", "error", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.Name == "" || req.Password == "" {
			http.Error(w, "Name and password are required", http.StatusUnauthorized)
			return
		}

		token, err := auth.Login(r.Context(), req.Name, req.Password)
		if err != nil {
			log.Warn("login failed", "name", req.Name, "error", err)
			http.Error(w, err.Error(), GRPCErrorToHTTPStatus(err))
			return
		}

		writePlainText(w, log, token)
	}
}

// NewRegisterHandler создает обработчик для регистрации пользователя
// @Summary Регистрация пользователя
// @Description Регистрирует пользователя
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Учетные данные пользователя"
// @Success 200 {object} Message "Регистрация успешно завершена"
// @Failure 400 {string} string "Invalid request body или отсутствуют name/password"
// @Failure 401 {string} string "Invalid credentials - неверное имя пользователя или пароль"
// @Failure 409 {string} string "User Already Exists - такой пользователь уже существует"
// @Router /api/register [post]
func NewRegisterHandler(log *slog.Logger, auth core.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Error("failed to decode register request", "error", err)
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.Name == "" || req.Password == "" {
			http.Error(w, "Name and password are required", http.StatusUnauthorized)
			return
		}

		err := auth.Register(r.Context(), req.Name, req.Password, core.RoleUser)
		if err != nil {
			log.Warn("register failed", "name", req.Name, "error", err)
			http.Error(w, err.Error(), GRPCErrorToHTTPStatus(err))
			return
		}

		writeJSONFormatted(w, log, Message{
			Status:  "success",
			Message: "user registered successfully",
		})
	}
}
