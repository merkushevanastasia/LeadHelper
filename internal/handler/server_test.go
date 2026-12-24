package handler

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"leadhelper/internal/jira"
	"leadhelper/internal/middleware"
	"leadhelper/internal/model/dto"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"leadhelper/internal/config"
	"leadhelper/internal/model/entity"
	"leadhelper/internal/service"
)

// --- Фейковые репозитории в памяти ---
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

// newTestServer собирает HTTP-сервер на фейковых репозиториях.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	users := newFakeUserRepo()
	projects := newFakeProjectRepo()
	repos := newFakeRepoRepo()
	decomps := newFakeDecompRepo()
	tasks := newFakeTaskRepo()

	auth := service.NewAuthService(users, "test-secret", time.Hour, 48*time.Hour)
	cfg := config.Config{Server: config.ServerConfig{Addr: ":0"}, Auth: config.AuthConfig{JWTSecret: "test-secret", TokenTTL: time.Hour, RememberTTL: 48 * time.Hour}}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	s := NewServer(
		cfg,
		logger,
		auth,
		service.NewProjectService(projects),
		service.NewRepositoryService(repos, projects),
		service.NewBranchService(nil, nil, nil),
		service.NewDecompositionService(decomps, projects, tasks, nil, nil, nil),
		service.NewTaskService(tasks, decomps, projects, nil, nil, nil),
		service.NewLabelService(nil, nil),
		service.NewNoteService(nil, nil, nil),
		service.NewChecklistService(nil, nil),
		service.NewReleaseService(nil, nil),
		service.NewFileService(nil, nil, nil),
		nil,
		fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>leadhelper</html>")}},
	)
	return s.Handler()
}

// doRequest выполняет HTTP-запрос к тестовому серверу.
func doRequest(t *testing.T, h http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// registerUser регистрирует пользователя и возвращает JWT-токен.
func registerUser(t *testing.T, h http.Handler, login, password string) string {
	t.Helper()
	rec := doRequest(t, h, http.MethodPost, "/api/user/register",
		fmt.Sprintf(`{"login":%q,"password":%q}`, login, password), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("register %s: код %d, тело %s", login, rec.Code, rec.Body.String())
	}
	var resp dto.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("register %s: JSON: %v", login, err)
	}
	if resp.Token == "" {
		t.Fatalf("register %s: пустой токен", login)
	}
	return resp.Token
}

