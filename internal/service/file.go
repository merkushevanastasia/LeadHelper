package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"

	"leadhelper/internal/model/entity"
)

// FileService управляет файлами проектов и декомпозиций.
type FileService struct {
	files    repository.FileRepository
	projects repository.ProjectRepository
	decomps  repository.DecompositionRepository
}

// NewFileService создаёт сервис файлов.
func NewFileService(files repository.FileRepository, projects repository.ProjectRepository, decomps repository.DecompositionRepository) *FileService {
	return &FileService{files: files, projects: projects, decomps: decomps}
}

// Create сохраняет файл; ErrForbidden для чужих объектов. При decompositionID
// != nil файл привязывается к декомпозиции.
func (s *FileService) Create(ctx context.Context, ownerID, projectID int64, decompositionID *int64, name string, content []byte) (entity.File, error) {
	slog.Default().Debug("service.File.create", "ownerID", ownerID, "projectID", projectID, "decompositionID", decompositionID)
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.File{}, err
	}
	if decompositionID != nil {
		if err := s.checkDecomposition(ctx, projectID, *decompositionID); err != nil {
			return entity.File{}, err
		}
	}
	if name == "" {
		return entity.File{}, entity.ErrInvalidInput
	}
	return s.files.Create(ctx, entity.File{
		ProjectID:       projectID,
		DecompositionID: decompositionID,
		Name:            name,
		Content:         content,
	})
}

// List возвращает файлы проекта; при decompositionID != nil — только файлы
// декомпозиции; ErrForbidden для чужих объектов.
func (s *FileService) List(ctx context.Context, ownerID, projectID int64, decompositionID *int64) ([]entity.File, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	if decompositionID != nil {
		if err := s.checkDecomposition(ctx, projectID, *decompositionID); err != nil {
			return nil, err
		}
	}
	return s.files.ListByProject(ctx, projectID, decompositionID)
}

// Get возвращает файл; ErrForbidden для чужих объектов.
func (s *FileService) Get(ctx context.Context, ownerID, projectID, fileID int64) (entity.File, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.File{}, err
	}
	file, err := s.files.GetByID(ctx, fileID)
	if err != nil {
		return entity.File{}, err
	}
	if file.ProjectID != projectID {
		return entity.File{}, entity.ErrForbidden
	}
	return file, nil
}

// Delete удаляет файл; ErrForbidden для чужих объектов.
func (s *FileService) Delete(ctx context.Context, ownerID, projectID, fileID int64) error {
	slog.Default().Debug("service.File.delete", "ownerID", ownerID, "projectID", projectID, "fileID", fileID)
	if _, err := s.Get(ctx, ownerID, projectID, fileID); err != nil {
		return err
	}
	return s.files.Delete(ctx, fileID)
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *FileService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}

// checkDecomposition проверяет, что декомпозиция принадлежит проекту.
func (s *FileService) checkDecomposition(ctx context.Context, projectID, decompositionID int64) error {
	dec, err := s.decomps.GetByID(ctx, decompositionID)
	if err != nil {
		return err
	}
	if dec.ProjectID != projectID {
		return entity.ErrForbidden
	}
	return nil
}
