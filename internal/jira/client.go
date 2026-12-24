package jira

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"

	"leadhelper/internal/model/entity"
)

// maxJiraLogBody — максимальный размер тела, логируемого в debug-логах Jira.
const maxJiraLogBody = 64 * 1024

// Config описывает подключение к Jira.
type Config struct {
	// Host — базовый URL сервера Jira (например, https://jira.example.com).
	Host string
	// Email — учётная запись для basic-аутентификации.
	Email string
	// APIToken — API-токен Jira.
	APIToken string
	// Project — ключ проекта Jira по умолчанию.
	Project string
	// RetryCount — число повторных попыток при сбое (0 — без повторов).
	RetryCount int
	// RetryDelay — пауза между повторными попытками.
	RetryDelay time.Duration
	// Timeout — полный таймаут запроса к Jira (0 — 30 секунд).
	Timeout time.Duration
	// ConnectTimeout — таймаут установки соединения (0 — 10 секунд).
	ConnectTimeout time.Duration
}

// Client — экспортёр декомпозиций в Jira.
type Client struct {
	http *resty.Client
	cfg  Config
}

// NewClient создаёт клиент Jira на базе resty с basic-аутентификацией
// парой email:api-токен. Таймауты запросов берутся из конфигурации:
// Timeout — полный таймаут, ConnectTimeout — таймаут соединения.
func NewClient(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	connectTimeout := cfg.ConnectTimeout
	if connectTimeout <= 0 {
		connectTimeout = 10 * time.Second
	}
	rc := resty.New().
		SetBaseURL(strings.TrimRight(cfg.Host, "/")).
		SetBasicAuth(cfg.Email, cfg.APIToken).
		SetHeader("Content-Type", "application/json").
		SetTimeout(timeout).
		SetTransport(&debugTransport{base: &nethttp.Transport{
			DialContext: (&net.Dialer{Timeout: connectTimeout}).DialContext,
		}})
	rc.OnAfterResponse(func(_ *resty.Client, resp *resty.Response) error {
		slog.Default().Debug("jira response",
			"status", resp.StatusCode(),
			"headers", resp.Header(),
			"body", truncateJiraBody(string(resp.Body())),
		)
		return nil
	})
	return &Client{http: rc, cfg: cfg}
}

// debugTransport оборачивает http.RoundTripper и логирует на уровне debug
// КАЖДЫЙ запрос к Jira: метод, путь, заголовки (включая Authorization),
// тело запроса и сетевые ошибки. Тело запроса читается и восстанавливается,
// поэтому обработка не затрагивается.
type debugTransport struct {
	base nethttp.RoundTripper
}

// RoundTrip логирует запрос и делегирует базовому транспорту.
func (t *debugTransport) RoundTrip(req *nethttp.Request) (*nethttp.Response, error) {
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewReader(body))
	}
	slog.Default().Debug("jira request",
		"method", req.Method,
		"url", req.URL.String(),
		"headers", req.Header,
		"body", truncateJiraBody(string(body)),
	)
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		slog.Default().Debug("jira request failed",
			"method", req.Method,
			"url", req.URL.String(),
			"error", err.Error(),
		)
	}
	return resp, err
}

// truncateJiraBody обрезает тело до maxJiraLogBody с пометкой.
func truncateJiraBody(s string) string {
	if len(s) <= maxJiraLogBody {
		return s
	}
	return s[:maxJiraLogBody] + "...(truncated)"
}

// issuePayload — тело задачи Jira API.
type issuePayload struct {
	Fields issueFields `json:"fields"`
}

// issueFields — содержимое задачи Jira.
type issueFields struct {
	Project     issueProject `json:"project"`
	Summary     string       `json:"summary"`
	Description string       `json:"description"`
	IssueType   issueType    `json:"issuetype"`
	Labels      []string     `json:"labels,omitempty"`
	// TimeOriginalEstimate — первоначальная оценка задачи в секундах.
	TimeOriginalEstimate int64 `json:"timeoriginalestimate,omitempty"`
}

// issueProject — ключ проекта Jira.
type issueProject struct {
	Key string `json:"key"`
}

// issueType — тип задачи Jira.
type issueType struct {
	Name string `json:"name"`
}

// issueLinkPayload — тело связи между двумя задачами Jira API.
type issueLinkPayload struct {
	Type         issueLinkType `json:"type"`
	InwardIssue  issueLinkKey  `json:"inwardIssue"`
	OutwardIssue issueLinkKey  `json:"outwardIssue"`
}

// issueLinkType — тип связи Jira (например, Relates).
type issueLinkType struct {
	Name string `json:"name"`
}

// issueLinkKey — ключ задачи Jira в связи.
type issueLinkKey struct {
	Key string `json:"key"`
}

