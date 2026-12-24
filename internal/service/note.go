package service

import (
	"context"
	"fmt"
	"leadhelper/internal/repository"
	"log/slog"
	"strings"
	"time"

	"leadhelper/internal/model/entity"
)

// NoteService управляет заметками проектов и репозиториев. Заметка
// принадлежит либо проекту, либо репозиторию (RepositoryID != 0).
// Заметки репозиториев хранят информацию о запуске, важной информации и т.п.
// Все заметки проекта или репозитория можно экспортировать в Markdown-файл.
type NoteService struct {
	notes    repository.NoteRepository
	projects repository.ProjectRepository
	repos    repository.RepositoryRepository
}

// NewNoteService создаёт сервис заметок.
func NewNoteService(notes repository.NoteRepository, projects repository.ProjectRepository, repos repository.RepositoryRepository) *NoteService {
	return &NoteService{notes: notes, projects: projects, repos: repos}
}

// Create создаёт заметку проекта; ErrForbidden для чужих проектов,
// ErrInvalidInput при пустом заголовке.
func (s *NoteService) Create(ctx context.Context, ownerID, projectID int64, title, content string) (entity.Note, error) {
	slog.Default().Debug("service.Note.create", "ownerID", ownerID, "projectID", projectID)
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return entity.Note{}, err
	}
	if title == "" {
		return entity.Note{}, entity.ErrInvalidInput
	}
	return s.notes.Create(ctx, entity.Note{
		ProjectID: projectID,
		Title:     title,
		Content:   content,
	})
}

// CreateRepoNote создаёт заметку репозитория; ErrForbidden для чужих
// репозиториев, ErrInvalidInput при пустом заголовке.
func (s *NoteService) CreateRepoNote(ctx context.Context, ownerID, repositoryID int64, title, content string) (entity.Note, error) {
	slog.Default().Debug("service.Note.createreponote", "ownerID", ownerID, "repositoryID", repositoryID)
	if title == "" {
		return entity.Note{}, entity.ErrInvalidInput
	}
	if err := s.checkRepoOwnership(ctx, ownerID, repositoryID); err != nil {
		return entity.Note{}, err
	}
	return s.notes.Create(ctx, entity.Note{
		RepositoryID: repositoryID,
		Title:        title,
		Content:      content,
	})
}

// List возвращает заметки проекта; ErrForbidden для чужих проектов.
func (s *NoteService) List(ctx context.Context, ownerID, projectID int64) ([]entity.Note, error) {
	if err := s.checkProject(ctx, ownerID, projectID); err != nil {
		return nil, err
	}
	return s.notes.ListByProject(ctx, projectID)
}

// ListByRepository возвращает заметки репозитория; ErrForbidden для
// чужих репозиториев.
func (s *NoteService) ListByRepository(ctx context.Context, ownerID, repositoryID int64) ([]entity.Note, error) {
	if err := s.checkRepoOwnership(ctx, ownerID, repositoryID); err != nil {
		return nil, err
	}
	return s.notes.ListByRepository(ctx, repositoryID)
}

// Get возвращает заметку; ErrForbidden для чужих проектов и репозиториев.
func (s *NoteService) Get(ctx context.Context, ownerID, noteID int64) (entity.Note, error) {
	note, err := s.notes.GetByID(ctx, noteID)
	if err != nil {
		return entity.Note{}, err
	}
	if note.RepositoryID != 0 {
		if err := s.checkRepoOwnership(ctx, ownerID, note.RepositoryID); err != nil {
			return entity.Note{}, err
		}
		return note, nil
	}
	if err := s.checkProject(ctx, ownerID, note.ProjectID); err != nil {
		return entity.Note{}, err
	}
	return note, nil
}

