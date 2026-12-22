package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"leadhelper/internal/model/entity"
)

// fakeResult — тестовая реализация sql.Result.
type fakeResult struct {
	rows int64
	err  error
}

func (f fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (f fakeResult) RowsAffected() (int64, error) { return f.rows, f.err }

// TestIsUniqueViolation проверяет распознавание нарушения уникальности (23505).
func TestIsUniqueViolation(t *testing.T) {
	unique := &pgconn.PgError{Code: "23505"}
	if !isUniqueViolation(fmt.Errorf("обёртка: %w", unique)) {
		t.Error("23505 должна распознаваться как нарушение уникальности")
	}
	other := &pgconn.PgError{Code: "23503"}
	if isUniqueViolation(other) {
		t.Error("другой код PG не должен распознаваться как 23505")
	}
	if isUniqueViolation(errors.New("обычная ошибка")) {
		t.Error("обычная ошибка не должна распознаваться как нарушение уникальности")
	}
	if isUniqueViolation(nil) {
		t.Error("nil не должен распознаваться как нарушение уникальности")
	}
}

// TestInternalErr проверяет, что техническая ошибка оборачивается в ErrInternal.
func TestInternalErr(t *testing.T) {
	err := internalErr(errors.New("boom"))
	if !errors.Is(err, entity.ErrInternal) {
		t.Errorf("err = %v, должен содержать ErrInternal", err)
	}
}

// TestNotFoundOrInternal проверяет маппинг ошибок запроса.
func TestNotFoundOrInternal(t *testing.T) {
	if notFoundOrInternal(nil) != nil {
		t.Error("nil должен оставаться nil")
	}
	if !errors.Is(notFoundOrInternal(sql.ErrNoRows), entity.ErrNotFound) {
		t.Error("sql.ErrNoRows должен маппиться в ErrNotFound")
	}
	if !errors.Is(notFoundOrInternal(errors.New("boom")), entity.ErrInternal) {
		t.Error("прочие ошибки должны маппиться в ErrInternal")
	}
}

// TestUniqueViolationErr проверяет маппинг нарушения уникальности в ErrLoginTaken.
func TestUniqueViolationErr(t *testing.T) {
	unique := fmt.Errorf("дубликат: %w", &pgconn.PgError{Code: "23505"})
	if !errors.Is(uniqueViolationErr(unique), entity.ErrLoginTaken) {
		t.Error("нарушение уникальности должно маппиться в ErrLoginTaken")
	}
	if !errors.Is(uniqueViolationErr(errors.New("boom")), entity.ErrInternal) {
		t.Error("прочие ошибки должны маппиться в ErrInternal")
	}
}

// TestRequireAffected проверяет проверку затронутых строк.
func TestRequireAffected(t *testing.T) {
	if err := requireAffected(fakeResult{rows: 1}, nil); err != nil {
		t.Errorf("1 строка: err = %v, ожидалось nil", err)
	}
	if err := requireAffected(fakeResult{rows: 0}, nil); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("0 строк: err = %v, ожидалось ErrNotFound", err)
	}
	if err := requireAffected(fakeResult{}, errors.New("exec fail")); !errors.Is(err, entity.ErrInternal) {
		t.Errorf("ошибка exec: err = %v, ожидалось ErrInternal", err)
	}
	if err := requireAffected(fakeResult{err: errors.New("count fail")}, nil); !errors.Is(err, entity.ErrInternal) {
		t.Errorf("ошибка подсчёта: err = %v, ожидалось ErrInternal", err)
	}
}

// TestSQLExecutorInterface проверяет, что *sql.DB удовлетворяет sqlExecutor.
func TestSQLExecutorInterface(t *testing.T) {
	var _ sqlExecutor = (*sql.DB)(nil)
	var _ = context.Background
}
