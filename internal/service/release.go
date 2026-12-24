package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"
	"time"

	"leadhelper/internal/model/entity"
)

// ReleaseService управляет релизами проектов.
type ReleaseService struct {
	releases repository.ReleaseRepository
	projects repository.ProjectRepository
}

// NewReleaseService создаёт сервис релизов.
func NewReleaseService(releases repository.ReleaseRepository, projects repository.ProjectRepository) *ReleaseService {
	return &ReleaseService{releases: releases, projects: projects}
}

// Create создаёт релиз в проекте; ErrForbidden для чужих проектов.
func (s *ReleaseService) Create(ctx context.Context, ownerID, projectID int64, version, description string, releasedAt *time.Time) (entity.Release, error) {
	slog.Default().Debug("service.Release.create", "ownerID", ownerID, "projectID", projectID)
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.Release{}, err
	}
	if version == "" {
		return entity.Release{}, entity.ErrInvalidInput
	}
	return s.releases.Create(ctx, entity.Release{
		ProjectID:   projectID,
		Version:     version,
		Description: description,
		ReleasedAt:  releasedAt,
	})
}

// List возвращает релизы проекта; ErrForbidden для чужих проектов.
func (s *ReleaseService) List(ctx context.Context, ownerID, projectID int64) ([]entity.Release, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.releases.ListByProject(ctx, projectID)
}

// Get возвращает релиз; ErrForbidden для чужих проектов.
func (s *ReleaseService) Get(ctx context.Context, ownerID, projectID, releaseID int64) (entity.Release, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.Release{}, err
	}
	rel, err := s.releases.GetByID(ctx, releaseID)
	if err != nil {
		return entity.Release{}, err
	}
	if rel.ProjectID != projectID {
		return entity.Release{}, entity.ErrForbidden
	}
	return rel, nil
}

// Update изменяет релиз; ErrForbidden для чужих проектов.
func (s *ReleaseService) Update(ctx context.Context, ownerID, projectID, releaseID int64, version, description string, releasedAt *time.Time) (entity.Release, error) {
	slog.Default().Debug("service.Release.update", "ownerID", ownerID, "projectID", projectID, "releaseID", releaseID)
	rel, err := s.Get(ctx, ownerID, projectID, releaseID)
	if err != nil {
		return entity.Release{}, err
	}
	if version == "" {
		return entity.Release{}, entity.ErrInvalidInput
	}
	rel.Version = version
	rel.Description = description
	rel.ReleasedAt = releasedAt
	return s.releases.Update(ctx, rel)
}

// Delete удаляет релиз; ErrForbidden для чужих проектов.
func (s *ReleaseService) Delete(ctx context.Context, ownerID, projectID, releaseID int64) error {
	slog.Default().Debug("service.Release.delete", "ownerID", ownerID, "projectID", projectID, "releaseID", releaseID)
	if _, err := s.Get(ctx, ownerID, projectID, releaseID); err != nil {
		return err
	}
	return s.releases.Delete(ctx, releaseID)
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *ReleaseService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
