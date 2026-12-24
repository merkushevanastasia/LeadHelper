package service

import (
	"context"
	"errors"
	"fmt"
	"leadhelper/internal/repository"
	"log/slog"
	"strings"
	"time"

	"leadhelper/internal/model/entity"
)

// TaskService управляет задачами декомпозиций: создаёт, редактирует,
// связывает и удаляет задачи. Применяет значения по умолчанию (тип IDEV,
// тип связи depends), вычисляет дату начала (текущий день либо дата
// окончания самой последней задачи-зависимости), проверяет, что репозиторий
// и ветка принадлежат проекту декомпозиции, и собирает полное описание
// задачи: репозиторий, ветка, ссылки-постановки в wiki-разметке, разделы
// «В рамках текущей задачи» и DOD, оценку, даты и чек-лист. Описание
// хранится в таблице tasks целиком и используется при экспорте в Jira.
type TaskService struct {
	tasks    repository.TaskRepository
	decomps  repository.DecompositionRepository
	projects repository.ProjectRepository
	repos    repository.RepositoryRepository
	branches repository.BranchRepository
	labels   repository.LabelRepository
}

// NewTaskService создаёт сервис задач.
func NewTaskService(tasks repository.TaskRepository, decomps repository.DecompositionRepository, projects repository.ProjectRepository, repos repository.RepositoryRepository, branches repository.BranchRepository, labels repository.LabelRepository) *TaskService {
	return &TaskService{tasks: tasks, decomps: decomps, projects: projects, repos: repos, branches: branches, labels: labels}
}

// Create создаёт задачу в декомпозиции; ErrForbidden для чужих объектов
// (декомпозиция, репозиторий, ветка), ErrInvalidInput при некорректных данных.
func (s *TaskService) Create(ctx context.Context, ownerID, decompositionID int64, t entity.Task) (entity.Task, error) {
	slog.Default().Debug("service.Task.create", "ownerID", ownerID, "decompositionID", decompositionID, "title", t.Title)
	dec, err := s.requireDecompositionOwnership(ctx, ownerID, decompositionID)
	if err != nil {
		return entity.Task{}, err
	}
	t.DecompositionID = decompositionID
	if err := s.checkEntities(ctx, dec.ProjectID, t); err != nil {
		return entity.Task{}, err
	}
	t = s.applyDefaults(t)
	t = s.applyTitlePrefix(ctx, t)
	if err := s.applyStartDate(ctx, &t); err != nil {
		return entity.Task{}, err
	}
	s.applyEndDate(&t)
	if err := validateTask(t); err != nil {
		return entity.Task{}, err
	}
	t.Description = s.buildDescription(ctx, t)
	return s.tasks.Create(ctx, t)
}

// List возвращает задачи декомпозиции; ErrForbidden для чужих объектов.
func (s *TaskService) List(ctx context.Context, ownerID, decompositionID int64) ([]entity.Task, error) {
	if _, err := s.requireDecompositionOwnership(ctx, ownerID, decompositionID); err != nil {
		return nil, err
	}
	tasks, err := s.tasks.ListByDecomposition(ctx, decompositionID)
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		fillExtrasFromDescription(&tasks[i])
	}
	return tasks, nil
}

// Get возвращает задачу; ErrForbidden для чужих объектов.
func (s *TaskService) Get(ctx context.Context, ownerID, taskID int64) (entity.Task, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return entity.Task{}, err
	}
	if _, err := s.requireDecompositionOwnership(ctx, ownerID, task.DecompositionID); err != nil {
		return entity.Task{}, err
	}
	fillExtrasFromDescription(&task)
	return task, nil
}

// Update изменяет задачу; ErrForbidden для чужих объектов.
func (s *TaskService) Update(ctx context.Context, ownerID, taskID int64, t entity.Task) (entity.Task, error) {
	slog.Default().Debug("service.Task.update", "ownerID", ownerID, "taskID", taskID, "title", t.Title)
	existing, err := s.Get(ctx, ownerID, taskID)
	if err != nil {
		return entity.Task{}, err
	}
	dec, err := s.decomps.GetByID(ctx, existing.DecompositionID)
	if err != nil {
		return entity.Task{}, err
	}
	t.ID = existing.ID
	t.DecompositionID = existing.DecompositionID
	if err := s.checkEntities(ctx, dec.ProjectID, t); err != nil {
		return entity.Task{}, err
	}
	t = s.applyDefaults(t)
	t = s.applyTitlePrefix(ctx, t)
	if err := s.applyStartDate(ctx, &t); err != nil {
		return entity.Task{}, err
	}
	s.applyEndDate(&t)
	if err := validateTask(t); err != nil {
		return entity.Task{}, err
	}
	t.Description = s.buildDescription(ctx, t)
	return s.tasks.Update(ctx, t)
}

