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

// fileRepository реализует repository.FileRepository поверх database/sql.
type fileRepository struct {
	db sqlExecutor
}

// NewFileRepository создаёт репозиторий файлов поверх database/sql.
func NewFileRepository(db *sql.DB) repository.FileRepository {
	return &fileRepository{db: newDebugExecutor(db)}
}

// Create создаёт файл и возвращает его с идентификатором и датой создания.
func (r *fileRepository) Create(ctx context.Context, f entity.File) (entity.File, error) {
	stmt := table.Files.
		INSERT(table.Files.ProjectID, table.Files.DecompositionID, table.Files.Name, table.Files.Content).
		MODEL(fileToModel(f)).
		RETURNING(table.Files.ID, table.Files.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		return entity.File{}, internalErr(err)
	}
	f.ID = id
	f.CreatedAt = createdAt
	return f, nil
}

// GetByID возвращает файл по идентификатору; ErrNotFound, если файла нет.
func (r *fileRepository) GetByID(ctx context.Context, id int64) (entity.File, error) {
	stmt := table.Files.SELECT(table.Files.AllColumns).
		WHERE(table.Files.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Files
	err := row.Scan(&m.ID, &m.ProjectID, &m.DecompositionID, &m.Name, &m.Content, &m.CreatedAt)
	if err != nil {
		return entity.File{}, notFoundOrInternal(err)
	}
	return fileFromModel(m), nil
}

// ListByProject возвращает файлы проекта; если decompositionID задан —
// только файлы, привязанные к этой декомпозиции.
func (r *fileRepository) ListByProject(ctx context.Context, projectID int64, decompositionID *int64) ([]entity.File, error) {
	where := table.Files.ProjectID.EQ(jetpg.Int(projectID))
	if decompositionID != nil {
		where = where.AND(table.Files.DecompositionID.EQ(jetpg.Int(*decompositionID)))
	}
	stmt := table.Files.SELECT(table.Files.AllColumns).
		WHERE(where).
		ORDER_BY(table.Files.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	files := []entity.File{}
	for rows.Next() {
		var m model.Files
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.DecompositionID, &m.Name, &m.Content, &m.CreatedAt); err != nil {
			return nil, internalErr(err)
		}
		files = append(files, fileFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return files, nil
}

// Delete удаляет файл; ErrNotFound, если файла нет.
func (r *fileRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Files.DELETE().WHERE(table.Files.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}
