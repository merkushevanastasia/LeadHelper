package jira

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"leadhelper/internal/model/entity"
)

// newJiraTestServer создаёт тестовый сервер Jira: responses — коды ответов
// по порядку запросов (последний код повторяется), count — счётчик запросов,
// paths — пути всех запросов.
func newJiraTestServer(t *testing.T, responses []int) (*httptest.Server, *int32, *[]string) {
	t.Helper()
	var count int32
	paths := &[]string{}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&count, 1)
		*paths = append(*paths, r.URL.Path)
		idx := int(n) - 1
		if idx >= len(responses) {
			idx = len(responses) - 1
		}
		code := responses[idx]
		w.Header().Set("Content-Type", "application/json")
		if code >= 400 {
			w.WriteHeader(code)
			fmt.Fprintf(w, `{"errorMessages":["ошибка %d"]}`, code)
			return
		}
		w.WriteHeader(code)
		fmt.Fprintf(w, `{"key":"TEST-%d","id":"%d"}`, n, n)
	}))
	t.Cleanup(ts.Close)
	return ts, &count, paths
}

// TestExportDecompositionSuccess проверяет успешный экспорт: родительская
// задача-Story плюс задачи декомпозиции, все запросы на /rest/api/2/issue.
func TestExportDecompositionSuccess(t *testing.T) {
	ts, count, paths := newJiraTestServer(t, []int{http.StatusCreated})
	client := NewClient(Config{
		Host:       ts.URL,
		Email:      "dev@example.com",
		APIToken:   "token",
		Project:    "TEST",
		RetryCount: 3,
		RetryDelay: time.Millisecond,
	})

	d := entity.Decomposition{ID: 1, ProjectID: 1, Title: "Декомпозиция", Description: "описание"}
	tasks := []entity.Task{
		{ID: 1, DecompositionID: 1, Title: "задача 1", TaskType: entity.TaskTypeIDEV},
		{ID: 2, DecompositionID: 1, Title: "задача 2", TaskType: entity.TaskTypeRequirement},
	}

	keys, err := client.ExportDecomposition(context.Background(), d, tasks, "TEST")
	if err != nil {
		t.Fatalf("ExportDecomposition: %v", err)
	}
	if len(keys) != 3 {
		t.Errorf("keys = %v, ожидалось 3 ключа", keys)
	}
	if got := atomic.LoadInt32(count); got != 3 {
		t.Errorf("запросов = %d, ожидалось 3", got)
	}
	for _, p := range *paths {
		if p != "/rest/api/2/issue" {
			t.Errorf("путь = %q, ожидалось /rest/api/2/issue", p)
		}
	}
}

// TestExportDecompositionRetryOn500 проверяет ретрай при ответе 5xx:
// два ответа 500, затем успех; всего попыток 3.
func TestExportDecompositionRetryOn500(t *testing.T) {
	ts, count, _ := newJiraTestServer(t, []int{http.StatusInternalServerError, http.StatusInternalServerError, http.StatusCreated})
	client := NewClient(Config{Host: ts.URL, Project: "TEST", RetryCount: 3, RetryDelay: time.Millisecond})

	keys, err := client.ExportDecomposition(context.Background(), entity.Decomposition{Title: "D"}, nil, "TEST")
	if err != nil {
		t.Fatalf("ExportDecomposition: %v", err)
	}
	if len(keys) != 1 {
		t.Errorf("keys = %v, ожидалось 1 ключ", keys)
	}
	if got := atomic.LoadInt32(count); got != 3 {
		t.Errorf("попыток = %d, ожидалось 3", got)
	}
}

