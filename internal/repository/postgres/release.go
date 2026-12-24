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

// releaseRepository реализует repository.ReleaseRepository поверх database/sql.
type releaseRepository struct {
	db sqlExecutor
}

// NewReleaseRepository создаёт репозиторий релизов поверх database/sql.
func NewReleaseRepository(db *sql.DB) repository.ReleaseRepository {
	return &releaseRepository{db: newDebugExecutor(db)}
}

// Create создаёт релиз и возвращает его с идентификатором и датой создания.
func (r *releaseRepository) Create(ctx context.Context, rel entity.Release) (entity.Release, error) {
	stmt := table.Releases.
		INSERT(table.Releases.ProjectID, table.Releases.Version, table.Releases.Description, table.Releases.ReleasedAt).
		MODEL(releaseToModel(rel)).
		RETURNING(table.Releases.ID, table.Releases.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		return entity.Release{}, internalErr(err)
	}
	rel.ID = id
	rel.CreatedAt = createdAt
	return rel, nil
}

// GetByID возвращает релиз по идентификатору; ErrNotFound, если релиза нет.
func (r *releaseRepository) GetByID(ctx context.Context, id int64) (entity.Release, error) {
	stmt := table.Releases.SELECT(table.Releases.AllColumns).
		WHERE(table.Releases.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Releases
	err := row.Scan(&m.ID, &m.ProjectID, &m.Version, &m.Description, &m.ReleasedAt, &m.CreatedAt)
	if err != nil {
		return entity.Release{}, notFoundOrInternal(err)
	}
	return releaseFromModel(m), nil
}

// ListByProject возвращает релизы проекта в порядке создания.
func (r *releaseRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Release, error) {
	stmt := table.Releases.SELECT(table.Releases.AllColumns).
		WHERE(table.Releases.ProjectID.EQ(jetpg.Int(projectID))).
		ORDER_BY(table.Releases.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	releases := []entity.Release{}
	for rows.Next() {
		var m model.Releases
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Version, &m.Description, &m.ReleasedAt, &m.CreatedAt); err != nil {
			return nil, internalErr(err)
		}
		releases = append(releases, releaseFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return releases, nil
}

// Update изменяет релиз, включая опциональную дату релиза.
func (r *releaseRepository) Update(ctx context.Context, rel entity.Release) (entity.Release, error) {
	var released jetpg.TimestampzExpression
	if rel.ReleasedAt != nil {
		released = jetpg.TimestampzT(*rel.ReleasedAt)
	} else {
		released = jetpg.TimestampzExp(jetpg.NULL)
	}
	stmt := table.Releases.
		UPDATE(table.Releases.ID).
		SET(
			table.Releases.Version.SET(jetpg.String(rel.Version)),
			table.Releases.Description.SET(jetpg.String(rel.Description)),
			table.Releases.ReleasedAt.SET(released),
		).
		WHERE(table.Releases.ID.EQ(jetpg.Int(rel.ID)))
	query, args := stmt.Sql()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return entity.Release{}, internalErr(err)
	}
	return r.GetByID(ctx, rel.ID)
}

// Delete удаляет релиз; ErrNotFound, если релиза нет.
func (r *releaseRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Releases.DELETE().WHERE(table.Releases.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}
