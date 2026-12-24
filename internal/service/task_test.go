package service

import (
	"testing"

	"leadhelper/internal/model/entity"
)

// TestParseSectionExtras проверяет извлечение свободных строк из секций
// описания: чек-лист-пункты исключаются, конечная пунктуация снимается.
func TestParseSectionExtras(t *testing.T) {
	desc := "заголовок\n" +
		"{+}*DOD*{+}:\n" +
		"* Ручная строка A;\n" +
		"* UT написаны;\n" +
		"* Локально проверено.\n" +
		"Estimate work: 2d.\n"
	got := parseSectionExtras(desc, "{+}*DOD*{+}:", []string{"UT написаны"})
	want := []string{"Ручная строка A", "Локально проверено"}
	if len(got) != len(want) {
		t.Fatalf("пунктов: %v (ожидалось %v)", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("пункт %d: %q (ожидалось %q)", i, got[i], want[i])
		}
	}
}

// TestParseSectionExtrasStopsAtNextSection проверяет, что следующая секция
// завершает разбор текущей.
func TestParseSectionExtrasStopsAtNextSection(t *testing.T) {
	desc := "{+}*Действия в рамках текущей задачи*{+}:\n" +
		"* Добавить столбцы;\n" +
		"{+}*DOD*{+}:\n" +
		"* Не должен попасть."
	got := parseSectionExtras(desc, "{+}*Действия в рамках текущей задачи*{+}:", nil)
	if len(got) != 1 || got[0] != "Добавить столбцы" {
		t.Fatalf("пункты: %v", got)
	}
}

// TestFillExtrasFromDescription проверяет заполнение extras при пустом
// описании и отсутствие перезаписи при уже заполненных полях.
func TestFillExtrasFromDescription(t *testing.T) {
	task := &entity.Task{}
	fillExtrasFromDescription(task)
	if len(task.ExtraScope) != 0 || len(task.ExtraDod) != 0 {
		t.Fatal("пустое описание не должно давать extras")
	}
	task = &entity.Task{
		Description: "{+}*DOD*{+}:\n* Ручная строка.\n",
		ExtraDod:    []string{"уже задано"},
	}
	fillExtrasFromDescription(task)
	if len(task.ExtraDod) != 1 || task.ExtraDod[0] != "уже задано" {
		t.Fatalf("существующие extras не должны перезаписываться: %v", task.ExtraDod)
	}
}
