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

// projectRepository реализует repository.ProjectRepository поверх database/sql.
type projectRepository struct {
	db sqlExecutor
}

// NewProjectRepository создаёт репозиторий проектов поверх database/sql.
func NewProjectRepository(db *sql.DB) repository.ProjectRepository {
	return &projectRepository{db: newDebugExecutor(db)}
}

// Create создаёт проект и возвращает его с идентификатором и датами.
func (r *projectRepository) Create(ctx context.Context, p entity.Project) (entity.Project, error) {
	stmt := table.Projects.
		INSERT(table.Projects.OwnerID, table.Projects.Name, table.Projects.Description, table.Projects.JiraProjectKey).
		MODEL(projectToModel(p)).
		RETURNING(table.Projects.ID, table.Projects.CreatedAt, table.Projects.UpdatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
		updatedAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt, &updatedAt); err != nil {
		return entity.Project{}, internalErr(err)
	}
	p.ID = id
	p.CreatedAt = createdAt
	p.UpdatedAt = updatedAt
	return p, nil
}

// GetByID возвращает проект по идентификатору; ErrNotFound, если проекта нет.
func (r *projectRepository) GetByID(ctx context.Context, id int64) (entity.Project, error) {
	stmt := table.Projects.SELECT(table.Projects.AllColumns).
		WHERE(table.Projects.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Projects
	err := row.Scan(&m.ID, &m.OwnerID, &m.Name, &m.Description, &m.JiraProjectKey, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return entity.Project{}, notFoundOrInternal(err)
	}
	return projectFromModel(m), nil
}

// ListByOwner возвращает все проекты владельца в порядке создания.
func (r *projectRepository) ListByOwner(ctx context.Context, ownerID int64) ([]entity.Project, error) {
	stmt := table.Projects.SELECT(table.Projects.AllColumns).
		WHERE(table.Projects.OwnerID.EQ(jetpg.Int(ownerID))).
		ORDER_BY(table.Projects.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	projects := []entity.Project{}
	for rows.Next() {
		var m model.Projects
		if err := rows.Scan(&m.ID, &m.OwnerID, &m.Name, &m.Description, &m.JiraProjectKey, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, internalErr(err)
		}
		projects = append(projects, projectFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return projects, nil
}

// Update изменяет название и описание проекта, обновляя момент изменения.
func (r *projectRepository) Update(ctx context.Context, p entity.Project) (entity.Project, error) {
	stmt := table.Projects.
		UPDATE(table.Projects.ID).
		SET(
			table.Projects.Name.SET(jetpg.String(p.Name)),
			table.Projects.Description.SET(jetpg.String(p.Description)),
			table.Projects.JiraProjectKey.SET(jetpg.String(p.JiraProjectKey)),
			table.Projects.UpdatedAt.SET(jetpg.TimestampzT(time.Now())),
		).
		WHERE(table.Projects.ID.EQ(jetpg.Int(p.ID)))
	query, args := stmt.Sql()
	if _, err := r.db.ExecContext(ctx, query, args...); err != nil {
		return entity.Project{}, internalErr(err)
	}
	return r.GetByID(ctx, p.ID)
}

// Delete удаляет проект; ErrNotFound, если проекта нет.
func (r *projectRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Projects.DELETE().WHERE(table.Projects.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}
