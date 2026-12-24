package service

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"leadhelper/internal/model/entity"
)

// fakeUserRepo — тестовая реализация UserRepository в памяти.
type fakeUserRepo struct {
	users map[int64]entity.User
	next  int64
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[int64]entity.User{}}
}

func (f *fakeUserRepo) Create(_ context.Context, u entity.User) (entity.User, error) {
	for _, existing := range f.users {
		if existing.Login == u.Login {
			return entity.User{}, entity.ErrLoginTaken
		}
	}
	f.next++
	u.ID = f.next
	f.users[u.ID] = u
	return u, nil
}

func (f *fakeUserRepo) GetByLogin(_ context.Context, login string) (entity.User, error) {
	for _, u := range f.users {
		if u.Login == login {
			return u, nil
		}
	}
	return entity.User{}, entity.ErrNotFound
}

func (f *fakeUserRepo) GetByID(_ context.Context, id int64) (entity.User, error) {
	u, ok := f.users[id]
	if !ok {
		return entity.User{}, entity.ErrNotFound
	}
	return u, nil
}

// fakeProjectRepo — тестовая реализация ProjectRepository в памяти.
type fakeProjectRepo struct {
	projects map[int64]entity.Project
	next     int64
}

func newFakeProjectRepo() *fakeProjectRepo {
	return &fakeProjectRepo{projects: map[int64]entity.Project{}}
}

func (f *fakeProjectRepo) Create(_ context.Context, p entity.Project) (entity.Project, error) {
	f.next++
	p.ID = f.next
	f.projects[p.ID] = p
	return p, nil
}

func (f *fakeProjectRepo) GetByID(_ context.Context, id int64) (entity.Project, error) {
	p, ok := f.projects[id]
	if !ok {
		return entity.Project{}, entity.ErrNotFound
	}
	return p, nil
}

func (f *fakeProjectRepo) ListByOwner(_ context.Context, ownerID int64) ([]entity.Project, error) {
	var out []entity.Project
	for _, p := range f.projects {
		if p.OwnerID == ownerID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeProjectRepo) Update(_ context.Context, p entity.Project) (entity.Project, error) {
	if _, ok := f.projects[p.ID]; !ok {
		return entity.Project{}, entity.ErrNotFound
	}
	f.projects[p.ID] = p
	return p, nil
}

func (f *fakeProjectRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.projects[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.projects, id)
	return nil
}

// fakeDecompRepo — тестовая реализация DecompositionRepository в памяти.
type fakeDecompRepo struct {
	decomps map[int64]entity.Decomposition
	next    int64
}

func newFakeDecompRepo() *fakeDecompRepo {
	return &fakeDecompRepo{decomps: map[int64]entity.Decomposition{}}
}

func (f *fakeDecompRepo) Create(_ context.Context, d entity.Decomposition) (entity.Decomposition, error) {
	f.next++
	d.ID = f.next
	f.decomps[d.ID] = d
	return d, nil
}

func (f *fakeDecompRepo) GetByID(_ context.Context, id int64) (entity.Decomposition, error) {
	d, ok := f.decomps[id]
	if !ok {
		return entity.Decomposition{}, entity.ErrNotFound
	}
	return d, nil
}

func (f *fakeDecompRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Decomposition, error) {
	var out []entity.Decomposition
	for _, d := range f.decomps {
		if d.ProjectID == projectID {
			out = append(out, d)
		}
	}
	return out, nil
}

func (f *fakeDecompRepo) Update(_ context.Context, d entity.Decomposition) (entity.Decomposition, error) {
	if _, ok := f.decomps[d.ID]; !ok {
		return entity.Decomposition{}, entity.ErrNotFound
	}
	f.decomps[d.ID] = d
	return d, nil
}

func (f *fakeDecompRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.decomps[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.decomps, id)
	return nil
}

// fakeTaskRepo — тестовая реализация TaskRepository в памяти.
type fakeTaskRepo struct {
	tasks map[int64]entity.Task
	next  int64
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{tasks: map[int64]entity.Task{}}
}

func (f *fakeTaskRepo) Create(_ context.Context, t entity.Task) (entity.Task, error) {
	f.next++
	t.ID = f.next
	f.tasks[t.ID] = t
	return t, nil
}

func (f *fakeTaskRepo) GetByID(_ context.Context, id int64) (entity.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return entity.Task{}, entity.ErrNotFound
	}
	return t, nil
}

func (f *fakeTaskRepo) ListByDecomposition(_ context.Context, decompositionID int64) ([]entity.Task, error) {
	var out []entity.Task
	for _, t := range f.tasks {
		if t.DecompositionID == decompositionID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTaskRepo) Update(_ context.Context, t entity.Task) (entity.Task, error) {
	if _, ok := f.tasks[t.ID]; !ok {
		return entity.Task{}, entity.ErrNotFound
	}
	f.tasks[t.ID] = t
	return t, nil
}

func (f *fakeTaskRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.tasks[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.tasks, id)
	return nil
}

// hashPassword helper для тестов: bcrypt-хеш пароля.
func hashPassword(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	return string(h)
}

// TestAuthServiceRegister проверяет успешную регистрацию и выдачу токена.
func TestAuthServiceRegister(t *testing.T) {
	ctx := context.Background()
	users := newFakeUserRepo()
	svc := NewAuthService(users, "test-secret", time.Hour, 48*time.Hour)

	user, token, err := svc.Register(ctx, "alice", "secret123")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if user.Login != "alice" {
		t.Errorf("Login = %q, ожидалось alice", user.Login)
	}
	if user.PasswordHash == "" {
		t.Error("PasswordHash пуст")
	}
	id, err := svc.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if id != user.ID {
		t.Errorf("ParseToken ID = %d, ожидалось %d", id, user.ID)
	}
}

// TestAuthServiceRegisterInvalid проверяет валидацию логина и пароля.
func TestAuthServiceRegisterInvalid(t *testing.T) {
	ctx := context.Background()
	svc := NewAuthService(newFakeUserRepo(), "test-secret", time.Hour, 48*time.Hour)

	if _, _, err := svc.Register(ctx, "ab", "secret123"); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("короткий логин: err = %v, ожидалось ErrInvalidInput", err)
	}
	if _, _, err := svc.Register(ctx, "alice", "123"); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("короткий пароль: err = %v, ожидалось ErrInvalidInput", err)
	}
}

// TestAuthServiceRegisterDuplicate проверяет, что повторный логин
// возвращает ErrLoginTaken.
func TestAuthServiceRegisterDuplicate(t *testing.T) {
	ctx := context.Background()
	svc := NewAuthService(newFakeUserRepo(), "test-secret", time.Hour, 48*time.Hour)

	if _, _, err := svc.Register(ctx, "alice", "secret123"); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if _, _, err := svc.Register(ctx, "alice", "secret123"); !errors.Is(err, entity.ErrLoginTaken) {
		t.Errorf("err = %v, ожидалось ErrLoginTaken", err)
	}
}

