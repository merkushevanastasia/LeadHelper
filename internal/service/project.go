package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"

	"leadhelper/internal/model/entity"
)

// ProjectService управляет проектами пользователя.
type ProjectService struct {
	projects repository.ProjectRepository
}

// NewProjectService создаёт сервис проектов.
func NewProjectService(projects repository.ProjectRepository) *ProjectService {
	return &ProjectService{projects: projects}
}

// Create создаёт проект владельца ownerID.
func (s *ProjectService) Create(ctx context.Context, ownerID int64, name, description, jiraProjectKey string) (entity.Project, error) {
	slog.Default().Debug("service.Project.create", "ownerID", ownerID)
	if name == "" {
		return entity.Project{}, entity.ErrInvalidInput
	}
	return s.projects.Create(ctx, entity.Project{
		OwnerID:        ownerID,
		Name:           name,
		Description:    description,
		JiraProjectKey: jiraProjectKey,
	})
}

// List возвращает все проекты пользователя ownerID.
func (s *ProjectService) List(ctx context.Context, ownerID int64) ([]entity.Project, error) {
	return s.projects.ListByOwner(ctx, ownerID)
}

// Get возвращает проект; ErrForbidden, если проект принадлежит другому
// пользователю, ErrNotFound — если проекта нет.
func (s *ProjectService) Get(ctx context.Context, ownerID, projectID int64) (entity.Project, error) {
	return s.requireOwnership(ctx, ownerID, projectID)
}

// Update изменяет название и описание проекта; ErrForbidden для чужих проектов.
func (s *ProjectService) Update(ctx context.Context, ownerID, projectID int64, name, description, jiraProjectKey string) (entity.Project, error) {
	slog.Default().Debug("service.Project.update", "ownerID", ownerID, "projectID", projectID)
	if _, err := s.requireOwnership(ctx, ownerID, projectID); err != nil {
		return entity.Project{}, err
	}
	if name == "" {
		return entity.Project{}, entity.ErrInvalidInput
	}
	return s.projects.Update(ctx, entity.Project{
		ID:             projectID,
		OwnerID:        ownerID,
		Name:           name,
		Description:    description,
		JiraProjectKey: jiraProjectKey,
	})
}

// Delete удаляет проект; ErrForbidden для чужих проектов.
func (s *ProjectService) Delete(ctx context.Context, ownerID, projectID int64) error {
	slog.Default().Debug("service.Project.delete", "ownerID", ownerID, "projectID", projectID)
	if _, err := s.requireOwnership(ctx, ownerID, projectID); err != nil {
		return err
	}
	return s.projects.Delete(ctx, projectID)
}

// requireOwnership загружает проект и проверяет, что он принадлежит ownerID.
func (s *ProjectService) requireOwnership(ctx context.Context, ownerID, projectID int64) (entity.Project, error) {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return entity.Project{}, err
	}
	if project.OwnerID != ownerID {
		return entity.Project{}, entity.ErrForbidden
	}
	return project, nil
}
