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

// decompositionRepository реализует repository.DecompositionRepository поверх database/sql.
type decompositionRepository struct {
	db sqlExecutor
}

// NewDecompositionRepository создаёт репозиторий декомпозиций поверх database/sql.
func NewDecompositionRepository(db *sql.DB) repository.DecompositionRepository {
	return &decompositionRepository{db: newDebugExecutor(db)}
}

// Create создаёт декомпозицию и возвращает её с идентификатором и датами.
func (r *decompositionRepository) Create(ctx context.Context, d entity.Decomposition) (entity.Decomposition, error) {
	stmt := table.Decompositions.
		INSERT(table.Decompositions.ProjectID, table.Decompositions.Title, table.Decompositions.Description).
		MODEL(decompositionToModel(d)).
		RETURNING(table.Decompositions.ID, table.Decompositions.CreatedAt, table.Decompositions.UpdatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
		updatedAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt, &updatedAt); err != nil {
		return entity.Decomposition{}, internalErr(err)
	}
	d.ID = id
	d.CreatedAt = createdAt
	d.UpdatedAt = updatedAt
	return d, nil
}

// GetByID возвращает декомпозицию по идентификатору; ErrNotFound, если её нет.
func (r *decompositionRepository) GetByID(ctx context.Context, id int64) (entity.Decomposition, error) {
	stmt := table.Decompositions.SELECT(table.Decompositions.AllColumns).
		WHERE(table.Decompositions.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Decompositions
	err := row.Scan(&m.ID, &m.ProjectID, &m.Title, &m.Description, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return entity.Decomposition{}, notFoundOrInternal(err)
	}
	return decompositionFromModel(m), nil
}

// ListByProject возвращает декомпозиции проекта в порядке создания.
func (r *decompositionRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Decomposition, error) {
	stmt := table.Decompositions.SELECT(table.Decompositions.AllColumns).
		WHERE(table.Decompositions.ProjectID.EQ(jetpg.Int(projectID))).
		ORDER_BY(table.Decompositions.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	decomps := []entity.Decomposition{}
	for rows.Next() {
		var m model.Decompositions
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Title, &m.Description, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, internalErr(err)
		}
		decomps = append(decomps, decompositionFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return decomps, nil
}

// Update изменяет декомпозицию, обновляя момент изменения.
func (r *decompositionRepository) Update(ctx context.Context, d entity.Decomposition) (entity.Decomposition, error) {
	stmt := table.Decompositions.
		UPDATE(table.Decompositions.ID).
		SET(
			table.Decompositions.Title.SET(jetpg.String(d.Title)),
			table.Decompositions.Description.SET(jetpg.String(d.Description)),
			table.Decompositions.UpdatedAt.SET(jetpg.TimestampzT(time.Now())),
		).
		WHERE(table.Decompositions.ID.EQ(jetpg.Int(d.ID)))
	query, args := stmt.Sql()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return entity.Decomposition{}, internalErr(err)
	}
	return r.GetByID(ctx, d.ID)
}

// Delete удаляет декомпозицию; ErrNotFound, если её нет.
func (r *decompositionRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Decompositions.DELETE().WHERE(table.Decompositions.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}