// TestAuthServiceLogin проверяет вход: успех, неверный пароль,
// неизвестный логин.
func TestAuthServiceLogin(t *testing.T) {
	ctx := context.Background()
	users := newFakeUserRepo()
	users.users[1] = entity.User{
		ID:           1,
		Login:        "alice",
		PasswordHash: hashPassword(t, "secret123"),
		Name:         "alice",
	}
	svc := NewAuthService(users, "test-secret", time.Hour, 48*time.Hour)

	user, token, err := svc.Login(ctx, "alice", "secret123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.ID != 1 || token == "" {
		t.Errorf("user = %+v, token = %q", user, token)
	}

	if _, _, err := svc.Login(ctx, "alice", "wrong"); !errors.Is(err, entity.ErrInvalidCredentials) {
		t.Errorf("неверный пароль: err = %v, ожидалось ErrInvalidCredentials", err)
	}
	if _, _, err := svc.Login(ctx, "bob", "secret123"); !errors.Is(err, entity.ErrInvalidCredentials) {
		t.Errorf("неизвестный логин: err = %v, ожидалось ErrInvalidCredentials", err)
	}
}

// TestAuthServiceParseToken проверяет разбор токенов: мусор и чужой секрет.
func TestAuthServiceParseToken(t *testing.T) {
	svc := NewAuthService(newFakeUserRepo(), "test-secret", time.Hour, 48*time.Hour)

	if _, err := svc.ParseToken("garbage"); err == nil {
		t.Error("мусорный токен должен приводить к ошибке")
	}

	other := NewAuthService(newFakeUserRepo(), "other-secret", time.Hour, 48*time.Hour)
	token, err := other.GenerateToken(7, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	if _, err := svc.ParseToken(token); err == nil {
		t.Error("токен, подписанный другим секретом, должен приводить к ошибке")
	}
}

// TestAuthServiceUser проверяет получение пользователя по ID.
func TestAuthServiceUser(t *testing.T) {
	ctx := context.Background()
	users := newFakeUserRepo()
	users.users[1] = entity.User{ID: 1, Login: "alice"}
	svc := NewAuthService(users, "test-secret", time.Hour, 48*time.Hour)

	user, err := svc.User(ctx, 1)
	if err != nil || user.Login != "alice" {
		t.Errorf("User(1) = %+v, err = %v", user, err)
	}
	if _, err := svc.User(ctx, 999); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("User(999): err = %v, ожидалось ErrNotFound", err)
	}
}

// TestProjectServiceCreateInvalid проверяет валидацию названия проекта.
func TestProjectServiceCreateInvalid(t *testing.T) {
	ctx := context.Background()
	svc := NewProjectService(newFakeProjectRepo())
	if _, err := svc.Create(ctx, 1, "", "описание", ""); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("err = %v, ожидалось ErrInvalidInput", err)
	}
}

// TestProjectServiceCRUD проверяет полный жизненный цикл проекта
// и проверки владения.
func TestProjectServiceCRUD(t *testing.T) {
	ctx := context.Background()
	repo := newFakeProjectRepo()
	svc := NewProjectService(repo)

	p, err := svc.Create(ctx, 1, "Проект", "описание", "")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.OwnerID != 1 || p.ID == 0 {
		t.Errorf("проект = %+v", p)
	}

	got, err := svc.Get(ctx, 1, p.ID)
	if err != nil || got.Name != "Проект" {
		t.Errorf("Get = %+v, err = %v", got, err)
	}
	if _, err := svc.Get(ctx, 2, p.ID); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужой проект: err = %v, ожидалось ErrForbidden", err)
	}
	if _, err := svc.Get(ctx, 1, 999); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("нет проекта: err = %v, ожидалось ErrNotFound", err)
	}

	list, err := svc.List(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Errorf("List(1) = %+v, err = %v", list, err)
	}
	list, err = svc.List(ctx, 2)
	if err != nil || len(list) != 0 {
		t.Errorf("List(2) = %+v, err = %v", list, err)
	}

	upd, err := svc.Update(ctx, 1, p.ID, "Новое имя", "", "")
	if err != nil || upd.Name != "Новое имя" {
		t.Errorf("Update = %+v, err = %v", upd, err)
	}
	if _, err := svc.Update(ctx, 1, p.ID, "", "", ""); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("пустое имя при Update: err = %v, ожидалось ErrInvalidInput", err)
	}

	if err := svc.Delete(ctx, 2, p.ID); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужое удаление: err = %v, ожидалось ErrForbidden", err)
	}
	if err := svc.Delete(ctx, 1, p.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, 1, p.ID); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("после удаления: err = %v, ожидалось ErrNotFound", err)
	}
}

// taskFixture готовит сервис задач с проектами и декомпозициями.
func taskFixture(t *testing.T) (*TaskService, *fakeProjectRepo, *fakeDecompRepo, *fakeTaskRepo) {
	t.Helper()
	projects := newFakeProjectRepo()
	projects.projects[1] = entity.Project{ID: 1, OwnerID: 1, Name: "P"}
	projects.projects[2] = entity.Project{ID: 2, OwnerID: 2, Name: "Q"}
	decomps := newFakeDecompRepo()
	decomps.decomps[1] = entity.Decomposition{ID: 1, ProjectID: 1, Title: "D1"}
	tasks := newFakeTaskRepo()
	svc := NewTaskService(tasks, decomps, projects, newFakeRepoRepo(), newFakeBranchRepo(), newFakeLabelRepo())
	return svc, projects, decomps, tasks
}

// TestTaskServiceDefaults проверяет значения по умолчанию задачи:
// тип IDEV, дата начала сегодня, тип связи depends.
func TestTaskServiceDefaults(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := taskFixture(t)

	task, err := svc.Create(ctx, 1, 1, entity.Task{
		Title: "задача",
		Links: []entity.TaskLink{{LinkedTaskID: 5}},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if task.TaskType != entity.TaskTypeIDEV {
		t.Errorf("TaskType = %q, ожидалось IDEV", task.TaskType)
	}
	if task.StartDate == nil {
		t.Error("StartDate должен быть задан (сегодня)")
	}
	if task.DecompositionID != 1 {
		t.Errorf("DecompositionID = %d, ожидалось 1", task.DecompositionID)
	}
	if len(task.Links) != 1 || task.Links[0].LinkType != "depends" {
		t.Errorf("Links = %+v, ожидался LinkType=depends", task.Links)
	}
}

// TestTaskServiceValidation проверяет валидацию обязательных полей
// и ссылок задачи.
func TestTaskServiceValidation(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := taskFixture(t)

	if _, err := svc.Create(ctx, 1, 1, entity.Task{}); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("пустой Title: err = %v, ожидалось ErrInvalidInput", err)
	}
	if _, err := svc.Create(ctx, 1, 1, entity.Task{
		Title: "t",
		Refs:  []entity.TaskRef{{Label: "Постановка", URL: ""}},
	}); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("ref без URL: err = %v, ожидалось ErrInvalidInput", err)
	}
	if _, err := svc.Create(ctx, 1, 1, entity.Task{
		Title: "t",
		Links: []entity.TaskLink{{LinkedTaskID: 0}},
	}); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("связь с нулевым ID: err = %v, ожидалось ErrInvalidInput", err)
	}
}

