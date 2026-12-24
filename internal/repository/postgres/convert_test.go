package postgres

import (
	"reflect"
	"testing"
	"time"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository/model"
)

// TestUserConversion проверяет конвертацию пользователя в обе стороны.
func TestUserConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	u := entity.User{ID: 7, Login: "alice", PasswordHash: "hash", Name: "Алиса", CreatedAt: now}

	m := userToModel(u)
	if m.ID != 7 || m.Login != "alice" || m.PasswordHash != "hash" || m.Name != "Алиса" || !m.CreatedAt.Equal(now) {
		t.Errorf("userToModel = %+v", m)
	}
	back := userFromModel(m)
	if !reflect.DeepEqual(back, u) {
		t.Errorf("roundtrip = %+v, ожидалось %+v", back, u)
	}
}

// TestProjectConversion проверяет конвертацию проекта в обе стороны.
func TestProjectConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	p := entity.Project{ID: 3, OwnerID: 1, Name: "Проект", Description: "описание", CreatedAt: now, UpdatedAt: now}

	m := projectToModel(p)
	if m.ID != 3 || m.OwnerID != 1 || m.Name != "Проект" {
		t.Errorf("projectToModel = %+v", m)
	}
	if !reflect.DeepEqual(projectFromModel(m), p) {
		t.Errorf("roundtrip = %+v", projectFromModel(m))
	}
}

// TestRepositoryConversion проверяет конвертацию репозитория в обе стороны.
// Связи с проектами хранятся в join-таблице project_repositories и не
// входят в roundtrip модели репозитория.
func TestRepositoryConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	r := entity.Repository{ID: 2, Name: "repo", Description: "git", Link: "https://git/repo", CreatedAt: now}

	if !reflect.DeepEqual(repositoryFromModel(repositoryToModel(r)), r) {
		t.Errorf("roundtrip repo = %+v", repositoryFromModel(repositoryToModel(r)))
	}
}

// TestBranchConversion проверяет конвертацию ветки в обе стороны.
func TestBranchConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	b := entity.Branch{ID: 5, RepositoryID: 1, Name: "main", Purpose: "основная ветка", Link: "https://git/main", CreatedAt: now}

	if !reflect.DeepEqual(branchFromModel(branchToModel(b)), b) {
		t.Errorf("roundtrip branch = %+v", branchFromModel(branchToModel(b)))
	}
}

// TestDecompositionConversion проверяет конвертацию декомпозиции в обе стороны.
func TestDecompositionConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	d := entity.Decomposition{ID: 4, ProjectID: 1, Title: "Декомпозиция", Description: "desc", CreatedAt: now, UpdatedAt: now}

	if !reflect.DeepEqual(decompositionFromModel(decompositionToModel(d)), d) {
		t.Errorf("roundtrip decomposition = %+v", decompositionFromModel(decompositionToModel(d)))
	}
}

// TestTaskConversion проверяет конвертацию задачи в обе стороны:
// типы int<->int32, TaskType string<->entity.TaskType, nullable-поля.
// Связи (Refs/Links) хранятся отдельно и в этой конвертации не участвуют.
func TestTaskConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	start := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	projectID := int64(1)
	branchID := int64(2)
	tk := entity.Task{
		ID: 10, DecompositionID: 4, ProjectID: &projectID, BranchID: &branchID,
		Title: "задача", TaskType: entity.TaskTypeBUG, Description: "описание",
		Scope: "в рамках задачи", DOD: "готово", EstimateWork: 3, EstimateReview: 2,
		StartDate: &start, CreatedAt: now, UpdatedAt: now,
	}

	m := taskToModel(tk)
	if m.EstimateWork != 3 || m.EstimateReview != 2 || m.TaskType != "BUG" || m.Dod != "готово" {
		t.Errorf("taskToModel = %+v", m)
	}
	if m.ProjectID == nil || *m.ProjectID != 1 || m.BranchID == nil || *m.BranchID != 2 {
		t.Errorf("taskToModel nullable = %+v", m)
	}
	back := taskFromModel(m)
	if back.TaskType != entity.TaskTypeBUG || back.EstimateWork != 3 || back.EstimateReview != 2 {
		t.Errorf("roundtrip task = %+v", back)
	}
	if back.StartDate == nil || !back.StartDate.Equal(start) {
		t.Errorf("roundtrip StartDate = %v", back.StartDate)
	}
	if back.ProjectID == nil || *back.ProjectID != 1 || back.BranchID == nil || *back.BranchID != 2 {
		t.Errorf("roundtrip nullable = %+v", back)
	}

	// Nullable-поля пустой задачи.
	empty := entity.Task{Title: "x"}
	em := taskToModel(empty)
	if em.ProjectID != nil || em.BranchID != nil || em.StartDate != nil {
		t.Errorf("пустая задача: nullable заполнены: %+v", em)
	}
}

