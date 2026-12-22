package service

import (
	"context"
	"leadhelper/internal/repository"
	"log/slog"

	"leadhelper/internal/model/entity"
)

// ChecklistService управляет проверяемыми пунктами проектов («Информация/
// требования», «Действия в рамках текущей задачи» и «DOD»). Пункты хранятся в БД (таблица
// checklist_items) и доступны во всех задачах проекта; их можно
// модифицировать и добавлять новые.
type ChecklistService struct {
	checklists repository.ChecklistRepository
	projects   repository.ProjectRepository
}

// NewChecklistService создаёт сервис чек-листов.
func NewChecklistService(checklists repository.ChecklistRepository, projects repository.ProjectRepository) *ChecklistService {
	return &ChecklistService{checklists: checklists, projects: projects}
}

// List возвращает пункты чек-листа проекта (обе секции); ErrForbidden для
// чужих проектов.
func (s *ChecklistService) List(ctx context.Context, ownerID, projectID int64) ([]entity.ChecklistItem, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.checklists.ListByProject(ctx, projectID)
}

// Create добавляет пункт чек-листа (секция ChecklistInfo, ChecklistScope
// или ChecklistDOD) в конец секции; ErrForbidden для чужих проектов,
// ErrInvalidInput при пустом тексте или неизвестной секции.
func (s *ChecklistService) Create(ctx context.Context, ownerID, projectID int64, section, text string) (entity.ChecklistItem, error) {
	slog.Default().Debug("service.Checklist.create", "ownerID", ownerID, "projectID", projectID)
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.ChecklistItem{}, err
	}
	if text == "" {
		return entity.ChecklistItem{}, entity.ErrInvalidInput
	}
	if section != entity.ChecklistInfo && section != entity.ChecklistScope && section != entity.ChecklistDOD {
		return entity.ChecklistItem{}, entity.ErrInvalidInput
	}
	existing, err := s.checklists.ListByProject(ctx, projectID)
	if err != nil {
		return entity.ChecklistItem{}, err
	}
	position := 0
	for _, item := range existing {
		if item.Section == section && item.Position >= position {
			position = item.Position + 1
		}
	}
	return s.checklists.Create(ctx, entity.ChecklistItem{
		ProjectID: projectID,
		Section:   section,
		Text:      text,
		Position:  position,
	})
}

// Update изменяет текст и порядок пункта чек-листа; ErrForbidden для
// чужих проектов, ErrInvalidInput при пустом тексте.
func (s *ChecklistService) Update(ctx context.Context, ownerID, itemID int64, text string, position int) (entity.ChecklistItem, error) {
	slog.Default().Debug("service.Checklist.update", "ownerID", ownerID, "itemID", itemID)
	item, err := s.checklists.GetByID(ctx, itemID)
	if err != nil {
		return entity.ChecklistItem{}, err
	}
	if err := s.checkProject(ctx, ownerID, item.ProjectID); err != nil {
		return entity.ChecklistItem{}, err
	}
	if text == "" {
		return entity.ChecklistItem{}, entity.ErrInvalidInput
	}
	item.Text = text
	item.Position = position
	return s.checklists.Update(ctx, item)
}

// Delete удаляет пункт чек-листа; ErrForbidden для чужих проектов.
func (s *ChecklistService) Delete(ctx context.Context, ownerID, itemID int64) error {
	slog.Default().Debug("service.Checklist.delete", "ownerID", ownerID, "itemID", itemID)
	item, err := s.checklists.GetByID(ctx, itemID)
	if err != nil {
		return err
	}
	if err := s.checkProject(ctx, ownerID, item.ProjectID); err != nil {
		return err
	}
	return s.checklists.Delete(ctx, itemID)
}

// checkProject проверяет, что проект принадлежит пользователю.
func (s *ChecklistService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}