// TestTaskServiceSelfLink проверяет запрет связи задачи с самой собой.
func TestTaskServiceSelfLink(t *testing.T) {
	ctx := context.Background()
	svc, _, _, tasks := taskFixture(t)
	tasks.tasks[10] = entity.Task{ID: 10, DecompositionID: 1, Title: "t"}

	_, err := svc.Update(ctx, 1, 10, entity.Task{
		Title: "t",
		Links: []entity.TaskLink{{LinkedTaskID: 10}},
	})
	if !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("err = %v, ожидалось ErrInvalidInput", err)
	}
}

// TestTaskServiceForbidden проверяет цепочку владения задачами:
// декомпозиция → проект → пользователь.
func TestTaskServiceForbidden(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := taskFixture(t)

	if _, err := svc.Create(ctx, 2, 1, entity.Task{Title: "t"}); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужая декомпозиция Create: err = %v, ожидалось ErrForbidden", err)
	}
	if _, err := svc.List(ctx, 2, 1); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужая декомпозиция List: err = %v, ожидалось ErrForbidden", err)
	}
}

// TestTaskServiceExportFile проверяет экспорт задачи в файл Markdown:
// имя файла, заголовок, даты и полное описание в содержимом.
func TestTaskServiceExportFile(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := taskFixture(t)
	end := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	task, err := svc.Create(ctx, 1, 1, entity.Task{
		Title: "Task A", TaskType: entity.TaskTypeRequirement,
		EndDate: &end, EstimateWork: 4, EstimateReview: 2,
		Scope: "Сделать", DOD: "Готово",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	filename, content, err := svc.ExportFile(ctx, 1, task.ID)
	if err != nil {
		t.Fatalf("ExportFile: %v", err)
	}
	if !strings.Contains(filename, fmt.Sprintf("task-%d", task.ID)) || !strings.HasSuffix(filename, ".md") {
		t.Errorf("filename = %q, ожидалось task-<id>-*.md", filename)
	}
	for _, want := range []string{"# Task A", "**Тип задачи:** Requirement", "**Дата окончания:** 25.12.2026", "Дата начала:", "Estimate work:", "{+}*Действия в рамках текущей задачи*{+}:", "{+}*DOD*{+}:"} {
		if !strings.Contains(content, want) {
			t.Errorf("content не содержит %q", want)
		}
	}
	// Чужая задача — ErrForbidden.
	if _, _, err := svc.ExportFile(ctx, 2, task.ID); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужая задача: err = %v, ожидалось ErrForbidden", err)
	}
	// Несуществующая задача — ErrNotFound.
	if _, _, err := svc.ExportFile(ctx, 1, 999); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("несуществующая: err = %v, ожидалось ErrNotFound", err)
	}
}

// TestExportFilename проверяет формирование имени файла экспорта.
func TestExportFilename(t *testing.T) {
	if got := exportFilename(entity.Task{ID: 7, Title: "My Task"}); got != "task-7-my-task.md" {
		t.Errorf("got = %q", got)
	}
	if got := exportFilename(entity.Task{ID: 8, Title: "Привет мир"}); got != "task-8.md" {
		t.Errorf("got = %q", got)
	}
}

// fakeRepoRepo — тестовая реализация RepositoryRepository в памяти.
// owners связывает проект с владельцем и используется в ListByOwner.
type fakeRepoRepo struct {
	repos  map[int64]entity.Repository
	next   int64
	owners map[int64]int64 // projectID -> ownerID
}

func newFakeRepoRepo() *fakeRepoRepo {
	return &fakeRepoRepo{repos: map[int64]entity.Repository{}, owners: map[int64]int64{}}
}

func (f *fakeRepoRepo) Create(_ context.Context, r entity.Repository) (entity.Repository, error) {
	f.next++
	r.ID = f.next
	f.repos[r.ID] = r
	return r, nil
}

func (f *fakeRepoRepo) GetByID(_ context.Context, id int64) (entity.Repository, error) {
	r, ok := f.repos[id]
	if !ok {
		return entity.Repository{}, entity.ErrNotFound
	}
	return r, nil
}

func (f *fakeRepoRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Repository, error) {
	var out []entity.Repository
	for _, r := range f.repos {
		for _, pid := range r.ProjectIDs {
			if pid == projectID {
				out = append(out, r)
				break
			}
		}
	}
	return out, nil
}

func (f *fakeRepoRepo) ListByOwner(_ context.Context, ownerID int64) ([]entity.Repository, error) {
	var out []entity.Repository
	for _, r := range f.repos {
		for _, pid := range r.ProjectIDs {
			if f.owners[pid] == ownerID {
				out = append(out, r)
				break
			}
		}
	}
	return out, nil
}

func (f *fakeRepoRepo) Update(_ context.Context, r entity.Repository) (entity.Repository, error) {
	if _, ok := f.repos[r.ID]; !ok {
		return entity.Repository{}, entity.ErrNotFound
	}
	f.repos[r.ID] = r
	return r, nil
}

func (f *fakeRepoRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.repos[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.repos, id)
	return nil
}

// fakeBranchRepo — тестовая реализация BranchRepository в памяти.
// repoProjects связывает репозиторий с проектами (many-to-many) и
// используется в ListByProject.
type fakeBranchRepo struct {
	branches     map[int64]entity.Branch
	next         int64
	repoProjects map[int64][]int64 // repositoryID -> projectIDs
}

func newFakeBranchRepo() *fakeBranchRepo {
	return &fakeBranchRepo{branches: map[int64]entity.Branch{}, repoProjects: map[int64][]int64{}}
}

func (f *fakeBranchRepo) Create(_ context.Context, b entity.Branch) (entity.Branch, error) {
	f.next++
	b.ID = f.next
	f.branches[b.ID] = b
	return b, nil
}

func (f *fakeBranchRepo) GetByID(_ context.Context, id int64) (entity.Branch, error) {
	b, ok := f.branches[id]
	if !ok {
		return entity.Branch{}, entity.ErrNotFound
	}
	return b, nil
}

