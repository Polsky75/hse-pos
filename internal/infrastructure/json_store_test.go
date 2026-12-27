package infrastructure_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Polsky75/hse-pos/internal/domain"
	"github.com/Polsky75/hse-pos/internal/infrastructure"
)

func writeState(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pos.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("записать файл: %v", err)
	}
	return path
}

func TestJSONEvaluationRepositoryRejectsScoreOutOfRange(t *testing.T) {
	path := writeState(t, `{
  "students": [{"id": "s1", "name": "Студент"}],
  "criteria": [{"id": "c1", "name": "Тест", "max_score": 10, "weight": 1}],
  "evaluations": [{
    "id": "e1",
    "student_id": "s1",
    "criterion_id": "c1",
    "score": 11,
    "comment": "",
    "created_at": "2026-01-01T12:00:00Z"
  }]
}`)

	repository := infrastructure.NewEvaluationRepository(infrastructure.NewJSONFile(path))
	if _, err := repository.List(); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("List: %v, ожидалась ErrScoreOutOfRange", err)
	}

	id, _ := domain.NewEvaluationID("e1")
	if _, err := repository.GetByID(id); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("GetByID: %v, ожидалась ErrScoreOutOfRange", err)
	}
}

func TestJSONEvaluationRepositoryRejectsUnknownCriterion(t *testing.T) {
	path := writeState(t, `{
  "students": [{"id": "s1", "name": "Студент"}],
  "criteria": [{"id": "c1", "name": "Тест", "max_score": 10, "weight": 1}],
  "evaluations": [{
    "id": "e1",
    "student_id": "s1",
    "criterion_id": "c-missing",
    "score": 5,
    "comment": "",
    "created_at": "2026-01-01T12:00:00Z"
  }]
}`)

	repository := infrastructure.NewEvaluationRepository(infrastructure.NewJSONFile(path))
	if _, err := repository.List(); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("List: %v, ожидалась ErrCriterionNotFound", err)
	}
}

func TestJSONRubricRepositoryRejectsInvalidCriterion(t *testing.T) {
	path := writeState(t, `{
  "criteria": [{"id": "c1", "name": "Тест", "max_score": 0, "weight": 1}]
}`)

	repository := infrastructure.NewRubricRepository(infrastructure.NewJSONFile(path))
	if _, err := repository.Load(); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("Load: %v, ожидалась ErrMaxScoreNonPositive", err)
	}
}

func TestJSONRubricRepositoryRejectsDuplicateNames(t *testing.T) {
	path := writeState(t, `{
  "criteria": [
    {"id": "c1", "name": "Тест", "max_score": 10, "weight": 1},
    {"id": "c2", "name": "Тест", "max_score": 10, "weight": 1}
  ]
}`)

	repository := infrastructure.NewRubricRepository(infrastructure.NewJSONFile(path))
	if _, err := repository.Load(); !errors.Is(err, domain.ErrCriterionExists) {
		t.Errorf("Load: %v, ожидалась ErrCriterionExists", err)
	}
}

func TestJSONStudentRepositoryRejectsEmptyName(t *testing.T) {
	path := writeState(t, `{
  "students": [{"id": "s1", "name": "   "}]
}`)

	repository := infrastructure.NewStudentRepository(infrastructure.NewJSONFile(path))
	if _, err := repository.List(); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("List: %v, ожидалась ErrEmptyName", err)
	}
}