// ExportDecomposition отправляет декомпозицию и её задачи в Jira: сначала
// создаётся задача-родитель для декомпозиции, затем по одной задаче на каждую
// подзадачу с первоначальной оценкой (timeoriginalestimate = работы + ревью
// в секундах), затем связи Relates между задачами по внутренним связям
// (depends/contained, дедуплицированные пары). При сбое (сеть или 5xx)
// отправка повторяется RetryCount раз с паузой RetryDelay. Возвращает список
// созданных ключей задач Jira.
// projectKey — ключ Jira-проекта, в который создаются задачи; пустая строка —
// используется JIRA_PROJECT_KEY из конфигурации.
func (c *Client) ExportDecomposition(ctx context.Context, d entity.Decomposition, tasks []entity.Task, projectKey string) ([]string, error) {
	if c.cfg.Host == "" {
		return nil, fmt.Errorf("jira: хост не настроен (JIRA_HOST)")
	}
	if projectKey == "" {
		projectKey = c.cfg.Project
	}
	keys := []string{}
	taskKeys := make(map[int64]string, len(tasks))

	parentPayload := issuePayload{Fields: issueFields{
		Project:     issueProject{Key: projectKey},
		Summary:     "[Декомпозиция] " + d.Title,
		Description: decompositionDescription(d, tasks),
		IssueType:   issueType{Name: "Story"},
	}}
	parentKey, err := c.createIssueWithRetry(ctx, parentPayload)
	if err != nil {
		return nil, fmt.Errorf("jira: задача декомпозиции: %w", err)
	}
	keys = append(keys, parentKey)

	for _, t := range tasks {
		payload := issuePayload{Fields: issueFields{
			Project:              issueProject{Key: projectKey},
			Summary:              taskSummary(t),
			Description:          taskDescription(t),
			IssueType:            issueType{Name: jiraIssueType(t.TaskType)},
			Labels:               []string{string(t.TaskType)},
			TimeOriginalEstimate: estimateSeconds(t),
		}}
		key, err := c.createIssueWithRetry(ctx, payload)
		if err != nil {
			return keys, fmt.Errorf("jira: задача %q: %w", t.Title, err)
		}
		keys = append(keys, key)
		taskKeys[t.ID] = key
	}
	if err := c.createTaskLinks(ctx, tasks, taskKeys); err != nil {
		return keys, err
	}
	return keys, nil
}

// createIssueWithRetry создаёт задачу в Jira с повторными попытками.
func (c *Client) createIssueWithRetry(ctx context.Context, payload issuePayload) (string, error) {
	var attempts = c.cfg.RetryCount + 1
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(c.cfg.RetryDelay)
		}
		key, err := c.createIssue(ctx, payload)
		if err == nil {
			return key, nil
		}
		lastErr = err
		if !isRetryable(err) {
			return "", err
		}
	}
	return "", lastErr
}

// createIssue выполняет один POST /rest/api/2/issue.
func (c *Client) createIssue(ctx context.Context, payload issuePayload) (string, error) {
	var result struct {
		Key string `json:"key"`
		ID  string `json:"id"`
	}
	resp, err := c.http.R().SetContext(ctx).SetBody(payload).SetResult(&result).Post("/rest/api/2/issue")
	if err != nil {
		return "", err
	}
	if resp.StatusCode() >= 500 {
		return "", fmt.Errorf("jira: сервер вернул %d", resp.StatusCode())
	}
	if resp.StatusCode() >= 400 {
		return "", fmt.Errorf("jira: ошибка %d: %s", resp.StatusCode(), string(resp.Body()))
	}
	return result.Key, nil
}

// workingDayHours — длительность рабочего дня в часах: оценки задач хранятся
// в днях, а поле timeoriginalestimate Jira принимает секунды.
const workingDayHours = 8

// estimateSeconds переводит первоначальную оценку задачи (работы + ревью,
// в днях) в секунды для поля timeoriginalestimate Jira: 1 день = 8 часов.
func estimateSeconds(t entity.Task) int64 {
	return int64(t.EstimateWork+t.EstimateReview) * workingDayHours * 3600
}