// Delete удаляет задачу; ErrForbidden для чужих объектов.
func (s *TaskService) Delete(ctx context.Context, ownerID, taskID int64) error {
	slog.Default().Debug("service.Task.delete", "ownerID", ownerID, "taskID", taskID)
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return err
	}
	if _, err := s.requireDecompositionOwnership(ctx, ownerID, task.DecompositionID); err != nil {
		return err
	}
	return s.tasks.Delete(ctx, taskID)
}

// ExportFile собирает документ задачи в Markdown (заголовок, тип, даты,
// связи и полное описание) и возвращает имя файла и содержимое для
// скачивания. ErrForbidden для чужих объектов, ErrNotFound для
// несуществующей задачи.
func (s *TaskService) ExportFile(ctx context.Context, ownerID, taskID int64) (string, string, error) {
	task, err := s.Get(ctx, ownerID, taskID)
	if err != nil {
		return "", "", err
	}
	desc := s.buildDescription(ctx, task)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", task.Title)
	fmt.Fprintf(&b, "**Тип задачи:** %s\n\n", task.TaskType)
	if task.StartDate != nil {
		fmt.Fprintf(&b, "**Дата начала:** %s\n\n", task.StartDate.Format("02.01.2006"))
	}
	if task.EndDate != nil {
		fmt.Fprintf(&b, "**Дата окончания:** %s\n\n", task.EndDate.Format("02.01.2006"))
	}
	if len(task.Links) > 0 {
		b.WriteString("**Связи:**\n")
		for _, l := range task.Links {
			title := fmt.Sprintf("задача #%d", l.LinkedTaskID)
			if linked, err := s.tasks.GetByID(ctx, l.LinkedTaskID); err == nil {
				title = linked.Title
			}
			fmt.Fprintf(&b, "- %s → «%s» (задача #%d)\n", linkTypeLabel(l.LinkType), title, l.LinkedTaskID)
		}
		b.WriteString("\n")
	}
	if names := s.labelNames(ctx, task.LabelIDs); len(names) > 0 {
		fmt.Fprintf(&b, "**Метки:** %s\n\n", strings.Join(names, ", "))
	}
	b.WriteString(desc)
	b.WriteString("\n")
	return exportFilename(task), b.String(), nil
}

// linkTypeLabel переводит внутренний тип связи в человекочитаемый текст
// для экспорта: depends → «Зависит от», contained → «Содержится в».
func linkTypeLabel(linkType string) string {
	switch linkType {
	case "depends":
		return "Зависит от"
	case "contained":
		return "Содержится в"
	default:
		return linkType
	}
}

// exportFilename формирует безопасное имя файла для экспорта задачи:
// task-<id>-<slug>.md, где slug — заголовок, очищенный от символов,
// безопасных для имени файла; если заголовок не содержит подходящих-символов — task-<id>.md.
func exportFilename(t entity.Task) string {
	slug := strings.Map(func(r rune) rune {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_':
			return r
		case r == ' ':
			return '-'
		default:
			return -1
		}
	}, strings.ToLower(strings.TrimSpace(t.Title)))
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return fmt.Sprintf("task-%d.md", t.ID)
	}
	return fmt.Sprintf("task-%d-%s.md", t.ID, slug)
}

// requireDecompositionOwnership проверяет цепочку владения:
// декомпозиция → проект → пользователь.
func (s *TaskService) requireDecompositionOwnership(ctx context.Context, ownerID, decompositionID int64) (entity.Decomposition, error) {
	dec, err := s.decomps.GetByID(ctx, decompositionID)
	if err != nil {
		return entity.Decomposition{}, err
	}
	project, err := s.projects.GetByID(ctx, dec.ProjectID)
	if err != nil {
		return entity.Decomposition{}, err
	}
	if project.OwnerID != ownerID {
		return entity.Decomposition{}, entity.ErrForbidden
	}
	return dec, nil
}

