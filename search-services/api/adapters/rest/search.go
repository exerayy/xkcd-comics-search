package rest

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/exerayy/xkcd-comics-search/search-services/api/core"
)

const (
	defaultSearchLimit = 10

	// searchLimitAllValue - query значение limit для получения всех результатов из NewSearchHandler
	searchLimitAllValue = "all"

	// searchLimitAll - значение для limit при котором сервис Search вернет все результаты
	searchLimitAll = -1
)

// Comics информация о комиксе
type Comics struct {
	ID       int64     `json:"id"`
	ImageURL string    `json:"url"`
	PageURL  string    `json:"page_url"`
	Date     time.Time `json:"date"`
}

// SearchComicsResponse результаты поиска
type SearchComicsResponse struct {
	Comics []Comics `json:"comics"`
	Total  int      `json:"total"`
}

func newSearchHandler(log *slog.Logger, comicsSearch func(ctx context.Context, phrase string, limit int64) ([]core.Comics, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		phrase := r.URL.Query().Get("phrase")
		if phrase == "" {
			log.Error("phrase is required")
			http.Error(w, "phrase is required", http.StatusBadRequest)
			return
		}

		intLimit, err := parseSearchLimit(log, r.URL.Query().Get("limit"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		comics, err := comicsSearch(r.Context(), phrase, intLimit)

		if err != nil {
			log.Error("failed to search", "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		jsonComics := make([]Comics, len(comics))
		for i, comic := range comics {
			jsonComics[i] = Comics{
				ID:       comic.ID,
				ImageURL: comic.ImageURL,
				PageURL:  comic.PageURL,
				Date:     comic.Date,
			}
		}

		writeJSONFormatted(w, log, SearchComicsResponse{
			Comics: jsonComics,
			Total:  len(jsonComics),
		})
	}
}

func parseSearchLimit(log *slog.Logger, limit string) (int64, error) {
	intLimit := defaultSearchLimit
	var err error

	switch {
	case limit == searchLimitAllValue:
		intLimit = searchLimitAll

	case limit != "":
		intLimit, err = strconv.Atoi(limit)
		if err != nil {
			log.Error("failed to parse limit", "error", err, "limit", limit)
			return 0, err
		}

		if intLimit < 0 {
			log.Error("limit must not be < 0", "limit", intLimit)
			return 0, fmt.Errorf("limit must not be < 0")
		}
	}

	return int64(intLimit), nil
}

// NewSearchHandler создает обработчик для поиска комиксов
// @Summary Поиск комиксов
// @Description Выполняет поиск комиксов по фразе с ограничением конкурентности запросов
// @Tags search
// @Accept json
// @Produce json
// @Param phrase query string true "Поисковая фраза" example("linux")
// @Param limit query string false "Максимальное количество результатов. Используйте all, чтобы вернуть все подходящие результаты" default(10) example("all")
// @Success 200 {object} SearchComicsResponse "Результаты поиска"
// @Failure 400 {string} string "phrase is required or not valid limit"
// @Failure 500 {string} string "Internal server error"
// @Failure 503 {string} string "Service temporarily unavailable - превышен лимит конкурентности"
// @Router /api/search [get]
// NewSearchHandler создает обработчик для поиска комиксов.
//
// Параметры запроса:
//   - phrase: (обязательный) поисковая фраза
//   - limit: максимальное количество результатов. Используйте "all", чтобы вернуть все подходящие результаты.
func NewSearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return newSearchHandler(log, searcher.Search)
}

// NewSearchIndexHandler создает обработчик для индексированного поиска комиксов
// @Summary Индексированный поиск комиксов
// @Description Выполняет поиск комиксов по индексу с ограничением скорости запросов (rate limiting)
// @Tags search
// @Accept json
// @Produce json
// @Param phrase query string true "Поисковая фраза" example("linux")
// @Param limit query string false "Максимальное количество результатов. Используйте all, чтобы вернуть все подходящие результаты" default(10) example("all")
// @Success 200 {object} SearchComicsResponse "Результаты поиска"
// @Failure 400 {string} string "phrase is required or not valid limit"
// @Failure 500 {string} string "Internal server error"
// @Router /api/isearch [get]
// NewSearchIndexHandler создает обработчик для поиска комиксов по индексу.
//
// Параметры запроса:
//   - phrase: (обязательный) поисковая фраза
//   - limit: максимальное количество результатов. Используйте "all", чтобы вернуть все подходящие результаты.
func NewSearchIndexHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return newSearchHandler(log, searcher.SearchIndex)
}

// FavoritesResponse ответ со списком избранных комиксов
type FavoritesResponse struct {
	Comics []Comics `json:"comics"`
	Total  int      `json:"total"`
}

// NewAddToFavoritesHandler создает обработчик для добавления комикса в избранное
// @Summary Добавить комикс в избранное
// @Description Добавляет указанный комикс в избранное текущего пользователя
// @Tags favorites
// @Accept json
// @Produce json
// @Param id query int true "ID комикса"
// @Success 200 {object} map[string]string "Успешное добавление"
// @Failure 400 {string} string "Некорректный запрос"
// @Failure 401 {string} string "Не авторизован"
// @Failure 500 {string} string "Внутренняя ошибка сервера"
// @Router /api/favorites [post]
func NewAddToFavoritesHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userName, exist := getNameFromContext(r.Context())
		if !exist {
			log.Error("failed to get name from context", "user", userName)
			http.Error(w, "failed to get name from context", http.StatusUnauthorized)
			return
		}
		if userName == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		comicIDStr := r.URL.Query().Get("id")
		comicID, err := strconv.ParseInt(comicIDStr, 10, 64)
		if err != nil || comicID <= 0 {
			http.Error(w, "invalid comic id", http.StatusBadRequest)
			return
		}

		err = searcher.AddToFavorites(r.Context(), userName, comicID)
		if err != nil {
			log.Error("failed to add to favorites", "error", err, "user", userName, "comic_id", comicID)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSONFormatted(w, log, map[string]string{
			"status": "added to favorites",
		})
	}
}

// NewRemoveFromFavoritesHandler создает обработчик для удаления комикса из избранного
// @Summary Удалить комикс из избранного
// @Description Удаляет указанный комикс из избранного текущего пользователя
// @Tags favorites
// @Accept json
// @Produce json
// @Param id path int true "ID комикса"
// @Success 200 {object} map[string]string "Успешное удаление"
// @Failure 400 {string} string "Некорректный ID комикса"
// @Failure 401 {string} string "Не авторизован"
// @Failure 500 {string} string "Внутренняя ошибка сервера"
// @Router /api/favorites/{id} [delete]
func NewRemoveFromFavoritesHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userName, exist := getNameFromContext(r.Context())
		if !exist {
			log.Error("failed to get name from context", "user", userName)
			http.Error(w, "failed to get name from context", http.StatusUnauthorized)
			return
		}
		if userName == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		comicIDStr := r.URL.Query().Get("id")
		comicID, err := strconv.ParseInt(comicIDStr, 10, 64)
		if err != nil || comicID <= 0 {
			http.Error(w, "invalid comic id", http.StatusBadRequest)
			return
		}

		err = searcher.RemoveFromFavorites(r.Context(), userName, comicID)
		if err != nil {
			log.Error("failed to remove from favorites", "error", err, "user", userName, "comic_id", comicID)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSONFormatted(w, log, Message{
			Status:  "success",
			Message: "removed from favorites",
		})
	}
}

