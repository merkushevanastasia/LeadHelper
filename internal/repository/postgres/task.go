package postgres

import (
	"context"
	"database/sql"
	"leadhelper/internal/repository"
	"strings"
	"time"

	jetpg "github.com/go-jet/jet/v2/postgres"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository/model"
	"leadhelper/internal/repository/table"
)

// taskRepository реализует repository.TaskRepository поверх database/sql.
// Ссылки и связи задач хранятся в таблицах task_refs и task_links и
// перезаписываются в транзакции при каждом сохранении.
type taskRepository struct {
	db dbSource
}

// NewTaskRepository создаёт репозиторий задач поверх database/sql.
func NewTaskRepository(db *sql.DB) repository.TaskRepository {
	return &taskRepository{db: newDebugDB(db)}
}

// Create создаёт задачу вместе с её ссылками и связями в одной транзакции.
func (r *taskRepository) Create(ctx context.Context, t entity.Task) (entity.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Task{}, internalErr(err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt := table.Tasks.
		INSERT(table.Tasks.DecompositionID, table.Tasks.ProjectID, table.Tasks.BranchID,
			table.Tasks.Title, table.Tasks.TaskType,
			table.Tasks.Description, table.Tasks.Scope, table.Tasks.Dod,
			table.Tasks.WorkArea, table.Tasks.EstimateWork, table.Tasks.EstimateReview,
			table.Tasks.StartDate, table.Tasks.EndDate, table.Tasks.Checklist,
			table.Tasks.ExternalJiraKey, table.Tasks.Info, table.Tasks.ExtraInfo,
			table.Tasks.ExternalLinkType).
		MODEL(taskToModel(t)).
		RETURNING(table.Tasks.ID, table.Tasks.CreatedAt, table.Tasks.UpdatedAt)
	query, args := stmt.Sql()
	var (
		id        int64
		createdAt time.Time
		updatedAt time.Time
	)
	if err := tx.QueryRowContext(ctx, query, args...).Scan(&id, &createdAt, &updatedAt); err != nil {
		return entity.Task{}, internalErr(err)
	}
	t.ID = id
	t.CreatedAt = createdAt
	t.UpdatedAt = updatedAt
	if err := r.saveTaskRefs(ctx, tx, t.ID, t.Refs); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskLinks(ctx, tx, t.ID, t.Links); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskRepos(ctx, tx, t.ID, t.RepositoryIDs); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskLabels(ctx, tx, t.ID, t.LabelIDs); err != nil {
		return entity.Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return entity.Task{}, internalErr(err)
	}
	return t, nil
}

// GetByID возвращает задачу по идентификатору вместе с её ссылками и
// связями; ErrNotFound, если задачи нет.
func (r *taskRepository) GetByID(ctx context.Context, id int64) (entity.Task, error) {
	stmt := table.Tasks.SELECT(table.Tasks.AllColumns).
		WHERE(table.Tasks.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return entity.Task{}, internalErr(err)
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return entity.Task{}, internalErr(err)
		}
		return entity.Task{}, entity.ErrNotFound
	}
	t, err := scanTask(rows)
	if err != nil {
		return entity.Task{}, err
	}
	refs, err := r.loadTaskRefs(ctx, id)
	if err != nil {
		return entity.Task{}, err
	}
	links, err := r.loadTaskLinks(ctx, id)
	if err != nil {
		return entity.Task{}, err
	}
	repoIDs, err := r.loadTaskRepos(ctx, id)
	if err != nil {
		return entity.Task{}, err
	}
	labelIDs, err := r.loadTaskLabels(ctx, id)
	if err != nil {
		return entity.Task{}, err
	}
	t.Refs = refs
	t.Links = links
	t.RepositoryIDs = repoIDs
	t.LabelIDs = labelIDs
	return t, nil
}

