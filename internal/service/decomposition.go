package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"leadhelper/internal/repository"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"leadhelper/internal/model/entity"
)

// DecompositionService управляет декомпозициями проектов. Кроме CRUD
// операций, декомпозицию можно экспортировать в CSV для ручного импорта
// в Jira (кнопка «Скачать CSV») или автоматически отправить в Jira через
// REST API (кнопка автоэкспорта).
type DecompositionService struct {
	decomps  repository.DecompositionRepository
	projects repository.ProjectRepository
	tasks    repository.TaskRepository
	repos    repository.RepositoryRepository
	labels   repository.LabelRepository
	branches repository.BranchRepository
}

// NewDecompositionService создаёт сервис декомпозиций.
func NewDecompositionService(decomps repository.DecompositionRepository, projects repository.ProjectRepository, tasks repository.TaskRepository, repos repository.RepositoryRepository, labels repository.LabelRepository, branches repository.BranchRepository) *DecompositionService {
	return &DecompositionService{decomps: decomps, projects: projects, tasks: tasks, repos: repos, labels: labels, branches: branches}
}

// Create создаёт декомпозицию в проекте; ErrForbidden для чужих проектов.
func (s *DecompositionService) Create(ctx context.Context, ownerID, projectID int64, title, description string) (entity.Decomposition, error) {
	slog.Default().Debug("service.Decomposition.create", "ownerID", ownerID, "projectID", projectID)
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.Decomposition{}, err
	}
	if title == "" {
		return entity.Decomposition{}, entity.ErrInvalidInput
	}
	return s.decomps.Create(ctx, entity.Decomposition{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
	})
}

// List возвращает декомпозиции проекта; ErrForbidden для чужих проектов.
func (s *DecompositionService) List(ctx context.Context, ownerID, projectID int64) ([]entity.Decomposition, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.decomps.ListByProject(ctx, projectID)
}

// Get возвращает декомпозицию; ErrForbidden для чужих проектов.
func (s *DecompositionService) Get(ctx context.Context, ownerID, projectID, decompositionID int64) (entity.Decomposition, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.Decomposition{}, err
	}
	dec, err := s.decomps.GetByID(ctx, decompositionID)
	if err != nil {
		return entity.Decomposition{}, err
	}
	if dec.ProjectID != projectID {
		return entity.Decomposition{}, entity.ErrForbidden
	}
	return dec, nil
}

// Update изменяет декомпозицию; ErrForbidden для чужих проектов.
func (s *DecompositionService) Update(ctx context.Context, ownerID, projectID, decompositionID int64, title, description string) (entity.Decomposition, error) {
	slog.Default().Debug("service.Decomposition.update", "ownerID", ownerID, "projectID", projectID, "decompositionID", decompositionID)
	dec, err := s.Get(ctx, ownerID, projectID, decompositionID)
	if err != nil {
		return entity.Decomposition{}, err
	}
	if title == "" {
		return entity.Decomposition{}, entity.ErrInvalidInput
	}
	dec.Title = title
	dec.Description = description
	return s.decomps.Update(ctx, dec)
}

// Delete удаляет декомпозицию; ErrForbidden для чужих проектов.
func (s *DecompositionService) Delete(ctx context.Context, ownerID, projectID, decompositionID int64) error {
	slog.Default().Debug("service.Decomposition.delete", "ownerID", ownerID, "projectID", projectID, "decompositionID", decompositionID)
	if _, err := s.Get(ctx, ownerID, projectID, decompositionID); err != nil {
		return err
	}
	return s.decomps.Delete(ctx, decompositionID)
}

// ExportCSV собирает всю декомпозицию проекта в CSV-файл для ручного
// импорта в Jira: одна строка — одна задача, колонки Summary, Issue Type,
// Description, Labels, Repositories, Branch, Work Area, Estimate Work (дн),
// Estimate Review (дн), Initial Estimate (дн), Start Date, End Date,
// Depends On, Contained In. Возвращает имя
// файла и содержимое; ErrForbidden для чужих проектов.
func (s *DecompositionService) ExportCSV(ctx context.Context, ownerID, projectID, decompositionID int64) (string, string, error) {
	if _, err := s.Get(ctx, ownerID, projectID, decompositionID); err != nil {
		return "", "", err
	}
	tasks, err := s.tasks.ListByDecomposition(ctx, decompositionID)
	if err != nil {
		return "", "", err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"Summary", "Issue Type", "External Jira Key", "Description", "Labels", "Repositories",
		"Branch", "Work Area", "Estimate Work (дн)", "Estimate Review (дн)", "Initial Estimate (дн)",
		"Start Date", "End Date", "Depends On", "Contained In",
	}
	if err := w.Write(header); err != nil {
		return "", "", entity.ErrInternal
	}
	for _, t := range tasks {
		row := []string{
			t.Title,
			string(t.TaskType),
			t.ExternalJiraKey,
			t.Description,
			strings.Join(s.labelNames(ctx, t.LabelIDs), ", "),
			strings.Join(s.repoNames(ctx, t.RepositoryIDs), ", "),
			s.branchName(ctx, t.BranchID),
			t.WorkArea,
			itoa(t.EstimateWork),
			itoa(t.EstimateReview),
			itoa(t.EstimateTotal()),
			dateString(t.StartDate),
			dateString(t.EndDate),
			s.linkIDs(ctx, t, "depends"),
			s.linkIDs(ctx, t, "contained"),
		}
		if err := w.Write(row); err != nil {
			return "", "", entity.ErrInternal
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", "", entity.ErrInternal
	}
	filename := fmt.Sprintf("decomposition-%d-tasks.csv", decompositionID)
	return filename, buf.String(), nil
}

// linkIDs возвращает ID связанных задач заданного типа связи.
func (s *DecompositionService) linkIDs(ctx context.Context, t entity.Task, linkType string) string {
	ids := []string{}
	for _, l := range t.Links {
		if l.LinkType == linkType && l.LinkedTaskID != 0 {
			ids = append(ids, fmt.Sprintf("%d", l.LinkedTaskID))
		}
	}
	return strings.Join(ids, ", ")
}

// repoNames возвращает названия репозиториев (пропуская несуществующие).
func (s *DecompositionService) repoNames(ctx context.Context, ids []int64) []string {
	names := []string{}
	for _, id := range ids {
		if r, err := s.repos.GetByID(ctx, id); err == nil {
			names = append(names, r.Name)
		}
	}
	return names
}

// labelNames возвращает названия меток (пропуская несуществующие).
func (s *DecompositionService) labelNames(ctx context.Context, ids []int64) []string {
	names := []string{}
	for _, id := range ids {
		if l, err := s.labels.GetByID(ctx, id); err == nil {
			names = append(names, l.Name)
		}
	}
	return names
}

// branchName возвращает имя ветки (пусто, если ветка не выбрана).
func (s *DecompositionService) branchName(ctx context.Context, branchID *int64) string {
	if branchID == nil {
		return ""
	}
	if b, err := s.branches.GetByID(ctx, *branchID); err == nil {
		return b.Name
	}
	return ""
}

// dateString форматирует дату для CSV-экспорта в формате dd/MMM/yy —
// формат дат, который ожидает Jira при ручном импорте.
func dateString(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("02/Jan/06")
}

// itoa форматирует число для CSV-экспорта.
func itoa(n int) string {
	return strconv.Itoa(n)
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *DecompositionService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
