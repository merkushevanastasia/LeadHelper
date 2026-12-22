package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"
	"strings"

	"leadhelper/internal/model/entity"
)

// LabelService управляет метками проекта. Метки — сущности проекта с
// уникальным именем в пределах проекта; используются для маркировки задач
// (выбор нескольких меток на задачу).
type LabelService struct {
	labels   repository.LabelRepository
	projects repository.ProjectRepository
}

// NewLabelService создаёт сервис меток.
func NewLabelService(labels repository.LabelRepository, projects repository.ProjectRepository) *LabelService {
	return &LabelService{labels: labels, projects: projects}
}

// Create создаёт метку проекта; ErrForbidden для чужого проекта,
// ErrInvalidInput при пустом имени, ErrNameTaken при повторе имени
// в пределах проекта.
func (s *LabelService) Create(ctx context.Context, ownerID, projectID int64, name, description string) (entity.Label, error) {
	slog.Default().Debug("service.Label.create", "ownerID", ownerID, "projectID", projectID)
	if err := s.checkProjectOwner(ctx, ownerID, projectID); err != nil {
		return entity.Label{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Label{}, entity.ErrInvalidInput
	}
	return s.labels.Create(ctx, entity.Label{
		ProjectID:   projectID,
		Name:        name,
		Description: description,
	})
}

// List возвращает метки проекта; ErrForbidden для чужого проекта.
func (s *LabelService) List(ctx context.Context, ownerID, projectID int64) ([]entity.Label, error) {
	if err := s.checkProjectOwner(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.labels.ListByProject(ctx, projectID)
}

// Get возвращает метку проекта; ErrForbidden для чужого проекта.
func (s *LabelService) Get(ctx context.Context, ownerID, projectID, labelID int64) (entity.Label, error) {
	if err := s.checkProjectOwner(ctx, ownerID, projectID); err != nil {
		return entity.Label{}, err
	}
	label, err := s.labels.GetByID(ctx, labelID)
	if err != nil {
		return entity.Label{}, err
	}
	if label.ProjectID != projectID {
		return entity.Label{}, entity.ErrForbidden
	}
	return label, nil
}

// Update изменяет метку проекта; ErrForbidden для чужого проекта,
// ErrInvalidInput при пустом имени, ErrNameTaken при повторе имени.
func (s *LabelService) Update(ctx context.Context, ownerID, projectID, labelID int64, name, description string) (entity.Label, error) {
	slog.Default().Debug("service.Label.update", "ownerID", ownerID, "projectID", projectID, "labelID", labelID)
	label, err := s.Get(ctx, ownerID, projectID, labelID)
	if err != nil {
		return entity.Label{}, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return entity.Label{}, entity.ErrInvalidInput
	}
	label.Name = name
	label.Description = description
	return s.labels.Update(ctx, label)
}

// Delete удаляет метку проекта; ErrForbidden для чужого проекта.
func (s *LabelService) Delete(ctx context.Context, ownerID, projectID, labelID int64) error {
	slog.Default().Debug("service.Label.delete", "ownerID", ownerID, "projectID", projectID, "labelID", labelID)
	if _, err := s.Get(ctx, ownerID, projectID, labelID); err != nil {
		return err
	}
	return s.labels.Delete(ctx, labelID)
}

// checkProjectOwner проверяет, что проект принадлежит пользователю.
func (s *LabelService) checkProjectOwner(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
