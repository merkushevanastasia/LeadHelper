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

// branchRepository реализует repository.BranchRepository поверх database/sql.
// Ветки — сущности репозитория (связь один-ко-многим: ветка принадлежит
// репозиторию через branches.repository_id).
type branchRepository struct {
	db sqlExecutor
}

// NewBranchRepository создаёт репозиторий веток поверх database/sql.
func NewBranchRepository(db *sql.DB) repository.BranchRepository {
	return &branchRepository{db: newDebugExecutor(db)}
}

// Create создаёт ветку репозитория и возвращает её с идентификатором и датой.
func (r *branchRepository) Create(ctx context.Context, b entity.Branch) (entity.Branch, error) {
	stmt := table.Branches.
		INSERT(table.Branches.RepositoryID, table.Branches.Name, table.Branches.Purpose, table.Branches.Link).
		MODEL(branchToModel(b)).
		RETURNING(table.Branches.ID, table.Branches.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		return entity.Branch{}, internalErr(err)
	}
	b.ID = id
	b.CreatedAt = createdAt
	return b, nil
}

// GetByID возвращает ветку по идентификатору; ErrNotFound, если ветки нет.
func (r *branchRepository) GetByID(ctx context.Context, id int64) (entity.Branch, error) {
	stmt := table.Branches.SELECT(table.Branches.AllColumns).
		WHERE(table.Branches.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Branches
	if err := row.Scan(&m.ID, &m.RepositoryID, &m.Name, &m.Purpose, &m.Link, &m.CreatedAt); err != nil {
		return entity.Branch{}, notFoundOrInternal(err)
	}
	return branchFromModel(m), nil
}

// ListByProject возвращает ветки всех репозиториев проекта в порядке создания.
func (r *branchRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Branch, error) {
	repos := table.ProjectRepositories.SELECT(table.ProjectRepositories.RepositoryID).
		WHERE(table.ProjectRepositories.ProjectID.EQ(jetpg.Int(projectID)))
	return r.queryBranches(ctx, table.Branches.SELECT(table.Branches.AllColumns).
		WHERE(table.Branches.RepositoryID.IN(repos)).
		ORDER_BY(table.Branches.ID.ASC()))
}

// ListByRepository возвращает ветки репозитория в порядке создания.
func (r *branchRepository) ListByRepository(ctx context.Context, repositoryID int64) ([]entity.Branch, error) {
	return r.queryBranches(ctx, table.Branches.SELECT(table.Branches.AllColumns).
		WHERE(table.Branches.RepositoryID.EQ(jetpg.Int(repositoryID))).
		ORDER_BY(table.Branches.ID.ASC()))
}

// Update изменяет ветку (включая репозиторий-владелец).
func (r *branchRepository) Update(ctx context.Context, b entity.Branch) (entity.Branch, error) {
	stmt := table.Branches.
		UPDATE(table.Branches.ID).
		SET(
			table.Branches.RepositoryID.SET(jetpg.Int(b.RepositoryID)),
			table.Branches.Name.SET(jetpg.String(b.Name)),
			table.Branches.Purpose.SET(jetpg.String(b.Purpose)),
			table.Branches.Link.SET(jetpg.String(b.Link)),
		).
		WHERE(table.Branches.ID.EQ(jetpg.Int(b.ID)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return entity.Branch{}, internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return entity.Branch{}, entity.ErrNotFound
	}
	return r.GetByID(ctx, b.ID)
}

// Delete удаляет ветку; ErrNotFound, если ветки нет.
func (r *branchRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Branches.DELETE().WHERE(table.Branches.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}

// queryBranches выполняет prepared-запрос и сканирует строки веток.
func (r *branchRepository) queryBranches(ctx context.Context, stmt jetpg.SelectStatement) ([]entity.Branch, error) {
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	branches := []entity.Branch{}
	for rows.Next() {
		var m model.Branches
		if err := rows.Scan(&m.ID, &m.RepositoryID, &m.Name, &m.Purpose, &m.Link, &m.CreatedAt); err != nil {
			return nil, internalErr(err)
		}
		branches = append(branches, branchFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return branches, nil
}
