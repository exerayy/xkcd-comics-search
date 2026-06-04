package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// WordsResponse ответ с нормализованными словами
type WordsResponse struct {
	Words []string `json:"words"`
	Total int      `json:"total"`
}

// NewWordsHandler создает обработчик для нормализации фразы
// @Summary Нормализация фразы
// @Description Нормализует переданную фразу, разбивая её на слова и приводя к нормальной форме
// @Tags words
// @Accept json
// @Produce json
// @Param phrase query string true "Фраза для нормализации" example("hello world")
// @Success 200 {object} WordsResponse "Успешная нормализация"
// @Failure 400 {string} string "Invalid phrase или phrase too large"
// @Failure 500 {string} string "Internal server error"
// @Router /api/words [get]
func NewWordsHandler(log *slog.Logger, normalizer core.Normalizer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phrase := r.URL.Query().Get("phrase")

		words, err := normalizer.Norm(r.Context(), phrase)
		if err != nil {
			log.Error("failed to normalize phrase", "error", err)

			if errors.Is(err, core.ErrBadArguments) {
				http.Error(w, "invalid phrase", http.StatusBadRequest)
				return
			}

			if st, ok := status.FromError(err); ok && st.Code() == codes.ResourceExhausted {
				http.Error(w, "phrase too large", http.StatusBadRequest)
				return
			}

			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		response := WordsResponse{
			Words: words,
			Total: len(words),
		}

		writeJSONFormatted(w, log, response)
	}
}
