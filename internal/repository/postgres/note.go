package postgres

import (
	"context"
	"database/sql"
	"leadhelper/internal/repository"

	"leadhelper/internal/model/entity"
)

// noteColumns — порядок колонок заметок при сканировании.
const noteColumns = `id, project_id, repository_id, title, content, created_at, updated_at`

// noteRepository реализует repository.NoteRepository поверх database/sql.
// Заметки бывают двух видов: проектные (project_id задан) и репозиторные
// (repository_id задан); ровно одно из полей обязательно (notes_owner_check).
// NULL-колонки сканируются через sql.NullInt64, поэтому запросы пишутся
// сырым SQL с явными VALUES.
type noteRepository struct {
	db sqlExecutor
}

// NewNoteRepository создаёт репозиторий заметок поверх database/sql.
func NewNoteRepository(db *sql.DB) repository.NoteRepository {
	return &noteRepository{db: newDebugExecutor(db)}
}

// Create создаёт заметку и возвращает её с идентификатором и датами.
func (r *noteRepository) Create(ctx context.Context, n entity.Note) (entity.Note, error) {
	const q = `INSERT INTO notes (project_id, repository_id, title, content)
VALUES ($1, $2, $3, $4)
RETURNING ` + noteColumns
	var projectArg, repoArg any
	if n.ProjectID != 0 {
		projectArg = n.ProjectID
	}
	if n.RepositoryID != 0 {
		repoArg = n.RepositoryID
	}
	row := r.db.QueryRowContext(ctx, q, projectArg, repoArg, n.Title, n.Content)
	note, err := scanNote(row)
	if err != nil {
		return entity.Note{}, internalErr(err)
	}
	return note, nil
}

// GetByID возвращает заметку по идентификатору; ErrNotFound, если заметки нет.
func (r *noteRepository) GetByID(ctx context.Context, id int64) (entity.Note, error) {
	const q = `SELECT ` + noteColumns + ` FROM notes WHERE id = $1`
	row := r.db.QueryRowContext(ctx, q, id)
	note, err := scanNote(row)
	if err != nil {
		return entity.Note{}, notFoundOrInternal(err)
	}
	return note, nil
}

// ListByProject возвращает проектные заметки в порядке создания.
func (r *noteRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Note, error) {
	const q = `SELECT ` + noteColumns + ` FROM notes
WHERE project_id = $1 AND repository_id IS NULL
ORDER BY id`
	return r.queryNotes(ctx, q, projectID)
}

// ListByRepository возвращает репозиторные заметки в порядке создания.
func (r *noteRepository) ListByRepository(ctx context.Context, repositoryID int64) ([]entity.Note, error) {
	const q = `SELECT ` + noteColumns + ` FROM notes
WHERE repository_id = $1 AND project_id IS NULL
ORDER BY id`
	return r.queryNotes(ctx, q, repositoryID)
}

// Update изменяет заметку, обновляя момент изменения.
func (r *noteRepository) Update(ctx context.Context, n entity.Note) (entity.Note, error) {
	const q = `UPDATE notes SET title = $2, content = $3, updated_at = now()
WHERE id = $1
RETURNING ` + noteColumns
	row := r.db.QueryRowContext(ctx, q, n.ID, n.Title, n.Content)
	note, err := scanNote(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return entity.Note{}, entity.ErrNotFound
		}
		return entity.Note{}, internalErr(err)
	}
	return note, nil
}

// Delete удаляет заметку; ErrNotFound, если заметки нет.
func (r *noteRepository) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM notes WHERE id = $1`
	res, err := r.db.ExecContext(ctx, q, id)
	return requireAffected(res, err)
}

// queryNotes выполняет запрос и сканирует строки заметок.
func (r *noteRepository) queryNotes(ctx context.Context, q string, arg int64) ([]entity.Note, error) {
	rows, err := r.db.QueryContext(ctx, q, arg)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	notes := []entity.Note{}
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, internalErr(err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return notes, nil
}

// noteScanner — общий интерфейс сканера (QueryRow и Rows).
type noteScanner interface {
	Scan(dest ...any) error
}

// scanNote сканирует строку заметки, маппя NULL-идентификаторы в домен.
func scanNote(s noteScanner) (entity.Note, error) {
	var (
		n          entity.Note
		projectID  sql.NullInt64
		repository sql.NullInt64
	)
	err := s.Scan(&n.ID, &projectID, &repository, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return entity.Note{}, err
	}
	if projectID.Valid {
		n.ProjectID = projectID.Int64
	}
	if repository.Valid {
		n.RepositoryID = repository.Int64
	}
	return n, nil
}
