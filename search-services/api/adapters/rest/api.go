package rest

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Message общее сообщение-ответ
type Message struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func writeJSONFormatted(w http.ResponseWriter, log *slog.Logger, data interface{}) {
	w.Header().Set("Content-Type", "application/json")

	formattedJSON, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Error("failed to marshal JSON", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if _, err = w.Write(formattedJSON); err != nil {
		log.Error("failed to write JSON response", "error", err)
	}
}

func writePlainText(w http.ResponseWriter, log *slog.Logger, text string) {
	w.Header().Set("Content-Type", "text/plain")
	if _, err := w.Write([]byte(text)); err != nil {
		log.Error("failed to write text", "error", err)
	}
}

func GRPCErrorToHTTPStatus(err error) int {
	if st, ok := status.FromError(err); ok {
		switch st.Code() {
		case codes.InvalidArgument:
			return http.StatusBadRequest
		case codes.Unauthenticated:
			return http.StatusUnauthorized
		case codes.PermissionDenied:
			return http.StatusForbidden
		case codes.NotFound:
			return http.StatusNotFound
		case codes.Internal:
			return http.StatusInternalServerError
		case codes.Unavailable:
			return http.StatusServiceUnavailable
		case codes.AlreadyExists:
			return http.StatusConflict
		default:
			return http.StatusInternalServerError
		}
	}

	return http.StatusInternalServerError
}

func getNameFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(core.NameKey).(string)
	return userID, ok
}
