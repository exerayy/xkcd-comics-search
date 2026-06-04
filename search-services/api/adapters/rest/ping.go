package rest

import (
	"log/slog"
	"net/http"
	"sync"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
)

const (
	pingStatusOK          = "ok"
	pingStatusUnavailable = "unavailable"
)

// PingResponse ответ с состоянием сервисов
type PingResponse struct {
	Replies map[string]string `json:"replies"`
}

// NewPingHandler создает обработчик для проверки состояния сервисов
// @Summary Проверка состояния сервисов
// @Description Проверяет доступность всех зависимых сервисов (words, update, search)
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} PingResponse "Статус всех сервисов"
// @Router /api/ping [get]
func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		replies := make(map[string]string, len(pingers))
		mu := sync.Mutex{}
		wg := sync.WaitGroup{}

		for name, pinger := range pingers {
			wg.Go(func() {
				err := pinger.Ping(ctx)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					log.Debug("service ping failed", "service", name, "error", err)
					replies[name] = pingStatusUnavailable
				} else {
					replies[name] = pingStatusOK
				}
			})
		}
		wg.Wait()

		response := PingResponse{
			Replies: replies,
		}

		writeJSONFormatted(w, log, response)
	}
}