// Update изменяет заметку; ErrForbidden для чужих владельцев,
// ErrInvalidInput при пустом заголовке.
func (s *NoteService) Update(ctx context.Context, ownerID, noteID int64, title, content string) (entity.Note, error) {
	slog.Default().Debug("service.Note.update", "ownerID", ownerID, "noteID", noteID)
	note, err := s.Get(ctx, ownerID, noteID)
	if err != nil {
		return entity.Note{}, err
	}
	if title == "" {
		return entity.Note{}, entity.ErrInvalidInput
	}
	note.Title = title
	note.Content = content
	return s.notes.Update(ctx, note)
}

// Delete удаляет заметку; ErrForbidden для чужих владельцев.
func (s *NoteService) Delete(ctx context.Context, ownerID, noteID int64) error {
	slog.Default().Debug("service.Note.delete", "ownerID", ownerID, "noteID", noteID)
	if _, err := s.Get(ctx, ownerID, noteID); err != nil {
		return err
	}
	return s.notes.Delete(ctx, noteID)
}

// ExportProjectNotes собирает все заметки проекта в Markdown-файл и
// возвращает имя файла и содержимое; ErrForbidden для чужих проектов.
func (s *NoteService) ExportProjectNotes(ctx context.Context, ownerID, projectID int64) (string, string, error) {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return "", "", err
	}
	if project.OwnerID != ownerID {
		return "", "", entity.ErrForbidden
	}
	notes, err := s.notes.ListByProject(ctx, projectID)
	if err != nil {
		return "", "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Заметки проекта «%s»\n\n", project.Name)
	writeNotes(&b, notes)
	return notesFilename("project", projectID), b.String(), nil
}

// ExportRepoNotes собирает все заметки репозитория в Markdown-файл и
// возвращает имя файла и содержимое; ErrForbidden для чужих репозиториев.
func (s *NoteService) ExportRepoNotes(ctx context.Context, ownerID, repositoryID int64) (string, string, error) {
	repo, err := s.repos.GetByID(ctx, repositoryID)
	if err != nil {
		return "", "", err
	}
	if err := s.checkRepoOwnership(ctx, ownerID, repositoryID); err != nil {
		return "", "", err
	}
	notes, err := s.notes.ListByRepository(ctx, repositoryID)
	if err != nil {
		return "", "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Заметки репозитория «%s»\n\n", repo.Name)
	if repo.Link != "" {
		fmt.Fprintf(&b, "Ссылка: %s\n\n", repo.Link)
	}
	writeNotes(&b, notes)
	return notesFilename("repository", repositoryID), b.String(), nil
}

// writeNotes добавляет заметки в Markdown-буфер.
func writeNotes(b *strings.Builder, notes []entity.Note) {
	if len(notes) == 0 {
		b.WriteString("_Заметок нет._\n")
		return
	}
	for _, n := range notes {
		fmt.Fprintf(b, "## %s\n\n", n.Title)
		fmt.Fprintf(b, "%s\n\n", n.Content)
		fmt.Fprintf(b, "_Создано: %s; обновлено: %s_\n\n",
			n.CreatedAt.Format("02.01.2006 15:04"), n.UpdatedAt.Format("02.01.2006 15:04"))
	}
}

// notesFilename формирует имя файла экспорта заметок.
func notesFilename(kind string, id int64) string {
	return fmt.Sprintf("notes-%s-%d.md", kind, id)
}

// checkRepoOwnership проверяет, что пользователь владеет репозиторием
// репозитория принадлежит пользователю.
func (s *NoteService) checkRepoOwnership(ctx context.Context, ownerID, repositoryID int64) error {
	repo, err := s.repos.GetByID(ctx, repositoryID)
	if err != nil {
		return err
	}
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
func (s *NoteService) checkProject(ctx context.Context, ownerID, projectID int64) error {
	project, err := s.projects.GetByID(ctx, projectID)
	if err != nil {
		return err
	}
	if project.OwnerID != ownerID {
		return entity.ErrForbidden
	}
	return nil
}

// ensure time import used (CreatedAt/UpdatedAt formatting above).
var _ = time.Now