// TestRegisterHandler проверяет регистрацию: 200 с cookie и токеном,
// 409 при занятом логине, 400 при неверных данных.
func TestRegisterHandler(t *testing.T) {
	h := newTestServer(t)

	rec := doRequest(t, h, http.MethodPost, "/api/user/register",
		`{"login":"alice","password":"secret123"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("код = %d, ожидалось 200, тело: %s", rec.Code, rec.Body.String())
	}
	var resp dto.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if resp.User.Login != "alice" || resp.Token == "" {
		t.Errorf("ответ = %+v", resp)
	}
	var cookieFound bool
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == middleware.TokenCookieName && ck.Value != "" {
			cookieFound = true
		}
	}
	if !cookieFound {
		t.Errorf("cookie %s не установлен", middleware.TokenCookieName)
	}

	// Дубликат логина — 409.
	rec = doRequest(t, h, http.MethodPost, "/api/user/register",
		`{"login":"alice","password":"secret123"}`, nil)
	if rec.Code != http.StatusConflict {
		t.Errorf("дубликат: код = %d, ожидалось 409", rec.Code)
	}

	// Короткий логин — 400.
	rec = doRequest(t, h, http.MethodPost, "/api/user/register",
		`{"login":"ab","password":"secret123"}`, nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("короткий логин: код = %d, ожидалось 400", rec.Code)
	}

	// Битый JSON — 400.
	rec = doRequest(t, h, http.MethodPost, "/api/user/register", `{`, nil)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("битый JSON: код = %d, ожидалось 400", rec.Code)
	}
}

// TestLoginHandler проверяет вход: 200 при успехе, 401 при неверной паре.
func TestLoginHandler(t *testing.T) {
	h := newTestServer(t)
	registerUser(t, h, "alice", "secret123")

	rec := doRequest(t, h, http.MethodPost, "/api/user/login",
		`{"login":"alice","password":"secret123"}`, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("код = %d, ожидалось 200, тело: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodPost, "/api/user/login",
		`{"login":"alice","password":"wrong"}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("неверный пароль: код = %d, ожидалось 401", rec.Code)
	}
}

// TestMeHandler проверяет /api/user/me: 401 без токена, 200 с Bearer.
func TestMeHandler(t *testing.T) {
	h := newTestServer(t)
	token := registerUser(t, h, "alice", "secret123")

	rec := doRequest(t, h, http.MethodGet, "/api/user/me", "", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("без токена: код = %d, ожидалось 401", rec.Code)
	}

	rec = doRequest(t, h, http.MethodGet, "/api/user/me", "", map[string]string{
		"Authorization": "Bearer " + token,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("с токеном: код = %d, ожидалось 200", rec.Code)
	}
	var user struct {
		Login string `json:"login"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil || user.Login != "alice" {
		t.Errorf("ответ = %s", rec.Body.String())
	}
}

// TestProjectHandlers проверяет CRUD проектов через HTTP.
func TestProjectHandlers(t *testing.T) {
	h := newTestServer(t)
	token := registerUser(t, h, "alice", "secret123")
	auth := map[string]string{"Authorization": "Bearer " + token}

	rec := doRequest(t, h, http.MethodPost, "/api/projects",
		`{"name":"Проект","description":"описание"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание: код = %d, ожидалось 201, тело: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID == 0 {
		t.Fatalf("созданный проект: %s", rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodGet, "/api/projects", "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("список: код = %d", rec.Code)
	}
	var list []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list) != 1 {
		t.Errorf("список = %s", rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d", created.ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("получение: код = %d", rec.Code)
	}

	rec = doRequest(t, h, http.MethodGet, "/api/projects/999", "", auth)
	if rec.Code != http.StatusNotFound {
		t.Errorf("нет проекта: код = %d, ожидалось 404", rec.Code)
	}

	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/projects/%d", created.ID),
		`{"name":"Новое","description":""}`, auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление: код = %d", rec.Code)
	}

	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/projects/%d", created.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление: код = %d, ожидалось 204", rec.Code)
	}

	// Чужой пользователь получает 403.
	otherToken := registerUser(t, h, "bob", "secret123")
	rec = doRequest(t, h, http.MethodPost, "/api/projects",
		`{"name":"Чужой","description":""}`, map[string]string{"Authorization": "Bearer " + otherToken})
	if rec.Code != http.StatusCreated {
		t.Fatalf("проект bob: код = %d", rec.Code)
	}
	var bobProject struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &bobProject); err != nil {
		t.Fatalf("JSON проекта bob: %v", err)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d", bobProject.ID), "", auth)
	if rec.Code != http.StatusForbidden {
		t.Errorf("чужой проект: код = %d, ожидалось 403", rec.Code)
	}
}

// TestTaskHandlers проверяет создание декомпозиции и задачи с типом
// по умолчанию IDEV и датой начала сегодня.
func TestTaskHandlers(t *testing.T) {
	h := newTestServer(t)
	token := registerUser(t, h, "alice", "secret123")
	auth := map[string]string{"Authorization": "Bearer " + token}

	rec := doRequest(t, h, http.MethodPost, "/api/projects",
		`{"name":"Проект","description":""}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("проект: код = %d", rec.Code)
	}

	rec = doRequest(t, h, http.MethodPost, "/api/projects/1/decompositions",
		`{"title":"Декомпозиция","description":"описание"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("декомпозиция: код = %d, тело: %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodPost, "/api/projects/1/decompositions/1/tasks",
		`{"title":"задача","estimate_work":3,"estimate_review":2}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("задача: код = %d, тело: %s", rec.Code, rec.Body.String())
	}
	var task struct {
		TaskType      string  `json:"task_type"`
		StartDate     *string `json:"start_date"`
		EstimateTotal int     `json:"estimate_total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &task); err != nil {
		t.Fatalf("JSON задачи: %v", err)
	}
	if task.TaskType != "IDEV" {
		t.Errorf("task_type = %q, ожидалось IDEV", task.TaskType)
	}
	if task.StartDate == nil || *task.StartDate == "" {
		t.Error("start_date должна быть задана (сегодня)")
	}
	if task.EstimateTotal != 5 {
		t.Errorf("estimate_total = %d, ожидалось 5", task.EstimateTotal)
	}

	// Задача без названия — 400.
	rec = doRequest(t, h, http.MethodPost, "/api/projects/1/decompositions/1/tasks",
		`{"title":""}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустой title: код = %d, ожидалось 400", rec.Code)
	}
}

// TestGzipMiddleware проверяет сжатие запросов и ответов gzip.
func TestGzipMiddleware(t *testing.T) {
	h := newTestServer(t)

	// Запрос с gzip-телом.
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write([]byte(`{"login":"alice","password":"secret123"}`)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/user/register", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("gzip-запрос: код = %d, тело: %s", rec.Code, rec.Body.String())
	}

	// Ответ с gzip:Accept-Encoding.
	token := registerUser(t, h, "bob", "secret123")
	rec = doRequest(t, h, http.MethodGet, "/api/projects", "", map[string]string{
		"Authorization":   "Bearer " + token,
		"Accept-Encoding": "gzip",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("запрос списка: код = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("Content-Encoding = %q, ожидалось gzip", got)
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Accept-Encoding") {
		t.Errorf("Vary = %q, должен содержать Accept-Encoding", rec.Header().Get("Vary"))
	}
	zr, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	body, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("чтение gzip: %v", err)
	}
	var list []map[string]any
	if err := json.Unmarshal(body, &list); err != nil {
		t.Fatalf("JSON после распаковки: %v, тело: %s", err, string(body))
	}
}

// TestSPAFallback проверяет отдачу фронтенда: неизвестный путь —
// index.html, неизвестный /api/* — 404 JSON.
func TestSPAFallback(t *testing.T) {
	h := newTestServer(t)

	rec := doRequest(t, h, http.MethodGet, "/unknown-page", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "leadhelper") {
		t.Errorf("SPA-fallback: код = %d, тело = %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodGet, "/api/nope", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("/api/nope: код = %d, ожидалось 404", rec.Code)
	}
	var errBody struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil || errBody.Error == "" {
		t.Errorf("ошибка API: %s", rec.Body.String())
	}
}

// TestTaskExportHandler проверяет выдачу файла экспорта задачи:
// код 200, Content-Disposition attachment и содержимое Markdown.
func TestTaskExportHandler(t *testing.T) {
	h := newTestServer(t)
	token := registerUser(t, h, "exporter", "secret123")
	auth := map[string]string{"Authorization": "Bearer " + token}

	doRequest(t, h, http.MethodPost, "/api/projects", `{"name":"P"}`, auth)
	doRequest(t, h, http.MethodPost, "/api/projects/1/decompositions", `{"title":"D"}`, auth)
	rec := doRequest(t, h, http.MethodPost, "/api/projects/1/decompositions/1/tasks",
		`{"title":"Task A","task_type":"Requirement"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("задача: код = %d", rec.Code)
	}

	rec = doRequest(t, h, http.MethodGet, "/api/tasks/1/export", "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("экспорт: код = %d, тело: %s", rec.Code, rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") || !strings.Contains(cd, ".md") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "# Task A") || !strings.Contains(body, "**Тип задачи:** Requirement") {
		t.Errorf("тело экспорта не содержит заголовок/тип: %s", body)
	}

	// Чужой пользователь — 404/403.
	token2 := registerUser(t, h, "other", "secret123")
	auth2 := map[string]string{"Authorization": "Bearer " + token2}
	rec = doRequest(t, h, http.MethodGet, "/api/tasks/1/export", "", auth2)
	if rec.Code == http.StatusOK {
		t.Errorf("чужая задача: код = %d, ожидался отказ", rec.Code)
	}
}

// fakeRepoRepo — фейковое хранилище репозиториев (связь с проектами
// многие-ко-многим хранится в самом репозитории).
type fakeRepoRepo struct {
	repos map[int64]entity.Repository
	next  int64
}

func newFakeRepoRepo() *fakeRepoRepo {
	return &fakeRepoRepo{repos: map[int64]entity.Repository{}}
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

// ListByOwner возвращает все репозитории: владельца не видно на уровне
// хранилища, ownership проверяется сервисом через владельцев проектов.
func (f *fakeRepoRepo) ListByOwner(_ context.Context, _ int64) ([]entity.Repository, error) {
	var out []entity.Repository
	for _, r := range f.repos {
		out = append(out, r)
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

// fakeBranchRepo — фейковое хранилище веток. Ветки принадлежат
// репозиториям (один-ко-многим); список по проекту строится через связи
// репозиториев с проектами.
type fakeBranchRepo struct {
	repos    *fakeRepoRepo
	branches map[int64]entity.Branch
	next     int64
}

func newFakeBranchRepo(repos *fakeRepoRepo) *fakeBranchRepo {
	return &fakeBranchRepo{repos: repos, branches: map[int64]entity.Branch{}}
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
		r, err := f.repos.GetByID(context.Background(), b.RepositoryID)
		if err != nil {
			continue
		}
		for _, pid := range r.ProjectIDs {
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

// fakeNoteRepo — фейковое хранилище заметок. Заметка принадлежит либо
// проекту, либо репозиторию (владелец хранится в соответствующем поле).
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
		if n.ProjectID == projectID && n.RepositoryID == 0 {
			out = append(out, n)
		}
	}
	return out, nil
}

func (f *fakeNoteRepo) ListByRepository(_ context.Context, repositoryID int64) ([]entity.Note, error) {
	var out []entity.Note
	for _, n := range f.notes {
		if n.RepositoryID == repositoryID && n.ProjectID == 0 {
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

// fakeChecklistRepo — фейковое хранилище пунктов чек-листов проектов.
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

// fakeReleaseRepo — фейковое хранилище релизов.
type fakeReleaseRepo struct {
	mu       sync.Mutex
	releases map[int64]entity.Release
	next     int64
}

func newFakeReleaseRepo() *fakeReleaseRepo {
	return &fakeReleaseRepo{releases: map[int64]entity.Release{}}
}

func (f *fakeReleaseRepo) Create(_ context.Context, r entity.Release) (entity.Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	r.ID = f.next
	f.releases[r.ID] = r
	return r, nil
}

func (f *fakeReleaseRepo) GetByID(_ context.Context, id int64) (entity.Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.releases[id]
	if !ok {
		return entity.Release{}, entity.ErrNotFound
	}
	return r, nil
}

func (f *fakeReleaseRepo) ListByProject(_ context.Context, projectID int64) ([]entity.Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []entity.Release
	for _, r := range f.releases {
		if r.ProjectID == projectID {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeReleaseRepo) Update(_ context.Context, r entity.Release) (entity.Release, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.releases[r.ID]; !ok {
		return entity.Release{}, entity.ErrNotFound
	}
	f.releases[r.ID] = r
	return r, nil
}

func (f *fakeReleaseRepo) Delete(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.releases[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.releases, id)
	return nil
}

// fakeFileRepo — фейковое хранилище файлов.
type fakeFileRepo struct {
	mu    sync.Mutex
	files map[int64]entity.File
	next  int64
}

func newFakeFileRepo() *fakeFileRepo {
	return &fakeFileRepo{files: map[int64]entity.File{}}
}

func (f *fakeFileRepo) Create(_ context.Context, file entity.File) (entity.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	file.ID = f.next
	f.files[file.ID] = file
	return file, nil
}

func (f *fakeFileRepo) GetByID(_ context.Context, id int64) (entity.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	file, ok := f.files[id]
	if !ok {
		return entity.File{}, entity.ErrNotFound
	}
	return file, nil
}

// ListByProject возвращает файлы проекта; при decompositionID != nil —
// только файлы указанной декомпозиции.
func (f *fakeFileRepo) ListByProject(_ context.Context, projectID int64, decompositionID *int64) ([]entity.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.files[id]; !ok {
		return entity.ErrNotFound
	}
	delete(f.files, id)
	return nil
}

// newFullTestServer собирает сервер со всеми сервисами (фейковые хранилища
// в памяти). jiraClient может быть nil — тогда экспорт в Jira вернёт ошибку.
func newFullTestServer(t *testing.T, jiraClient *jira.Client) http.Handler {
	t.Helper()
	users := newFakeUserRepo()
	projects := newFakeProjectRepo()
	repos := newFakeRepoRepo()
	branches := newFakeBranchRepo(repos)
	decomps := newFakeDecompRepo()
	tasks := newFakeTaskRepo()
	notes := newFakeNoteRepo()
	checklists := newFakeChecklistRepo()
	releases := newFakeReleaseRepo()
	files := newFakeFileRepo()

	auth := service.NewAuthService(users, "test-secret", time.Hour, 48*time.Hour)
	cfg := config.Config{Server: config.ServerConfig{Addr: ":0"}, Auth: config.AuthConfig{JWTSecret: "test-secret", TokenTTL: time.Hour, RememberTTL: 48 * time.Hour}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	s := NewServer(
		cfg,
		logger,
		auth,
		service.NewProjectService(projects),
		service.NewRepositoryService(repos, projects),
		service.NewBranchService(branches, repos, projects),
		service.NewDecompositionService(decomps, projects, tasks, repos, nil, branches),
		service.NewTaskService(tasks, decomps, projects, repos, branches, nil),
		service.NewLabelService(nil, nil),
		service.NewNoteService(notes, projects, repos),
		service.NewChecklistService(checklists, projects),
		service.NewReleaseService(releases, projects),
		service.NewFileService(files, projects, decomps),
		jiraClient,
		fstest.MapFS{
			"index.html":    &fstest.MapFile{Data: []byte("<html>leadhelper</html>")},
			"css/style.css": &fstest.MapFile{Data: []byte("body { margin: 0 }")},
		},
	)
	return s.Handler()
}

// bearer строкает заголовок Authorization с Bearer-токеном.
func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

// createProject создаёт проект и возвращает его идентификатор.
func createProject(t *testing.T, h http.Handler, token, name string) int64 {
	t.Helper()
	rec := doRequest(t, h, http.MethodPost, "/api/projects",
		fmt.Sprintf(`{"name":%q,"description":"описание проекта"}`, name), bearer(token))
	if rec.Code != http.StatusCreated {
		t.Fatalf("createProject %q: код %d, тело %s", name, rec.Code, rec.Body.String())
	}
	var resp dto.ProjectResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("createProject %q: JSON: %v", name, err)
	}
	return resp.ID
}

// createRepository создаёт репозиторий, связанный с проектом.
func createRepository(t *testing.T, h http.Handler, token, name string, projectID int64) int64 {
	t.Helper()
	rec := doRequest(t, h, http.MethodPost, "/api/repositories",
		fmt.Sprintf(`{"name":%q,"description":"репозиторий","link":"https://git.example.com/%s","project_ids":[%d]}`, name, name, projectID),
		bearer(token))
	if rec.Code != http.StatusCreated {
		t.Fatalf("createRepository %q: код %d, тело %s", name, rec.Code, rec.Body.String())
	}
	var resp dto.RepositoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("createRepository %q: JSON: %v", name, err)
	}
	return resp.ID
}

// createDecomposition создаёт декомпозицию в проекте.
func createDecomposition(t *testing.T, h http.Handler, token string, projectID int64, title string) int64 {
	t.Helper()
	rec := doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/decompositions", projectID),
		fmt.Sprintf(`{"title":%q,"description":"описание"}`, title), bearer(token))
	if rec.Code != http.StatusCreated {
		t.Fatalf("createDecomposition %q: код %d, тело %s", title, rec.Code, rec.Body.String())
	}
	var resp dto.DecompositionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("createDecomposition %q: JSON: %v", title, err)
	}
	return resp.ID
}

// createTask создаёт задачу в декомпозиции и возвращает её идентификатор.
func createTask(t *testing.T, h http.Handler, token string, projectID, decompositionID int64, body string) int64 {
	t.Helper()
	rec := doRequest(t, h, http.MethodPost,
		fmt.Sprintf("/api/projects/%d/decompositions/%d/tasks", projectID, decompositionID),
		body, bearer(token))
	if rec.Code != http.StatusCreated {
		t.Fatalf("createTask: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var resp dto.TaskResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("createTask: JSON: %v", err)
	}
	return resp.ID
}

// uploadFile загружает файл через multipart (поле file, опционально
// decomposition_id) и возвращает идентификатор файла.
func uploadFile(t *testing.T, h http.Handler, token string, projectID int64, decompositionID int64, filename, content string) int64 {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("uploadFile: form file: %v", err)
	}
	if _, err := fw.Write([]byte(content)); err != nil {
		t.Fatalf("uploadFile: запись: %v", err)
	}
	if decompositionID > 0 {
		if err := mw.WriteField("decomposition_id", fmt.Sprintf("%d", decompositionID)); err != nil {
			t.Fatalf("uploadFile: поле: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("uploadFile: close: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/projects/%d/files", projectID), &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("uploadFile %q: код %d, тело %s", filename, rec.Code, rec.Body.String())
	}
	var resp dto.FileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("uploadFile %q: JSON: %v", filename, err)
	}
	return resp.ID
}

// TestRepositoryHandlers проверяет CRUD репозиториев: связь многие-ко-многим
// с проектами, проверку владельца, списки по проекту и по пользователю.
func TestRepositoryHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект A")

	// Создание репозитория, связанного с проектом.
	rec := doRequest(t, h, http.MethodPost, "/api/repositories",
		fmt.Sprintf(`{"name":"repo-one","description":"первый","link":"https://git.example.com/repo-one","project_ids":[%d]}`, projectID), auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var repo dto.RepositoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &repo); err != nil {
		t.Fatalf("создание: JSON: %v", err)
	}
	if repo.ID == 0 || len(repo.ProjectIDs) != 1 || repo.ProjectIDs[0] != projectID {
		t.Fatalf("создание: неожиданный ответ: %+v", repo)
	}

	// Получение по идентификатору.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d", repo.ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("получение: код %d", rec.Code)
	}

	// Список репозиториев проекта.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/repositories", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список по проекту: код %d", rec.Code)
	}
	var byProject []dto.RepositoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &byProject); err != nil || len(byProject) != 1 {
		t.Errorf("список по проекту = %s", rec.Body.String())
	}

	// Список всех репозиториев пользователя.
	rec = doRequest(t, h, http.MethodGet, "/api/repositories", "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список: код %d", rec.Code)
	}
	var all []dto.RepositoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &all); err != nil || len(all) != 1 {
		t.Errorf("список = %s", rec.Body.String())
	}

	// Обновление.
	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/repositories/%d", repo.ID),
		fmt.Sprintf(`{"name":"repo-two","description":"второй","link":"https://git.example.com/repo-two","project_ids":[%d]}`, projectID), auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var updated dto.RepositoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil || updated.Name != "repo-two" {
		t.Errorf("обновление: %s", rec.Body.String())
	}

	// Пустое имя — 400.
	rec = doRequest(t, h, http.MethodPost, "/api/repositories",
		fmt.Sprintf(`{"name":"","project_ids":[%d]}`, projectID), auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустое имя: код %d, ожидалось 400", rec.Code)
	}

	// Чужой пользователь получает 403.
	otherToken := registerUser(t, h, "bob", "secret123")
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d", repo.ID), "", bearer(otherToken))
	if rec.Code != http.StatusForbidden {
		t.Errorf("чужой репозиторий: код %d, ожидалось 403", rec.Code)
	}

	// Удаление.
	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/repositories/%d", repo.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление: код %d, ожидалось 204", rec.Code)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d", repo.ID), "", auth)
	if rec.Code != http.StatusNotFound {
		t.Errorf("получение после удаления: код %d, ожидалось 404", rec.Code)
	}
}

// TestBranchHandlers проверяет ветки: связь один-ко-многим с репозиториями,
// списки по репозиторию и по проекту, перенос между репозиториями, удаление.
func TestBranchHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект B")
	repoID := createRepository(t, h, token, "repo-main", projectID)

	// Создание веток в репозитории.
	rec := doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/repositories/%d/branches", repoID),
		`{"name":"main","purpose":"основная ветка","link":"https://git.example.com/tree/main"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание ветки: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var first dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatalf("создание ветки: JSON: %v", err)
	}
	if first.ID == 0 || first.RepositoryID != repoID {
		t.Fatalf("создание ветки: неожиданный ответ: %+v", first)
	}

	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/repositories/%d/branches", repoID),
		`{"name":"dev","purpose":"разработка"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("вторая ветка: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var second dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &second); err != nil {
		t.Fatalf("вторая ветка: JSON: %v", err)
	}

	// Пустое имя — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/repositories/%d/branches", repoID),
		`{"name":""}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустое имя ветки: код %d, ожидалось 400", rec.Code)
	}

	// Список по репозиторию.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d/branches", repoID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список по репозиторию: код %d", rec.Code)
	}
	var repoBranches []dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &repoBranches); err != nil || len(repoBranches) != 2 {
		t.Errorf("список по репозиторию = %s", rec.Body.String())
	}

	// Список по проекту (через связи репозиториев с проектами).
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/branches", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список по проекту: код %d", rec.Code)
	}
	var projectBranches []dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &projectBranches); err != nil || len(projectBranches) != 2 {
		t.Errorf("список по проекту = %s", rec.Body.String())
	}

	// Получение по идентификатору.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/branches/%d", first.ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("получение ветки: код %d", rec.Code)
	}

	// Обновление: переименование и перенос в другой репозиторий того же проекта.
	repo2ID := createRepository(t, h, token, "repo-second", projectID)
	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/branches/%d", first.ID),
		fmt.Sprintf(`{"name":"main-renamed","purpose":"обновлённая","repository_id":%d}`, repo2ID), auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление ветки: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var moved dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &moved); err != nil || moved.Name != "main-renamed" || moved.RepositoryID != repo2ID {
		t.Errorf("обновление ветки: %s", rec.Body.String())
	}

	// Удаление второй ветки (она осталась в исходном репозитории).
	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/branches/%d", second.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление ветки: код %d, ожидалось 204", rec.Code)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/branches/%d", second.ID), "", auth)
	if rec.Code != http.StatusNotFound {
		t.Errorf("получение после удаления: код %d, ожидалось 404", rec.Code)
	}
	// Перенесённая ветка остаётся во втором репозитории.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d/branches", repo2ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список repo2 после удаления: код %d", rec.Code)
	}
	var remaining []dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &remaining); err != nil || len(remaining) != 1 || remaining[0].ID != first.ID {
		t.Errorf("список repo2 после удаления = %s", rec.Body.String())
	}
	// Исходный репозиторий опустел.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d/branches", repoID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список repo после удаления: код %d", rec.Code)
	}
	var repoRemaining []dto.BranchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &repoRemaining); err != nil || len(repoRemaining) != 0 {
		t.Errorf("список repo после удаления = %s", rec.Body.String())
	}
}

// TestChecklistHandlers проверяет чек-лист проекта: пункты разделов
// «Действия в рамках текущей задачи» и DOD хранятся в БД, позиционируются
// автоматически, валидируются секция и текст.
func TestChecklistHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект C")

	// Создание пункта раздела scope.
	rec := doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/checklist-items", projectID),
		`{"section":"scope","text":"Написать/поправить UT"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание пункта: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var item dto.ChecklistItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &item); err != nil {
		t.Fatalf("создание пункта: JSON: %v", err)
	}
	if item.ID == 0 || item.Section != "scope" || item.Position != 0 {
		t.Fatalf("создание пункта: неожиданный ответ: %+v", item)
	}

	// Пункт раздела dod.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/checklist-items", projectID),
		`{"section":"dod","text":"UT написаны/поправлены и успешно проходят"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("dod-пункт: код %d, тело %s", rec.Code, rec.Body.String())
	}

	// Пустой текст — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/checklist-items", projectID),
		`{"section":"scope","text":""}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустой текст: код %d, ожидалось 400", rec.Code)
	}

	// Неизвестная секция — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/checklist-items", projectID),
		`{"section":"unknown","text":"текст"}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("неизвестная секция: код %d, ожидалось 400", rec.Code)
	}

	// Список пунктов проекта.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/checklist-items", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список: код %d", rec.Code)
	}
	var items []dto.ChecklistItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil || len(items) != 2 {
		t.Errorf("список = %s", rec.Body.String())
	}

	// Обновление текста и позиции.
	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/checklist-items/%d", item.ID),
		`{"text":"Написать UT (обновлено)","position":2}`, auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var updated dto.ChecklistItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil || updated.Text != "Написать UT (обновлено)" || updated.Position != 2 {
		t.Errorf("обновление: %s", rec.Body.String())
	}

	// Удаление.
	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/checklist-items/%d", item.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление: код %d, ожидалось 204", rec.Code)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/checklist-items", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список после удаления: код %d", rec.Code)
	}
	var remaining []dto.ChecklistItemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &remaining); err != nil || len(remaining) != 1 {
		t.Errorf("список после удаления = %s", rec.Body.String())
	}
}

// TestNoteHandlers проверяет заметки проектов и репозиториев: CRUD,
// валидацию заголовка и экспорт всех заметок в markdown-файл.
func TestNoteHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект D")
	repoID := createRepository(t, h, token, "repo-notes", projectID)

	// Создание заметки проекта.
	rec := doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/notes", projectID),
		`{"title":"Как запустить","content":"make run"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание заметки: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var note dto.NoteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &note); err != nil {
		t.Fatalf("создание заметки: JSON: %v", err)
	}
	if note.ID == 0 || note.ProjectID != projectID {
		t.Fatalf("создание заметки: неожиданный ответ: %+v", note)
	}

	// Пустой заголовок — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/notes", projectID),
		`{"title":"","content":"текст"}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустой заголовок: код %d, ожидалось 400", rec.Code)
	}

	// Вторая заметка проекта.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/notes", projectID),
		`{"title":"Важно","content":"не удалять ветку main"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("вторая заметка: код %d", rec.Code)
	}

	// Список заметок проекта.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/notes", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список: код %d", rec.Code)
	}
	var notes []dto.NoteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &notes); err != nil || len(notes) != 2 {
		t.Errorf("список = %s", rec.Body.String())
	}

	// Получение, обновление, удаление.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/notes/%d", projectID, note.ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("получение: код %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/projects/%d/notes/%d", projectID, note.ID),
		`{"title":"Как запустить (обновлено)","content":"make run --prod"}`, auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление: код %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/projects/%d/notes/%d", projectID, note.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление: код %d, ожидалось 204", rec.Code)
	}

	// Экспорт заметок проекта в markdown.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/notes-export", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("экспорт заметок: код %d, тело %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "markdown") {
		t.Errorf("Content-Type = %q, ожидался markdown", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Errorf("Content-Disposition = %q, ожидался attachment", cd)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Важно") || !strings.Contains(body, "не удалять ветку main") {
		t.Errorf("экспорт без ожидаемого содержимого: %s", body)
	}

	// Заметки репозитория: создание и экспорт.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/repositories/%d/notes", repoID),
		`{"title":"Запуск репозитория","content":"go test ./..."}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание заметки репозитория: код %d, тело %s", rec.Code, rec.Body.String())
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d/notes", repoID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список заметок репозитория: код %d", rec.Code)
	}
	var repoNotes []dto.NoteResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &repoNotes); err != nil || len(repoNotes) != 1 {
		t.Errorf("список заметок репозитория = %s", rec.Body.String())
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/repositories/%d/notes-export", repoID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("экспорт заметок репозитория: код %d", rec.Code)
	}
	if body := rec.Body.String(); !strings.Contains(body, "Запуск репозитория") {
		t.Errorf("экспорт репозитория без заголовка: %s", body)
	}

	// Пустой заголовок заметки репозитория — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/repositories/%d/notes", repoID),
		`{"title":"","content":"текст"}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустой заголовок репозитория: код %d, ожидалось 400", rec.Code)
	}
}

