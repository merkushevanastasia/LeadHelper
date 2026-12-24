package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"

	"leadhelper/internal/model/entity"
)

// BranchService управляет ветками репозиториев. Ветки — сущности
// репозитория (один-ко-многим): каждая ветка принадлежит ровно одному
// репозиторию через branches.repository_id.
type BranchService struct {
	branches repository.BranchRepository
	repos    repository.RepositoryRepository
	projects repository.ProjectRepository
}

// NewBranchService создаёт сервис веток.
func NewBranchService(branches repository.BranchRepository, repos repository.RepositoryRepository, projects repository.ProjectRepository) *BranchService {
	return &BranchService{branches: branches, repos: repos, projects: projects}
}

// Create создаёт ветку репозитория; ErrForbidden для чужих репозиториев,
// ErrInvalidInput при пустом имени.
func (s *BranchService) Create(ctx context.Context, ownerID, repositoryID int64, name, purpose, link string) (entity.Branch, error) {
	slog.Default().Debug("service.Branch.create", "ownerID", ownerID, "repositoryID", repositoryID)
	if name == "" {
		return entity.Branch{}, entity.ErrInvalidInput
	}
	if _, err := s.GetRepository(ctx, ownerID, repositoryID); err != nil {
		return entity.Branch{}, err
	}
	return s.branches.Create(ctx, entity.Branch{
		RepositoryID: repositoryID,
		Name:         name,
		Purpose:      purpose,
		Link:         link,
	})
}

// ListByProject возвращает ветки всех репозиториев проекта; ErrForbidden
// для чужих проектов.
func (s *BranchService) ListByProject(ctx context.Context, ownerID, projectID int64) ([]entity.Branch, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.branches.ListByProject(ctx, projectID)
}

// ListByRepository возвращает ветки репозитория; ErrForbidden для чужих
// репозиториев.
func (s *BranchService) ListByRepository(ctx context.Context, ownerID, repositoryID int64) ([]entity.Branch, error) {
	if _, err := s.GetRepository(ctx, ownerID, repositoryID); err != nil {
		return nil, err
	}
	return s.branches.ListByRepository(ctx, repositoryID)
}

// Get возвращает ветку; ErrForbidden, если репозиторий-владелец чужой.
func (s *BranchService) Get(ctx context.Context, ownerID, branchID int64) (entity.Branch, error) {
	branch, err := s.branches.GetByID(ctx, branchID)
	if err != nil {
		return entity.Branch{}, err
	}
	if _, err := s.GetRepository(ctx, ownerID, branch.RepositoryID); err != nil {
		return entity.Branch{}, err
	}
	return branch, nil
}

// Update изменяет ветку (название, назначение, ссылку и при желании
// репозиторий-владелец); ErrForbidden для чужих объектов, ErrInvalidInput
// при пустом имени.
func (s *BranchService) Update(ctx context.Context, ownerID, branchID int64, name, purpose, link string, repositoryID *int64) (entity.Branch, error) {
	slog.Default().Debug("service.Branch.update", "ownerID", ownerID, "repositoryID", repositoryID, "branchID", branchID)
	branch, err := s.Get(ctx, ownerID, branchID)
	if err != nil {
		return entity.Branch{}, err
	}
	if name == "" {
		return entity.Branch{}, entity.ErrInvalidInput
	}
	if repositoryID != nil {
		if _, err := s.GetRepository(ctx, ownerID, *repositoryID); err != nil {
			return entity.Branch{}, err
		}
		branch.RepositoryID = *repositoryID
	}
	branch.Name = name
	branch.Purpose = purpose
	branch.Link = link
	return s.branches.Update(ctx, branch)
}

// Delete удаляет ветку; ErrForbidden для чужих объектов.
func (s *BranchService) Delete(ctx context.Context, ownerID, branchID int64) error {
	slog.Default().Debug("service.Branch.delete", "ownerID", ownerID, "branchID", branchID)
	if _, err := s.Get(ctx, ownerID, branchID); err != nil {
		return err
	}
	return s.branches.Delete(ctx, branchID)
}

// GetRepository возвращает репозиторий и проверяет, что пользователь владеет
// им (владелец репозитория либо владелец хотя бы одного связанного проекта).
func (s *BranchService) GetRepository(ctx context.Context, ownerID, repositoryID int64) (entity.Repository, error) {
	repo, err := s.repos.GetByID(ctx, repositoryID)
	if err != nil {
		return entity.Repository{}, err
	}
	if repo.OwnerID == ownerID {
		return repo, nil
	}
	for _, pid := range repo.ProjectIDs {
		project, err := s.projects.GetByID(ctx, pid)
		if err != nil {
			continue
		}
		if project.OwnerID == ownerID {
			return repo, nil
		}
	}
	return entity.Repository{}, entity.ErrForbidden
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *BranchService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
