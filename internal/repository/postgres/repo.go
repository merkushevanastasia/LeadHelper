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

// repositoryRepository реализует repository.RepositoryRepository поверх database/sql.
// Репозитории связаны с проектами многие-ко-многим через junction-таблицу
// project_repositories; связи хранятся отдельно от самой сущности.
type repositoryRepository struct {
	db dbSource
}

// NewRepositoryRepository создаёт репозиторий git-репозиториев поверх database/sql.
func NewRepositoryRepository(db *sql.DB) repository.RepositoryRepository {
	return &repositoryRepository{db: newDebugDB(db)}
}

// Create создаёт репозиторий и его связи с проектами в одной транзакции.
func (r *repositoryRepository) Create(ctx context.Context, repo entity.Repository) (entity.Repository, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Repository{}, internalErr(err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt := table.Repositories.
		INSERT(table.Repositories.Name, table.Repositories.Description, table.Repositories.Link, table.Repositories.OwnerID).
		MODEL(repositoryToModel(repo)).
		RETURNING(table.Repositories.ID, table.Repositories.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		return entity.Repository{}, internalErr(err)
	}
	if err := r.saveProjectLinks(ctx, tx, id, repo.ProjectIDs); err != nil {
		return entity.Repository{}, err
	}
	if err := tx.Commit(); err != nil {
		return entity.Repository{}, internalErr(err)
	}
	repo.ID = id
	repo.CreatedAt = createdAt
	return repo, nil
}

// GetByID возвращает репозиторий со связями проектов; ErrNotFound, если нет.
func (r *repositoryRepository) GetByID(ctx context.Context, id int64) (entity.Repository, error) {
	stmt := table.Repositories.SELECT(table.Repositories.AllColumns).
		WHERE(table.Repositories.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Repositories
	if err := row.Scan(&m.ID, &m.Name, &m.Description, &m.Link, &m.CreatedAt, &m.OwnerID); err != nil {
		return entity.Repository{}, notFoundOrInternal(err)
	}
	repo := repositoryFromModel(m)
	projectIDs, err := r.loadProjectLinks(ctx, id)
	if err != nil {
		return entity.Repository{}, err
	}
	repo.ProjectIDs = projectIDs
	return repo, nil
}

// ListByProject возвращает репозитории проекта со связями в порядке создания.
func (r *repositoryRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Repository, error) {
	sub := table.ProjectRepositories.SELECT(table.ProjectRepositories.RepositoryID).
		WHERE(table.ProjectRepositories.ProjectID.EQ(jetpg.Int(projectID)))
	stmt := table.Repositories.SELECT(table.Repositories.AllColumns).
		WHERE(table.Repositories.ID.IN(sub)).
		ORDER_BY(table.Repositories.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	repos := []entity.Repository{}
	ids := []int64{}
	for rows.Next() {
		var m model.Repositories
		if err := rows.Scan(&m.ID, &m.Name, &m.Description, &m.Link, &m.CreatedAt, &m.OwnerID); err != nil {
			return nil, internalErr(err)
		}
		repos = append(repos, repositoryFromModel(m))
		ids = append(ids, m.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	projectsByRepo, err := r.loadProjectLinksByRepos(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range repos {
		repos[i].ProjectIDs = projectsByRepo[repos[i].ID]
	}
	return repos, nil
}

// ListByOwner возвращает все репозитории пользователя: собственные
// (owner_id) и привязанные к его проектам (общий доступ many-to-many),
// без дубликатов, в порядке создания.
func (r *repositoryRepository) ListByOwner(ctx context.Context, ownerID int64) ([]entity.Repository, error) {
	const q = `SELECT DISTINCT r.id, r.name, r.description, r.link, r.created_at, r.owner_id
FROM repositories r
WHERE r.owner_id = $1
   OR EXISTS (
       SELECT 1 FROM project_repositories pr
       JOIN projects p ON p.id = pr.project_id
       WHERE pr.repository_id = r.id AND p.owner_id = $1
   )
ORDER BY r.id`
	rows, err := r.db.QueryContext(ctx, q, ownerID)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	repos := []entity.Repository{}
	ids := []int64{}
	for rows.Next() {
		var m model.Repositories
		if err := rows.Scan(&m.ID, &m.Name, &m.Description, &m.Link, &m.CreatedAt, &m.OwnerID); err != nil {
			return nil, internalErr(err)
		}
		repos = append(repos, repositoryFromModel(m))
		ids = append(ids, m.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	projectsByRepo, err := r.loadProjectLinksByRepos(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range repos {
		repos[i].ProjectIDs = projectsByRepo[repos[i].ID]
	}
	return repos, nil
}

// Update изменяет репозиторий и полностью перезаписывает его связи
// с проектами в одной транзакции.
func (r *repositoryRepository) Update(ctx context.Context, repo entity.Repository) (entity.Repository, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Repository{}, internalErr(err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt := table.Repositories.
		UPDATE(table.Repositories.ID).
		SET(
			table.Repositories.Name.SET(jetpg.String(repo.Name)),
			table.Repositories.Description.SET(jetpg.String(repo.Description)),
			table.Repositories.Link.SET(jetpg.String(repo.Link)),
		).
		WHERE(table.Repositories.ID.EQ(jetpg.Int(repo.ID)))
	query, args := stmt.Sql()
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return entity.Repository{}, internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return entity.Repository{}, entity.ErrNotFound
	}

	del := table.ProjectRepositories.DELETE().WHERE(table.ProjectRepositories.RepositoryID.EQ(jetpg.Int(repo.ID)))
	q, a := del.Sql()
	if _, err := tx.ExecContext(ctx, q, a...); err != nil {
		return entity.Repository{}, internalErr(err)
	}
	if err := r.saveProjectLinks(ctx, tx, repo.ID, repo.ProjectIDs); err != nil {
		return entity.Repository{}, err
	}
	if err := tx.Commit(); err != nil {
		return entity.Repository{}, internalErr(err)
	}
	return r.GetByID(ctx, repo.ID)
}

// Delete удаляет репозиторий; ErrNotFound, если репозитория нет.
func (r *repositoryRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Repositories.DELETE().WHERE(table.Repositories.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}

// saveProjectLinks вставляет связи репозитория с проектами в транзакцию.
func (r *repositoryRepository) saveProjectLinks(ctx context.Context, tx txExecutor, repoID int64, projectIDs []int64) error {
	for _, projectID := range projectIDs {
		stmt := table.ProjectRepositories.
			INSERT(table.ProjectRepositories.ProjectID, table.ProjectRepositories.RepositoryID).
			VALUES(jetpg.Int(projectID), jetpg.Int(repoID))
		query, args := stmt.Sql()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return internalErr(err)
		}
	}
	return nil
}

// loadProjectLinks возвращает идентификаторы проектов репозитория.
func (r *repositoryRepository) loadProjectLinks(ctx context.Context, repoID int64) ([]int64, error) {
	stmt := table.ProjectRepositories.SELECT(table.ProjectRepositories.ProjectID).
		WHERE(table.ProjectRepositories.RepositoryID.EQ(jetpg.Int(repoID))).
		ORDER_BY(table.ProjectRepositories.ProjectID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	result := []int64{}
	for rows.Next() {
		var projectID int64
		if err := rows.Scan(&projectID); err != nil {
			return nil, internalErr(err)
		}
		result = append(result, projectID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}

// loadProjectLinksByRepos пакетно загружает связи «репозиторий → проекты»
// для набора репозиториев.
func (r *repositoryRepository) loadProjectLinksByRepos(ctx context.Context, repoIDs []int64) (map[int64][]int64, error) {
	result := map[int64][]int64{}
	if len(repoIDs) == 0 {
		return result, nil
	}
	exprs := make([]jetpg.Expression, len(repoIDs))
	for i, id := range repoIDs {
		exprs[i] = jetpg.Int(id)
	}
	stmt := table.ProjectRepositories.SELECT(table.ProjectRepositories.RepositoryID, table.ProjectRepositories.ProjectID).
		WHERE(table.ProjectRepositories.RepositoryID.IN(exprs...)).
		ORDER_BY(table.ProjectRepositories.RepositoryID.ASC(), table.ProjectRepositories.ProjectID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var repoID, projectID int64
		if err := rows.Scan(&repoID, &projectID); err != nil {
			return nil, internalErr(err)
		}
		result[repoID] = append(result[repoID], projectID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}
