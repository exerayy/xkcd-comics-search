package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"

	"github.com/exerayy/xkcd-comics-search/search-services/auth/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

type UserDB struct {
	Name           string `db:"name"`
	HashedPassword string `db:"hashed_password"`
	Role           string `db:"role"`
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

func (db *DB) Close() {
	err := db.conn.Close()
	if err != nil {
		db.log.Error("failed to close connection", "error", err)
	}
}

func (db *DB) GetUser(ctx context.Context, name string) (core.UserDB, bool, error) {
	query := `
		SELECT name, hashed_password, role 
		FROM users 
		WHERE name = $1
	`

	var user UserDB
	err := db.conn.GetContext(ctx, &user, query, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.UserDB{}, false, nil
		}
		db.log.Error("failed to get user", "name", name, "error", err)
		return core.UserDB{}, false, fmt.Errorf("database error: %w", err)
	}

	return core.UserDB{
		Name:           user.Name,
		HashedPassword: user.HashedPassword,
		Role:           user.Role,
	}, true, nil
}

func (db *DB) CreateUser(ctx context.Context, user core.UserDB) error {
	query := `
		INSERT INTO users (name, hashed_password, role)
		VALUES ($1, $2, $3)
	`

	_, err := db.conn.ExecContext(ctx, query, user.Name, user.HashedPassword, user.Role)
	if err != nil {
		db.log.Error("failed to create user", "name", user.Name, "error", err)
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}
