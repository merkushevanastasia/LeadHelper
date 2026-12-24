// Package entity содержит чистые доменные сущности, ошибки предметной
// области и интерфейсы (порты) хранилищ. Пакет не зависит от внешних
// библиотек и является ядром приложения.
package entity

import (
	"errors"
	"time"
)

// Типы доменных ошибок. Услои выше переводят их в HTTP-коды.
var (
	// ErrNotFound — сущность не найдена (HTTP 404).
	ErrNotFound = errors.New("сущность не найдена")
	// ErrLoginTaken — логин уже занят (HTTP 409).
	ErrLoginTaken = errors.New("логин уже занят")
	// ErrNameTaken — название уже занято в пределах проекта (HTTP 409).
	ErrNameTaken = errors.New("название уже занято")
	// ErrInvalidCredentials — неверная пара логин/пароль (HTTP 401).
	ErrInvalidCredentials = errors.New("неверная пара логин/пароль")
	// ErrInvalidInput — запрос не прошёл валидацию (HTTP 400).
	ErrInvalidInput = errors.New("неверные данные запроса")
	// ErrForbidden — доступ к чужому объекту (HTTP 403).
	ErrForbidden = errors.New("доступ запрещён")
	// ErrInternal — внутренняя ошибка (HTTP 500).
	ErrInternal = errors.New("внутренняя ошибка")
)

// User — зарегистрированный пользователь системы.
type User struct {
	// ID — уникальный идентификатор.
	ID int64
	// Login — уникальное имя пользователя.
	Login string
	// PasswordHash — bcrypt-хеш пароля.
	PasswordHash string
	// Name — отображаемое имя (необязательное).
	Name string
	// CreatedAt — момент регистрации.
	CreatedAt time.Time
}

// Project — проект пользователя.
type Project struct {
	// ID — уникальный идентификатор.
	ID int64
	// OwnerID — идентификатор владельца.
	OwnerID int64
	// Name — название проекта.
	Name string
	// Description — описание проекта.
	Description string
	// JiraProjectKey — ключ Jira-проекта, в который экспортируются
	// декомпозиции проекта (пусто — используется ключ из конфигурации).
	JiraProjectKey string
	// CreatedAt — момент создания.
	CreatedAt time.Time
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time
}

// Repository — git-репозиторий, связанный с проектами многие-ко-многим.
type Repository struct {
	// ID — уникальный идентификатор.
	ID int64
	// OwnerID — пользователь-владелец репозитория; репозиторий может
	// существовать независимо от проектов.
	OwnerID int64
	// ProjectIDs — проекты, к которым привязан репозиторий (many-to-many).
	ProjectIDs []int64
	// Name — название репозитория.
	Name string
	// Description — описание репозитория.
	Description string
	// Link — ссылка на сам репозиторий (URL в git-сервере).
	Link string
	// CreatedAt — момент создания.
	CreatedAt time.Time
}

// Branch — ветка репозитория: один репозиторий имеет много веток
// (один-ко-многим).
type Branch struct {
	// ID — уникальный идентификатор.
	ID int64
	// RepositoryID — репозиторий, которому принадлежит ветка.
	RepositoryID int64
	// Name — имя ветки.
	Name string
	// Purpose — назначение ветки (для чего она предназначена).
	Purpose string
	// Link — ссылка на ветку (например, в веб-интерфейсе git-сервера).
	Link string
	// CreatedAt — момент создания.
	CreatedAt time.Time
}

// Label — метка проекта: тег для задач (например, «ИгроникSprint8Бэк»).
// Метки уникальны в пределах проекта и могут быть выбраны для задач
// многие-ко-многим.
type Label struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект, которому принадлежит метка.
	ProjectID int64
	// Name — название метки (уникально в пределах проекта).
	Name string
	// Description — описание метки (необязательное).
	Description string
	// CreatedAt — момент создания.
	CreatedAt time.Time
}

// Decomposition — декомпозиция работ внутри проекта.
type Decomposition struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект, которому принадлежит декомпозиция.
	ProjectID int64
	// Title — название декомпозиции.
	Title string
	// Description — описание декомпозиции.
	Description string
	// CreatedAt — момент создания.
	CreatedAt time.Time
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time
}

// TaskType — тип задачи. Допустимые значения: IDEV, Requirement, BUG и др.
type TaskType string

// Типы задач, используемые в системе.
const (
	// TaskTypeIDEV — задача разработки.
	TaskTypeIDEV TaskType = "IDEV"
	// TaskTypeRequirement — задача-требование (постановка).
	TaskTypeRequirement TaskType = "Requirement"
	// TaskTypeBUG — дефект.
	TaskTypeBUG TaskType = "BUG"
)