// TestTaskRefConversion проверяет конвертацию ссылок задачи.
func TestTaskRefConversion(t *testing.T) {
	r := entity.TaskRef{ID: 1, TaskID: 10, Label: "Постановка", URL: "https://confluence/page"}
	if !reflect.DeepEqual(taskRefFromModel(taskRefToModel(r)), r) {
		t.Errorf("roundtrip ref = %+v", taskRefFromModel(taskRefToModel(r)))
	}
}

// TestTaskLinkConversion проверяет конвертацию связей задач.
func TestTaskLinkConversion(t *testing.T) {
	l := entity.TaskLink{TaskID: 1, LinkedTaskID: 2, LinkType: "depends"}
	if !reflect.DeepEqual(taskLinkFromModel(taskLinkToModel(l)), l) {
		t.Errorf("roundtrip link = %+v", taskLinkFromModel(taskLinkToModel(l)))
	}
}

// TestNoteConversion проверяет конвертацию заметки.
func TestNoteConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	n := entity.Note{ID: 6, ProjectID: 1, Title: "запуск", Content: "инструкция", CreatedAt: now, UpdatedAt: now}
	if !reflect.DeepEqual(noteFromModel(noteToModel(n)), n) {
		t.Errorf("roundtrip note = %+v", noteFromModel(noteToModel(n)))
	}
}

// TestReleaseConversion проверяет конвертацию релиза, включая nullable ReleasedAt.
func TestReleaseConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	released := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	r := entity.Release{ID: 8, ProjectID: 1, Version: "1.0.0", Description: "первый релиз", ReleasedAt: &released, CreatedAt: now}
	if !reflect.DeepEqual(releaseFromModel(releaseToModel(r)), r) {
		t.Errorf("roundtrip release = %+v", releaseFromModel(releaseToModel(r)))
	}
	// ReleasedAt = nil.
	r2 := entity.Release{ID: 9, ProjectID: 1, Version: "0.1"}
	if releaseFromModel(releaseToModel(r2)).ReleasedAt != nil {
		t.Errorf("ReleasedAt должен остаться nil: %+v", releaseFromModel(releaseToModel(r2)))
	}
}

// TestFileConversion проверяет конвертацию файла, включая nullable DecompositionID.
func TestFileConversion(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	decID := int64(4)
	f := entity.File{ID: 11, ProjectID: 1, DecompositionID: &decID, Name: "doc.txt", Content: []byte("hello"), CreatedAt: now}
	got := fileFromModel(fileToModel(f))
	if !reflect.DeepEqual(got, f) {
		t.Errorf("roundtrip file = %+v", got)
	}
	// Файл проекта (без декомпозиции).
	f2 := entity.File{ID: 12, ProjectID: 1, Name: "readme.txt", Content: []byte("readme")}
	got2 := fileFromModel(fileToModel(f2))
	if got2.DecompositionID != nil {
		t.Errorf("DecompositionID должен остаться nil: %+v", got2)
	}
	// Проверка структуры модели.
	var _ model.Files
}
