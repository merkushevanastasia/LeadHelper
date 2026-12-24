package postgres

import (
	"context"
	"database/sql"
	"leadhelper/internal/repository"
	"time"

	jetpg "github.com/go-jet/jet/v2/postgres"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository/model"
	"leadhelper/internal/repository/table"
)

// userRepository реализует repository.UserRepository поверх database/sql.
type userRepository struct {
	db sqlExecutor
}

// NewUserRepository создаёт репозиторий пользователей поверх database/sql.
func NewUserRepository(db *sql.DB) repository.UserRepository {
	return &userRepository{db: newDebugExecutor(db)}
}

// Create создаёт пользователя; при занятом логине возвращает ErrLoginTaken.
func (r *userRepository) Create(ctx context.Context, u entity.User) (entity.User, error) {
	stmt := table.Users.
		INSERT(table.Users.Login, table.Users.PasswordHash, table.Users.Name).
		MODEL(userToModel(u)).
		RETURNING(table.Users.ID, table.Users.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		return entity.User{}, uniqueViolationErr(err)
	}
	u.ID = id
	u.CreatedAt = createdAt
	return u, nil
}

// GetByLogin находит пользователя по логину; ErrNotFound, если пользователя нет.
func (r *userRepository) GetByLogin(ctx context.Context, login string) (entity.User, error) {
	stmt := table.Users.SELECT(table.Users.AllColumns).
		WHERE(table.Users.Login.EQ(jetpg.String(login)))
	query, args := stmt.Sql()
	return r.scanUser(r.db.QueryRowContext(ctx, query, args...))
}

// GetByID находит пользователя по идентификатору; ErrNotFound, если пользователя нет.
func (r *userRepository) GetByID(ctx context.Context, id int64) (entity.User, error) {
	stmt := table.Users.SELECT(table.Users.AllColumns).
		WHERE(table.Users.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	return r.scanUser(r.db.QueryRowContext(ctx, query, args...))
}

// scanUser сканирует строку пользователя из QueryRow.
func (r *userRepository) scanUser(row *sql.Row) (entity.User, error) {
	var m model.Users
	err := row.Scan(&m.ID, &m.Login, &m.PasswordHash, &m.Name, &m.CreatedAt)
	if err != nil {
		return entity.User{}, notFoundOrInternal(err)
	}
	return userFromModel(m), nil
}
