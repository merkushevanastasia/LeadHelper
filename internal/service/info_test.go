package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"leadhelper/internal/model/entity"
)

// TestBuildDescriptionInfoOrder проверяет порядок блоков в описании задачи:
// ручные пункты ExtraInfo идут ПЕРЕД выбираемыми пунктами Info и ПЕРЕД
// ссылок-постановок; свободные строки ExtraScope/ExtraDod стоят в разделах
// «Действия» и DOD ПЕРЕД выбираемыми пунктами.
func TestBuildDescriptionInfoOrder(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewTaskService(s.tasks, s.decomps, s.projects, s.repos, s.branches, s.labels)

	task := entity.Task{
		Title:         "задача с информацией",
		RepositoryIDs: []int64{s.repoID},
		WorkArea:      "Модуль notification",
		ExtraInfo:     []string{"Ручной пункт информации"},
		Info:          []string{"Основная постановка находится в корневой задаче"},
		Refs:          []entity.TaskRef{{Name: "Постановка", URL: "https://wiki.example.com/x"}},
		ExtraScope:    []string{"Ручной пункт действия"},
		Scope:         "Выбранный пункт действия",
		ExtraDod:      []string{"Ручной пункт DOD"},
		DOD:           "Выбранный пункт DOD",
	}
	desc := svc.buildDescription(ctx, task)

	for _, want := range []string{
		"+*Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ):*+",
		"* Репозитории;",
		"* Место исправления: Модуль notification;",
		"* Ручной пункт информации;",
		"* Основная постановка находится в корневой задаче;",
		"* [Постановка|https://wiki.example.com/x].",
		"{+}*Действия в рамках текущей задачи*{+}:",
		"{+}*DOD*{+}:",
	} {
		if !strings.Contains(desc, want) {
			t.Errorf("описание не содержит %q:\n%s", want, desc)
		}
	}

	// Порядок: Репозитории → ExtraInfo → Info → refs.
	iRepos := strings.Index(desc, "* Репозитории;")
	iExtra, iInfo := strings.Index(desc, "* Ручной пункт информации;"), strings.Index(desc, "* Основная постановка находится в корневой задаче;")
	if !(iRepos >= 0 && iRepos < iExtra) {
		t.Errorf("нарушен порядок: «Репозитории» до ExtraInfo (%d/%d)", iRepos, iExtra)
	}
	iRef := strings.Index(desc, "* [Постановка|https://wiki.example.com/x].")
	if !(iExtra < iInfo && iInfo < iRef) {
		t.Errorf("нарушен порядок ExtraInfo → Info → refs: %d/%d/%d", iExtra, iInfo, iRef)
	}

	// Порядок в «Действиях»: ExtraScope до выбираемых.
	iScopeHeader := strings.Index(desc, "{+}*Действия в рамках текущей задачи*{+}:")
	iScopeExtra, iScopeSel := strings.Index(desc, "* Ручной пункт действия"), strings.Index(desc, "* Выбранный пункт действия")
	if !(iScopeHeader < iScopeExtra && iScopeExtra < iScopeSel) {
		t.Errorf("нарушен порядок ExtraScope → scopeSelected в разделе действий")
	}

	// Порядок в DOD: ExtraDod до выбираемых.
	iDodHeader := strings.Index(desc, "{+}*DOD*{+}:")
	iDodExtra, iDodSel := strings.Index(desc, "* Ручной пункт DOD"), strings.Index(desc, "* Выбранный пункт DOD")
	if !(iDodHeader < iDodExtra && iDodExtra < iDodSel) {
		t.Errorf("нарушен порядок ExtraDod → dodSelected в DOD (%d/%d/%d)", iDodHeader, iDodExtra, iDodSel)
	}
}

// TestChecklistInfoSection проверяет создание пункта чек-листа в секции
// «Информация/требования» и rejection неизвестной секции.
func TestChecklistInfoSection(t *testing.T) {
	ctx := context.Background()
	s := newTestSetup(t)
	svc := NewChecklistService(s.checklists, s.projects)

	item, err := svc.Create(ctx, 1, s.projectID, entity.ChecklistInfo, "Место доработок - Модуль notification;")
	if err != nil {
		t.Fatalf("Create(info): %v", err)
	}
	if item.Section != entity.ChecklistInfo {
		t.Errorf("секция = %q, ожидалось %q", item.Section, entity.ChecklistInfo)
	}

	if _, err := svc.Create(ctx, 1, s.projectID, "unknown", "текст"); !errors.Is(err, entity.ErrInvalidInput) {
		t.Errorf("неизвестная секция: ожидался ErrInvalidInput, получено %v", err)
	}
}

// TestDescriptionPublic метод Description отдаёт то же wiki-описание задачи,
// что используется при экспорте (Confluence/Jira).
func TestDescriptionPublic(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := taskFixture(t)
	task, err := svc.Create(ctx, 1, 1, entity.Task{
		Title:       "desc task",
		Scope:       "UT",
		DOD:         "готово",
		Description: "Необходимо доработать",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	desc, err := svc.Description(ctx, 1, task.ID)
	if err != nil {
		t.Fatalf("Description: %v", err)
	}
	for _, part := range []string{
		"+*Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ):*+",
		"+*Описание:*+", "Необходимо доработать",
		"{+}*Действия в рамках текущей задачи*{+}:", "* UT",
		"{+}*DOD*{+}:", "* готово",
	} {
		if !strings.Contains(desc, part) {
			t.Errorf("описание не содержит %q; описание:\n%s", part, desc)
		}
	}
	if _, err := svc.Description(ctx, 2, task.ID); !errors.Is(err, entity.ErrForbidden) {
		t.Errorf("чужой проект: err = %v, ожидалось ErrForbidden", err)
	}
	if _, err := svc.Description(ctx, 1, 999); !errors.Is(err, entity.ErrNotFound) {
		t.Errorf("нет задачи: err = %v, ожидалось ErrNotFound", err)
	}
}
