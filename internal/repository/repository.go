// Package repository содержит порты хранилищ данных и их реализации на go-jet.
package repository

import (
	"context"

	"leadhelper/internal/model/entity"
)

// UserRepository — порт хранилища пользователей.
type UserRepository interface {
	// Create создаёт пользователя; возвращает ErrLoginTaken при занятом логине.
	Create(ctx context.Context, u entity.User) (entity.User, error)
	// GetByLogin ищет пользователя по логину; ErrNotFound если нет.
	GetByLogin(ctx context.Context, login string) (entity.User, error)
	// GetByID ищет пользователя по идентификатору; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.User, error)
}

// ProjectRepository — порт хранилища проектов.
type ProjectRepository interface {
	// Create создаёт проект.
	Create(ctx context.Context, p entity.Project) (entity.Project, error)
	// GetByID возвращает проект; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Project, error)
	// ListByOwner возвращает все проекты владельца.
	ListByOwner(ctx context.Context, ownerID int64) ([]entity.Project, error)
	// Update изменяет название и описание проекта.
	Update(ctx context.Context, p entity.Project) (entity.Project, error)
	// Delete удаляет проект.
	Delete(ctx context.Context, id int64) error
}

// RepositoryRepository — порт хранилища репозиториев. Связь с проектами
// многие-ко-многим.
type RepositoryRepository interface {
	// Create создаёт репозиторий и его связи с проектами.
	Create(ctx context.Context, r entity.Repository) (entity.Repository, error)
	// GetByID возвращает репозиторий со связями проектов; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Repository, error)
	// ListByProject возвращает репозитории проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Repository, error)
	// ListByOwner возвращает все репозитории, привязанные к проектам
	// владельца (без дубликатов).
	ListByOwner(ctx context.Context, ownerID int64) ([]entity.Repository, error)
	// Update изменяет репозиторий.
	Update(ctx context.Context, r entity.Repository) (entity.Repository, error)
	// Delete удаляет репозиторий.
	Delete(ctx context.Context, id int64) error
}

// BranchRepository — порт хранилища веток. Ветки принадлежат репозиториям
// (один-ко-многим).
type BranchRepository interface {
	// Create создаёт ветку репозитория.
	Create(ctx context.Context, b entity.Branch) (entity.Branch, error)
	// GetByID возвращает ветку; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Branch, error)
	// ListByProject возвращает ветки всех репозиториев проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Branch, error)
	// ListByRepository возвращает ветки репозитория.
	ListByRepository(ctx context.Context, repositoryID int64) ([]entity.Branch, error)
	// Update изменяет ветку.
	Update(ctx context.Context, b entity.Branch) (entity.Branch, error)
	// Delete удаляет ветку.
	Delete(ctx context.Context, id int64) error
}

// DecompositionRepository — порт хранилища декомпозиций.
type DecompositionRepository interface {
	// Create создаёт декомпозицию.
	Create(ctx context.Context, d entity.Decomposition) (entity.Decomposition, error)
	// GetByID возвращает декомпозицию; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Decomposition, error)
	// ListByProject возвращает декомпозиции проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Decomposition, error)
	// Update изменяет декомпозицию.
	Update(ctx context.Context, d entity.Decomposition) (entity.Decomposition, error)
	// Delete удаляет декомпозицию.
	Delete(ctx context.Context, id int64) error
}

// LabelRepository — порт хранилища меток проекта.
type LabelRepository interface {
	// Create создаёт метку; возвращает ErrNameTaken при повторе имени
	// в пределах проекта.
	Create(ctx context.Context, l entity.Label) (entity.Label, error)
	// GetByID возвращает метку; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Label, error)
	// ListByProject возвращает метки проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Label, error)
	// Update изменяет метку.
	Update(ctx context.Context, l entity.Label) (entity.Label, error)
	// Delete удаляет метку.
	Delete(ctx context.Context, id int64) error
}

// TaskRepository — порт хранилища задач вместе со ссылками и связями.
type TaskRepository interface {
	// Create создаёт задачу, её ссылки и связи.
	Create(ctx context.Context, t entity.Task) (entity.Task, error)
	// GetByID возвращает задачу со ссылками и связями; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Task, error)
	// ListByDecomposition возвращает задачи декомпозиции.
	ListByDecomposition(ctx context.Context, decompositionID int64) ([]entity.Task, error)
	// Update изменяет задачу, её ссылки и связи.
	Update(ctx context.Context, t entity.Task) (entity.Task, error)
	// Delete удаляет задачу.
	Delete(ctx context.Context, id int64) error
}

// NoteRepository — порт хранилища заметок. Заметки принадлежат проектам
// или репозиториям.
type NoteRepository interface {
	// Create создаёт заметку.
	Create(ctx context.Context, n entity.Note) (entity.Note, error)
	// GetByID возвращает заметку; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Note, error)
	// ListByProject возвращает заметки проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Note, error)
	// ListByRepository возвращает заметки репозитория.
	ListByRepository(ctx context.Context, repositoryID int64) ([]entity.Note, error)
	// Update изменяет заметку.
	Update(ctx context.Context, n entity.Note) (entity.Note, error)
	// Delete удаляет заметку.
	Delete(ctx context.Context, id int64) error
}

// ChecklistRepository — порт хранилища пунктов чек-листов проектов.
type ChecklistRepository interface {
	// Create создаёт пункт чек-листа.
	Create(ctx context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error)
	// GetByID возвращает пункт чек-листа; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.ChecklistItem, error)
	// ListByProject возвращает пункты чек-листа проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.ChecklistItem, error)
	// Update изменяет текст и порядок пункта.
	Update(ctx context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error)
	// Delete удаляет пункт чек-листа.
	Delete(ctx context.Context, id int64) error
}

// ReleaseRepository — порт хранилища релизов.
type ReleaseRepository interface {
	// Create создаёт релиз.
	Create(ctx context.Context, r entity.Release) (entity.Release, error)
	// GetByID возвращает релиз; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.Release, error)
	// ListByProject возвращает релизы проекта.
	ListByProject(ctx context.Context, projectID int64) ([]entity.Release, error)
	// Update изменяет релиз.
	Update(ctx context.Context, r entity.Release) (entity.Release, error)
	// Delete удаляет релиз.
	Delete(ctx context.Context, id int64) error
}

// FileRepository — порт хранилища файлов.
type FileRepository interface {
	// Create сохраняет файл.
	Create(ctx context.Context, f entity.File) (entity.File, error)
	// GetByID возвращает файл; ErrNotFound если нет.
	GetByID(ctx context.Context, id int64) (entity.File, error)
	// ListByProject возвращает файлы проекта; при decompositionID != nil —
	// только файлы декомпозиции.
	ListByProject(ctx context.Context, projectID int64, decompositionID *int64) ([]entity.File, error)
	// Delete удаляет файл.
	Delete(ctx context.Context, id int64) error
}
