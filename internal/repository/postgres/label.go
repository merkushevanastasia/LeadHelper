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

// labelRepository реализует repository.LabelRepository поверх database/sql.
// Имена меток уникальны в пределах проекта (ограничение
// labels_project_name_unique); нарушение уникальности мапится в
// entity.ErrNameTaken.
type labelRepository struct {
	db sqlExecutor
}

// NewLabelRepository создаёт репозиторий меток поверх database/sql.
func NewLabelRepository(db *sql.DB) repository.LabelRepository {
	return &labelRepository{db: newDebugExecutor(db)}
}

// Create создаёт метку; ErrNameTaken, если имя уже занято в проекте.
func (r *labelRepository) Create(ctx context.Context, l entity.Label) (entity.Label, error) {
	stmt := table.Labels.
		INSERT(table.Labels.ProjectID, table.Labels.Name, table.Labels.Description).
		MODEL(labelToModel(l)).
		RETURNING(table.Labels.ID, table.Labels.CreatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
	)
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt); err != nil {
		if isUniqueViolation(err) {
			return entity.Label{}, entity.ErrNameTaken
		}
		return entity.Label{}, internalErr(err)
	}
	l.ID = id
	l.CreatedAt = createdAt
	return l, nil
}

// GetByID возвращает метку; ErrNotFound, если метки нет.
func (r *labelRepository) GetByID(ctx context.Context, id int64) (entity.Label, error) {
	stmt := table.Labels.SELECT(table.Labels.AllColumns).
		WHERE(table.Labels.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.Labels
	if err := row.Scan(&m.ID, &m.ProjectID, &m.Name, &m.Description, &m.CreatedAt); err != nil {
		return entity.Label{}, notFoundOrInternal(err)
	}
	return labelFromModel(m), nil
}

// ListByProject возвращает метки проекта в порядке создания.
func (r *labelRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.Label, error) {
	stmt := table.Labels.SELECT(table.Labels.AllColumns).
		WHERE(table.Labels.ProjectID.EQ(jetpg.Int(projectID))).
		ORDER_BY(table.Labels.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	labels := []entity.Label{}
	for rows.Next() {
		var m model.Labels
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Name, &m.Description, &m.CreatedAt); err != nil {
			return nil, internalErr(err)
		}
		labels = append(labels, labelFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return labels, nil
}

// Update изменяет метку; ErrNotFound, если метки нет; ErrNameTaken, если
// новое имя уже занято в проекте.
func (r *labelRepository) Update(ctx context.Context, l entity.Label) (entity.Label, error) {
	stmt := table.Labels.
		UPDATE(table.Labels.ID).
		SET(
			table.Labels.Name.SET(jetpg.String(l.Name)),
			table.Labels.Description.SET(jetpg.String(l.Description)),
		).
		WHERE(table.Labels.ID.EQ(jetpg.Int(l.ID)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return entity.Label{}, entity.ErrNameTaken
		}
		return entity.Label{}, internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return entity.Label{}, entity.ErrNotFound
	}
	return r.GetByID(ctx, l.ID)
}

// Delete удаляет метку; ErrNotFound, если метки нет. Связи задач с меткой
// удаляются каскадом.
func (r *labelRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Labels.DELETE().WHERE(table.Labels.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}

// labelToModel преобразует доменную метку в модель таблицы labels.
func labelToModel(l entity.Label) model.Labels {
	return model.Labels{
		ID:          l.ID,
		ProjectID:   l.ProjectID,
		Name:        l.Name,
		Description: l.Description,
		CreatedAt:   l.CreatedAt,
	}
}

// labelFromModel преобразует модель таблицы labels в доменную метку.
func labelFromModel(m model.Labels) entity.Label {
	return entity.Label{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
	}
}
