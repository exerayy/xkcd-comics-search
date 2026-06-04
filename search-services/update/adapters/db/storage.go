package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/update/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

type dbStats struct {
	ComicsFetched int `db:"comics_fetched"`
	WordsTotal    int `db:"words_total"`
	WordsUnique   int `db:"words_unique"`
}

func New(log *slog.Logger, address string) (*DB, error) {

	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) Save(ctx context.Context, comics core.Comics) error {
	query := `
		INSERT INTO comics (id, url, image_url, words, date, status_ok, downloaded_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (id) DO UPDATE SET
			url = EXCLUDED.url,
			image_url = EXCLUDED.image_url,
			words = EXCLUDED.words,
			date = EXCLUDED.date,
			status_ok = EXCLUDED.status_ok,
			downloaded_at = NOW()
	`

	_, err := db.conn.ExecContext(ctx, query,
		comics.ID,
		comics.URL,
		comics.ImageURL,
		comics.Words,
		comics.Date,
		comics.StatusOK,
	)

	if err != nil {
		db.log.Error("failed to upsert comic", "id", comics.ID, "error", err)
		return fmt.Errorf("failed to upsert comic %d: %w", comics.ID, err)
	}

	db.log.Debug("comic saved successfully", "id", comics.ID, "words_count", len(comics.Words))
	return nil
}

func (db *DB) Stats(ctx context.Context) (core.DBStats, error) {
	var stats dbStats

	query := `
	SELECT
		COUNT(DISTINCT c.id) AS comics_fetched,
		COALESCE(SUM(array_length(c.words, 1)), 0) AS words_total,
		COUNT(DISTINCT w.word) AS words_unique
	FROM comics c
	LEFT JOIN LATERAL unnest(c.words) AS w(word) ON TRUE
    `

	err := db.conn.GetContext(ctx, &stats, query)
	if err != nil {
		db.log.Error("failed to get database stats", "error", err)
		return core.DBStats{}, fmt.Errorf("failed to get database stats: %w", err)
	}

	db.log.Debug("database stats",
		"comics", stats.ComicsFetched,
		"total_words", stats.WordsTotal,
		"unique_words", stats.WordsUnique)

	return core.DBStats{
		ComicsFetched: stats.ComicsFetched,
		WordsTotal:    stats.WordsTotal,
		WordsUnique:   stats.WordsUnique,
	}, nil
}

func (db *DB) IDsSorted(ctx context.Context) ([]int, error) {
	query := `SELECT id FROM comics WHERE status_ok = true ORDER BY id`

	var ids []int
	err := db.conn.SelectContext(ctx, &ids, query)
	if err != nil {
		db.log.Error("failed to get comics ids", "error", err)
		return nil, fmt.Errorf("failed to get comic IDs: %w", err)
	}

	return ids, nil
}

func (db *DB) Drop(ctx context.Context) error {
	query := `TRUNCATE TABLE comics CASCADE`

	_, err := db.conn.ExecContext(ctx, query)
	if err != nil {
		db.log.Error("failed to drop comics table", "error", err)
		return fmt.Errorf("failed to drop comics table: %w", err)
	}

	db.log.Info("successfully dropped all comics data")
	return nil
}
