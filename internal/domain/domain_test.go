package domain_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/Polsky75/hse-pos/internal/domain"
)

func newCriterion(t *testing.T, id, name string, maxScore, weight float64) domain.Criterion {
	t.Helper()
	criterionID, err := domain.NewCriterionID(id)
	if err != nil {
		t.Fatalf("NewCriterionID: %v", err)
	}
	criterion, err := domain.NewCriterion(criterionID, name, maxScore, weight)
	if err != nil {
		t.Fatalf("NewCriterion: %v", err)
	}
	return criterion
}

func newEvaluation(
	t *testing.T,
	factory domain.EvaluationFactory,
	id, studentID string,
	criterion domain.Criterion,
	value float64,
) domain.Evaluation {
	t.Helper()
	evaluationID, err := domain.NewEvaluationID(id)
	if err != nil {
		t.Fatalf("NewEvaluationID: %v", err)
	}
	studentIDValue, err := domain.NewStudentID(studentID)
	if err != nil {
		t.Fatalf("NewStudentID: %v", err)
	}
	evaluation, err := factory.Create(
		evaluationID,
		studentIDValue,
		criterion,
		value,
		"",
		time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return evaluation
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestScoreBounds(t *testing.T) {
	max, err := domain.NewMaxScore(10)
	if err != nil {
		t.Fatalf("NewMaxScore: %v", err)
	}
	if _, err := domain.NewBoundedScore(10, max); err != nil {
		t.Errorf("верхняя граница должна быть допустима: %v", err)
	}
	if _, err := domain.NewBoundedScore(11, max); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("ожидалась ErrScoreOutOfRange, получено %v", err)
	}
	if _, err := domain.NewBoundedScore(-1, max); !errors.Is(err, domain.ErrNegativeScore) {
		t.Errorf("ожидалась ErrNegativeScore, получено %v", err)
	}
}

func TestCriterionValidation(t *testing.T) {
	id, _ := domain.NewCriterionID("c1")
	if _, err := domain.NewCriterion(id, "", 10, 1); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("пустое имя: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 0, 1); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("нулевой максимум: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 10, 0); !errors.Is(err, domain.ErrWeightNonPositive) {
		t.Errorf("нулевой вес: %v", err)
	}
}

func TestRubricRejectsDuplicates(t *testing.T) {
	rubric := domain.NewRubric()
	if err := rubric.AddCriterion(newCriterion(t, "c1", "Тест", 10, 2)); err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	if err := rubric.AddCriterion(newCriterion(t, "c2", "Тест", 10, 2)); !errors.Is(err, domain.ErrCriterionExists) {
		t.Errorf("дубликат имени: %v", err)
	}
	if err := rubric.AddCriterion(newCriterion(t, "c1", "Проект", 10, 2)); !errors.Is(err, domain.ErrCriterionExists) {
		t.Errorf("дубликат идентификатора: %v", err)
	}
}

func TestEvaluationFactoryEnforcesRange(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)

	if _, err := newEvaluationWithError(factory, criterion, 10); err != nil {
		t.Errorf("граница должна приниматься: %v", err)
	}
	if _, err := newEvaluationWithError(factory, criterion, 10.01); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("ожидалась ErrScoreOutOfRange, получено %v", err)
	}
	if _, err := newEvaluationWithError(factory, criterion, -1); !errors.Is(err, domain.ErrNegativeScore) {
		t.Errorf("ожидалась ErrNegativeScore, получено %v", err)
	}
}

func newEvaluationWithError(
	factory domain.EvaluationFactory,
	criterion domain.Criterion,
	value float64,
) (domain.Evaluation, error) {
	id, _ := domain.NewEvaluationID("e1")
	studentID, _ := domain.NewStudentID("s1")
	return factory.Create(id, studentID, criterion, value, "", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
}

func TestEvaluationFactoryUpdate(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	other := newCriterion(t, "c2", "Проект", 10, 3)
	current := newEvaluation(t, factory, "e1", "s1", criterion, 7)

	updated, err := factory.Update(current, criterion, 9, "исправлено")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !almostEqual(updated.Score().Value(), 9) {
		t.Errorf("балл = %v, ожидалось 9", updated.Score().Value())
	}
	if updated.Comment() != "исправлено" {
		t.Errorf("комментарий = %q", updated.Comment())
	}
	if updated.ID() != current.ID() {
		t.Errorf("идентификатор изменился")
	}
	if _, err := factory.Update(current, other, 9, ""); !errors.Is(err, domain.ErrCriterionMismatch) {
		t.Errorf("ожидалась ErrCriterionMismatch, получено %v", err)
	}
}

func TestWeightedFinalScore(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	rubric := domain.NewRubric()
	criterion1 := newCriterion(t, "c1", "Тест", 10, 2)
	criterion2 := newCriterion(t, "c2", "Проект", 10, 3)
	_ = rubric.AddCriterion(criterion1)
	_ = rubric.AddCriterion(criterion2)

	evaluations := []domain.Evaluation{
		newEvaluation(t, factory, "e1", "s1", criterion1, 8),
		newEvaluation(t, factory, "e2", "s1", criterion2, 9),
	}

	service, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	score, err := service.Calculate(rubric, evaluations)
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 8.6) {
		t.Errorf("итог = %v, ожидалось 8.6", score.Value())
	}
}