// checkEntities проверяет, что связанный репозиторий и ветка связаны с
// проектом декомпозиции: репозиторий должен быть привязан к проекту
// (many-to-many), ветка — к репозиторию, привязанному к проекту
// (один-ко-многим); ErrForbidden для чужих объектов.
func (s *TaskService) checkEntities(ctx context.Context, projectID int64, t entity.Task) error {
	for _, rid := range t.RepositoryIDs {
		repo, err := s.repos.GetByID(ctx, rid)
		if err != nil {
			return err
		}
		if !containsID(repo.ProjectIDs, projectID) {
			return entity.ErrForbidden
		}
	}
	for _, lid := range t.LabelIDs {
		label, err := s.labels.GetByID(ctx, lid)
		if err != nil {
			return err
		}
		if label.ProjectID != projectID {
			return entity.ErrForbidden
		}
	}
	if t.BranchID != nil {
		branch, err := s.branches.GetByID(ctx, *t.BranchID)
		if err != nil {
			return err
		}
		repo, err := s.repos.GetByID(ctx, branch.RepositoryID)
		if err != nil {
			return err
		}
		if !containsID(repo.ProjectIDs, projectID) {
			return entity.ErrForbidden
		}
	}
	return nil
}

// containsID проверяет наличие идентификатора в списке.
func containsID(ids []int64, id int64) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// applyDefaults применяет значения по умолчанию: пустой тип — IDEV,
// пустой тип связи — depends.
func (s *TaskService) applyDefaults(t entity.Task) entity.Task {
	if t.TaskType == "" {
		t.TaskType = entity.TaskTypeIDEV
	}
	for i := range t.Links {
		if t.Links[i].LinkType == "" {
			t.Links[i].LinkType = "depends"
		}
	}
	return t
}

// applyStartDate заполняет дату начала: если задача зависит от других задач,
// дата начала — окончание самой последней из них (при отсутствии окончания
// её дата начала); иначе — текущий день. Явно заданная дата не меняется.
func (s *TaskService) applyStartDate(ctx context.Context, t *entity.Task) error {
	if t.StartDate != nil {
		return nil
	}
	var best *time.Time
	for _, link := range t.Links {
		if link.LinkType != "depends" || link.LinkedTaskID == 0 || link.LinkedTaskID == t.ID {
			continue
		}
		linked, err := s.tasks.GetByID(ctx, link.LinkedTaskID)
		if err != nil {
			if errors.Is(err, entity.ErrNotFound) {
				continue
			}
			return err
		}
		candidate := linked.EndDate
		if candidate == nil {
			candidate = linked.StartDate
		}
		if candidate == nil {
			continue
		}
		if best == nil || candidate.After(*best) {
			best = candidate
		}
	}
	if best != nil {
		t.StartDate = best
		return nil
	}
	now := time.Now()
	t.StartDate = &now
	return nil
}

// applyEndDate заполняет дату окончания, если она не указана: дата начала
// плюс первоначальная оценка задачи (в днях).
func (s *TaskService) applyEndDate(t *entity.Task) {
	if t.EndDate != nil || t.StartDate == nil {
		return
	}
	end := t.StartDate.AddDate(0, 0, t.EstimateTotal())
	t.EndDate = &end
}

// Description возвращает собранное описание задачи в wiki-разметке (как
// уходит в Confluence/Jira): секции «Информация/требования», «Описание»,
// «Действия», «DOD», оценки и даты.
func (s *TaskService) Description(ctx context.Context, ownerID, taskID int64) (string, error) {
	task, err := s.Get(ctx, ownerID, taskID)
	if err != nil {
		return "", err
	}
	return s.buildDescription(ctx, task), nil
}

