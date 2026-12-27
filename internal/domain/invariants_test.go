package domain_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/Polsky75/hse-pos/internal/domain"
)

func TestIDsRejectEmptyAndTrim(t *testing.T) {
	if _, err := domain.NewStudentID("   "); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой StudentID: %v", err)
	}
	if _, err := domain.NewCriterionID(""); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой CriterionID: %v", err)
	}
	if _, err := domain.NewEvaluationID("\t"); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой EvaluationID: %v", err)
	}

	studentID, err := domain.NewStudentID(" s1 ")
	if err != nil {
		t.Fatalf("NewStudentID: %v", err)
	}
	if string(studentID) != "s1" {
		t.Errorf("StudentID = %q, ожидалось s1", studentID)
	}
}

func TestStudentInvariants(t *testing.T) {
	id, err := domain.NewStudentID("s1")
	if err != nil {
		t.Fatalf("NewStudentID: %v", err)
	}
	if _, err := domain.NewStudent(domain.StudentID(""), "Иван"); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой ID: %v", err)
	}
	if _, err := domain.NewStudent(id, "   "); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("пустое имя: %v", err)
	}

	student, err := domain.NewStudent(id, "  Иван Петров  ")
	if err != nil {
		t.Fatalf("NewStudent: %v", err)
	}
	if student.Name() != "Иван Петров" {
		t.Errorf("имя = %q, ожидалось с обрезанными пробелами", student.Name())
	}
}

func TestCriterionInvariants(t *testing.T) {
	id, err := domain.NewCriterionID("c1")
	if err != nil {
		t.Fatalf("NewCriterionID: %v", err)
	}
	if _, err := domain.NewCriterion(id, "  ", 10, 1); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("пустое имя: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 0, 1); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("нулевой максимум: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", -1, 1); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("отрицательный максимум: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 10, 0); !errors.Is(err, domain.ErrWeightNonPositive) {
		t.Errorf("нулевой вес: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 10, -1); !errors.Is(err, domain.ErrWeightNonPositive) {
		t.Errorf("отрицательный вес: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", math.NaN(), 1); !errors.Is(err, domain.ErrInvalidNumber) {
		t.Errorf("NaN в максимуме: %v", err)
	}
	if _, err := domain.NewCriterion(id, "Тест", 10, math.Inf(1)); !errors.Is(err, domain.ErrInvalidNumber) {
		t.Errorf("бесконечность в весе: %v", err)
	}
}

func TestScoreInvariants(t *testing.T) {
	if _, err := domain.NewScore(-0.01); !errors.Is(err, domain.ErrNegativeScore) {
		t.Errorf("отрицательный балл: %v", err)
	}
	if _, err := domain.NewScore(math.NaN()); !errors.Is(err, domain.ErrInvalidNumber) {
		t.Errorf("NaN: %v", err)
	}
	if _, err := domain.NewScore(math.Inf(-1)); !errors.Is(err, domain.ErrInvalidNumber) {
		t.Errorf("-Inf: %v", err)
	}

	max, _ := domain.NewMaxScore(5)
	if _, err := domain.NewBoundedScore(5, max); err != nil {
		t.Errorf("граничный балл должен приниматься: %v", err)
	}
	if _, err := domain.NewBoundedScore(5.01, max); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("балл выше максимума: %v", err)
	}
	if _, err := domain.NewBoundedScore(1, domain.MaxScore{}); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("нулевой максимум: %v", err)
	}
}

func TestCriterionScoreFor(t *testing.T) {
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	if score, err := criterion.ScoreFor(10); err != nil || !almostEqual(score.Value(), 10) {
		t.Errorf("ScoreFor(10) = %v, %v", score.Value(), err)
	}
	if _, err := criterion.ScoreFor(10.01); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("ScoreFor выше максимума: %v", err)
	}
	if _, err := criterion.ScoreFor(-0.01); !errors.Is(err, domain.ErrNegativeScore) {
		t.Errorf("ScoreFor ниже нуля: %v", err)
	}
}

func TestFinalScoreBounds(t *testing.T) {
	for _, value := range []float64{-0.1, 10.1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := domain.NewFinalScore(value); err == nil {
			t.Errorf("NewFinalScore(%v) прошёл, ожидалась ошибка", value)
		}
	}
	for _, value := range []float64{0, 10} {
		if _, err := domain.NewFinalScore(value); err != nil {
			t.Errorf("NewFinalScore(%v) = %v", value, err)
		}
	}
	if score, err := domain.NewFinalScore(10 + 5e-10); err != nil || !almostEqual(score.Value(), 10) {
		t.Errorf("пограничное значение сверху: %v, %v", score.Value(), err)
	}
	if score, err := domain.NewFinalScore(-5e-10); err != nil || !almostEqual(score.Value(), 0) {
		t.Errorf("пограничное значение снизу: %v, %v", score.Value(), err)
	}
}

