// Интеграционные тесты postgres-слоя: полный CRUD поверх внешнего
// PostgreSQL (docker-compose) с применёнными миграциями. Тестовая база
// leadhelper_test пересоздаётся в TestMain и переиспользуется всеми тестами.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"leadhelper/internal/model/entity"
	"leadhelper/internal/repository"

	"github.com/jackc/pgx/v5"
)

var (
	// testDB — общее подключение к тестовой базе leadhelper_test для всех тестов пакета.
	testDB *repository.DB
	// testCtx — общий контекст тестов.
	testCtx = context.Background()
)

// TestMain пересоздаёт тестовую базу leadhelper_test на внешнем PostgreSQL
// (docker-compose) и применяет миграции. Если PostgreSQL недоступен,
// тесты пропускаются (exit 0), а не падают.
func TestMain(m *testing.M) {
	baseDSN := os.Getenv("LEADHELPER_DSN")
	if baseDSN == "" {
		baseDSN = "postgres://leadhelper:leadhelper@127.0.0.1:5433/leadhelper?sslmode=disable"
	}
	testDSN, adminDSN, err := splitDSN(baseDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration tests: невалидный LEADHELPER_DSN: %v, тесты пропущены\n", err)
		os.Exit(0)
	}
	admin, err := pgx.Connect(context.Background(), adminDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration tests: PostgreSQL недоступен (%v), тесты пропущены\n", err)
		os.Exit(0)
	}
	// Обрываем живые соединения к тестовой базе и пересоздаём её начисто,
	// чтобы каждый прогон получал свежую схему после миграций.
	_, _ = admin.Exec(context.Background(),
		"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'leadhelper_test' AND pid <> pg_backend_pid()")
	if _, err := admin.Exec(context.Background(), "DROP DATABASE IF EXISTS leadhelper_test"); err != nil {
		fmt.Fprintf(os.Stderr, "integration tests: DROP DATABASE leadhelper_test: %v, тесты пропущены\n", err)
		admin.Close(context.Background())
		os.Exit(0)
	}
	if _, err := admin.Exec(context.Background(), "CREATE DATABASE leadhelper_test"); err != nil {
		fmt.Fprintf(os.Stderr, "integration tests: CREATE DATABASE leadhelper_test: %v, тесты пропущены\n", err)
		admin.Close(context.Background())
		os.Exit(0)
	}
	admin.Close(context.Background())

	db, err := repository.New(context.Background(), testDSN)
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration tests: подключение к leadhelper_test: %v, тесты пропущены\n", err)
		os.Exit(0)
	}
	testDB = db
	code := m.Run()
	db.Close()
	os.Exit(code)
}

// splitDSN строит две строки подключения из базовой DSN: тестовую базу
// (leadhelper_test) и администраторскую (база postgres для CREATE/DROP DATABASE).
func splitDSN(base string) (testDSN, adminDSN string, err error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", "", err
	}
	admin := *u
	admin.Path = "/postgres"
	test := *u
	test.Path = "/leadhelper_test"
	return test.String(), admin.String(), nil
}

// mustUser создаёт пользователя-владельца для тестов.
func mustUser(t *testing.T, login string) entity.User {
	t.Helper()
	u, err := NewUserRepository(testDB.SQL).Create(testCtx, entity.User{
		Login: login, PasswordHash: "hash-" + login, Name: login,
	})
	if err != nil {
		t.Fatalf("create user %s: %v", login, err)
	}
	return u
}

// mustProject создаёт проект-контейнер для тестов.
func mustProject(t *testing.T, ownerID int64, name string) entity.Project {
	t.Helper()
	p, err := NewProjectRepository(testDB.SQL).Create(testCtx, entity.Project{
		OwnerID: ownerID, Name: name, Description: "описание " + name,
	})
	if err != nil {
		t.Fatalf("create project %s: %v", name, err)
	}
	return p
}