// createTaskLinks создаёт связи типа Relates между задачами декомпозиции по
// их внутренним связям (depends/contained). Пары дедуплицируются (ключ
// min-max), связи задачи с самой собой и задачи без ключа Jira пропускаются.
// Кроме того, для каждой задачи с заполненным ExternalJiraKey создаётся связь Relates
// на этот ключ (внешняя задача может находиться в другом проекте Jira).
// При сбое (сеть или 5xx) повторение — RetryCount раз с паузой RetryDelay.
func (c *Client) createTaskLinks(ctx context.Context, tasks []entity.Task, taskKeys map[int64]string) error {
	seen := map[string]bool{}
	for _, t := range tasks {
		srcKey, ok := taskKeys[t.ID]
		if !ok {
			continue
		}
		for _, l := range t.Links {
			if l.LinkedTaskID == t.ID {
				continue
			}
			dstKey, ok := taskKeys[l.LinkedTaskID]
			if !ok {
				continue
			}
			pair := pairKey(t.ID, l.LinkedTaskID)
			if seen[pair] {
				continue
			}
			seen[pair] = true
			payload := issueLinkPayload{
				Type:         issueLinkType{Name: "Relates"},
				InwardIssue:  issueLinkKey{Key: srcKey},
				OutwardIssue: issueLinkKey{Key: dstKey},
			}
			if err := c.createIssueLinkWithRetry(ctx, payload); err != nil {
				return fmt.Errorf("jira: связь задач %q: %w", t.Title, err)
			}
		}
		if t.ExternalJiraKey != "" {
			pair := "ext:" + srcKey + ":" + t.ExternalJiraKey
			if !seen[pair] {
				seen[pair] = true
				extPayload := issueLinkPayload{
					Type:         issueLinkType{Name: externalLinkTypeName(t.ExternalLinkType)},
					InwardIssue:  issueLinkKey{Key: srcKey},
					OutwardIssue: issueLinkKey{Key: t.ExternalJiraKey},
				}
				if err := c.createIssueLinkWithRetry(ctx, extPayload); err != nil {
					return fmt.Errorf("jira: связь задач %q: %w", t.Title, err)
				}
			}
		}
	}
	return nil
}

// externalLinkTypeName сопоставляет тип связи внешней задачи с именем типа
// связи Jira: «depends» → Depends on, «after» → после (постановка выполняется
// после внешней задачи), «before» → перед (до внешней задачи), «duplicate» →
// Duplicate; пустое/неизвестное значение → Relates.
func externalLinkTypeName(linkType string) string {
	switch linkType {
	case "depends":
		return "Depends on"
	case "after":
		return "после"
	case "before":
		return "до"
	case "duplicate":
		return "Duplicate"
	default:
		return "Relates"
	}
}

// pairKey возвращает ключ пары задач, независимый от порядка (мин-макс ID).
func pairKey(a, b int64) string {
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("%d-%d", a, b)
}

// createIssueLinkWithRetry создаёт связь в Jira с повторными попытками.
func (c *Client) createIssueLinkWithRetry(ctx context.Context, payload issueLinkPayload) error {
	attempts := c.cfg.RetryCount + 1
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			time.Sleep(c.cfg.RetryDelay)
		}
		err := c.createIssueLink(ctx, payload)
		if err == nil {
			return nil
		}
		lastErr = err
		if !isRetryable(err) {
			return err
		}
	}
	return lastErr
}

// createIssueLink выполняет один POST /rest/api/2/issueLink.
func (c *Client) createIssueLink(ctx context.Context, payload issueLinkPayload) error {
	resp, err := c.http.R().SetContext(ctx).SetBody(payload).Post("/rest/api/2/issueLink")
	if err != nil {
		return err
	}
	if resp.StatusCode() >= 500 {
		return fmt.Errorf("jira: сервер вернул %d", resp.StatusCode())
	}
	if resp.StatusCode() >= 400 {
		return fmt.Errorf("jira: ошибка %d: %s", resp.StatusCode(), string(resp.Body()))
	}
	return nil
}

// isRetryable определяет, стоит ли повторять попытку: сетевые ошибки и 5xx.
func isRetryable(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "сервер вернул 5") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "EOF")
}

// decompositionDescription собирает текстовое описание декомпозиции.
func decompositionDescription(d entity.Decomposition, tasks []entity.Task) string {
	var b strings.Builder
	b.WriteString(d.Description)
	b.WriteString("\n\nЗадачи декомпозиции:\n")
	for _, t := range tasks {
		fmt.Fprintf(&b, "- [%s] %s\n", t.TaskType, t.Title)
	}
	return b.String()
}

// taskSummary формирует заголовок задачи Jira.
func taskSummary(t entity.Task) string {
	return fmt.Sprintf("[%s] %s", t.TaskType, t.Title)
}

// taskDescription возвращает описание задачи Jira. Описание задачи уже
// собрано целиком (включая ссылки-постановки, репозиторий, ветку, оценку,
// даты и чек-лист) и хранится в tasks.description; ссылки заданы в wiki-
// разметке [название|URL], которую Jira отображает кликабельными.
func taskDescription(t entity.Task) string {
	return t.Description
}

// jiraIssueType сопоставляет доменный тип задачи с типом задачи Jira.
func jiraIssueType(tt entity.TaskType) string {
	switch tt {
	case entity.TaskTypeBUG:
		return "Bug"
	case entity.TaskTypeRequirement:
		return "Story"
	default:
		return "Task"
	}
}