// TestReleaseHandlers проверяет CRUD релизов проекта.
func TestReleaseHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект E")

	// Создание релиза.
	rec := doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/releases", projectID),
		`{"version":"1.0.0","description":"первый релиз"}`, auth)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание релиза: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var rel dto.ReleaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatalf("создание релиза: JSON: %v", err)
	}
	if rel.ID == 0 || rel.Version != "1.0.0" {
		t.Fatalf("создание релиза: неожиданный ответ: %+v", rel)
	}

	// Пустая версия — 400.
	rec = doRequest(t, h, http.MethodPost, fmt.Sprintf("/api/projects/%d/releases", projectID),
		`{"version":""}`, auth)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("пустая версия: код %d, ожидалось 400", rec.Code)
	}

	// Список релизов.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/releases", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список: код %d", rec.Code)
	}
	var releases []dto.ReleaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &releases); err != nil || len(releases) != 1 {
		t.Errorf("список = %s", rec.Body.String())
	}

	// Получение, обновление, удаление.
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/releases/%d", projectID, rel.ID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("получение: код %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodPut, fmt.Sprintf("/api/projects/%d/releases/%d", projectID, rel.ID),
		`{"version":"1.1.0","description":"обновлённый релиз"}`, auth)
	if rec.Code != http.StatusOK {
		t.Errorf("обновление: код %d", rec.Code)
	}
	rec = doRequest(t, h, http.MethodDelete, fmt.Sprintf("/api/projects/%d/releases/%d", projectID, rel.ID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление: код %d, ожидалось 204", rec.Code)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/releases/%d", projectID, rel.ID), "", auth)
	if rec.Code != http.StatusNotFound {
		t.Errorf("получение после удаления: код %d, ожидалось 404", rec.Code)
	}
}