func TestEvaluationFactoryRejectsBadIDsAndCriterion(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	studentID, _ := domain.NewStudentID("s1")
	id, _ := domain.NewEvaluationID("e1")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	if _, err := factory.Create("", studentID, criterion, 5, "", now); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой ID оценки: %v", err)
	}
	if _, err := factory.Create(id, "", criterion, 5, "", now); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("пустой ID студента: %v", err)
	}
	if _, err := factory.Create(id, studentID, domain.Criterion{}, 5, "", now); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("нулевой критерий: %v", err)
	}
}

func TestEvaluationUpdatePreservesIdentity(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	current := newEvaluation(t, factory, "e1", "s1", criterion, 7)

	updated, err := factory.Update(current, criterion, 9, "  новый комментарий  ")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.ID() != current.ID() {
		t.Errorf("ID изменился")
	}
	if updated.StudentID() != current.StudentID() {
		t.Errorf("студент изменился")
	}
	if updated.CriterionID() != current.CriterionID() {
		t.Errorf("критерий изменился")
	}
	if !updated.CreatedAt().Equal(current.CreatedAt()) {
		t.Errorf("дата создания изменилась")
	}
	if updated.Comment() != "новый комментарий" {
		t.Errorf("комментарий = %q", updated.Comment())
	}
	if _, err := factory.Update(current, criterion, 10.01, ""); !errors.Is(err, domain.ErrScoreOutOfRange) {
		t.Errorf("Update с баллом выше максимума: %v", err)
	}
}

func TestRubricRejectsZeroCriterion(t *testing.T) {
	rubric := domain.NewRubric()
	if err := rubric.AddCriterion(domain.Criterion{}); !errors.Is(err, domain.ErrEmptyID) {
		t.Errorf("нулевой критерий: %v", err)
	}
}

func TestGradingServiceValidation(t *testing.T) {
	if _, err := domain.NewGradingService(nil); !errors.Is(err, domain.ErrInvalidFactory) {
		t.Errorf("NewGradingService(nil): %v", err)
	}
	service, err := domain.NewGradingService(domain.NewEvaluationFactory())
	if err != nil {
		t.Fatalf("NewGradingService: %v", err)
	}

	studentID, _ := domain.NewStudentID("s1")
	criterionID, _ := domain.NewCriterionID("c1")
	id, _ := domain.NewEvaluationID("e1")
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	if _, err := service.Assign(id, studentID, criterionID, 5, "", now, nil, nil); !errors.Is(err, domain.ErrNilRubric) {
		t.Errorf("Assign без рубрикатора: %v", err)
	}

	rubric := domain.NewRubric()
	criterion := newCriterion(t, "c1", "Тест", 10, 2)
	_ = rubric.AddCriterion(criterion)

	evaluation, err := service.Assign(id, studentID, criterionID, 5, "", now, rubric, nil)
	if err != nil {
		t.Fatalf("Assign: %v", err)
	}
	if _, err := service.Update(evaluation, 6, "", nil); !errors.Is(err, domain.ErrNilRubric) {
		t.Errorf("Update без рубрикатора: %v", err)
	}
	if _, err := service.Update(evaluation, 6, "", domain.NewRubric()); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("Update с удалённым критерием: %v", err)
	}
}

func TestFinalScoreStrategiesRejectNilRubric(t *testing.T) {
	for _, strategy := range []domain.FinalScoreStrategy{
		domain.WeightedStrategy{},
		domain.SimpleStrategy{},
	} {
		if _, err := strategy.Calculate(nil, nil); !errors.Is(err, domain.ErrNilRubric) {
			t.Errorf("стратегия %T без рубрикатора: %v", strategy, err)
		}
	}
}

func TestFinalScoreServiceRejectsNilRubric(t *testing.T) {
	service, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	if _, err := service.Calculate(nil, nil); !errors.Is(err, domain.ErrNilRubric) {
		t.Errorf("Calculate(nil): %v", err)
	}
}

func TestSimpleScoreTreatsMissingAsZero(t *testing.T) {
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
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 4) {
		t.Errorf("итог = %v, ожидалось 4", score.Value())
	}
}

func TestWeightedScoreAtMax(t *testing.T) {
	factory := domain.NewEvaluationFactory()
	rubric := domain.NewRubric()
	criterion1 := newCriterion(t, "c1", "Тест", 10, 2)
	criterion2 := newCriterion(t, "c2", "Проект", 5, 3)
	_ = rubric.AddCriterion(criterion1)
	_ = rubric.AddCriterion(criterion2)

	service, err := domain.NewFinalScoreService(domain.WeightedStrategy{})
	if err != nil {
		t.Fatalf("NewFinalScoreService: %v", err)
	}
	score, err := service.Calculate(rubric, []domain.Evaluation{
		newEvaluation(t, factory, "e1", "s1", criterion1, 10),
		newEvaluation(t, factory, "e2", "s1", criterion2, 5),
	})
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	if !almostEqual(score.Value(), 10) {
		t.Errorf("итог = %v, ожидалось 10", score.Value())
	}
}