func TestWeightedScoreTreatsMissingAsZero(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	rubric := domain.NewRubric()
	criterion1 := newCriterion(t, "c1", "Тест", 10, 2)
	criterion2 := newCriterion(t, "c2", "Проект", 10, 3)
	_ = rubric.AddCriterion(criterion1)
	_ = rubric.AddCriterion(criterion2)

	service, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	score, err := service.Calculate(rubric, []domain.Evaluation{
		newEvaluation(t, factory, "e1", "s1", criterion1, 8),
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 3.2) {
		t.Errorf("итог = %v, ожидалось 3.2", score.Value())
	}
}

func TestSimpleFinalScore(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	rubric := domain.NewRubric()
	criterion1 := newCriterion(t, "c1", "Тест", 10, 2)
	criterion2 := newCriterion(t, "c2", "Проект", 10, 3)
	_ = rubric.AddCriterion(criterion1)
	_ = rubric.AddCriterion(criterion2)

	service, err := domain.NewFinalScoreService(domain.SimpleStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	score, err := service.Calculate(rubric, []domain.Evaluation{
		newEvaluation(t, factory, "e1", "s1", criterion1, 8),
		newEvaluation(t, factory, "e2", "s1", criterion2, 9),
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 8.5) {
		t.Errorf("итог = %v, ожидалось 8.5", score.Value())
	}
}

func TestFinalScoreRequiresRubric(t *testing.T) {
	service, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	if _, err := service.Calculate(domain.NewRubric(), nil); !errors.Is(err, domain.ErrEmptyRubric) {
		t.Errorf("ожидалась ErrEmptyRubric, получено %v", err)
	}
}

func TestRoundedScoreDecorator(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	rubric := domain.NewRubric()
	criterion := newCriterion(t, "c1", "Тест", 3, 1)
	_ = rubric.AddCriterion(criterion)

	base, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	rounded, err := domain.NewRoundedScoreCalculator(base, 2)
	if err != nil {
		t.Fatalf("NewRoundedScoreCalculator: %v", err)
	}
	score, err := rounded.Calculate(rubric, []domain.Evaluation{
		newEvaluation(t, factory, "e1", "s1", criterion, 2),
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 6.67) {
		t.Errorf("итог = %v, ожидалось 6.67", score.Value())
	}
}

func TestFinalScoreRange(t *testing.T) {
	if _, err := domain.NewFinalScore(11); !errors.Is(err, domain.ErrInvalidFinalScore) {
		t.Errorf("ожидалась ErrInvalidFinalScore, получено %v", err)
	}
	if _, err := domain.NewFinalScoreService(nil); !errors.Is(err, domain.ErrInvalidStrategy) {
		t.Errorf("ожидалась ErrInvalidStrategy, получено %v", err)
	}
	base, _ := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if _, err := domain.NewRoundedScoreCalculator(nil, 2); !errors.Is(err, domain.ErrInvalidCalculator) {
		t.Errorf("ожидалась ErrInvalidCalculator, получено %v", err)
	}
	if _, err := domain.NewRoundedScoreCalculator(base, 7); !errors.Is(err, domain.ErrInvalidPrecision) {
		t.Errorf("ожидалась ErrInvalidPrecision, получено %v", err)
	}
}

func TestGradingServiceRejectsUnknownCriterionAndDuplicate(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	service, err := domain.NewGradingService(factory)
	if err != nil {
		t.Fatalf("NewGradingService: %v", err)
	}

	studentID, _ := domain.NewStudentID("s1")
	criterionID, _ := domain.NewCriterionID("c1")
	id, _ := domain.NewEvaluationID("e1")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	rubric := domain.NewRubric()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	_ = rubric.AddCriterion(criterion)

	if _, err := service.Assign(id, studentID, "c-missing", 5, "", now, rubric, nil); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("неизвестный критерий: %v", err)
	}

	evaluation, err := service.Assign(id, studentID, criterionID, 8, "", now, rubric, nil)
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}

	secondID, _ := domain.NewEvaluationID("e2")
	if _, err := service.Assign(secondID, studentID, criterionID, 9, "", now, rubric, []domain.Evaluation{evaluation}); !errors.Is(err, domain.ErrEvaluationExists) {
		t.Errorf("дубликат оценки: %v", err)
	}

	updated, err := service.Update(evaluation, 9, "исправлено", rubric)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !almostEqual(updated.Score().Value(), 9) {
		t.Errorf("балл = %v, ожидалось 9", updated.Score().Value())
	}
}