// TestExportDecompositionNoRetryOn400 проверяет, что ошибка 4xx
// не повторяется: ровно одна попытка.
func TestExportDecompositionNoRetryOn400(t *testing.T) {
	ts, count, _ := newJiraTestServer(t, []int{http.StatusBadRequest})
	client := NewClient(Config{Host: ts.URL, Project: "TEST", RetryCount: 3, RetryDelay: time.Millisecond})

	_, err := client.ExportDecomposition(context.Background(), entity.Decomposition{Title: "D"}, nil, "TEST")
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("err = %v, ожидалась ошибка с кодом 400", err)
	}
	if got := atomic.LoadInt32(count); got != 1 {
		t.Errorf("попыток = %d, ожидалось 1", got)
	}
}

// TestExportDecompositionNoHost проверяет, что без JIRA_HOST экспорт
// завершается ошибкой конфигурации.
func TestExportDecompositionNoHost(t *testing.T) {
	client := NewClient(Config{})
	_, err := client.ExportDecomposition(context.Background(), entity.Decomposition{}, nil, "")
	if err == nil || !strings.Contains(err.Error(), "JIRA_HOST") {
		t.Errorf("err = %v, ожидалась ошибка про JIRA_HOST", err)
	}
}

// TestIsRetryable проверяет классификацию ошибок: сетевые сбои и 5xx
// повторяемы, клиентские ошибки 4xx — нет.
func TestIsRetryable(t *testing.T) {
	retryable := []error{
		errors.New("jira: сервер вернул 500"),
		errors.New("jira: сервер вернул 502"),
		errors.New("dial tcp: connection refused"),
		errors.New("context deadline exceeded: timeout"),
		errors.New("unexpected EOF"),
	}
	for _, err := range retryable {
		if !isRetryable(err) {
			t.Errorf("isRetryable(%v) = false, ожидалось true", err)
		}
	}
	nonRetryable := []error{
		errors.New("jira: ошибка 400: bad request"),
		errors.New("jira: ошибка 401: unauthorized"),
		errors.New("jira: ошибка 404: not found"),
	}
	for _, err := range nonRetryable {
		if isRetryable(err) {
			t.Errorf("isRetryable(%v) = true, ожидалось false", err)
		}
	}
}