// NewGetFavoritesHandler создает обработчик для получения избранных комиксов
// @Summary Получить избранные комиксы
// @Description Возвращает список избранных комиксов текущего пользователя
// @Tags favorites
// @Accept json
// @Produce json
// @Success 200 {object} FavoritesResponse "Список избранных комиксов"
// @Failure 401 {string} string "Не авторизован"
// @Failure 500 {string} string "Внутренняя ошибка сервера"
// @Router /api/favorites [get]
func NewGetFavoritesHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userName, exist := getNameFromContext(r.Context())
		if !exist {
			log.Error("failed to get name from context", "user", userName)
			http.Error(w, "failed to get name from context", http.StatusUnauthorized)
			return
		}
		if userName == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		comics, err := searcher.GetFavorites(r.Context(), userName)
		if err != nil {
			log.Error("failed to get favorites", "error", err, "user", userName)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		jsonComics := make([]Comics, len(comics))
		for i, comic := range comics {
			jsonComics[i] = Comics{
				ID:       comic.ID,
				ImageURL: comic.ImageURL,
				PageURL:  comic.PageURL,
				Date:     comic.Date,
			}
		}

		writeJSONFormatted(w, log, FavoritesResponse{
			Comics: jsonComics,
			Total:  len(jsonComics),
		})
	}
}
