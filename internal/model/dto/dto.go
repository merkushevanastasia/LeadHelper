// Package dto содержит request/response-модели HTTP API приложения.
package dto

import (
	"time"
)

// AuthRequest — тело запроса регистрации или входа.
type AuthRequest struct {
	// Login — имя пользователя.
	Login string `json:"login"`
	// Password — пароль.
	Password string `json:"password"`
	// Remember — «запомнить меня» (увеличенный срок токена).
	Remember bool `json:"remember"`
}

// UserResponse —representation пользователя в ответах API.
type UserResponse struct {
	// ID — идентификатор пользователя.
	ID int64 `json:"id"`
	// Login — имя пользователя.
	Login string `json:"login"`
	// Name — отображаемое имя.
	Name string `json:"name"`
}

// AuthResponse — ответ успешной регистрации или входа.
type AuthResponse struct {
	// User — данные аутентифицированного пользователя.
	User UserResponse `json:"user"`
	// Token — JWT-токен (дублируется в cookie).
	Token string `json:"token"`
}

// ProjectRequest — тело запроса создания или изменения проекта.
type ProjectRequest struct {
	// JiraProjectKey — ключ Jira-проекта, в который экспортируются декомпозиции.
	JiraProjectKey string `json:"jira_project_key"`
	// Name — название проекта.
	Name string `json:"name"`
	// Description — описание проекта.
	Description string `json:"description"`
	// RepositoryIDs — идентификаторы существующих репозиториев,
	// привязываемых к проекту при создании или изменении.
	RepositoryIDs []int64 `json:"repository_ids"`
}

// ProjectResponse — representation проекта.
type ProjectResponse struct {
	// JiraProjectKey — ключ Jira-проекта, в который экспортируются декомпозиции.
	JiraProjectKey string `json:"jira_project_key"`
	// ID — идентификатор проекта.
	ID int64 `json:"id"`
	// Name — название проекта.
	Name string `json:"name"`
	// Description — описание проекта.
	Description string `json:"description"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time `json:"updated_at"`
}

// RepositoryRequest — тело запроса создания или изменения репозитория.
type RepositoryRequest struct {
	// ProjectIDs — идентификаторы проектов, к которым привязан репозиторий (many-to-many).
	ProjectIDs []int64 `json:"project_ids"`
	// Name — название репозитория.
	Name string `json:"name"`
	// Description — описание репозитория.
	Description string `json:"description"`
	// Link — ссылка на репозиторий.
	Link string `json:"link"`
}

// RepositoryResponse — representation репозитория.
type RepositoryResponse struct {
	// ID — идентификатор репозитория.
	ID int64 `json:"id"`
	// ProjectIDs — связанные проекты (many-to-many).
	ProjectIDs []int64 `json:"project_ids"`
	// Name — название репозитория.
	Name string `json:"name"`
	// Description — описание репозитория.
	Description string `json:"description"`
	// Link — ссылка на репозиторий.
	Link string `json:"link"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
}

// BranchRequest — тело запроса создания или изменения ветки проекта.
type BranchRequest struct {
	// Name — имя ветки.
	Name string `json:"name"`
	// Purpose — назначение ветки.
	Purpose string `json:"purpose"`
	// Link — ссылка на ветку.
	Link string `json:"link"`
	// RepositoryID — репозиторий-владелец ветки (один-ко-многим).
	RepositoryID int64 `json:"repository_id"`
}

// BranchResponse — representation ветки проекта.
type BranchResponse struct {
	// ID — идентификатор ветки.
	ID int64 `json:"id"`
	// RepositoryID — репозиторий-владелец ветки (один-ко-многим).
	RepositoryID int64 `json:"repository_id"`
	// Name — имя ветки.
	Name string `json:"name"`
	// Purpose — назначение ветки.
	Purpose string `json:"purpose"`
	// Link — ссылка на ветку.
	Link string `json:"link"`
	// RepositoryIDs — связанные репозитории (многие-ко-многим).
	RepositoryIDs []int64 `json:"repository_ids"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
}

// DecompositionRequest — тело запроса создания или изменения декомпозиции.
type DecompositionRequest struct {
	// Title — название декомпозиции.
	Title string `json:"title"`
	// Description — описание декомпозиции.
	Description string `json:"description"`
}

// DecompositionResponse — representation декомпозиции.
type DecompositionResponse struct {
	// ID — идентификатор декомпозиции.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец.
	ProjectID int64 `json:"project_id"`
	// Title — название декомпозиции.
	Title string `json:"title"`
	// Description — описание декомпозиции.
	Description string `json:"description"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time `json:"updated_at"`
}

// TaskRefRequest — связанный компонент задачи (ссылка-постановка: тип + URL + название).
type TaskRefRequest struct {
	// Name — текст ссылки (отображается как название ссылки).
	Name string `json:"name"`
	// Label — подпись ссылки.
	Label string `json:"label"`
	// URL — адрес ссылки.
	URL string `json:"url"`
}