// TestFileHandlers проверяет загрузку, список, скачивание и удаление файлов
// проекта и декомпозиции.
func TestFileHandlers(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект F")
	decID := createDecomposition(t, h, token, projectID, "Декомпозиция F")

	// Файл проекта (без декомпозиции).
	projectFileID := uploadFile(t, h, token, projectID, 0, "readme.txt", "прочти меня")
	// Файл декомпозиции.
	decFileID := uploadFile(t, h, token, projectID, decID, "plan.md", "# План работ")

	// Список всех файлов проекта.
	rec := doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/files", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("список: код %d", rec.Code)
	}
	var files []dto.FileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &files); err != nil || len(files) != 2 {
		t.Fatalf("список = %s", rec.Body.String())
	}

	// Список только файлов декомпозиции.
	rec = doRequest(t, h, http.MethodGet,
		fmt.Sprintf("/api/projects/%d/files?decomposition_id=%d", projectID, decID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список по декомпозиции: код %d", rec.Code)
	}
	var decFiles []dto.FileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &decFiles); err != nil || len(decFiles) != 1 || decFiles[0].ID != decFileID {
		t.Errorf("список по декомпозиции = %s", rec.Body.String())
	}

	// Скачивание файла проекта.
	req := httptest.NewRequest(http.MethodGet,
		fmt.Sprintf("/api/projects/%d/files/%d/download", projectID, projectFileID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("скачивание: код %d", rec.Code)
	}
	if got := rec.Body.String(); got != "прочти меня" {
		t.Errorf("содержимое файла = %q", got)
	}

	// Удаление файла.
	rec = doRequest(t, h, http.MethodDelete,
		fmt.Sprintf("/api/projects/%d/files/%d", projectID, projectFileID), "", auth)
	if rec.Code != http.StatusNoContent {
		t.Errorf("удаление файла: код %d, ожидалось 204", rec.Code)
	}
	rec = doRequest(t, h, http.MethodGet, fmt.Sprintf("/api/projects/%d/files", projectID), "", auth)
	if rec.Code != http.StatusOK {
		t.Errorf("список после удаления: код %d", rec.Code)
	}
	var remaining []dto.FileResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &remaining); err != nil || len(remaining) != 1 {
		t.Errorf("список после удаления = %s", rec.Body.String())
	}
}