func (f *fakeBranchRepo) ListByRepository(_ context.Context, repositoryID int64) ([]entity.Branch, error) {
	var out []entity.Branch
	for _, b := range f.branches {
		if b.RepositoryID == repositoryID {
			out = append(out, b)
		}
	}
	return out, nil
}

func (f *fakeBranchRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Branch, error) {
	var out []entity.Branch
	for _, b := range f.branches {
		for _, pid := range f.repoProjects[b.RepositoryID] {
			if pid == projectID {
				out = append(out, b)
				break
			}
		}
	}
	return out, nil
}

func (f *fakeBranchRepo) Update(_ context.Context, b entity.Branch) (entity.Branch, error) {
	if _, ok := f.branches[b.ID]; !ok {
		return entity.Branch{}, entity.ErrNotFound
	}
	f.branches[b.ID] = b
	return b, nil
}

func (f *fakeBranchRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.branches[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.branches, id)
	return nil
}

// fakeNoteRepo — тестовая реализация NoteRepository в памяти.
type fakeNoteRepo struct {
	notes map[int64]entity.Note
	next  int64
}

func newFakeNoteRepo() *fakeNoteRepo {
	return &fakeNoteRepo{notes: map[int64]entity.Note{}}
}

func (f *fakeNoteRepo) Create(_ context.Context, n entity.Note) (entity.Note, error) {
	f.next++
	n.ID = f.next
	f.notes[n.ID] = n
	return n, nil
}

func (f *fakeNoteRepo) GetByID(_ context.Context, id int64) (entity.Note, error) {
	n, ok := f.notes[id]
	if !ok {
		return entity.Note{}, entity.ErrNotFound
	}
	return n, nil
}

func (f *fakeNoteRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Note, error) {
	var out []entity.Note
	for _, n := range f.notes {
		if n.ProjectID == projectID {
			out = append(out, n)
		}
	}
	return out, nil
}

func (f *fakeNoteRepo) ListByRepository(_ context.Context, repositoryID int64) ([]entity.Note, error) {
	var out []entity.Note
	for _, n := range f.notes {
		if n.RepositoryID == repositoryID {
			out = append(out, n)
		}
	}
	return out, nil
}

func (f *fakeNoteRepo) Update(_ context.Context, n entity.Note) (entity.Note, error) {
	if _, ok := f.notes[n.ID]; !ok {
		return entity.Note{}, entity.ErrNotFound
	}
	f.notes[n.ID] = n
	return n, nil
}

func (f *fakeNoteRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.notes[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.notes, id)
	return nil
}

// fakeLabelRepo — тестовая реализация LabelRepository в памяти.
type fakeLabelRepo struct {
	labels map[int64]entity.Label
	next   int64
}

func newFakeLabelRepo() *fakeLabelRepo {
	return &fakeLabelRepo{labels: map[int64]entity.Label{}}
}

func (f *fakeLabelRepo) Create(_ context.Context, l entity.Label) (entity.Label, error) {
	f.next++
	l.ID = f.next
	f.labels[l.ID] = l
	return l, nil
}

func (f *fakeLabelRepo) GetByID(_ context.Context, id int64) (entity.Label, error) {
	l, ok := f.labels[id]
	if !ok {
		return entity.Label{}, entity.ErrNotFound
	}
	return l, nil
}