// TestUserRepository покрывает CRUD пользователей и уникальный логин.
func TestUserRepository(t *testing.T) {
	repo := NewUserRepository(testDB.SQL)

	u, err := repo.Create(testCtx, entity.User{Login: "int-alice", PasswordHash: "h1", Name: "Алиса"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if u.ID == 0 || u.CreatedAt.IsZero() {
		t.Fatalf("ожидались ID и CreatedAt, получено %+v", u)
	}

	byLogin, err := repo.GetByLogin(testCtx, "int-alice")
	if err != nil {
		t.Fatalf("get by login: %v", err)
	}
	if byLogin.ID != u.ID {
		t.Fatalf("ID не совпал: %d != %d", byLogin.ID, u.ID)
	}

	byID, err := repo.GetByID(testCtx, u.ID)
	if err != nil || byID.Login != "int-alice" {
		t.Fatalf("get by id: %v %+v", err, byID)
	}

	_, err = repo.Create(testCtx, entity.User{Login: "int-alice", PasswordHash: "h2"})
	if !errors.Is(err, entity.ErrLoginTaken) {
		t.Fatalf("ожидался ErrLoginTaken, получено %v", err)
	}

	_, err = repo.GetByLogin(testCtx, "нет-такого")
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
	_, err = repo.GetByID(testCtx, 999999)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}

// TestProjectRepository покрывает CRUD проектов и выборку по владельцу.
func TestProjectRepository(t *testing.T) {
	repo := NewProjectRepository(testDB.SQL)
	owner := mustUser(t, "int-proj-owner")
	other := mustUser(t, "int-proj-other")

	p := mustProject(t, owner.ID, "Проект А")

	p.Name = "Проект А (обновлён)"
	p.Description = "новое описание"
	updated, err := repo.Update(testCtx, p)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != p.Name || updated.UpdatedAt.IsZero() {
		t.Fatalf("update не применился: %+v", updated)
	}

	mustProject(t, other.ID, "Чужой проект")
	list, err := repo.ListByOwner(testCtx, owner.ID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("ожидался ровно свой проект, получено %+v", list)
	}

	if err := repo.Delete(testCtx, p.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, p.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound после удаления, получено %v", err)
	}
}

// TestRepositoryRepository покрывает CRUD репозиториев проекта.
func TestRepositoryRepository(t *testing.T) {
	repo := NewRepositoryRepository(testDB.SQL)
	owner := mustUser(t, "int-repo-owner")
	p := mustProject(t, owner.ID, "Проект с репозиториями")

	r, err := repo.Create(testCtx, entity.Repository{OwnerID: owner.ID, ProjectIDs: []int64{p.ID}, Name: "backend", Description: "основной", Link: "https://git/backend"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.GetByID(testCtx, r.ID)
	if err != nil || got.Name != "backend" {
		t.Fatalf("get: %v %+v", err, got)
	}

	r.Description = "обновлено"
	if _, err := repo.Update(testCtx, r); err != nil {
		t.Fatalf("update: %v", err)
	}

	mustProject(t, owner.ID, "Второй")
	list, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}

	// Независимый репозиторий (без проектов) виден владельцу и остаётся
	// «своим» даже без привязки к проектам.
	indep, err := repo.Create(testCtx, entity.Repository{OwnerID: owner.ID, Name: "independent"})
	if err != nil {
		t.Fatalf("create independent: %v", err)
	}
	owned, err := repo.ListByOwner(testCtx, owner.ID)
	if err != nil {
		t.Fatalf("list by owner: %v", err)
	}
	found := false
	for _, item := range owned {
		if item.ID == indep.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("независимый репозиторий не найден в списке владельца: %+v", owned)
	}
	if len(indep.ProjectIDs) != 0 {
		t.Fatalf("независимый репозиторий не должен иметь проектов: %+v", indep)
	}

	if err := repo.Delete(testCtx, indep.ID); err != nil {
		t.Fatalf("delete independent: %v", err)
	}
	if err := repo.Delete(testCtx, r.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, r.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}

// TestBranchRepository покрывает CRUD веток репозитория.
func TestBranchRepository(t *testing.T) {
	repo := NewBranchRepository(testDB.SQL)
	owner := mustUser(t, "int-branch-owner")
	p := mustProject(t, owner.ID, "Проект с ветками")
	rep, err := NewRepositoryRepository(testDB.SQL).Create(testCtx, entity.Repository{OwnerID: owner.ID, ProjectIDs: []int64{p.ID}, Name: "git"})
	if err != nil {
		t.Fatalf("create repo: %v", err)
	}

	b, err := repo.Create(testCtx, entity.Branch{
		RepositoryID: rep.ID, Name: "feature/moderation",
		Purpose: "ручная модерация креативов", Link: "https://git/branch/1",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.GetByID(testCtx, b.ID)
	if err != nil || got.Purpose != b.Purpose {
		t.Fatalf("get: %v %+v", err, got)
	}

	b.Purpose = "обновлённое назначение"
	if _, err := repo.Update(testCtx, b); err != nil {
		t.Fatalf("update: %v", err)
	}

	list, err := repo.ListByRepository(testCtx, rep.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}

	byProj, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(byProj) != 1 || byProj[0].ID != b.ID {
		t.Fatalf("list by project: %v %+v", err, byProj)
	}

	if err := repo.Delete(testCtx, b.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestDecompositionRepository покрывает CRUD декомпозиций.
func TestDecompositionRepository(t *testing.T) {
	repo := NewDecompositionRepository(testDB.SQL)
	owner := mustUser(t, "int-decomp-owner")
	p := mustProject(t, owner.ID, "Проект с декомпозициями")

	d, err := repo.Create(testCtx, entity.Decomposition{ProjectID: p.ID, Title: "Модерация креативов", Description: "user story"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	d.Title = "Модерация креативов v2"
	if _, err := repo.Update(testCtx, d); err != nil {
		t.Fatalf("update: %v", err)
	}

	list, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(list) != 1 || list[0].Title != d.Title {
		t.Fatalf("list: %v %+v", err, list)
	}

	if err := repo.Delete(testCtx, d.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, d.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}

// TestTaskRepository покрывает задачи вместе со ссылками и связями.
func TestTaskRepository(t *testing.T) {
	repo := NewTaskRepository(testDB.SQL)
	owner := mustUser(t, "int-task-owner")
	p := mustProject(t, owner.ID, "Проект с задачами")
	dec, err := NewDecompositionRepository(testDB.SQL).Create(testCtx, entity.Decomposition{ProjectID: p.ID, Title: "Декомпозиция"})
	if err != nil {
		t.Fatalf("create decomp: %v", err)
	}
	start := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)

	t1, err := repo.Create(testCtx, entity.Task{
		DecompositionID: dec.ID, ProjectID: &p.ID,
		Title:       "[Постановка] Ручная модерация креативов",
		TaskType:    entity.TaskTypeRequirement,
		Description: "User story: как модератор...", Scope: "Действия в рамках текущей задачи",
		DOD: "Методы задокументированы", EstimateWork: 8, EstimateReview: 2,
		StartDate: &start,
		Refs: []entity.TaskRef{
			{Label: "Номер задачи", URL: "https://jira/IGR-294"},
			{Label: "Постановка", URL: "https://confluence/242398466"},
		},
	})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if t1.EstimateTotal() != 10 {
		t.Fatalf("итоговая оценка: %d", t1.EstimateTotal())
	}

	t2, err := repo.Create(testCtx, entity.Task{
		DecompositionID: dec.ID, Title: "[ММБ-бэк] Модификация таблицы creative",
		TaskType: entity.TaskTypeIDEV,
	})
	if err != nil {
		t.Fatalf("create task2: %v", err)
	}

	// Связь между задачами.
	t1.Links = []entity.TaskLink{{TaskID: t1.ID, LinkedTaskID: t2.ID, LinkType: "depends"}}
	if _, err := repo.Update(testCtx, t1); err != nil {
		t.Fatalf("update with link: %v", err)
	}

	got, err := repo.GetByID(testCtx, t1.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Refs) != 2 {
		t.Fatalf("ожидалось 2 ссылки, получено %d", len(got.Refs))
	}
	if len(got.Links) != 1 || got.Links[0].LinkedTaskID != t2.ID {
		t.Fatalf("ожидалась 1 связь, получено %+v", got.Links)
	}
	if got.StartDate == nil || !got.StartDate.Equal(start) {
		t.Fatalf("StartDate не сохранился: %v", got.StartDate)
	}

	list, err := repo.ListByDecomposition(testCtx, dec.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %v %+v", err, list)
	}

	// Обновление заменяет ссылки.
	got.Refs = []entity.TaskRef{{Label: "Списания", URL: "https://jira/IGR-644"}}
	if _, err := repo.Update(testCtx, got); err != nil {
		t.Fatalf("update refs: %v", err)
	}
	after, err := repo.GetByID(testCtx, t1.ID)
	if err != nil || len(after.Refs) != 1 || after.Refs[0].URL != "https://jira/IGR-644" {
		t.Fatalf("refs не обновились: %v %+v", err, after)
	}

	if err := repo.Delete(testCtx, t2.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, t2.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}

// TestNoteRepository покрывает CRUD заметок проекта.
func TestNoteRepository(t *testing.T) {
	repo := NewNoteRepository(testDB.SQL)
	owner := mustUser(t, "int-note-owner")
	p := mustProject(t, owner.ID, "Проект с заметками")

	n, err := repo.Create(testCtx, entity.Note{ProjectID: p.ID, Title: "Как запускать", Content: "go run ./cmd/leadhelper"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	n.Content = "обновлённая инструкция"
	if _, err := repo.Update(testCtx, n); err != nil {
		t.Fatalf("update: %v", err)
	}
	list, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(list) != 1 || list[0].Content != n.Content {
		t.Fatalf("list: %v %+v", err, list)
	}
	if err := repo.Delete(testCtx, n.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	// Заметка репозитория: отдельный владелец, список по репозиторию.
	rep, err := NewRepositoryRepository(testDB.SQL).Create(testCtx,
		entity.Repository{OwnerID: owner.ID, ProjectIDs: []int64{p.ID}, Name: "notes-repo"})
	if err != nil {
		t.Fatalf("create repo for note: %v", err)
	}
	rn, err := repo.Create(testCtx, entity.Note{
		RepositoryID: rep.ID, Title: "Запуск репозитория", Content: "go test ./...",
	})
	if err != nil {
		t.Fatalf("create repo note: %v", err)
	}
	if rn.RepositoryID != rep.ID || rn.ProjectID != 0 {
		t.Fatalf("заметка репозитория: %+v", rn)
	}
	repoNotes, err := repo.ListByRepository(testCtx, rep.ID)
	if err != nil || len(repoNotes) != 1 || repoNotes[0].Title != rn.Title {
		t.Fatalf("list by repository: %v %+v", err, repoNotes)
	}
	// Заметки проекта не должны попадать в список заметок репозитория.
	projectNotes, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(projectNotes) != 0 {
		t.Fatalf("list by project после заметки репозитория: %v %+v", err, projectNotes)
	}
	if err := repo.Delete(testCtx, rn.ID); err != nil {
		t.Fatalf("delete repo note: %v", err)
	}
}

// TestChecklistRepository покрывает CRUD пунктов чек-листа проекта
// («Действия в рамках текущей задачи» и «DOD»).
func TestChecklistRepository(t *testing.T) {
	repo := NewChecklistRepository(testDB.SQL)
	owner := mustUser(t, "int-checklist-owner")
	p := mustProject(t, owner.ID, "Проект с чек-листом")

	item, err := repo.Create(testCtx, entity.ChecklistItem{
		ProjectID: p.ID, Section: entity.ChecklistScope,
		Text: "Написать UT", Position: 0,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.GetByID(testCtx, item.ID)
	if err != nil || got.Text != "Написать UT" || got.Position != 0 || got.Section != entity.ChecklistScope {
		t.Fatalf("get: %v %+v", err, got)
	}

	item.Text = "Написать и поправить UT"
	item.Position = 1
	if _, err := repo.Update(testCtx, item); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err = repo.GetByID(testCtx, item.ID)
	if err != nil || got.Text != "Написать и поправить UT" || got.Position != 1 {
		t.Fatalf("get after update: %v %+v", err, got)
	}

	// Пункт секции DOD в том же проекте.
	dod, err := repo.Create(testCtx, entity.ChecklistItem{
		ProjectID: p.ID, Section: entity.ChecklistDOD,
		Text: "UT успешно проходят", Position: 0,
	})
	if err != nil {
		t.Fatalf("create dod: %v", err)
	}

	list, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("list: %v %+v", err, list)
	}

	if err := repo.Delete(testCtx, dod.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, dod.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}

// TestReleaseRepository покрывает CRUD релизов с необязательной датой.
func TestReleaseRepository(t *testing.T) {
	repo := NewReleaseRepository(testDB.SQL)
	owner := mustUser(t, "int-release-owner")
	p := mustProject(t, owner.ID, "Проект с релизами")

	r, err := repo.Create(testCtx, entity.Release{ProjectID: p.ID, Version: "1.0.0", Description: "первый релиз"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.ReleasedAt != nil {
		t.Fatalf("ожидалась nil-дата релиза, получено %v", r.ReleasedAt)
	}

	released := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	r.ReleasedAt = &released
	if _, err := repo.Update(testCtx, r); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err := repo.GetByID(testCtx, r.ID)
	if err != nil || got.ReleasedAt == nil || !got.ReleasedAt.Equal(released) {
		t.Fatalf("дата релиза не сохранилась: %v %+v", err, got)
	}

	list, err := repo.ListByProject(testCtx, p.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %+v", err, list)
	}
	if err := repo.Delete(testCtx, r.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

// TestFileRepository покрывает файлы проектов и декомпозиций (BYTEA).
func TestFileRepository(t *testing.T) {
	repo := NewFileRepository(testDB.SQL)
	owner := mustUser(t, "int-file-owner")
	p := mustProject(t, owner.ID, "Проект с файлами")
	dec, err := NewDecompositionRepository(testDB.SQL).Create(testCtx, entity.Decomposition{ProjectID: p.ID, Title: "Декомпозиция с файлом"})
	if err != nil {
		t.Fatalf("create decomp: %v", err)
	}

	content := []byte("hello leadhelper\x00\x01 binary")
	f, err := repo.Create(testCtx, entity.File{ProjectID: p.ID, Name: "notes.txt", Content: content})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	fd, err := repo.Create(testCtx, entity.File{ProjectID: p.ID, DecompositionID: &dec.ID, Name: "task.txt", Content: []byte("decomp")})
	if err != nil {
		t.Fatalf("create decomp file: %v", err)
	}

	got, err := repo.GetByID(testCtx, f.ID)
	if err != nil || string(got.Content) != string(content) {
		t.Fatalf("содержимое файла не совпало: %v %q", err, got.Content)
	}

	all, err := repo.ListByProject(testCtx, p.ID, nil)
	if err != nil || len(all) != 2 {
		t.Fatalf("list all: %v %+v", err, all)
	}
	only, err := repo.ListByProject(testCtx, p.ID, &dec.ID)
	if err != nil || len(only) != 1 || only[0].ID != fd.ID {
		t.Fatalf("list by decomp: %v %+v", err, only)
	}

	if err := repo.Delete(testCtx, f.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	_, err = repo.GetByID(testCtx, f.ID)
	if !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("ожидался ErrNotFound, получено %v", err)
	}
}