// buildDescription собирает полное описание задачи по шаблону: секция
// «+*Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ):*+» (выбранные
// репозитории — автоматически в wiki-разметке [название|URL], место
// исправления, ссылки-постановки в wiki-разметке [название|URL]), секция
// «+*Описание:*+» (свободный текст, по умолчанию «Необходимо»), разделы
// «{+}*Действия в рамках текущей задачи*{+}:» и «{+}*DOD*{+}:», оценка и
// дата начала. Пункты всех списков разделяются «;», последний пункт списка
// завершается «.»; отдельная секция «Чек-лист» не выводится (те же пункты
// уже входят в DOD и действия). Сборка идемпотентна: описание
// пересобирается из полей задачи при каждом сохранении, поэтому
// повторное редактирование не дублирует секции.
func (s *TaskService) buildDescription(ctx context.Context, t entity.Task) string {
	base := extractBaseDescription(strings.TrimSpace(t.Description))
	var b strings.Builder

	infoItems := []string{}
	if len(t.RepositoryIDs) > 0 {
		// Заголовок списка репозиториев перед их ссылками.
		infoItems = append(infoItems, "Репозитории")
	}
	for _, rid := range t.RepositoryIDs {
		repo, err := s.repos.GetByID(ctx, rid)
		if err != nil {
			continue
		}
		if repo.Link != "" {
			infoItems = append(infoItems, fmt.Sprintf("[%s|%s]", repo.Name, repo.Link))
		} else {
			infoItems = append(infoItems, repo.Name)
		}
	}
	if t.WorkArea != "" {
		infoItems = append(infoItems, "Место исправления: "+t.WorkArea)
	}
	for _, item := range t.ExtraInfo {
		item = strings.TrimSpace(item)
		if item != "" {
			infoItems = append(infoItems, item)
		}
	}
	infoItems = append(infoItems, t.Info...)
	for _, ref := range t.Refs {
		if ref.URL == "" {
			continue
		}
		// Текст ссылки — имя ссылки (Название); при пустом имени — fallback на
		// подпись (Label), затем на generic-«ссылка» (ТЗ, п.4 m:3173).
		text := strings.TrimSpace(ref.Name)
		if text == "" {
			text = strings.TrimSpace(ref.Label)
		}
		if text == "" {
			text = "ссылка"
		}
		infoItems = append(infoItems, fmt.Sprintf("[%s|%s]", text, ref.URL))
	}
	b.WriteString("+*Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ):*+\n")
	writeWikiList(&b, infoItems)

	b.WriteString("+*Описание:*+\n")
	if base == "" {
		base = "Необходимо"
	}
	b.WriteString(base + "\n")

	scopeItems := []string{}
	for _, item := range t.ExtraScope {
		item = strings.TrimSpace(item)
		if item != "" {
			scopeItems = append(scopeItems, item)
		}
	}
	scopeItems = append(scopeItems, splitItems(t.Scope)...)
	if len(scopeItems) > 0 {
		b.WriteString("{+}*Действия в рамках текущей задачи*{+}:\n")
		writeWikiList(&b, scopeItems)
	}

	dodItems := []string{}
	for _, item := range t.ExtraDod {
		item = strings.TrimSpace(item)
		if item != "" {
			dodItems = append(dodItems, item)
		}
	}
	dodItems = append(dodItems, splitItems(t.DOD)...)
	if len(dodItems) > 0 {
		b.WriteString("{+}*DOD*{+}:\n")
		writeWikiList(&b, dodItems)
	}

	if t.EstimateWork > 0 || t.EstimateReview > 0 {
		fmt.Fprintf(&b, "Estimate work: %dd.\n", t.EstimateWork)
		fmt.Fprintf(&b, "Estimate review: %dd.\n", t.EstimateReview)
		fmt.Fprintf(&b, "(Estimate sum: %dd)\n", t.EstimateTotal())
	}
	if t.StartDate != nil {
		fmt.Fprintf(&b, "Дата начала: %s\n", t.StartDate.Format("02/Jan/06"))
	}
	return strings.TrimSpace(b.String())
}

// writeWikiList выводит пункты списка в wiki-разметке: все пункты
// разделяются «;», последний пункт завершается «.» (формат описания для
// импорта в Confluence/Jira).
func writeWikiList(b *strings.Builder, items []string) {
	for i, item := range items {
		// Нормализация: пункт не должен нести собственную конечную
		// пунктуацию — разделитель «;» (или «.» для последнего) добавляется
		// один раз.
		item = strings.TrimRight(item, " \t;.")
		term := ";"
		if i == len(items)-1 {
			term = "."
		}
		fmt.Fprintf(b, "* %s%s\n", item, term)
	}
}

// extractBaseDescription выделяет свободный текст задачи (секция
// «Описание») из уже собранного описания; для нового или свободного текста
// возвращает его как есть.
func extractBaseDescription(desc string) string {
	d := strings.TrimSpace(desc)
	const marker = "+*Описание:*+"
	if idx := strings.Index(d, marker); idx >= 0 {
		rest := d[idx+len(marker):]
		for _, stop := range []string{"{+}*DOD*{+}:", "{+}*Действия в рамках текущей задачи*{+}:", "Оценка работы:", "Estimate work:", "Чек-лист:", "Дата начала:"} {
			if end := strings.Index(rest, stop); end >= 0 {
				rest = rest[:end]
			}
		}
		base := strings.TrimSpace(rest)
		if base == "Необходимо" {
			return ""
		}
		return base
	}
	if idx := strings.Index(d, "+*Информация/требования"); idx >= 0 {
		d = strings.TrimSpace(d[:idx])
	}
	return d
}

