package postgres

import (
	"context"
	"database/sql"
	"leadhelper/internal/repository"

	jetpg "github.com/go-jet/jet/v2/postgres"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository/model"
	"leadhelper/internal/repository/table"
)

// checklistRepository реализует repository.ChecklistRepository поверх database/sql.
// Пункты чек-листов проектов («Действия в рамках текущей задачи» и «DOD»)
// хранятся в БД и доступны во всех задачах проекта.
type checklistRepository struct {
	db sqlExecutor
}

// NewChecklistRepository создаёт репозиторий пунктов чек-листов.
func NewChecklistRepository(db *sql.DB) repository.ChecklistRepository {
	return &checklistRepository{db: newDebugExecutor(db)}
}

// Create создаёт пункт чек-листа и возвращает его с идентификатором.
func (r *checklistRepository) Create(ctx context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error) {
	stmt := table.ChecklistItems.
		INSERT(table.ChecklistItems.ProjectID, table.ChecklistItems.Section,
			table.ChecklistItems.Text, table.ChecklistItems.Position).
		MODEL(checklistToModel(item)).
		RETURNING(table.ChecklistItems.ID)
	query, args := stmt.Sql()
	var id int64
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
		return entity.ChecklistItem{}, internalErr(err)
	}
	item.ID = id
	return item, nil
}

// GetByID возвращает пункт чек-листа; ErrNotFound, если пункта нет.
func (r *checklistRepository) GetByID(ctx context.Context, id int64) (entity.ChecklistItem, error) {
	stmt := table.ChecklistItems.SELECT(table.ChecklistItems.AllColumns).
		WHERE(table.ChecklistItems.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	row := r.db.QueryRowContext(ctx, query, args...)
	var m model.ChecklistItems
	if err := row.Scan(&m.ID, &m.ProjectID, &m.Section, &m.Text, &m.Position); err != nil {
		return entity.ChecklistItem{}, notFoundOrInternal(err)
	}
	return checklistFromModel(m), nil
}

// ListByProject возвращает пункты чек-листа проекта, сгруппированные
// по секциям и упорядоченные по позиции.
func (r *checklistRepository) ListByProject(ctx context.Context, projectID int64) ([]entity.ChecklistItem, error) {
	stmt := table.ChecklistItems.SELECT(table.ChecklistItems.AllColumns).
		WHERE(table.ChecklistItems.ProjectID.EQ(jetpg.Int(projectID))).
		ORDER_BY(table.ChecklistItems.Section.ASC(), table.ChecklistItems.Position.ASC(), table.ChecklistItems.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	items := []entity.ChecklistItem{}
	for rows.Next() {
		var m model.ChecklistItems
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Section, &m.Text, &m.Position); err != nil {
			return nil, internalErr(err)
		}
		items = append(items, checklistFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return items, nil
}

// Update изменяет текст и порядок пункта чек-листа.
func (r *checklistRepository) Update(ctx context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error) {
	stmt := table.ChecklistItems.
		UPDATE(table.ChecklistItems.ID).
		SET(
			table.ChecklistItems.Section.SET(jetpg.String(item.Section)),
			table.ChecklistItems.Text.SET(jetpg.String(item.Text)),
			table.ChecklistItems.Position.SET(jetpg.Int(int64(item.Position))),
		).
		WHERE(table.ChecklistItems.ID.EQ(jetpg.Int(item.ID)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return entity.ChecklistItem{}, internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return entity.ChecklistItem{}, entity.ErrNotFound
	}
	return r.GetByID(ctx, item.ID)
}

// Delete удаляет пункт чек-листа; ErrNotFound, если пункта нет.
func (r *checklistRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.ChecklistItems.DELETE().WHERE(table.ChecklistItems.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}
