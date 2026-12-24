// Package postgres реализует репозитории доменных сущностей поверх
// database/sql (драйвер "pgx"). SQL-запросы строятся go-jet, выполнение
// происходит через database/sql с ручным сканом результатов, что даёт
// полный контроль над обработкой NULL-значений.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"leadhelper/internal/model/entity"
)

// sqlExecutor объединяет методы выполнения запросов, общие для *sql.DB и *sql.Tx.
type sqlExecutor interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// isUniqueViolation проверяет, является ли ошибка нарушением уникального
// ограничения (код состояния PostgreSQL 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// internalErr оборачивает техническую ошибку в доменную ErrInternal.
func internalErr(err error) error {
	return fmt.Errorf("%w: %v", entity.ErrInternal, err)
}

// notFoundOrInternal мапит ошибку запроса в доменную: отсутствие строк
// — ErrNotFound, остальные ошибки — ErrInternal.
func notFoundOrInternal(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return entity.ErrNotFound
	}
	return internalErr(err)
}

// uniqueViolationErr мапит нарушение уникальности в ErrLoginTaken,
// остальные ошибки — в ErrInternal.
func uniqueViolationErr(err error) error {
	if isUniqueViolation(err) {
		return entity.ErrLoginTaken
	}
	return internalErr(err)
}

// requireAffected проверяет, что запрос затронул хотя бы одну строку;
// если нет — возвращает ErrNotFound.
func requireAffected(res sql.Result, err error) error {
	if err != nil {
		return internalErr(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return internalErr(err)
	}
	if n == 0 {
		return entity.ErrNotFound
	}
	return nil
}
