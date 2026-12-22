// Package repository отвечает за хранение данных: подключение к внешнему
// PostgreSQL (docker-compose), применение миграций и доступ к таблицам.
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"leadhelper/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB управляет подключением к внешнему PostgreSQL и пулом соединений.
type DB struct {
	// Pool — пул соединений pgx к базе приложения (используется для миграций).
	Pool *pgxpool.Pool
	// SQL — доступ к данным через database/sql (драйвер "pgx"); его получают репозитории.
	SQL *sql.DB
	// dsn — строка подключения, используемая приложением.
	dsn string
}

// New подключается к внешнему PostgreSQL по строке DSN и применяет миграции.
// PostgreSQL поднимается отдельно через docker-compose; встроенный
// (embedded) сервер больше не используется.
func New(ctx context.Context, dsn string) (*DB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("внешний PostgreSQL: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("внешний PostgreSQL недоступен: %w", err)
	}
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		pool.Close()
		return nil, err
	}
	sqlDB.SetMaxOpenConns(16)
	sqlDB.SetMaxIdleConns(4)
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		pool.Close()
		return nil, err
	}
	if err := migrations.Apply(ctx, pool); err != nil {
		sqlDB.Close()
		pool.Close()
		return nil, err
	}
	return &DB{Pool: pool, SQL: sqlDB, dsn: dsn}, nil
}

// DSN возвращает строку подключения к базе приложения.
func (db *DB) DSN() string {
	return db.dsn
}

// Close корректно останавливает database/sql и пул соединений.
func (db *DB) Close() {
	if db.SQL != nil {
		db.SQL.Close()
	}
	db.Pool.Close()
}