// splitItems разбивает список пунктов (Scope/DOD) на непустые строки.
func splitItems(s string) []string {
	items := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			items = append(items, line)
		}
	}
	return items
}

// fillExtrasFromDescription заполняет ExtraScope/ExtraDod из секций описания,
// если они пусты: свободные строки хранятся только внутри description
// (отдельных колонок в БД нет), поэтому при загрузке задачи они должны
// восстанавливаться, иначе ручные строки теряются при редактировании.
func fillExtrasFromDescription(t *entity.Task) {
	if t == nil || strings.TrimSpace(t.Description) == "" {
		return
	}
	if len(t.ExtraScope) == 0 {
		t.ExtraScope = parseSectionExtras(t.Description, "{+}*Действия в рамках текущей задачи*{+}:", splitItems(t.Scope))
	}
	if len(t.ExtraDod) == 0 {
		t.ExtraDod = parseSectionExtras(t.Description, "{+}*DOD*{+}:", splitItems(t.DOD))
	}
}

// parseSectionExtras извлекает пункты секции описания (строки вида
// «* пункт;», последний пункт завершается «.»), исключая пункты чек-листа
// (known): оставшиеся пункты — свободные строки ручного ввода.
func parseSectionExtras(desc, header string, known []string) []string {
	items := []string{}
	in := false
	for _, line := range strings.Split(desc, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == header {
			in = true
			continue
		}
		if !in {
			continue
		}
		if strings.HasPrefix(trimmed, "{+") || strings.HasPrefix(trimmed, "+*") {
			break
		}
		if strings.HasPrefix(trimmed, "Оценка работы:") || strings.HasPrefix(trimmed, "Estimate work:") || strings.HasPrefix(trimmed, "Дата начала:") {
			break
		}
		if !strings.HasPrefix(trimmed, "* ") {
			continue
		}
		item := strings.TrimSpace(strings.TrimPrefix(trimmed, "* "))
		item = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(item, ";"), "."))
		if item == "" {
			continue
		}
		dup := false
		for _, k := range known {
			kk := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSpace(k), ";"), "."))
			if kk == item {
				dup = true
				break
			}
		}
		if !dup {
			items = append(items, item)
		}
	}
	return items
}

// labelNames возвращает названия меток по идентификаторам (пропускает
// несуществующие).
func (s *TaskService) labelNames(ctx context.Context, ids []int64) []string {
	names := []string{}
	for _, id := range ids {
		if l, err := s.labels.GetByID(ctx, id); err == nil {
			names = append(names, l.Name)
		}
	}
	return names
}

// applyTitlePrefix добавляет к названию задачи префикс с названиями
// выбранных репозиториев: «[Название выбранных репозиториев] Название».
// При изменении выбора репозиториев старый префикс удаляется и
// собирается заново, поэтому повторное сохранение не дублирует префикс.
func (s *TaskService) applyTitlePrefix(ctx context.Context, t entity.Task) entity.Task {
	if len(t.RepositoryIDs) == 0 {
		return t
	}
	names := []string{}
	for _, rid := range t.RepositoryIDs {
		if repo, err := s.repos.GetByID(ctx, rid); err == nil {
			names = append(names, repo.Name)
		}
	}
	if len(names) == 0 {
		return t
	}
	title := strings.TrimSpace(t.Title)
	if strings.HasPrefix(title, "[") {
		if idx := strings.Index(title, "]"); idx >= 0 {
			title = strings.TrimSpace(title[idx+1:])
		}
	}
	prefix := "[" + strings.Join(names, ", ") + "]"
	if title == "" {
		t.Title = prefix
	} else {
		t.Title = prefix + " " + title
	}
	return t
}

// validateTask проверяет обязательные поля и ссылки задачи.
func validateTask(t entity.Task) error {
	if t.Title == "" {
		return entity.ErrInvalidInput
	}
	for _, ref := range t.Refs {
		if ref.URL == "" {
			return entity.ErrInvalidInput
		}
	}
	for _, link := range t.Links {
		if link.LinkedTaskID == 0 || link.LinkedTaskID == t.ID {
			return entity.ErrInvalidInput
		}
	}
	return nil
}
