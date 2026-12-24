package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"

	"leadhelper/internal/model/entity"
)

// RepositoryService управляет git-репозиториями. Репозитории — отдельные
// сущности, связанные с проектами многие-ко-многим (junction-таблица
// project_repositories): один репозиторий может использоваться несколькими
// проектами, один проект — несколькими репозиториями.
type RepositoryService struct {
	repos    repository.RepositoryRepository
	projects repository.ProjectRepository
}

// NewRepositoryService создаёт сервис репозиториев.
func NewRepositoryService(repos repository.RepositoryRepository, projects repository.ProjectRepository) *RepositoryService {
	return &RepositoryService{repos: repos, projects: projects}
}

// ListOwned возвращает все репозитории пользователя: собственные и
// привязанные к его проектам (без дубликатов).
func (s *RepositoryService) ListOwned(ctx context.Context, ownerID int64) ([]entity.Repository, error) {
	return s.repos.ListByOwner(ctx, ownerID)
}

// ListByProject возвращает репозитории проекта; ErrForbidden для чужих
// проектов.
func (s *RepositoryService) ListByProject(ctx context.Context, ownerID, projectID int64) ([]entity.Repository, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.repos.ListByProject(ctx, projectID)
}

// Create создаёт репозиторий и привязывает его к указанным проектам
// пользователя; ErrForbidden для чужих проектов, ErrInvalidInput при
// пустом имени.
func (s *RepositoryService) Create(ctx context.Context, ownerID int64, name, description, link string, projectIDs []int64) (entity.Repository, error) {
	slog.Default().Debug("service.Repository.create", "ownerID", ownerID)
	if name == "" {
		return entity.Repository{}, entity.ErrInvalidInput
	}
	if err := s.checkProjects(ctx, ownerID, projectIDs); err != nil {
		return entity.Repository{}, err
	}
	return s.repos.Create(ctx, entity.Repository{
		Name:        name,
		Description: description,
		Link:        link,
		OwnerID:     ownerID,
		ProjectIDs:  projectIDs,
	})
}

// Get возвращает репозиторий; ErrForbidden, если ни один из связанных
// проектов не принадлежит пользователю или репозиторий вообще не привязан.
func (s *RepositoryService) Get(ctx context.Context, ownerID, repoID int64) (entity.Repository, error) {
	repo, err := s.repos.GetByID(ctx, repoID)
	if err != nil {
		return entity.Repository{}, err
	}
	if err := s.checkRepoOwnership(ctx, ownerID, repo); err != nil {
		return entity.Repository{}, err
	}
	return repo, nil
}

// Update изменяет репозиторий и полностью заменяет его привязки к проектам;
// ErrForbidden для чужих объектов, ErrInvalidInput при пустом имени.
func (s *RepositoryService) Update(ctx context.Context, ownerID, repoID int64, name, description, link string, projectIDs []int64) (entity.Repository, error) {
	slog.Default().Debug("service.Repository.update", "ownerID", ownerID, "repoID", repoID)
	repo, err := s.Get(ctx, ownerID, repoID)
	if err != nil {
		return entity.Repository{}, err
	}
	if name == "" {
		return entity.Repository{}, entity.ErrInvalidInput
	}
	if err := s.checkProjects(ctx, ownerID, projectIDs); err != nil {
		return entity.Repository{}, err
	}
	repo.Name = name
	repo.Description = description
	repo.Link = link
	repo.ProjectIDs = projectIDs
	return s.repos.Update(ctx, repo)
}

// Delete удаляет репозиторий; ErrForbidden для чужих объектов.
func (s *RepositoryService) Delete(ctx context.Context, ownerID, repoID int64) error {
	slog.Default().Debug("service.Repository.delete", "ownerID", ownerID, "repoID", repoID)
	if _, err := s.Get(ctx, ownerID, repoID); err != nil {
		return err
	}
	return s.repos.Delete(ctx, repoID)
}

// BindToProject привязывает указанные репозитории к проекту проекта:
// для каждого репозитория проверяется владение пользователем и дедупликация
// (повторная привязка игнорируется). ErrForbidden для чужих проектов и
// репозиториев.
func (s *RepositoryService) BindToProject(ctx context.Context, ownerID, projectID int64, repositoryIDs []int64) error {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return err
	}
	for _, rid := range repositoryIDs {
		repo, err := s.Get(ctx, ownerID, rid)
		if err != nil {
			return err
		}
		linked := false
		for _, pid := range repo.ProjectIDs {
			if pid == projectID {
				linked = true
				break
			}
		}
		if linked {
			continue
		}
		repo.ProjectIDs = append(repo.ProjectIDs, projectID)
		if _, err := s.repos.Update(ctx, repo); err != nil {
			return err
		}
	}
	return nil
}

// checkProjects проверяет, что все указанные проекты принадлежат
// пользователю.
func (s *RepositoryService) checkProjects(ctx context.Context, ownerID int64, projectIDs []int64) error {
	for _, pid := range projectIDs {
		if err := s.checkProject(ctx, ownerID, pid); err != nil {
			return err
		}
	}
	return nil
}

// checkRepoOwnership проверяет, что пользователь владеет репозиторием:
// репозиторий либо явно принадлежит пользователю (owner_id), либо хотя бы
// один из связанных проектов принадлежит пользователю (общий доступ).
// Репозиторий без проектов доступен только своему владельцу.
func (s *RepositoryService) checkRepoOwnership(ctx context.Context, ownerID int64, repo entity.Repository) error {
	if repo.OwnerID == ownerID {
		return nil
	}
	for _, pid := range repo.ProjectIDs {
		project, err := s.projects.GetByID(ctx, pid)
		if err != nil {
			continue
		}
		if project.OwnerID == ownerID {
			return nil
		}
	}
	return entity.ErrForbidden
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *RepositoryService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
