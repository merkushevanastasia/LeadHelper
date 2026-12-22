package postgres

import (
	"context"
	"database/sql"
	"log/slog"
)

// txExecutor расширяет sqlExecutor методами управления транзакцией;
// его реализуют как *sql.Tx, так и debug-обёртка debugTx.
type txExecutor interface {
	sqlExecutor
	// Commit фиксирует транзакцию.
	Commit() error
	// Rollback откатывает транзакцию.
	Rollback() error
}

// dbSource — exécуттор, умеющий открывать транзакции (*sql.DB или debugDB).
type dbSource interface {
	sqlExecutor
	// BeginTx открывает новую транзакцию.
	BeginTx(ctx context.Context, opts *sql.TxOptions) (txExecutor, error)
}

// logSQL логирует SQL-запрос и аргументы на уровне debug.
func logSQL(query string, args []any) {
	slog.Default().Debug("sql query", "query", query, "args", args)
}

// debugExecutor оборачивает произвольный sqlExecutor и логирует каждый
// запрос на уровне debug (полные тексты запросов и аргументы).
type debugExecutor struct {
	inner sqlExecutor
}

// newDebugExecutor создаёт debug-обёртку над экзекьютором.
func newDebugExecutor(inner sqlExecutor) *debugExecutor {
	return &debugExecutor{inner: inner}
}

// QueryContext логирует запрос и делегирует внутреннему экзекьютору.
func (d *debugExecutor) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	logSQL(query, args)
	return d.inner.QueryContext(ctx, query, args...)
}

// QueryRowContext логирует запрос и делегирует внутреннему экзекьютору.
func (d *debugExecutor) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	logSQL(query, args)
	return d.inner.QueryRowContext(ctx, query, args...)
}

// ExecContext логирует запрос и делегирует внутреннему экзекьютору.
func (d *debugExecutor) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	logSQL(query, args)
	return d.inner.ExecContext(ctx, query, args...)
}

// debugTx оборачивает *sql.Tx и логирует запросы внутри транзакции.
type debugTx struct {
	inner *sql.Tx
}

// QueryContext логирует запрос транзакции и делегирует *sql.Tx.
func (d *debugTx) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	logSQL(query, args)
	return d.inner.QueryContext(ctx, query, args...)
}

// QueryRowContext логирует запрос транзакции и делегирует *sql.Tx.
func (d *debugTx) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	logSQL(query, args)
	return d.inner.QueryRowContext(ctx, query, args...)
}

// ExecContext логирует запрос транзакции и делегирует *sql.Tx.
func (d *debugTx) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	logSQL(query, args)
	return d.inner.ExecContext(ctx, query, args...)
}

// Commit логирует фиксацию и делегирует *sql.Tx.
func (d *debugTx) Commit() error {
	slog.Default().Debug("sql query", "query", "COMMIT")
	return d.inner.Commit()
}

// Rollback логирует откат и делегирует *sql.Tx.
func (d *debugTx) Rollback() error {
	slog.Default().Debug("sql query", "query", "ROLLBACK")
	return d.inner.Rollback()
}

// debugDB оборачивает *sql.DB: логирует прямые запросы и запросы
// внутри транзакций через debugTx.
type debugDB struct {
	inner *sql.DB
}

// newDebugDB создаёт debug-обёртку над *sql.DB.
func newDebugDB(db *sql.DB) *debugDB {
	return &debugDB{inner: db}
}

// QueryContext логирует запрос и делегирует *sql.DB.
func (d *debugDB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	logSQL(query, args)
	return d.inner.QueryContext(ctx, query, args...)
}

// QueryRowContext логирует запрос и делегирует *sql.DB.
func (d *debugDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	logSQL(query, args)
	return d.inner.QueryRowContext(ctx, query, args...)
}

// ExecContext логирует запрос и делегирует *sql.DB.
func (d *debugDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	logSQL(query, args)
	return d.inner.ExecContext(ctx, query, args...)
}

// BeginTx открывает транзакцию и оборачивает её debug-логированием.
func (d *debugDB) BeginTx(ctx context.Context, opts *sql.TxOptions) (txExecutor, error) {
	tx, err := d.inner.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	slog.Default().Debug("sql query", "query", "BEGIN")
	return &debugTx{inner: tx}, nil
}

// compile-time проверки совместимости обёрток.
var (
	_ sqlExecutor = (*debugExecutor)(nil)
	_ txExecutor  = (*debugTx)(nil)
	_ dbSource    = (*debugDB)(nil)
)