// TestCSVExport проверяет выгрузку декомпозиции в CSV для ручного импорта
// в Jira: код 200, тип text/csv, заголовок attachment и содержимое с
// колонками и названием задачи.
func TestCSVExport(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект G")
	decID := createDecomposition(t, h, token, projectID, "Декомпозиция G")
	createTask(t, h, token, projectID, decID,
		`{"title":"[ММБ-бэк] Модификация таблицы creative","task_type":"IDEV","description":"Описание задачи","estimate_work":4,"estimate_review":2}`)

	rec := doRequest(t, h, http.MethodGet,
		fmt.Sprintf("/api/projects/%d/decompositions/%d/export.csv", projectID, decID), "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("CSV-экспорт: код %d, тело %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Errorf("Content-Type = %q, ожидался text/csv", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Errorf("Content-Disposition = %q, ожидался attachment", cd)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Summary") {
		t.Errorf("CSV без колонки Summary: %s", body)
	}
	if !strings.Contains(body, "[ММБ-бэк] Модификация таблицы creative") {
		t.Errorf("CSV без названия задачи: %s", body)
	}
}

// TestExportDecomposition проверяет автоматический экспорт декомпозиции
// в Jira через resty-клиент: создаётся родительская задача и задачи
// декомпозиции; на каждый ответ возвращается ключ вида IGR-N.
func TestExportDecomposition(t *testing.T) {
	var counter int
	jiraSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/api/2/issue" {
			http.NotFound(w, r)
			return
		}
		counter++
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"key":"IGR-%d"}`, counter)
	}))
	defer jiraSrv.Close()

	jiraClient := jira.NewClient(jira.Config{
		Host:       jiraSrv.URL,
		Email:      "dev@example.com",
		APIToken:   "token",
		Project:    "IGR",
		RetryCount: 1,
	})

	h := newFullTestServer(t, jiraClient)
	token := registerUser(t, h, "alice", "secret123")
	auth := bearer(token)

	projectID := createProject(t, h, token, "Проект H")
	decID := createDecomposition(t, h, token, projectID, "Декомпозиция H")
	createTask(t, h, token, projectID, decID,
		`{"title":"Задача Jira 1","task_type":"IDEV"}`)

	rec := doRequest(t, h, http.MethodPost,
		fmt.Sprintf("/api/projects/%d/decompositions/%d/export", projectID, decID), "", auth)
	if rec.Code != http.StatusOK {
		t.Fatalf("экспорт в Jira: код %d, тело %s", rec.Code, rec.Body.String())
	}
	var resp dto.ExportResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("экспорт в Jira: JSON: %v", err)
	}
	// Родительская задача + одна задача декомпозиции.
	if len(resp.Keys) != 2 {
		t.Errorf("ключи = %v, ожидалось 2 ключа", resp.Keys)
	}
}

// TestLogoutHandler проверяет выход: 200 и сброс cookie токена.
func TestLogoutHandler(t *testing.T) {
	h := newFullTestServer(t, nil)
	token := registerUser(t, h, "alice", "secret123")

	rec := doRequest(t, h, http.MethodPost, "/api/user/logout", "", bearer(token))
	if rec.Code != http.StatusOK {
		t.Fatalf("выход: код %d, ожидалось 200", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["status"] != "ok" {
		t.Errorf("тело выхода = %s", rec.Body.String())
	}
	// Cookie токена сброшена (Max-Ages < 0 или пустая).
	cookies := rec.Result().Cookies()
	for _, ck := range cookies {
		if ck.Name == "leadhelper_token" && ck.MaxAge > 0 {
			t.Errorf("cookie токена не сброшена: %+v", ck)
		}
	}
}

// TestStaticServing проверяет отдачу фронтенда: index.html на «/»,
// статические файлы и SPA-fallback на index.html для неизвестных путей.
func TestStaticServing(t *testing.T) {
	h := newFullTestServer(t, nil)

	rec := doRequest(t, h, http.MethodGet, "/", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("index: код %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "leadhelper") {
		t.Errorf("index без содержимого: %s", rec.Body.String())
	}

	rec = doRequest(t, h, http.MethodGet, "/css/style.css", "", nil)
	if rec.Code != http.StatusOK {
		t.Errorf("css: код %d", rec.Code)
	}

	// SPA-fallback: неизвестный клиентский путь отдаёт index.html.
	rec = doRequest(t, h, http.MethodGet, "/projects/42/tasks", "", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "leadhelper") {
		t.Errorf("SPA-fallback: код %d, тело %s", rec.Code, rec.Body.String())
	}

	// Неизвестный API-маршрут — 404 JSON.
	rec = doRequest(t, h, http.MethodGet, "/api/unknown", "", nil)
	if rec.Code != http.StatusNotFound {
		t.Errorf("неизвестный API: код %d, ожидалось 404", rec.Code)
	}
}