// ListByDecomposition возвращает задачи декомпозиции вместе с их ссылками
// и связями в порядке создания.
func (r *taskRepository) ListByDecomposition(ctx context.Context, decompositionID int64) ([]entity.Task, error) {
	stmt := table.Tasks.SELECT(table.Tasks.AllColumns).
		WHERE(table.Tasks.DecompositionID.EQ(jetpg.Int(decompositionID))).
		ORDER_BY(table.Tasks.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	tasks := []entity.Task{}
	ids := []int64{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
		ids = append(ids, t.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	refsByTask, err := r.loadTaskRefsByTasks(ctx, ids)
	if err != nil {
		return nil, err
	}
	linksByTask, err := r.loadTaskLinksByTasks(ctx, ids)
	if err != nil {
		return nil, err
	}
	reposByTask, err := r.loadTaskReposByTasks(ctx, ids)
	if err != nil {
		return nil, err
	}
	labelsByTask, err := r.loadTaskLabelsByTasks(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		tasks[i].Refs = refsByTask[tasks[i].ID]
		tasks[i].Links = linksByTask[tasks[i].ID]
		tasks[i].RepositoryIDs = reposByTask[tasks[i].ID]
		tasks[i].LabelIDs = labelsByTask[tasks[i].ID]
	}
	return tasks, nil
}

// Update изменяет задачу и полностью перезаписывает её ссылки и связи
// в одной транзакции.
func (r *taskRepository) Update(ctx context.Context, t entity.Task) (entity.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Task{}, internalErr(err)
	}
	defer func() { _ = tx.Rollback() }()

	setArgs := []interface{}{
		table.Tasks.Title.SET(jetpg.String(t.Title)),
		table.Tasks.TaskType.SET(jetpg.String(string(t.TaskType))),
		table.Tasks.Description.SET(jetpg.String(t.Description)),
		table.Tasks.Scope.SET(jetpg.String(t.Scope)),
		table.Tasks.Dod.SET(jetpg.String(t.DOD)),
		table.Tasks.WorkArea.SET(jetpg.String(t.WorkArea)),
		table.Tasks.EstimateWork.SET(jetpg.Int(int64(t.EstimateWork))),
		table.Tasks.EstimateReview.SET(jetpg.Int(int64(t.EstimateReview))),
		table.Tasks.UpdatedAt.SET(jetpg.TimestampzT(time.Now())),
	}
	if t.ProjectID != nil {
		setArgs = append(setArgs, table.Tasks.ProjectID.SET(jetpg.Int(*t.ProjectID)))
	} else {
		setArgs = append(setArgs, table.Tasks.ProjectID.SET(jetpg.IntExp(jetpg.NULL)))
	}
	if t.BranchID != nil {
		setArgs = append(setArgs, table.Tasks.BranchID.SET(jetpg.Int(*t.BranchID)))
	} else {
		setArgs = append(setArgs, table.Tasks.BranchID.SET(jetpg.IntExp(jetpg.NULL)))
	}
	if t.StartDate != nil {
		setArgs = append(setArgs, table.Tasks.StartDate.SET(jetpg.DateT(*t.StartDate)))
	} else {
		setArgs = append(setArgs, table.Tasks.StartDate.SET(jetpg.DateExp(jetpg.NULL)))
	}
	if t.EndDate != nil {
		setArgs = append(setArgs, table.Tasks.EndDate.SET(jetpg.DateT(*t.EndDate)))
	} else {
		setArgs = append(setArgs, table.Tasks.EndDate.SET(jetpg.DateExp(jetpg.NULL)))
	}
	setArgs = append(setArgs, table.Tasks.Checklist.SET(jetpg.String(strings.Join(t.Checklist, "\n"))))
	setArgs = append(setArgs, table.Tasks.ExternalJiraKey.SET(jetpg.String(t.ExternalJiraKey)))
	setArgs = append(setArgs, table.Tasks.Info.SET(jetpg.String(strings.Join(t.Info, "\n"))))
	setArgs = append(setArgs, table.Tasks.ExtraInfo.SET(jetpg.String(strings.Join(t.ExtraInfo, "\n"))))
	setArgs = append(setArgs, table.Tasks.ExternalLinkType.SET(jetpg.String(t.ExternalLinkType)))
	stmt := table.Tasks.UPDATE(table.Tasks.ID).
		SET(setArgs[0], setArgs[1:]...).
		WHERE(table.Tasks.ID.EQ(jetpg.Int(t.ID)))
	query, args := stmt.Sql()
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return entity.Task{}, internalErr(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return entity.Task{}, entity.ErrNotFound
	}

	delRefs := table.TaskRefs.DELETE().WHERE(table.TaskRefs.TaskID.EQ(jetpg.Int(t.ID)))
	q, a := delRefs.Sql()
	if _, err := tx.ExecContext(ctx, q, a...); err != nil {
		return entity.Task{}, internalErr(err)
	}
	delLinks := table.TaskLinks.DELETE().WHERE(table.TaskLinks.TaskID.EQ(jetpg.Int(t.ID)))
	q, a = delLinks.Sql()
	if _, err := tx.ExecContext(ctx, q, a...); err != nil {
		return entity.Task{}, internalErr(err)
	}
	delRepos := table.TaskRepos.DELETE().WHERE(table.TaskRepos.TaskID.EQ(jetpg.Int(t.ID)))
	q, a = delRepos.Sql()
	if _, err := tx.ExecContext(ctx, q, a...); err != nil {
		return entity.Task{}, internalErr(err)
	}
	delLabels := table.TaskLabels.DELETE().WHERE(table.TaskLabels.TaskID.EQ(jetpg.Int(t.ID)))
	q, a = delLabels.Sql()
	if _, err := tx.ExecContext(ctx, q, a...); err != nil {
		return entity.Task{}, internalErr(err)
	}
	if err := r.saveTaskRefs(ctx, tx, t.ID, t.Refs); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskLinks(ctx, tx, t.ID, t.Links); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskRepos(ctx, tx, t.ID, t.RepositoryIDs); err != nil {
		return entity.Task{}, err
	}
	if err := r.saveTaskLabels(ctx, tx, t.ID, t.LabelIDs); err != nil {
		return entity.Task{}, err
	}
	if err := tx.Commit(); err != nil {
		return entity.Task{}, internalErr(err)
	}
	return r.GetByID(ctx, t.ID)
}

// Delete удаляет задачу (ссылки и связи удаляются каскадом); ErrNotFound,
// если задачи нет.
func (r *taskRepository) Delete(ctx context.Context, id int64) error {
	stmt := table.Tasks.DELETE().WHERE(table.Tasks.ID.EQ(jetpg.Int(id)))
	query, args := stmt.Sql()
	res, err := r.db.ExecContext(ctx, query, args...)
	return requireAffected(res, err)
}

// saveTaskRefs вставляет ссылки задачи в транзакции.
func (r *taskRepository) saveTaskRefs(ctx context.Context, tx txExecutor, taskID int64, refs []entity.TaskRef) error {
	for _, ref := range refs {
		ref.TaskID = taskID
		stmt := table.TaskRefs.
			INSERT(table.TaskRefs.TaskID, table.TaskRefs.Label, table.TaskRefs.Name, table.TaskRefs.URL).
			MODEL(taskRefToModel(ref))
		query, args := stmt.Sql()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return internalErr(err)
		}
	}
	return nil
}

// saveTaskLinks вставляет связи задачи в транзакции.
func (r *taskRepository) saveTaskLinks(ctx context.Context, tx txExecutor, taskID int64, links []entity.TaskLink) error {
	for _, link := range links {
		link.TaskID = taskID
		stmt := table.TaskLinks.
			INSERT(table.TaskLinks.TaskID, table.TaskLinks.LinkedTaskID, table.TaskLinks.LinkType).
			MODEL(taskLinkToModel(link))
		query, args := stmt.Sql()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return internalErr(err)
		}
	}
	return nil
}