// TestExportDecompositionLinksAndEstimate проверяет экспорт связей задач и
// первоначальной оценки в Jira: задача с work=4 и review=2 получает
// timeoriginalestimate=21600 секунд; зеркальная пара depends (10↔11)
// создаёт ровно одну связь Relates через /rest/api/2/issueLink.
func TestExportDecompositionLinksAndEstimate(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	var bodies []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		paths = append(paths, r.URL.Path)
		bodies = append(bodies, string(body))
		mu.Unlock()
		n := len(paths)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"key":"TEST-%d","id":"%d"}`, n, n)
	}))
	t.Cleanup(ts.Close)

	client := NewClient(Config{Host: ts.URL, Project: "TEST", RetryCount: 1, RetryDelay: time.Millisecond})
	d := entity.Decomposition{ID: 1, Title: "Декомпозиция"}
	tasks := []entity.Task{
		{ID: 10, DecompositionID: 1, Title: "A", TaskType: entity.TaskTypeIDEV,
			EstimateWork: 4, EstimateReview: 2,
			Links: []entity.TaskLink{{LinkedTaskID: 11, LinkType: "depends"}}},
		{ID: 11, DecompositionID: 1, Title: "B", TaskType: entity.TaskTypeIDEV,
			Links: []entity.TaskLink{{LinkedTaskID: 10, LinkType: "depends"}}},
	}

	keys, err := client.ExportDecomposition(context.Background(), d, tasks, "TEST")
	if err != nil {
		t.Fatalf("ExportDecomposition: %v", err)
	}
	if len(keys) != 3 {
		t.Fatalf("keys = %v, ожидалось 3 ключа", keys)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(paths) != 4 {
		t.Fatalf("запросов = %d (paths=%v), ожидалось 4", len(paths), paths)
	}
	for i := 0; i < 3; i++ {
		if paths[i] != "/rest/api/2/issue" {
			t.Fatalf("путь %d = %q, ожидалось /rest/api/2/issue", i, paths[i])
		}
	}
	if paths[3] != "/rest/api/2/issueLink" {
		t.Fatalf("путь 3 = %q, ожидалось /rest/api/2/issueLink", paths[3])
	}
	if !strings.Contains(bodies[1], `"timeoriginalestimate":172800`) { // 6 дней * 8 ч * 3600
		t.Fatalf("первоначальная оценка не экспортирована: %s", bodies[1])
	}
	if !strings.Contains(bodies[3], `"name":"Relates"`) {
		t.Fatalf("тип связи не Relates: %s", bodies[3])
	}
	if !strings.Contains(bodies[3], `"inwardIssue":{"key":"TEST-2"}`) ||
		!strings.Contains(bodies[3], `"outwardIssue":{"key":"TEST-3"}`) {
		t.Fatalf("ключи связи неверны: %s", bodies[3])
	}
}

// TestExportDecompositionProjectKeyAndExternalLink проверяет, что задачи
// декомпозиции создаются в указанном Jira-проекте (переопределяя глобальный
// ключ из конфигурации) и что для задачи с заполненным ExternalJiraKey
// создаётся связь Relates на внешний ключ (кросс-проектно).
func TestExportDecompositionProjectKeyAndExternalLink(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	var bodies []string
	counter := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		paths = append(paths, r.URL.Path)
		bodies = append(bodies, string(body))
		counter++
		n := counter
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"key":"OTHER-%d","id":"%d"}`, n, n)
	}))
	t.Cleanup(ts.Close)

	client := NewClient(Config{Host: ts.URL, Project: "GLOBAL", RetryCount: 1, RetryDelay: time.Millisecond})
	d := entity.Decomposition{ID: 1, Title: "Декомпозиция"}
	tasks := []entity.Task{
		{ID: 10, DecompositionID: 1, Title: "A", TaskType: entity.TaskTypeIDEV, ExternalJiraKey: "IGR-294"},
	}

	keys, err := client.ExportDecomposition(context.Background(), d, tasks, "OTHER")
	if err != nil {
		t.Fatalf("ExportDecomposition: %v", err)
	}
	if len(keys) != 2 {
		t.Fatalf("keys = %v, ожидалось 2 ключа (родитель + задача)", keys)
	}

	mu.Lock()
	defer mu.Unlock()
	issueCount, linkCount := 0, 0
	for i, p := range paths {
		switch p {
		case "/rest/api/2/issue":
			issueCount++
			if !strings.Contains(bodies[i], `"project":{"key":"OTHER"}`) {
				t.Errorf("запрос #%d: проект не OTHER: %s", i, bodies[i])
			}
		case "/rest/api/2/issueLink":
			linkCount++
			if !strings.Contains(bodies[i], `"outwardIssue":{"key":"IGR-294"}`) {
				t.Errorf("связь #%d не ведёт на внешний ключ: %s", i, bodies[i])
			}
			if !strings.Contains(bodies[i], `"inwardIssue":{"key":"OTHER-2"}`) {
				t.Errorf("связь #%d: inward не OTHER-2: %s", i, bodies[i])
			}
		}
	}
	if issueCount != 2 {
		t.Errorf("запросов к issue = %d, ожидалось 2", issueCount)
	}
	if linkCount != 1 {
		t.Errorf("связей = %d, ожидалась 1", linkCount)
	}
}

// TestExternalLinkTypeName проверяет маппинг типов связи внешней задачи
// на имена типов связи Jira: depends → Depends on, after → после,
// before → до, duplicate → Duplicate; пустое и неизвестное → Relates.
func TestExternalLinkTypeName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"depends", "Depends on"},
		{"after", "после"},
		{"before", "до"},
		{"duplicate", "Duplicate"},
		{"", "Relates"},
		{"relates", "Relates"},
		{"что-то-новое", "Relates"},
	}
	for _, c := range cases {
		if got := externalLinkTypeName(c.in); got != c.want {
			t.Errorf("externalLinkTypeName(%q) = %q, ожидалось %q", c.in, got, c.want)
		}
	}
}