// Task — задача внутри декомпозиции.
type Task struct {
	// ID — уникальный идентификатор.
	ID int64
	// DecompositionID — декомпозиция, которой принадлежит задача.
	DecompositionID int64
	// ProjectID — связанный проект (необязательный).
	ProjectID *int64
	// BranchID — связанная ветка (необязательная).
	BranchID *int64
	// RepositoryIDs — связанные репозитории (many-to-many, необязательные).
	RepositoryIDs []int64
	// LabelIDs — выбранные метки задачи (many-to-many, необязательные).
	LabelIDs []int64
	// Title — название задачи.
	Title string
	// TaskType — тип задачи (IDEV/Requirement/BUG и др.).
	TaskType TaskType
	// Description — описание задачи.
	Description string
	// Scope — раздел «В рамках текущей задачи».
	Scope string
	// DOD — раздел Definition of Done.
	DOD string
	// ExtraScope — свободные пункты «Действия в рамках текущей задачи»,
	// добавленные вручную (в описании идут перед выбираемыми пунктами).
	ExtraScope []string
	// ExtraDod — свободные пункты DOD, добавленные вручную (в описании идут
	// перед выбираемыми пунктами).
	ExtraDod []string
	// WorkArea — место доработок (модуль/подсистема, например «Модуль campaign»).
	WorkArea string
	// EstimateWork — оценка трудозатрат (часы).
	EstimateWork int
	// EstimateReview — оценка ревью (часы).
	EstimateReview int
	// StartDate — дата начала (по умолчанию — текущий день, либо дата
	// окончания самой последней задачи, от которой зависит текущая).
	StartDate *time.Time
	// EndDate — плановая дата окончания задачи.
	EndDate *time.Time
	// Checklist — выбранные фикс-пункты чек-листа (добавляются в описание
	// при экспорте в Jira).
	Checklist []string
	// ExternalJiraKey — номер внешней задачи Jira (может относиться к другому
	// проекту Jira); при экспорте создаётся связь на этот ключ.
	ExternalJiraKey string
	// ExternalLinkType — тип связи внешней задачи: «depends» (зависит от),
	// «after» (должна быть сделана после), «before» (должна быть сделана до),
	// «duplicate» (дубликат), «relates» (связано, по умолчанию).
	ExternalLinkType string
	// Info — выбранные пункты чек-листа секции «Информация/требования»
	// (добавляются в описание задачи).
	Info []string
	// ExtraInfo — свободные пункты блока «Информация/требования», добавленные
	// вручную (добавляются в описание перед выбираемыми).
	ExtraInfo []string
	// CreatedAt — момент создания.
	CreatedAt time.Time
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time
	// Refs — ссылки-постановки (может быть несколько, тип выбирается
	// из списка, количество не ограничено).
	Refs []TaskRef
	// Links — связи с другими задачами.
	Links []TaskLink
}

// EstimateTotal — сумма первоначальной оценки (estimate work + estimate review).
func (t Task) EstimateTotal() int {
	return t.EstimateWork + t.EstimateReview
}

// TaskRef — ссылка-постановка задачи (номер задачи, постановка, списание и т.п.).
type TaskRef struct {
	// ID — уникальный идентификатор.
	ID int64
	// TaskID — задача, которой принадлежит ссылка.
	TaskID int64
	// Label — подпись ссылки («Постановка», «Номер задачи», «Списания» и т.п.).
	Label string
	// Name — текст ссылки: отображается как текст ссылки в описании задачи.
	Name string
	// URL — адрес ссылки.
	URL string
}

// Секции чек-листа задач.
const (
	// ChecklistScope — раздел «В рамках текущей задачи».
	ChecklistScope = "scope"
	// ChecklistDOD — раздел DOD (Definition of Done).
	ChecklistDOD = "dod"
	// ChecklistInfo — раздел «Информация/требования» (обязательно к
	// ознакомлению).
	ChecklistInfo = "info"
)

// ChecklistItem — пункт чек-листа, добавляемый в описание задач проекта.
// Пункты хранятся в базе данных и доступны во всех задачах проекта.
type ChecklistItem struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект-владелец пункта.
	ProjectID int64
	// Section — секция чек-листа (ChecklistScope или ChecklistDOD).
	Section string
	// Text — текст пункта.
	Text string
	// Position — порядок пункта в секции.
	Position int
}

// TaskLink — связь между двумя задачами.
type TaskLink struct {
	// TaskID — задача-источник.
	TaskID int64
	// LinkedTaskID — связанная задача.
	LinkedTaskID int64
	// LinkType — тип связи («depends», «relates», «duplicates»).
	LinkType string
}

// Note — заметка (как запускать, важная информация и т.п.): принадлежит
// проекту или репозиторию (ровно один владелец).
type Note struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект-владелец заметки (0, если заметка репозитория).
	ProjectID int64
	// RepositoryID — репозиторий-владелец заметки (0, если заметка проекта).
	RepositoryID int64
	// Title — заголовок заметки.
	Title string
	// Content — текст заметки.
	Content string
	// CreatedAt — момент создания.
	CreatedAt time.Time
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time
}

// Release — релиз проекта.
type Release struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект, которому принадлежит релиз.
	ProjectID int64
	// Version — номер версии.
	Version string
	// Description — описание релиза.
	Description string
	// ReleasedAt — дата релиза (необязательная).
	ReleasedAt *time.Time
	// CreatedAt — момент создания.
	CreatedAt time.Time
}

// File — файл, прикреплённый к проекту или декомпозиции.
type File struct {
	// ID — уникальный идентификатор.
	ID int64
	// ProjectID — проект-владелец файла.
	ProjectID int64
	// DecompositionID — декомпозиция-владелец (nil — файл проекта).
	DecompositionID *int64
	// Name — имя файла.
	Name string
	// Content — содержимое файла.
	Content []byte
	// CreatedAt — момент загрузки.
	CreatedAt time.Time
}