// TaskLinkRequest — связь задач в запросе.
type TaskLinkRequest struct {
	// LinkedTaskID — связанная задача.
	LinkedTaskID int64 `json:"linked_task_id"`
	// LinkType — тип связи (depends, relates, duplicates).
	LinkType string `json:"link_type"`
}

// TaskRequest — тело запроса создания или изменения задачи.
type TaskRequest struct {
	// ExternalJiraKey — номер внешней задачи Jira (может быть из другого проекта).
	ExternalJiraKey string `json:"external_jira_key"`
	// ExternalLinkType — тип связи внешней задачи (depends, after, before,
	// duplicate, relates).
	ExternalLinkType string `json:"external_link_type"`
	// Info — выбранные пункты чек-листа «Информация/требования».
	Info []string `json:"info"`
	// ExtraInfo — свободные пункты блока «Информация/требования».
	ExtraInfo []string `json:"extra_info"`
	// ExtraScope — свободные пункты «Действия в рамках текущей задачи».
	ExtraScope []string `json:"extra_scope"`
	// ExtraDod — свободные пункты DOD.
	ExtraDod []string `json:"extra_dod"`
	// Title — название задачи.
	Title string `json:"title"`
	// TaskType — тип задачи (IDEV, Requirement, BUG и др.).
	TaskType string `json:"task_type"`
	// ProjectID — связанный проект (необязательный).
	ProjectID *int64 `json:"project_id"`
	// BranchID — связанная ветка (необязательная).
	BranchID *int64 `json:"branch_id"`
	// RepositoryIDs — связанные репозитории (необязательные, многие-ко-многим).
	RepositoryIDs []int64 `json:"repository_ids"`
	// LabelIDs — выбранные метки задачи (необязательные, многие-ко-многим).
	LabelIDs []int64 `json:"label_ids"`
	// Description — описание задачи.
	Description string `json:"description"`
	// Scope — раздел «В рамках текущей задачи».
	Scope string `json:"scope"`
	// DOD — раздел Definition of Done.
	DOD string `json:"dod"`
	// WorkArea — место доработок (модуль/подсистема).
	WorkArea string `json:"work_area"`
	// EstimateWork — оценка трудозатрат (часы).
	EstimateWork int `json:"estimate_work"`
	// EstimateReview — оценка ревью (часы).
	EstimateReview int `json:"estimate_review"`
	// StartDate — дата начала (ISO-8601; по умолчанию — сегодня либо дата
	// окончания самой последней задачи, от которой зависит текущая).
	StartDate *time.Time `json:"start_date"`
	// EndDate — плановая дата окончания (ISO-8601).
	EndDate *time.Time `json:"end_date"`
	// Checklist — выбранные фикс-пункты чек-листа.
	Checklist []string `json:"checklist"`
	// Refs — ссылки-постановки.
	Refs []TaskRefRequest `json:"refs"`
	// Links — связи с другими задачами.
	Links []TaskLinkRequest `json:"links"`
}

// TaskRefResponse — representation ссылки-постановки.
type TaskRefResponse struct {
	// Name — текст ссылки.
	Name string `json:"name"`
	// ID — идентификатор ссылки.
	ID int64 `json:"id"`
	// Label — подпись ссылки.
	Label string `json:"label"`
	// URL — адрес ссылки.
	URL string `json:"url"`
}

// TaskLinkResponse — representation связи задач.
type TaskLinkResponse struct {
	// TaskID — задача-источник.
	TaskID int64 `json:"task_id"`
	// LinkedTaskID — связанная задача.
	LinkedTaskID int64 `json:"linked_task_id"`
	// LinkType — тип связи.
	LinkType string `json:"link_type"`
}

