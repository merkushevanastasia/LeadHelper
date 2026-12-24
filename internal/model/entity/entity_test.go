package entity

import (
	"errors"
	"testing"
)

// TestEstimateTotal проверяет расчёт первоначальной оценки задачи:
// estimate work + estimate review, включая нулевые значения.
func TestEstimateTotal(t *testing.T) {
	cases := []struct {
		name   string
		work   int
		review int
		want   int
	}{
		{"нулевые оценки", 0, 0, 0},
		{"только работа", 5, 0, 5},
		{"только ревью", 0, 3, 3},
		{"обе заданы", 8, 2, 10},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			task := Task{EstimateWork: tc.work, EstimateReview: tc.review}
			if got := task.EstimateTotal(); got != tc.want {
				t.Errorf("EstimateTotal() = %d, ожидается %d", got, tc.want)
			}
		})
	}
}

// TestTaskTypeConstants фиксирует значения типов задач из ТЗ
// (IDEV, Requirement, BUG).
func TestTaskTypeConstants(t *testing.T) {
	if TaskTypeIDEV != "IDEV" {
		t.Errorf("TaskTypeIDEV = %q, ожидается IDEV", TaskTypeIDEV)
	}
	if TaskTypeRequirement != "Requirement" {
		t.Errorf("TaskTypeRequirement = %q, ожидается Requirement", TaskTypeRequirement)
	}
	if TaskTypeBUG != "BUG" {
		t.Errorf("TaskTypeBUG = %q, ожидается BUG", TaskTypeBUG)
	}
}

// TestDomainErrors гарантирует, что все доменные ошибки инициализированы
// и являются различными значениями.
func TestDomainErrors(t *testing.T) {
	errs := []error{
		ErrNotFound,
		ErrLoginTaken,
		ErrInvalidCredentials,
		ErrInvalidInput,
		ErrForbidden,
		ErrInternal,
	}
	for i, err := range errs {
		if err == nil {
			t.Fatalf("доменная ошибка #%d равна nil", i)
		}
		for j := i + 1; j < len(errs); j++ {
			if errors.Is(err, errs[j]) {
				t.Errorf("доменные ошибки #%d и #%d неразличимы", i, j)
			}
		}
	}
}
