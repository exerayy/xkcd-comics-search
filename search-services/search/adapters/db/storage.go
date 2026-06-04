package db

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/exerayy/xkcd-comics-search/search-services/search/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

const (
	// expectedComicsCount - примерное количество комиксов в БД
	// используется для предварительного выделения capacity map
	expectedComicsCount = 3500

	// expectedUniqueWords - примерное количество уникальных слов у комиксов в БД
	// используется для предварительного выделения capacity map
	expectedUniqueWords = 15000

	// maxOpenConns - максимальное количество открытых подключений к БД
	// 25 - умеренное значение, чтобы не перегружать БД
	// 40% от maxOpenConns - баланс между удержанием ресурсов и готовностью к нагрузке
	maxOpenConns = 25

	// maxIdleConns - количество простаивающих подключений, готовых к использованию
	// 10 - поддерживает горячий резерв для быстрого ответа на пиковые нагрузки
	maxIdleConns = 10

	// connMaxLifetime - максимальное время жизни подключения
	// 30 минут - достаточно для длительных операций, но не настолько долго, чтобы накопить проблемы
	connMaxLifetime = 30 * time.Minute

	// connMaxIdleTime - максимальное время простоя подключения до закрытия
	// 5 минут - баланс между удержанием ресурсов и готовностью к всплескам
	connMaxIdleTime = 5 * time.Minute
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

type Comic struct {
	ID         int64     `db:"id"`
	ImageURL   string    `db:"image_url"`
	URL        string    `db:"url"`
	Date       time.Time `db:"date"`
	MatchCount int64     `db:"match_count"`
}

func New(log *slog.Logger, address string) (*DB, error) {
	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(connMaxIdleTime)

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) Close() {
	err := db.conn.Close()
	if err != nil {
		db.log.Error("failed to close connection", "error", err)
	}
}

// Поиск комиксов по ключевым словам с сортировкой по количеству совпадений.
// При all = true - выводятся все подходящие записи из БД
//
// Алгоритм работы:
// 1. Фильтрация: words && $1::text[]
//   - комикс содержит хотя бы одно из искомых слов
//
// 2. Подсчет совпадений: подзапрос
//   - unnest(c.words) разворачивает массив слов
//   - COUNT(*) подсчитывает количество слов в комиксе, которые присутствуют в searchWords
//
// 3. Сортировка (Ранжирование по релевантности): ORDER BY m.match_count DESC, array_length(words, 1), c.id DESC
//   - Сначала комиксы с наибольшим количеством совпадений
//   - Затем комиксы с наименьшим количеством слов в words (чем меньше других лишних слов, тем лучше)
//   - Затем по убыванию id (для стабильности запроса, а также для того чтобы первые комиксы были новее)
func (db *DB) SelectByWords(ctx context.Context, searchWords []string, limit int64, all bool) ([]core.Comic, error) {
	query := `
	SELECT 
		c.id, 
		c.image_url,
		c.url,
		c.date,
		(
			SELECT COUNT(*)
			FROM unnest(c.words) AS w
			WHERE w = ANY($1::text[])
		) as match_count
	FROM comics c
	WHERE c.status_ok = true 
	AND c.words && $1::text[]
	ORDER BY match_count DESC, array_length(c.words, 1), c.id DESC
	LIMIT $2
	`
	sqlLimit := sql.NullInt64{}
	if !all {
		sqlLimit = sql.NullInt64{
			Int64: limit,
			Valid: true,
		}
	}
	var comics []Comic
	err := db.conn.SelectContext(ctx, &comics, query, pq.Array(searchWords), sqlLimit)
	if err != nil {
		db.log.Error("failed to get comics", "error", err)
		return nil, fmt.Errorf("failed to get comic: %w", err)
	}

	resComics := make([]core.Comic, len(comics))
	for i, comic := range comics {
		resComics[i] = core.Comic{
			ID:       comic.ID,
			ImageURL: comic.ImageURL,
			URL:      comic.URL,
			Date:     comic.Date,
		}
	}

	return resComics, nil
}

// SelectComicsIndexData - возвращает maps для индекса
// - map для подсчета количества совпадений: word -> ids (где встречается word)
// - map для сортировки по количеству слов: id -> words_length
func (db *DB) SelectComicsIndexData(ctx context.Context) (map[string][]int64, map[int64]int64, error) {
	query := `
    SELECT id, words, array_length(words, 1)
    FROM comics
    WHERE status_ok = true
    `

	rows, err := db.conn.QueryContext(ctx, query)
	if err != nil {
		db.log.Error("failed to select comics data", "error", err)
		return nil, nil, fmt.Errorf("failed to select comics data: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			db.log.Error("failed to close rows", "error", closeErr)
		}
	}()

	wordToIDs := make(map[string][]int64, expectedUniqueWords)
	idToLength := make(map[int64]int64, expectedComicsCount)

	var id int64
	var words []string
	var length int64
	for rows.Next() {
		err = rows.Scan(&id, pq.Array(&words), &length)
		if err != nil {
			db.log.Error("failed to scan comic row", "error", err)
			return nil, nil, fmt.Errorf("failed to scan comic row: %w", err)
		}

		idToLength[id] = length

		for _, word := range words {
			wordToIDs[word] = append(wordToIDs[word], id)
		}
	}

	if err = rows.Err(); err != nil {
		db.log.Error("comics rows iteration error", "error", err)
		return nil, nil, fmt.Errorf("comics rows iteration error: %w", err)
	}

	return wordToIDs, idToLength, nil
}

// SelectComicsByIDsPreserveOrder - возвращает комиксы по указанным ids, строго в том же порядке
func (db *DB) SelectComicsByIDsPreserveOrder(ctx context.Context, ids []int64) ([]core.Comic, error) {
	query := `
        SELECT id, image_url, url, date
        FROM comics
        WHERE status_ok = true AND id = ANY($1)
    `

	rows, err := db.conn.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		db.log.Error("failed to query comics", "error", err)
		return nil, fmt.Errorf("failed to query comics: %w", err)
	}
	defer func() {
		if closeErr := rows.Close(); closeErr != nil {
			db.log.Error("failed to close rows", "error", closeErr)
		}
	}()

	idComics := make(map[int64]Comic, len(ids))
	var id int64
	var imageURL, url string
	var date time.Time
	for rows.Next() {
		err = rows.Scan(&id, &imageURL, &url, &date)
		if err != nil {
			db.log.Error("failed to scan row", "error", err)
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		idComics[id] = Comic{
			ImageURL: imageURL,
			URL:      url,
			Date:     date,
		}
	}
	if err = rows.Err(); err != nil {
		db.log.Error("rows iteration error", "error", err)
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	comics := make([]core.Comic, len(ids))
	for i, id := range ids {
		comics[i] = core.Comic{
			ID:       id,
			ImageURL: idComics[id].ImageURL,
			URL:      idComics[id].URL,
			Date:     idComics[id].Date,
		}
	}

	return comics, nil
}

// AddFavorite добавляет комикс в избранное пользователя
func (db *DB) AddFavorite(ctx context.Context, userName string, comicID int64) error {
	query := `
		INSERT INTO user_favorites (user_name, comic_id)
		VALUES ($1, $2)
		ON CONFLICT (user_name, comic_id) DO NOTHING
	`

	result, err := db.conn.ExecContext(ctx, query, userName, comicID)
	if err != nil {
		db.log.Error("failed to add favorite",
			"user", userName,
			"comic_id", comicID,
			"error", err)
		return fmt.Errorf("failed to add favorite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		db.log.Error("failed to get rows affected", "error", err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("comic %d already in favorites for user %s", comicID, userName)
	}

	db.log.Info("comic added to favorites",
		"user", userName,
		"comic_id", comicID)
	return nil
}

// RemoveFavorite удаляет комикс из избранного пользователя
func (db *DB) RemoveFavorite(ctx context.Context, userName string, comicID int64) error {
	query := `
		DELETE FROM user_favorites
		WHERE user_name = $1 AND comic_id = $2
	`

	result, err := db.conn.ExecContext(ctx, query, userName, comicID)
	if err != nil {
		db.log.Error("failed to remove favorite",
			"user", userName,
			"comic_id", comicID,
			"error", err)
		return fmt.Errorf("failed to remove favorite: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		db.log.Error("failed to get rows affected", "error", err)
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("comic %d not found in favorites for user %s", comicID, userName)
	}

	db.log.Info("comic removed from favorites",
		"user", userName,
		"comic_id", comicID)
	return nil
}

// GetFavorites возвращает все избранные комиксы пользователя
func (db *DB) GetFavorites(ctx context.Context, userName string) ([]core.Comic, error) {
	query := `
		SELECT 
			c.id, 
			c.image_url,
			c.url,
			c.date
		FROM comics c
		INNER JOIN user_favorites uf ON c.id = uf.comic_id
		WHERE uf.user_name = $1 
			AND c.status_ok = true
		ORDER BY uf.liked_at DESC
	`

	var comics []Comic
	err := db.conn.SelectContext(ctx, &comics, query, userName)
	if err != nil {
		db.log.Error("failed to get favorites",
			"user", userName,
			"error", err)
		return nil, fmt.Errorf("failed to get favorites: %w", err)
	}

	resComics := make([]core.Comic, len(comics))
	for i, comic := range comics {
		resComics[i] = core.Comic{
			ID:       comic.ID,
			ImageURL: comic.ImageURL,
			URL:      comic.URL,
			Date:     comic.Date,
		}
	}

	db.log.Info("favorites retrieved",
		"user", userName,
		"count", len(resComics))

	return resComics, nil
}