// TaskResponse — representation задачи.
type TaskResponse struct {
	// ExternalJiraKey — номер внешней задачи Jira (может быть из другого проекта).
	ExternalJiraKey string `json:"external_jira_key"`
	// ExternalLinkType — тип связи внешней задачи.
	ExternalLinkType string `json:"external_link_type"`
	// Info — выбранные пункты чек-листа «Информация/требования».
	Info []string `json:"info"`
	// ExtraInfo — свободные пункты блока «Информация/требования».
	ExtraInfo []string `json:"extra_info"`
	// ExtraScope — свободные пункты «Действия в рамках текущей задачи».
	ExtraScope []string `json:"extra_scope"`
	// ExtraDod — свободные пункты DOD.
	ExtraDod []string `json:"extra_dod"`
	// ID — идентификатор задачи.
	ID int64 `json:"id"`
	// DecompositionID — декомпозиция-владелец.
	DecompositionID int64 `json:"decomposition_id"`
	// ProjectID — связанный проект.
	ProjectID *int64 `json:"project_id"`
	// BranchID — связанная ветка.
	BranchID *int64 `json:"branch_id"`
	// RepositoryIDs — связанные репозитории.
	RepositoryIDs []int64 `json:"repository_ids"`
	// LabelIDs — выбранные метки задачи.
	LabelIDs []int64 `json:"label_ids"`
	// Title — название задачи.
	Title string `json:"title"`
	// TaskType — тип задачи.
	TaskType string `json:"task_type"`
	// Description — описание задачи.
	Description string `json:"description"`
	// Scope — раздел «В рамках текущей задачи».
	Scope string `json:"scope"`
	// DOD — раздел Definition of Done.
	DOD string `json:"dod"`
	// WorkArea — место доработок.
	WorkArea string `json:"work_area"`
	// EstimateWork — оценка трудозатрат.
	EstimateWork int `json:"estimate_work"`
	// EstimateReview — оценка ревью.
	EstimateReview int `json:"estimate_review"`
	// EstimateTotal — первоначальная оценка (сумма).
	EstimateTotal int `json:"estimate_total"`
	// StartDate — дата начала.
	StartDate *time.Time `json:"start_date"`
	// EndDate — плановая дата окончания.
	EndDate *time.Time `json:"end_date"`
	// Checklist — фикс-пункты чек-листа.
	Checklist []string `json:"checklist"`
	// Refs — ссылки-постановки.
	Refs []TaskRefResponse `json:"refs"`
	// Links — связи с другими задачами.
	Links []TaskLinkResponse `json:"links"`
}

// LabelRequest — тело запроса создания или изменения метки.
type LabelRequest struct {
	// Name — название метки.
	Name string `json:"name"`
	// Description — описание метки.
	Description string `json:"description"`
}

// LabelResponse — representation метки проекта.
type LabelResponse struct {
	// ID — идентификатор метки.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец.
	ProjectID int64 `json:"project_id"`
	// Name — название метки.
	Name string `json:"name"`
	// Description — описание метки.
	Description string `json:"description"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
}

// NoteRequest — тело запроса создания или изменения заметки.
type NoteRequest struct {
	// Title — заголовок заметки.
	Title string `json:"title"`
	// Content — текст заметки.
	Content string `json:"content"`
}

// NoteResponse — representation заметки.
type NoteResponse struct {
	// ID — идентификатор заметки.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец (0 — заметка репозитория).
	ProjectID int64 `json:"project_id"`
	// RepositoryID — репозиторий-владелец (0 — заметка проекта).
	RepositoryID int64 `json:"repository_id"`
	// Title — заголовок заметки.
	Title string `json:"title"`
	// Content — текст заметки.
	Content string `json:"content"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt — момент последнего изменения.
	UpdatedAt time.Time `json:"updated_at"`
}

// ReleaseRequest — тело запроса создания или изменения релиза.
type ReleaseRequest struct {
	// Version — номер версии.
	Version string `json:"version"`
	// Description — описание релиза.
	Description string `json:"description"`
	// ReleasedAt — дата релиза (ISO-8601, необязательная).
	ReleasedAt *time.Time `json:"released_at"`
}

// ReleaseResponse — representation релиза.
type ReleaseResponse struct {
	// ID — идентификатор релиза.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец.
	ProjectID int64 `json:"project_id"`
	// Version — номер версии.
	Version string `json:"version"`
	// Description — описание релиза.
	Description string `json:"description"`
	// ReleasedAt — дата релиза.
	ReleasedAt *time.Time `json:"released_at"`
	// CreatedAt — момент создания.
	CreatedAt time.Time `json:"created_at"`
}

// FileResponse — representation файла (без содержимого).
type FileResponse struct {
	// ID — идентификатор файла.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец.
	ProjectID int64 `json:"project_id"`
	// DecompositionID — декомпозиция-владелец (null — файл проекта).
	DecompositionID *int64 `json:"decomposition_id"`
	// Name — имя файла.
	Name string `json:"name"`
	// CreatedAt — момент загрузки.
	CreatedAt time.Time `json:"created_at"`
}

// ExportResponse — ответ экспорта декомпозиции в Jira.
type ExportResponse struct {
	// Keys — ключи созданных задач Jira.
	Keys []string `json:"keys"`
}

// ChecklistItemRequest — тело запроса создания или изменения пункта чек-листа.
type ChecklistItemRequest struct {
	// Section — раздел чек-листа: "info" (информация/требования), "scope"
	// (действия в рамках текущей задачи) или "dod" (DOD).
	Section string `json:"section"`
	// Text — текст пункта.
	Text string `json:"text"`
	// Position — порядок пункта в списке.
	Position int `json:"position"`
}

// ChecklistItemResponse — representation пункта чек-листа.
type ChecklistItemResponse struct {
	// ID — идентификатор пункта.
	ID int64 `json:"id"`
	// ProjectID — проект-владелец.
	ProjectID int64 `json:"project_id"`
	// Section — раздел чек-листа.
	Section string `json:"section"`
	// Text — текст пункта.
	Text string `json:"text"`
	// Position — порядок пункта в списке.
	Position int `json:"position"`
}