func (f *fakeLabelRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Label, error) {
	var out []entity.Label
	for _, l := range f.labels {
		if l.ProjectID == projectID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeLabelRepo) Update(_ context.Context, l entity.Label) (entity.Label, error) {
	if _, ok := f.labels[l.ID]; !ok {
		return entity.Label{}, entity.ErrNotFound
	}
	f.labels[l.ID] = l
	return l, nil
}

func (f *fakeLabelRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.labels[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.labels, id)
	return nil
}

// fakeChecklistRepo — тестовая реализация ChecklistRepository в памяти.
type fakeChecklistRepo struct {
	items map[int64]entity.ChecklistItem
	next  int64
}

func newFakeChecklistRepo() *fakeChecklistRepo {
	return &fakeChecklistRepo{items: map[int64]entity.ChecklistItem{}}
}

func (f *fakeChecklistRepo) Create(_ context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error) {
	f.next++
	item.ID = f.next
	f.items[item.ID] = item
	return item, nil
}

func (f *fakeChecklistRepo) GetByID(_ context.Context, id int64) (entity.ChecklistItem, error) {
	item, ok := f.items[id]
	if !ok {
		return entity.ChecklistItem{}, entity.ErrNotFound
	}
	return item, nil
}

func (f *fakeChecklistRepo) ListByProject(_ context.Context, projectID int64) ([]entity.ChecklistItem, error) {
	var out []entity.ChecklistItem
	for _, item := range f.items {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (f *fakeChecklistRepo) Update(_ context.Context, item entity.ChecklistItem) (entity.ChecklistItem, error) {
	if _, ok := f.items[item.ID]; !ok {
		return entity.ChecklistItem{}, entity.ErrNotFound
	}
	f.items[item.ID] = item
	return item, nil
}

func (f *fakeChecklistRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.items[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.items, id)
	return nil
}

// fakeReleaseRepo — тестовая реализация ReleaseRepository в памяти.
type fakeReleaseRepo struct {
	releases map[int64]entity.Release
	next     int64
}

func newFakeReleaseRepo() *fakeReleaseRepo {
	return &fakeReleaseRepo{releases: map[int64]entity.Release{}}
}

func (f *fakeReleaseRepo) Create(_ context.Context, r entity.Release) (entity.Release, error) {
	f.next++
	r.ID = f.next
	f.releases[r.ID] = r
	return r, nil
}

func (f *fakeReleaseRepo) GetByID(_ context.Context, id int64) (entity.Release, error) {
	r, ok := f.releases[id]
	if !ok {
		return entity.Release{}, entity.ErrNotFound
	}
	return r, nil
}

func (f *fakeReleaseRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Release, error) {
	var out []entity.Release
	for _, r := range f.releases {
		if r.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeReleaseRepo) Update(_ context.Context, r entity.Release) (entity.Release, error) {
	if _, ok := f.releases[r.ID]; !ok {
		return entity.Release{}, entity.ErrNotFound
	}
	f.releases[r.ID] = r
	return r, nil
}

func (f *fakeReleaseRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.releases[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.releases, id)
	return nil
}

// fakeFileRepo — тестовая реализация FileRepository в памяти.
type fakeFileRepo struct {
	files map[int64]entity.File
	next  int64
}

func newFakeFileRepo() *fakeFileRepo {
	return &fakeFileRepo{files: map[int64]entity.File{}}
}

func (f *fakeFileRepo) Create(_ context.Context, file entity.File) (entity.File, error) {
	f.next++
	file.ID = f.next
	f.files[file.ID] = file
	return file, nil
}

func (f *fakeFileRepo) GetByID(_ context.Context, id int64) (entity.File, error) {
	file, ok := f.files[id]
	if !ok {
		return entity.File{}, entity.ErrNotFound
	}
	return file, nil
}

func (f *fakeFileRepo) ListByProject(_ context.Context, projectID int64, decompositionID *int64) ([]entity.File, error) {
	var out []entity.File
	for _, file := range f.files {
		if file.ProjectID != projectID {
			continue
		}
		if decompositionID != nil {
			if file.DecompositionID == nil || *file.DecompositionID != *decompositionID {
				continue
			}
		}
		out = append(out, file)
	}
	return out, nil
}

func (f *fakeFileRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.files[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.files, id)
	return nil
}

// testSetup — общий набор хранилищ и данных для тестов сервисов.
type testSetup struct {
	projectID      int64
	otherProjectID int64
	repoID         int64
	branchID       int64
	decID          int64

	projects   *fakeProjectRepo
	repos      *fakeRepoRepo
	branches   *fakeBranchRepo
	decomps    *fakeDecompRepo
	tasks      *fakeTaskRepo
	labels     *fakeLabelRepo
	notes      *fakeNoteRepo
	checklists *fakeChecklistRepo
	releases   *fakeReleaseRepo
	files      *fakeFileRepo
}

// newTestSetup создаёт хранилища и заполняет базовые данные: проект
// владельца 1, чужой проект владельца 2, репозиторий, ветку и
// декомпозицию.
func newTestSetup(t *testing.T) *testSetup {
	t.Helper()
	ctx := context.Background()
	s := &testSetup{
		projects:   newFakeProjectRepo(),
		repos:      newFakeRepoRepo(),
		branches:   newFakeBranchRepo(),
		decomps:    newFakeDecompRepo(),
		tasks:      newFakeTaskRepo(),
		labels:     newFakeLabelRepo(),
		notes:      newFakeNoteRepo(),
		checklists: newFakeChecklistRepo(),
		releases:   newFakeReleaseRepo(),
		files:      newFakeFileRepo(),
	}
	p, err := s.projects.Create(ctx, entity.Project{OwnerID: 1, Name: "Проект"})
	if err != nil {
		t.Fatalf("создание проекта: %v", err)
	}
	s.projectID = p.ID
	s.repos.owners[p.ID] = 1
	other, err := s.projects.Create(ctx, entity.Project{OwnerID: 2, Name: "Чужой"})
	if err != nil {
		t.Fatalf("создание чужого проекта: %v", err)
	}
	s.otherProjectID = other.ID
	r, err := s.repos.Create(ctx, entity.Repository{Name: "R", ProjectIDs: []int64{p.ID}})
	if err != nil {
		t.Fatalf("создание репозитория: %v", err)
	}
	s.repoID = r.ID
	s.branches.repoProjects[r.ID] = []int64{p.ID}
	b, err := s.branches.Create(ctx, entity.Branch{RepositoryID: r.ID, Name: "main"})
	if err != nil {
		t.Fatalf("создание ветки: %v", err)
	}
	s.branchID = b.ID
	d, err := s.decomps.Create(ctx, entity.Decomposition{ProjectID: p.ID, Title: "Декомпозиция"})
	if err != nil {
		t.Fatalf("создание декомпозиции: %v", err)
	}
	s.decID = d.ID
	return s
}

// TestRepositoryServiceCRUD проверяет полный CRUD репозиториев: создание,
// списки (владельца и проекта), получение, переименование, удаление и
// ошибки доступа.
func TestRepositoryServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewRepositoryService(s.repos, s.projects)

	r, err := svc.Create(ctx, 1, "новый-repo", "описание", "https://git/new-repo", []int64{s.projectID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if r.Name != "новый-repo" {
		t.Fatalf("имя репозитория = %q", r.Name)
	}

	owned, err := svc.ListOwned(ctx, 1)
	if err != nil {
		t.Fatalf("ListOwned: %v", err)
	}
	if len(owned) != 2 {
		t.Fatalf("ListOwned: ожидалось 2, получено %d", len(owned))
	}

	byProject, err := svc.ListByProject(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("ListByProject: %v", err)
	}
	if len(byProject) != 2 {
		t.Fatalf("ListByProject: ожидалось 2, получено %d", len(byProject))
	}

	got, err := svc.Get(ctx, 1, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Link != "https://git/new-repo" {
		t.Fatalf("ссылка = %q", got.Link)
	}

	updated, err := svc.Update(ctx, 1, r.ID, "переименован", "", "", []int64{s.projectID})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "переименован" {
		t.Fatalf("имя после обновления = %q", updated.Name)
	}

	if err := svc.Delete(ctx, 1, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, 1, r.ID); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("Get после удаления: ожидался ErrNotFound, получено %v", err)
	}

	if _, err := svc.Create(ctx, 1, "x", "", "", []int64{s.otherProjectID}); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, "", "", "", []int64{s.projectID}); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустое имя: ожидался ErrInvalidInput, получено %v", err)
	}

	// Репо-сирота без связанных проектов недоступен никому.
	s.repos.repos[999] = entity.Repository{ID: 999, Name: "сирота"}
	if _, err := svc.Get(ctx, 1, 999); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("репо-сирота: ожидался ErrForbidden, получено %v", err)
	}

	// Репо с несколькими проектами одного владельца возвращается один раз.
	p3, err := s.projects.Create(ctx, entity.Project{OwnerID: 1, Name: "Ещё"})
	if err != nil {
		t.Fatalf("создание проекта: %v", err)
	}
	s.repos.owners[p3.ID] = 1
	s.repos.repos[1000] = entity.Repository{ID: 1000, Name: "мульти", ProjectIDs: []int64{s.projectID, p3.ID}}
	owned, err = svc.ListOwned(ctx, 1)
	if err != nil {
		t.Fatalf("ListOwned: %v", err)
	}
	count := 0
	for _, repo := range owned {
		if repo.ID == 1000 {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("мульти-репо встречается %d раз (ожидалось 1)", count)
	}
}

// TestBranchServiceCRUD проверяет CRUD веток: создание с репозиторием,
// списки, перенос между репозиториями и ошибки доступа.
func TestBranchServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewBranchService(s.branches, s.repos, s.projects)

	b, err := svc.Create(ctx, 1, s.repoID, "feature", "назначение", "https://git/f")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if b.RepositoryID != s.repoID {
		t.Fatalf("RepositoryID = %d (ожидалось %d)", b.RepositoryID, s.repoID)
	}

	byProject, err := svc.ListByProject(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("ListByProject: %v", err)
	}
	if len(byProject) != 2 {
		t.Fatalf("ListByProject: ожидалось 2 (main + feature), получено %d", len(byProject))
	}

	byRepo, err := svc.ListByRepository(ctx, 1, s.repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(byRepo) != 2 {
		t.Fatalf("ListByRepository: ожидалось 2, получено %d", len(byRepo))
	}

	got, err := svc.Get(ctx, 1, b.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "feature" {
		t.Fatalf("имя ветки = %q", got.Name)
	}

	// Обновление без переноса сохраняет репозиторий.
	upd, err := svc.Update(ctx, 1, b.ID, "переименована", "", "", nil)
	if err != nil {
		t.Fatalf("Update(nil): %v", err)
	}
	if upd.RepositoryID != s.repoID {
		t.Fatalf("RepositoryID после обновления без переноса = %d", upd.RepositoryID)
	}

	// Перенос в другой репозиторий того же проекта.
	other, err := s.repos.Create(ctx, entity.Repository{Name: "R2", ProjectIDs: []int64{s.projectID}})
	if err != nil {
		t.Fatalf("создание репозитория: %v", err)
	}
	s.branches.repoProjects[other.ID] = []int64{s.projectID}
	moved, err := svc.Update(ctx, 1, b.ID, "перенесена", "", "", &other.ID)
	if err != nil {
		t.Fatalf("Update(перенос): %v", err)
	}
	if moved.RepositoryID != other.ID {
		t.Fatalf("RepositoryID после переноса = %d (ожидалось %d)", moved.RepositoryID, other.ID)
	}

	// Чужой репозиторий.
	foreign, err := s.repos.Create(ctx, entity.Repository{Name: "F", ProjectIDs: []int64{s.otherProjectID}})
	if err != nil {
		t.Fatalf("создание чужого репозитория: %v", err)
	}
	if _, err := svc.Create(ctx, 1, foreign.ID, "x", "", ""); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой репозиторий: ожидался ErrForbidden, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.repoID, "", "", ""); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустое имя: ожидался ErrInvalidInput, получено %v", err)
	}
	if _, err := svc.ListByProject(ctx, 2, s.projectID); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой пользователь: ожидался ErrForbidden, получено %v", err)
	}
}

// TestDecompositionServiceFull проверяет полный CRUD декомпозиций.
func TestDecompositionServiceFull(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewDecompositionService(s.decomps, s.projects, s.tasks, s.repos, s.labels, s.branches)

	d, err := svc.Create(ctx, 1, s.projectID, "новая", "описание")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	list, err := svc.List(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List: ожидалось 2, получено %d", len(list))
	}
	got, err := svc.Get(ctx, 1, s.projectID, d.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "новая" {
		t.Fatalf("заголовок = %q", got.Title)
	}
	upd, err := svc.Update(ctx, 1, s.projectID, d.ID, "обновлённая", "")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.Title != "обновлённая" {
		t.Fatalf("заголовок после обновления = %q", upd.Title)
	}
	if err := svc.Delete(ctx, 1, s.projectID, d.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Get(ctx, 1, s.projectID, d.ID); !errors.Is(err, entity.ErrNotFound) {
		t.Fatalf("Get после удаления: ожидался ErrNotFound, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.otherProjectID, "x", ""); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
}

// TestNoteServiceCRUD проверяет заметки проектов и репозиториев: создание,
// раздельные списки, обновление, удаление и ошибки.
func TestNoteServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewNoteService(s.notes, s.projects, s.repos)

	n, err := svc.Create(ctx, 1, s.projectID, "запуск", "инструкция")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	rn, err := svc.CreateRepoNote(ctx, 1, s.repoID, "заметка репозитория", "про запуск")
	if err != nil {
		t.Fatalf("CreateRepoNote: %v", err)
	}
	if rn.RepositoryID != s.repoID || rn.ProjectID != 0 {
		t.Fatalf("владелец заметки репозитория: ProjectID=%d RepositoryID=%d", rn.ProjectID, rn.RepositoryID)
	}

	list, err := svc.List(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("список проекта: ожидалось 1 (заметка репозитория не входит), получено %d", len(list))
	}

	repoNotes, err := svc.ListByRepository(ctx, 1, s.repoID)
	if err != nil {
		t.Fatalf("ListByRepository: %v", err)
	}
	if len(repoNotes) != 1 {
		t.Fatalf("список репозитория: ожидалось 1, получено %d", len(repoNotes))
	}

	got, err := svc.Get(ctx, 1, n.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "запуск" {
		t.Fatalf("заголовок = %q", got.Title)
	}
	upd, err := svc.Update(ctx, 1, n.ID, "обновлено", "текст")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.Title != "обновлено" {
		t.Fatalf("заголовок после обновления = %q", upd.Title)
	}
	if err := svc.Delete(ctx, 1, n.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := svc.Create(ctx, 1, s.otherProjectID, "x", ""); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.projectID, "", ""); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустой заголовок: ожидался ErrInvalidInput, получено %v", err)
	}
	foreign, err := s.repos.Create(ctx, entity.Repository{Name: "F", ProjectIDs: []int64{s.otherProjectID}})
	if err != nil {
		t.Fatalf("создание чужого репозитория: %v", err)
	}
	if _, err := svc.CreateRepoNote(ctx, 1, foreign.ID, "x", ""); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой репозиторий: ожидался ErrForbidden, получено %v", err)
	}
}

// TestNoteExport проверяет экспорт заметок проектов и репозиториев в
// Markdown-файлы.
func TestNoteExport(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewNoteService(s.notes, s.projects, s.repos)

	if _, err := svc.Create(ctx, 1, s.projectID, "запуск", "инструкция"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.CreateRepoNote(ctx, 1, s.repoID, "заметка репозитория", "про запуск"); err != nil {
		t.Fatalf("CreateRepoNote: %v", err)
	}

	fname, md, err := svc.ExportProjectNotes(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("ExportProjectNotes: %v", err)
	}
	if want := fmt.Sprintf("notes-project-%d.md", s.projectID); fname != want {
		t.Fatalf("имя файла = %q (ожидалось %q)", fname, want)
	}
	if !strings.Contains(md, "Заметки проекта") || !strings.Contains(md, "запуск") {
		t.Fatalf("содержимое экспорта проекта неполное: %q", md)
	}

	rfname, rmd, err := svc.ExportRepoNotes(ctx, 1, s.repoID)
	if err != nil {
		t.Fatalf("ExportRepoNotes: %v", err)
	}
	if want := fmt.Sprintf("notes-repository-%d.md", s.repoID); rfname != want {
		t.Fatalf("имя файла = %q (ожидалось %q)", rfname, want)
	}
	if !strings.Contains(rmd, "Заметки репозитория") {
		t.Fatalf("содержимое экспорта репозитория неполное: %q", rmd)
	}

	if _, _, err := svc.ExportProjectNotes(ctx, 2, s.projectID); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
}

// TestChecklistServiceCRUD проверяет пункты чек-листов: порядок в секциях,
// обновление, удаление и ошибки.
func TestChecklistServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewChecklistService(s.checklists, s.projects)

	i1, err := svc.Create(ctx, 1, s.projectID, entity.ChecklistScope, "Написать UT")
	if err != nil {
		t.Fatalf("Create(scope1): %v", err)
	}
	if i1.Position != 0 {
		t.Fatalf("позиция первого пункта scope = %d (ожидалось 0)", i1.Position)
	}
	i2, err := svc.Create(ctx, 1, s.projectID, entity.ChecklistScope, "Локально проверить")
	if err != nil {
		t.Fatalf("Create(scope2): %v", err)
	}
	if i2.Position != 1 {
		t.Fatalf("позиция второго пункта scope = %d (ожидалось 1)", i2.Position)
	}
	i3, err := svc.Create(ctx, 1, s.projectID, entity.ChecklistDOD, "Код проходит linter")
	if err != nil {
		t.Fatalf("Create(dod): %v", err)
	}
	if i3.Position != 0 {
		t.Fatalf("позиция первого пункта dod = %d (ожидалось 0)", i3.Position)
	}

	list, err := svc.List(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("List: ожидалось 3, получено %d", len(list))
	}

	upd, err := svc.Update(ctx, 1, i1.ID, "новый текст", 5)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.Text != "новый текст" || upd.Position != 5 {
		t.Fatalf("после обновления: текст=%q позиция=%d", upd.Text, upd.Position)
	}

	if err := svc.Delete(ctx, 1, i2.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, err = svc.List(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("List после удаления: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List после удаления: ожидалось 2, получено %d", len(list))
	}

	if _, err := svc.Create(ctx, 1, s.projectID, entity.ChecklistScope, ""); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустой текст: ожидался ErrInvalidInput, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.projectID, "other", "текст"); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("неизвестная секция: ожидался ErrInvalidInput, получено %v", err)
	}
	if _, err := svc.List(ctx, 1, s.otherProjectID); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
	s.checklists.items[999] = entity.ChecklistItem{ID: 999, ProjectID: s.otherProjectID, Section: entity.ChecklistScope, Text: "x"}
	if err := svc.Delete(ctx, 1, 999); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой пункт: ожидался ErrForbidden, получено %v", err)
	}
}

// TestDecompositionExportCSV проверяет экспорт декомпозиции в CSV: заголовок,
// поля задач, метки, репозитории, ветка и связи.
func TestDecompositionExportCSV(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)

	label, err := s.labels.Create(ctx, entity.Label{ProjectID: s.projectID, Name: "Метка"})
	if err != nil {
		t.Fatalf("создание метки: %v", err)
	}

	t1, err := s.tasks.Create(ctx, entity.Task{
		DecompositionID: s.decID,
		Title:           "Первая",
		TaskType:        entity.TaskTypeIDEV,
		LabelIDs:        []int64{label.ID},
		RepositoryIDs:   []int64{s.repoID},
		BranchID:        &s.branchID,
		WorkArea:        "Модуль campaign",
		EstimateWork:    4,
		EstimateReview:  2,
	})
	if err != nil {
		t.Fatalf("создание задачи 1: %v", err)
	}
	if _, err := s.tasks.Create(ctx, entity.Task{
		DecompositionID: s.decID,
		Title:           "Вторая",
		TaskType:        entity.TaskTypeBUG,
		Links:           []entity.TaskLink{{LinkedTaskID: t1.ID, LinkType: "depends"}},
	}); err != nil {
		t.Fatalf("создание задачи 2: %v", err)
	}

	svc := NewDecompositionService(s.decomps, s.projects, s.tasks, s.repos, s.labels, s.branches)
	fname, csvText, err := svc.ExportCSV(ctx, 1, s.projectID, s.decID)
	if err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}
	if want := fmt.Sprintf("decomposition-%d-tasks.csv", s.decID); fname != want {
		t.Fatalf("имя файла = %q (ожидалось %q)", fname, want)
	}

	rows, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil {
		t.Fatalf("парсинг CSV: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("строк CSV: ожидалось 3 (заголовок + 2 задачи), получено %d", len(rows))
	}
	expectedHeader := []string{
		"Summary", "Issue Type", "External Jira Key", "Description", "Labels", "Repositories",
		"Branch", "Work Area", "Estimate Work (дн)", "Estimate Review (дн)",
		"Initial Estimate (дн)", "Start Date", "End Date", "Depends On", "Contained In",
	}
	for i, h := range expectedHeader {
		if rows[0][i] != h {
			t.Fatalf("колонка %d: %q (ожидалось %q)", i, rows[0][i], h)
		}
	}

	bySummary := map[string][]string{}
	for _, row := range rows[1:] {
		bySummary[row[0]] = row
	}

	first, ok := bySummary["Первая"]
	if !ok {
		t.Fatal("задача «Первая» не найдена в CSV")
	}
	if first[1] != string(entity.TaskTypeIDEV) {
		t.Fatalf("тип первой задачи = %q", first[1])
	}
	if first[4] != "Метка" {
		t.Fatalf("метки первой задачи = %q", first[3])
	}
	if first[5] != "R" {
		t.Fatalf("репозитории первой задачи = %q", first[4])
	}
	if first[6] != "main" {
		t.Fatalf("ветка первой задачи = %q", first[5])
	}
	if first[7] != "Модуль campaign" {
		t.Fatalf("место доработок = %q", first[6])
	}
	if first[8] != "4" || first[9] != "2" {
		t.Fatalf("оценки: work=%q review=%q", first[8], first[9])
	}
	if first[10] != "6" {
		t.Fatalf("первоначальная оценка = %q (ожидалось 6)", first[10])
	}

	second, ok := bySummary["Вторая"]
	if !ok {
		t.Fatal("задача «Вторая» не найдена в CSV")
	}
	if second[1] != string(entity.TaskTypeBUG) {
		t.Fatalf("тип второй задачи = %q", second[1])
	}
	if second[13] != fmt.Sprint(t1.ID) {
		t.Fatalf("Depends On второй задачи = %q (ожидалось %q)", second[13], fmt.Sprint(t1.ID))
	}
}