// loadTaskRefs загружает ссылки одной задачи.
func (r *taskRepository) loadTaskRefs(ctx context.Context, taskID int64) ([]entity.TaskRef, error) {
	stmt := table.TaskRefs.SELECT(table.TaskRefs.AllColumns).
		WHERE(table.TaskRefs.TaskID.EQ(jetpg.Int(taskID))).
		ORDER_BY(table.TaskRefs.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	refs := []entity.TaskRef{}
	for rows.Next() {
		var m model.TaskRefs
		if err := rows.Scan(&m.ID, &m.TaskID, &m.Label, &m.Name, &m.URL); err != nil {
			return nil, internalErr(err)
		}
		refs = append(refs, taskRefFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return refs, nil
}

// loadTaskLinks загружает связи одной задачи.
func (r *taskRepository) loadTaskLinks(ctx context.Context, taskID int64) ([]entity.TaskLink, error) {
	stmt := table.TaskLinks.SELECT(table.TaskLinks.AllColumns).
		WHERE(table.TaskLinks.TaskID.EQ(jetpg.Int(taskID))).
		ORDER_BY(table.TaskLinks.TaskID.ASC(), table.TaskLinks.LinkedTaskID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	links := []entity.TaskLink{}
	for rows.Next() {
		var m model.TaskLinks
		if err := rows.Scan(&m.TaskID, &m.LinkedTaskID, &m.LinkType); err != nil {
			return nil, internalErr(err)
		}
		links = append(links, taskLinkFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return links, nil
}

// loadTaskRefsByTasks загружает ссылки набора задач одним запросом.
func (r *taskRepository) loadTaskRefsByTasks(ctx context.Context, ids []int64) (map[int64][]entity.TaskRef, error) {
	result := map[int64][]entity.TaskRef{}
	if len(ids) == 0 {
		return result, nil
	}
	exprs := make([]jetpg.Expression, 0, len(ids))
	for _, id := range ids {
		exprs = append(exprs, jetpg.Int(id))
	}
	stmt := table.TaskRefs.SELECT(table.TaskRefs.AllColumns).
		WHERE(table.TaskRefs.TaskID.IN(exprs...)).
		ORDER_BY(table.TaskRefs.ID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var m model.TaskRefs
		if err := rows.Scan(&m.ID, &m.TaskID, &m.Label, &m.Name, &m.URL); err != nil {
			return nil, internalErr(err)
		}
		result[m.TaskID] = append(result[m.TaskID], taskRefFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}

// loadTaskLinksByTasks загружает связи набора задач одним запросом.
func (r *taskRepository) loadTaskLinksByTasks(ctx context.Context, ids []int64) (map[int64][]entity.TaskLink, error) {
	result := map[int64][]entity.TaskLink{}
	if len(ids) == 0 {
		return result, nil
	}
	exprs := make([]jetpg.Expression, 0, len(ids))
	for _, id := range ids {
		exprs = append(exprs, jetpg.Int(id))
	}
	stmt := table.TaskLinks.SELECT(table.TaskLinks.AllColumns).
		WHERE(table.TaskLinks.TaskID.IN(exprs...)).
		ORDER_BY(table.TaskLinks.TaskID.ASC(), table.TaskLinks.LinkedTaskID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var m model.TaskLinks
		if err := rows.Scan(&m.TaskID, &m.LinkedTaskID, &m.LinkType); err != nil {
			return nil, internalErr(err)
		}
		result[m.TaskID] = append(result[m.TaskID], taskLinkFromModel(m))
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}

// saveTaskRepos вставляет связи задачи с репозиториями в транзакции.
func (r *taskRepository) saveTaskRepos(ctx context.Context, tx txExecutor, taskID int64, repoIDs []int64) error {
	for _, rid := range repoIDs {
		stmt := table.TaskRepos.
			INSERT(table.TaskRepos.TaskID, table.TaskRepos.RepositoryID).
			MODEL(model.TaskRepos{TaskID: taskID, RepositoryID: rid})
		query, args := stmt.Sql()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return internalErr(err)
		}
	}
	return nil
}

// saveTaskLabels вставляет метки задачи в транзакции.
func (r *taskRepository) saveTaskLabels(ctx context.Context, tx txExecutor, taskID int64, labelIDs []int64) error {
	for _, lid := range labelIDs {
		stmt := table.TaskLabels.
			INSERT(table.TaskLabels.TaskID, table.TaskLabels.LabelID).
			MODEL(model.TaskLabels{TaskID: taskID, LabelID: lid})
		query, args := stmt.Sql()
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return internalErr(err)
		}
	}
	return nil
}

// loadTaskRepos возвращает идентификаторы репозиториев, связанные с задачей.
func (r *taskRepository) loadTaskRepos(ctx context.Context, taskID int64) ([]int64, error) {
	stmt := table.TaskRepos.SELECT(table.TaskRepos.RepositoryID).
		WHERE(table.TaskRepos.TaskID.EQ(jetpg.Int(taskID))).
		ORDER_BY(table.TaskRepos.RepositoryID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, internalErr(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return ids, nil
}

// loadTaskLabels возвращает идентификаторы меток, связанные с задачей.
func (r *taskRepository) loadTaskLabels(ctx context.Context, taskID int64) ([]int64, error) {
	stmt := table.TaskLabels.SELECT(table.TaskLabels.LabelID).
		WHERE(table.TaskLabels.TaskID.EQ(jetpg.Int(taskID))).
		ORDER_BY(table.TaskLabels.LabelID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, internalErr(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return ids, nil
}

// loadTaskReposByTasks загружает связи набора задач с репозиториями одним запросом.
func (r *taskRepository) loadTaskReposByTasks(ctx context.Context, ids []int64) (map[int64][]int64, error) {
	result := map[int64][]int64{}
	if len(ids) == 0 {
		return result, nil
	}
	exprs := make([]jetpg.Expression, 0, len(ids))
	for _, id := range ids {
		exprs = append(exprs, jetpg.Int(id))
	}
	stmt := table.TaskRepos.SELECT(table.TaskRepos.TaskID, table.TaskRepos.RepositoryID).
		WHERE(table.TaskRepos.TaskID.IN(exprs...)).
		ORDER_BY(table.TaskRepos.TaskID.ASC(), table.TaskRepos.RepositoryID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var taskID, repoID int64
		if err := rows.Scan(&taskID, &repoID); err != nil {
			return nil, internalErr(err)
		}
		result[taskID] = append(result[taskID], repoID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}

// loadTaskLabelsByTasks загружает метки набора задач одним запросом.
func (r *taskRepository) loadTaskLabelsByTasks(ctx context.Context, ids []int64) (map[int64][]int64, error) {
	result := map[int64][]int64{}
	if len(ids) == 0 {
		return result, nil
	}
	exprs := make([]jetpg.Expression, 0, len(ids))
	for _, id := range ids {
		exprs = append(exprs, jetpg.Int(id))
	}
	stmt := table.TaskLabels.SELECT(table.TaskLabels.TaskID, table.TaskLabels.LabelID).
		WHERE(table.TaskLabels.TaskID.IN(exprs...)).
		ORDER_BY(table.TaskLabels.TaskID.ASC(), table.TaskLabels.LabelID.ASC())
	query, args := stmt.Sql()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, internalErr(err)
	}
	defer rows.Close()
	for rows.Next() {
		var taskID, labelID int64
		if err := rows.Scan(&taskID, &labelID); err != nil {
			return nil, internalErr(err)
		}
		result[taskID] = append(result[taskID], labelID)
	}
	if err := rows.Err(); err != nil {
		return nil, internalErr(err)
	}
	return result, nil
}

// scanTask сканирует строку задачи из QueryRows.
func scanTask(rows *sql.Rows) (entity.Task, error) {
	var m model.Tasks
	if err := rows.Scan(&m.ID, &m.DecompositionID, &m.ProjectID, &m.BranchID,
		&m.Title, &m.TaskType, &m.Description, &m.Scope, &m.Dod, &m.WorkArea,
		&m.EstimateWork, &m.EstimateReview, &m.StartDate, &m.EndDate, &m.Checklist, &m.ExternalJiraKey,
		&m.Info, &m.ExtraInfo, &m.ExternalLinkType, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return entity.Task{}, internalErr(err)
	}
	return taskFromModel(m), nil
}
