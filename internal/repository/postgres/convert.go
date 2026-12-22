package postgres

import (
	"database/sql"
	"strings"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository/model"
)

// userToModel преобразует доменного пользователя в модель таблицы users.
func userToModel(u entity.User) model.Users {
	return model.Users{
		ID:           u.ID,
		Login:        u.Login,
		PasswordHash: u.PasswordHash,
		Name:         u.Name,
		CreatedAt:    u.CreatedAt,
	}
}

// userFromModel преобразует модель таблицы users в доменного пользователя.
func userFromModel(m model.Users) entity.User {
	return entity.User{
		ID:           m.ID,
		Login:        m.Login,
		PasswordHash: m.PasswordHash,
		Name:         m.Name,
		CreatedAt:    m.CreatedAt,
	}
}

// projectToModel преобразует доменный проект в модель таблицы projects.
func projectToModel(p entity.Project) model.Projects {
	return model.Projects{
		ID:             p.ID,
		OwnerID:        p.OwnerID,
		Name:           p.Name,
		Description:    p.Description,
		JiraProjectKey: p.JiraProjectKey,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

// projectFromModel преобразует модель таблицы projects в доменный проект.
func projectFromModel(m model.Projects) entity.Project {
	return entity.Project{
		ID:             m.ID,
		OwnerID:        m.OwnerID,
		Name:           m.Name,
		Description:    m.Description,
		JiraProjectKey: m.JiraProjectKey,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

// repositoryToModel преобразует доменный репозиторий в модель таблицы repositories.
func repositoryToModel(r entity.Repository) model.Repositories {
	return model.Repositories{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Link:        r.Link,
		CreatedAt:   r.CreatedAt,
		OwnerID:     r.OwnerID,
	}
}

// repositoryFromModel преобразует модель таблицы repositories в доменный репозиторий.
func repositoryFromModel(m model.Repositories) entity.Repository {
	return entity.Repository{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		Link:        m.Link,
		CreatedAt:   m.CreatedAt,
		OwnerID:     m.OwnerID,
	}
}

// branchToModel преобразует доменную ветку в модель таблицы branches.
func branchToModel(b entity.Branch) model.Branches {
	return model.Branches{
		ID:           b.ID,
		RepositoryID: b.RepositoryID,
		Name:         b.Name,
		Purpose:      b.Purpose,
		Link:         b.Link,
		CreatedAt:    b.CreatedAt,
	}
}

// branchFromModel преобразует модель таблицы branches в доменную ветку.
func branchFromModel(m model.Branches) entity.Branch {
	return entity.Branch{
		ID:           m.ID,
		RepositoryID: m.RepositoryID,
		Name:         m.Name,
		Purpose:      m.Purpose,
		Link:         m.Link,
		CreatedAt:    m.CreatedAt,
	}
}

// decompositionToModel преобразует доменную декомпозицию в модель таблицы decompositions.
func decompositionToModel(d entity.Decomposition) model.Decompositions {
	return model.Decompositions{
		ID:          d.ID,
		ProjectID:   d.ProjectID,
		Title:       d.Title,
		Description: d.Description,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}
}

// decompositionFromModel преобразует модель таблицы decompositions в доменную декомпозицию.
func decompositionFromModel(m model.Decompositions) entity.Decomposition {
	return entity.Decomposition{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Title:       m.Title,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

// taskToModel преобразует доменную задачу в модель таблицы tasks.
func taskToModel(t entity.Task) model.Tasks {
	return model.Tasks{
		ID:               t.ID,
		DecompositionID:  t.DecompositionID,
		ProjectID:        t.ProjectID,
		BranchID:         t.BranchID,
		Title:            t.Title,
		TaskType:         string(t.TaskType),
		Description:      t.Description,
		Scope:            t.Scope,
		Dod:              t.DOD,
		WorkArea:         t.WorkArea,
		EstimateWork:     int32(t.EstimateWork),
		EstimateReview:   int32(t.EstimateReview),
		StartDate:        t.StartDate,
		EndDate:          t.EndDate,
		Checklist:        strings.Join(t.Checklist, "\n"),
		ExternalJiraKey:  t.ExternalJiraKey,
		Info:             strings.Join(t.Info, "\n"),
		ExtraInfo:        strings.Join(t.ExtraInfo, "\n"),
		ExternalLinkType: t.ExternalLinkType,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
	}
}

// taskFromModel преобразует модель таблицы tasks в доменную задачу.
func taskFromModel(m model.Tasks) entity.Task {
	return entity.Task{
		ID:               m.ID,
		DecompositionID:  m.DecompositionID,
		ProjectID:        m.ProjectID,
		BranchID:         m.BranchID,
		Title:            m.Title,
		TaskType:         entity.TaskType(m.TaskType),
		Description:      m.Description,
		Scope:            m.Scope,
		DOD:              m.Dod,
		WorkArea:         m.WorkArea,
		EstimateWork:     int(m.EstimateWork),
		EstimateReview:   int(m.EstimateReview),
		StartDate:        m.StartDate,
		EndDate:          m.EndDate,
		Checklist:        splitChecklist(m.Checklist),
		ExternalJiraKey:  m.ExternalJiraKey,
		Info:             splitChecklist(m.Info),
		ExtraInfo:        splitChecklist(m.ExtraInfo),
		ExternalLinkType: m.ExternalLinkType,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}

// splitChecklist разбирает строку чек-листа (пункты через перевод строки)
// в список; пустая строка даёт nil.
func splitChecklist(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// taskRefToModel преобразует доменную ссылку задачи в модель таблицы task_refs.
func taskRefToModel(r entity.TaskRef) model.TaskRefs {
	return model.TaskRefs{
		ID:     r.ID,
		TaskID: r.TaskID,
		Label:  r.Label,
		Name:   r.Name,
		URL:    r.URL,
	}
}

// taskRefFromModel преобразует модель таблицы task_refs в доменную ссылку задачи.
func taskRefFromModel(m model.TaskRefs) entity.TaskRef {
	return entity.TaskRef{
		ID:     m.ID,
		TaskID: m.TaskID,
		Label:  m.Label,
		Name:   m.Name,
		URL:    m.URL,
	}
}

// taskLinkToModel преобразует доменную связь задач в модель таблицы task_links.
func taskLinkToModel(l entity.TaskLink) model.TaskLinks {
	return model.TaskLinks{
		TaskID:       l.TaskID,
		LinkedTaskID: l.LinkedTaskID,
		LinkType:     l.LinkType,
	}
}

// taskLinkFromModel преобразует модель таблицы task_links в доменную связь задач.
func taskLinkFromModel(m model.TaskLinks) entity.TaskLink {
	return entity.TaskLink{
		TaskID:       m.TaskID,
		LinkedTaskID: m.LinkedTaskID,
		LinkType:     m.LinkType,
	}
}

// noteToModel преобразует доменную заметку в модель таблицы notes.
func noteToModel(n entity.Note) model.Notes {
	m := model.Notes{
		ID:        n.ID,
		Title:     n.Title,
		Content:   n.Content,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
	if n.ProjectID != 0 {
		m.ProjectID = sql.NullInt64{Int64: n.ProjectID, Valid: true}
	}
	if n.RepositoryID != 0 {
		m.RepositoryID = sql.NullInt64{Int64: n.RepositoryID, Valid: true}
	}
	return m
}

// noteFromModel преобразует модель таблицы notes в доменную заметку.
func noteFromModel(m model.Notes) entity.Note {
	n := entity.Note{
		ID:        m.ID,
		Title:     m.Title,
		Content:   m.Content,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
	if m.ProjectID.Valid {
		n.ProjectID = m.ProjectID.Int64
	}
	if m.RepositoryID.Valid {
		n.RepositoryID = m.RepositoryID.Int64
	}
	return n
}

// releaseToModel преобразует доменный релиз в модель таблицы releases.
func releaseToModel(r entity.Release) model.Releases {
	return model.Releases{
		ID:          r.ID,
		ProjectID:   r.ProjectID,
		Version:     r.Version,
		Description: r.Description,
		ReleasedAt:  r.ReleasedAt,
		CreatedAt:   r.CreatedAt,
	}
}

// releaseFromModel преобразует модель таблицы releases в доменный релиз.
func releaseFromModel(m model.Releases) entity.Release {
	return entity.Release{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Version:     m.Version,
		Description: m.Description,
		ReleasedAt:  m.ReleasedAt,
		CreatedAt:   m.CreatedAt,
	}
}

// fileToModel преобразует доменный файл в модель таблицы files.
func fileToModel(f entity.File) model.Files {
	return model.Files{
		ID:              f.ID,
		ProjectID:       f.ProjectID,
		DecompositionID: f.DecompositionID,
		Name:            f.Name,
		Content:         f.Content,
		CreatedAt:       f.CreatedAt,
	}
}

// fileFromModel преобразует модель таблицы files в доменный файл.
func fileFromModel(m model.Files) entity.File {
	return entity.File{
		ID:              m.ID,
		ProjectID:       m.ProjectID,
		DecompositionID: m.DecompositionID,
		Name:            m.Name,
		Content:         m.Content,
		CreatedAt:       m.CreatedAt,
	}
}

// checklistToModel преобразует доменный пункт чек-листа в модель таблицы
// checklist_items.
func checklistToModel(c entity.ChecklistItem) model.ChecklistItems {
	return model.ChecklistItems{
		ID:        c.ID,
		ProjectID: c.ProjectID,
		Section:   c.Section,
		Text:      c.Text,
		Position:  int64(c.Position),
	}
}

// checklistFromModel преобразует модель таблицы checklist_items в доменный
// пункт чек-листа.
func checklistFromModel(m model.ChecklistItems) entity.ChecklistItem {
	return entity.ChecklistItem{
		ID:        m.ID,
		ProjectID: m.ProjectID,
		Section:   m.Section,
		Text:      m.Text,
		Position:  int(m.Position),
	}
}