// TestReleaseServiceCRUD проверяет CRUD релизов.
func TestReleaseServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewReleaseService(s.releases, s.projects)

	releasedAt := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	r, err := svc.Create(ctx, 1, s.projectID, "1.0.0", "первый релиз", &releasedAt)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	list, err := svc.List(ctx, 1, s.projectID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("List: ожидалось 1, получено %d", len(list))
	}
	got, err := svc.Get(ctx, 1, s.projectID, r.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Version != "1.0.0" {
		t.Fatalf("версия = %q", got.Version)
	}
	upd, err := svc.Update(ctx, 1, s.projectID, r.ID, "1.1.0", "обновлён", nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if upd.Version != "1.1.0" {
		t.Fatalf("версия после обновления = %q", upd.Version)
	}
	if err := svc.Delete(ctx, 1, s.projectID, r.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.otherProjectID, "2.0.0", "", nil); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.projectID, "", "", nil); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустая версия: ожидался ErrInvalidInput, получено %v", err)
	}
}

// TestFileServiceCRUD проверяет файлы проектов и декомпозиций.
func TestFileServiceCRUD(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewFileService(s.files, s.projects, s.decomps)

	f, err := svc.Create(ctx, 1, s.projectID, nil, "README.md", []byte("привет"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	list, err := svc.List(ctx, 1, s.projectID, nil)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("List: ожидалось 1, получено %d", len(list))
	}
	got, err := svc.Get(ctx, 1, s.projectID, f.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if string(got.Content) != "привет" {
		t.Fatalf("содержимое = %q", string(got.Content))
	}

	dec := s.decID
	f2, err := svc.Create(ctx, 1, s.projectID, &dec, "notes.txt", []byte("заметки"))
	if err != nil {
		t.Fatalf("Create(декомпозиция): %v", err)
	}
	decList, err := svc.List(ctx, 1, s.projectID, &dec)
	if err != nil {
		t.Fatalf("List(декомпозиция): %v", err)
	}
	if len(decList) != 1 || decList[0].ID != f2.ID {
		t.Fatalf("список декомпозиции: %v", decList)
	}

	if err := svc.Delete(ctx, 1, s.projectID, f.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.otherProjectID, nil, "x", []byte("y")); !errors.Is(err, entity.ErrForbidden) {
		t.Fatalf("чужой проект: ожидался ErrForbidden, получено %v", err)
	}
	if _, err := svc.Create(ctx, 1, s.projectID, nil, "", []byte("y")); !errors.Is(err, entity.ErrInvalidInput) {
		t.Fatalf("пустое имя файла: ожидался ErrInvalidInput, получено %v", err)
	}
}

// TestTaskServiceExportHumanLinks проверяет экспорт задачи в MD: связи
// отображаются человекочитаемо («Зависит от» → «Заголовок» (задача #id)),
// а репозиторий в описании задан wiki-ссылкой [Название|URL].
func TestTaskServiceExportHumanLinks(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewTaskService(s.tasks, s.decomps, s.projects, s.repos, s.branches, s.labels)

	repo, err := s.repos.Create(ctx, entity.Repository{
		Name:       "Repo X",
		Link:       "https://git.example.com/x",
		ProjectIDs: []int64{s.projectID},
	})
	if err != nil {
		t.Fatalf("создание репозитория: %v", err)
	}

	t1, err := svc.Create(ctx, 1, s.decID, entity.Task{
		Title:          "Задача А",
		TaskType:       entity.TaskTypeIDEV,
		RepositoryIDs:  []int64{repo.ID},
		EstimateWork:   3,
		EstimateReview: 1,
		Refs:           []entity.TaskRef{{Name: "Постановка X", Label: "Постановка", URL: "https://wiki.example.com/x"}},
	})
	if err != nil {
		t.Fatalf("создание задачи А: %v", err)
	}
	t2, err := svc.Create(ctx, 1, s.decID, entity.Task{
		Title: "Задача Б",
		Links: []entity.TaskLink{{LinkedTaskID: t1.ID, LinkType: "depends"}},
	})
	if err != nil {
		t.Fatalf("создание задачи Б: %v", err)
	}

	tA, err := svc.Get(ctx, 1, t1.ID)
	if err != nil {
		t.Fatalf("Get задачи А: %v", err)
	}
	_, bodyB, err := svc.ExportFile(ctx, 1, t2.ID)
	if err != nil {
		t.Fatalf("ExportFile Б: %v", err)
	}
	// заголовок задачи А может иметь префикс репозитория, поэтому сверяем
	// с фактически сохранённым заголовком.
	for _, want := range []string{"Зависит от", "«" + tA.Title + "»", fmt.Sprintf("задача #%d", t1.ID)} {
		if !strings.Contains(bodyB, want) {
			t.Fatalf("экспорт Б не содержит %q:\n%s", want, bodyB)
		}
	}

	_, bodyA, err := svc.ExportFile(ctx, 1, t1.ID)
	if err != nil {
		t.Fatalf("ExportFile А: %v", err)
	}
	if !strings.Contains(bodyA, "[Repo X|https://git.example.com/x]") {
		t.Fatalf("экспорт А не содержит wiki-ссылку репозитория:\n%s", bodyA)
	}
	if !strings.Contains(bodyA, "[Постановка X|https://wiki.example.com/x]") {
		t.Fatalf("экспорт А не содержит wiki-ссылку по имени ссылки:\n%s", bodyA)
	}
}

// TestTaskServiceDateDefaults проверяет автозаполнение дат задачи:
// start day без явного значения берётся как максимальное окончание задач,
// от которых зависит задача (или текущее число), end date — start day плюс
// первоначальная оценка.
func TestTaskServiceDateDefaults(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewTaskService(s.tasks, s.decomps, s.projects, s.repos, s.branches, s.labels)

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 3)
	t1, err := svc.Create(ctx, 1, s.decID, entity.Task{
		Title:          "Задача А",
		TaskType:       entity.TaskTypeIDEV,
		EstimateWork:   2,
		EstimateReview: 1,
		StartDate:      &start,
		EndDate:        &end,
	})
	if err != nil {
		t.Fatalf("создание задачи А: %v", err)
	}
	t2, err := svc.Create(ctx, 1, s.decID, entity.Task{
		Title:          "Задача Б",
		TaskType:       entity.TaskTypeIDEV,
		EstimateWork:   4,
		EstimateReview: 2,
		Links:          []entity.TaskLink{{LinkedTaskID: t1.ID, LinkType: "depends"}},
	})
	if err != nil {
		t.Fatalf("создание задачи Б: %v", err)
	}
	if t2.StartDate == nil || !t2.StartDate.Equal(end) {
		t.Fatalf("start date Б: ожидалось %v, получено %v", end, t2.StartDate)
	}
	wantEnd := end.AddDate(0, 0, 6)
	if t2.EndDate == nil || !t2.EndDate.Equal(wantEnd) {
		t.Fatalf("end date Б: ожидалось %v, получено %v", wantEnd, t2.EndDate)
	}
}
