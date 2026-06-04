package rest

import (
	"log/slog"
	"net/http"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UpdateStatusResponse статус обновления
type UpdateStatusResponse struct {
	Status string `json:"status"`
}

// UpdateStatsResponse статистика базы данных
type UpdateStatsResponse struct {
	WordsTotal    int64 `json:"words_total"`
	WordsUnique   int64 `json:"words_unique"`
	ComicsFetched int64 `json:"comics_fetched"`
	ComicsTotal   int64 `json:"comics_total"`
}

// NewUpdateHandler создает обработчик для запуска обновления базы данных
// @Summary Запуск обновления базы данных
// @Description Запускает процесс загрузки комиксов XKCD
// @Tags database
// @Accept json
// @Produce json
// @Security TokenAuth
// @Success 200 {object} Message "Обновление успешно завершено"
// @Success 202 {object} Message "Обновление уже выполняется"
// @Failure 401 {string} string "Unauthorized - need valid token"
// @Failure 500 {string} string "Internal server error"
// @security TokenAuth
// @Router /api/db/update [post]
func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := updater.Update(r.Context())
		if err != nil {

			if st, ok := status.FromError(err); ok && st.Code() == codes.AlreadyExists {
				w.WriteHeader(http.StatusAccepted)
				writeJSONFormatted(w, log, Message{
					Status:  "accepted",
					Message: "update is already running",
				})
				return
			}

			log.Error("update failed", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSONFormatted(w, log, Message{
			Status:  "success",
			Message: "update completed successfully",
		})
	}
}

// NewUpdateStatsHandler создает обработчик для получения статистики базы данных
// @Summary Статистика базы данных
// @Description Возвращает статистику по загруженным комиксам и словам
// @Tags database
// @Accept json
// @Produce json
// @Security TokenAuth
// @Success 200 {object} UpdateStatsResponse "Статистика базы данных"
// @Failure 500 {string} string "Internal server error"
// @Router /api/db/stats [get]
func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		stats, err := updater.Stats(r.Context())
		if err != nil {
			log.Error("failed to get stats", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		res := UpdateStatsResponse{
			WordsTotal:    stats.WordsTotal,
			WordsUnique:   stats.WordsUnique,
			ComicsFetched: stats.ComicsFetched,
			ComicsTotal:   stats.ComicsTotal,
		}

		writeJSONFormatted(w, log, res)
	}
}

// NewUpdateStatusHandler создает обработчик для получения статуса обновления
// @Summary Статус обновления базы данных
// @Description Возвращает текущий статус процесса обновления (idle, running)
// @Tags database
// @Accept json
// @Produce json
// @Security TokenAuth
// @Success 200 {object} UpdateStatusResponse "Текущий статус обновления"
// @Failure 500 {string} string "Internal server error"
// @Router /api/db/status [get]
func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		st, err := updater.Status(r.Context())
		if err != nil {
			log.Error("failed to get status", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		res := UpdateStatusResponse{
			Status: string(st),
		}

		writeJSONFormatted(w, log, res)
	}
}

// NewDropHandler создает обработчик для удаления всех данных из БД
// @Summary Удаление базы данных
// @Description Удаляет все загруженные комиксы из базы данных
// @Tags database
// @Accept json
// @Produce json
// @Security TokenAuth
// @Success 200 {object} Message "База данных успешно очищена"
// @Failure 401 {string} string "Unauthorized - need valid token"
// @Failure 500 {string} string "Internal server error"
// @security TokenAuth
// @Router /api/db [delete]
func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := updater.Drop(r.Context())
		if err != nil {
			log.Error("failed to drop", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSONFormatted(w, log, Message{
			Status:  "success",
			Message: "drop completed successfully",
		})
	}
}
