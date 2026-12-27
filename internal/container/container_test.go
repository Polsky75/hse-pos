package container_test

import (
	"encoding/csv"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/Polsky75/hse-pos/internal/container"
	"github.com/Polsky75/hse-pos/internal/domain"
)

func newContainer(t *testing.T, strategy string) (*container.Container, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pos.json")
	app, err := container.New(container.Config{DataPath: path, Strategy: strategy})
	if err != nil {
		t.Fatalf("container.New: %v", err)
	}
	return app, path
}

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestEndToEnd(t *testing.T) {
	app, dataPath := newContainer(t, "weighted")

	ivan, err := app.App.AddStudent("Иван Петров")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	anna, err := app.App.AddStudent("Анна Смирнова")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	test, err := app.App.AddCriterion("Тест", 10, 2)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	project, err := app.App.AddCriterion("Проект", 10, 3)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	if _, err := app.App.AddCriterion("Тест", 10, 1); !errors.Is(err, domain.ErrCriterionExists) {
		t.Errorf("дубликат критерия: %v", err)
	}

	if _, err := app.App.AssignEvaluation(string(ivan.ID()), string(test.ID()), 8, "хорошо"); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(ivan.ID()), string(project.ID()), 9, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(anna.ID()), string(test.ID()), 10, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(anna.ID()), string(project.ID()), 10, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}

	ivanScore, err := app.App.FinalScore(string(ivan.ID()))
	if err != nil {
		t.Fatalf("FinalScore: %v", err)
	}
	if !almostEqual(ivanScore.Score, 8.6) {
		t.Errorf("итог Ивана = %v, ожидалось 8.6", ivanScore.Score)
	}
	if ivanScore.Graded != 2 || ivanScore.Total != 2 {
		t.Errorf("покрытие = %d/%d, ожидалось 2/2", ivanScore.Graded, ivanScore.Total)
	}

	reportPath := filepath.Join(t.TempDir(), "report.csv")
	rows, err := app.App.ExportFinalScores(reportPath)
	if err != nil {
		t.Fatalf("ExportFinalScores: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("строк = %d, ожидалось 2", len(rows))
	}

	file, err := os.Open(reportPath)
	if err != nil {
		t.Fatalf("открыть CSV: %v", err)
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatalf("прочитать CSV: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("строк CSV = %d, ожидалось 3", len(records))
	}
	if records[0][0] != "student_id" || records[0][2] != "final_score" {
		t.Errorf("заголовок CSV = %v", records[0])
	}
	scoresByName := make(map[string]string)
	for _, record := range records[1:] {
		scoresByName[record[1]] = record[2]
	}
	if scoresByName["Иван Петров"] != "8.60" {
		t.Errorf("итог Ивана в CSV = %q, ожидалось 8.60", scoresByName["Иван Петров"])
	}
	if scoresByName["Анна Смирнова"] != "10.00" {
		t.Errorf("итог Анны в CSV = %q, ожидалось 10.00", scoresByName["Анна Смирнова"])
	}

	reopened, err := container.New(container.Config{DataPath: dataPath, Strategy: "weighted"})
	if err != nil {
		t.Fatalf("повторный container.New: %v", err)
	}
	students, err := reopened.App.Students()
	if err != nil {
		t.Fatalf("Students: %v", err)
	}
	if len(students) != 2 {
		t.Errorf("студентов после перезапуска = %d, ожидалось 2", len(students))
	}
	evaluations, err := reopened.App.Evaluations()
	if err != nil {
		t.Fatalf("Evaluations: %v", err)
	}
	if len(evaluations) != 4 {
		t.Errorf("оценок после перезапуска = %d, ожидалось 4", len(evaluations))
	}
	reopenedScore, err := reopened.App.FinalScore(string(ivan.ID()))
	if err != nil {
		t.Fatalf("FinalScore после перезапуска: %v", err)
	}
	if !almostEqual(reopenedScore.Score, 8.6) {
		t.Errorf("итог после перезапуска = %v, ожидалось 8.6", reopenedScore.Score)
	}
}

func TestEvaluationLifecycle(t *testing.T) {
	app, _ := newContainer(t, "weighted")

	student, err := app.App.AddStudent("Студент")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	criterion, err := app.App.AddCriterion("Тест", 10, 1)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	evaluation, err := app.App.AssignEvaluation(string(student.ID()), string(criterion.ID()), 7, "первая")
	if err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(student.ID()), string(criterion.ID()), 8, ""); !errors.Is(err, domain.ErrEvaluationExists) {
		t.Errorf("дубликат оценки: %v", err)
	}

	updated, err := app.App.UpdateEvaluation(string(evaluation.ID()), 9, "исправлено")
	if err != nil {
		t.Fatalf("UpdateEvaluation: %v", err)
	}
	if !almostEqual(updated.Score().Value(), 9) {
		t.Errorf("балл после исправления = %v, ожидалось 9", updated.Score().Value())
	}
	view, err := app.App.FinalScore(string(student.ID()))
	if err != nil {
		t.Fatalf("FinalScore: %v", err)
	}
	if !almostEqual(view.Score, 9) {
		t.Errorf("итог = %v, ожидалось 9", view.Score)
	}

	if err := app.App.CancelEvaluation(string(evaluation.ID())); err != nil {
		t.Fatalf("CancelEvaluation: %v", err)
	}
	if err := app.App.CancelEvaluation(string(evaluation.ID())); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("повторная отмена: %v", err)
	}
	view, err = app.App.FinalScore(string(student.ID()))
	if err != nil {
		t.Fatalf("FinalScore после отмены: %v", err)
	}
	if !almostEqual(view.Score, 0) || view.Graded != 0 {
		t.Errorf("после отмены итог = %v, оценено %d", view.Score, view.Graded)
	}
}

func TestUnknownIDs(t *testing.T) {
	app, _ := newContainer(t, "weighted")
	student, err := app.App.AddStudent("Студент")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	criterion, err := app.App.AddCriterion("Тест", 10, 1)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	if _, err := app.App.AssignEvaluation("s-unknown", string(criterion.ID()), 5, ""); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("неизвестный студент: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(student.ID()), "c-unknown", 5, ""); !errors.Is(err, domain.ErrCriterionNotFound) {
		t.Errorf("неизвестный критерий: %v", err)
	}
}

func TestSimpleStrategy(t *testing.T) {
	app, _ := newContainer(t, "simple")
	student, err := app.App.AddStudent("Студент")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	criterion1, err := app.App.AddCriterion("Тест", 10, 2)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	criterion2, err := app.App.AddCriterion("Проект", 10, 3)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(student.ID()), string(criterion1.ID()), 8, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(student.ID()), string(criterion2.ID()), 9, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	view, err := app.App.FinalScore(string(student.ID()))
	if err != nil {
		t.Fatalf("FinalScore: %v", err)
	}
	if !almostEqual(view.Score, 8.5) {
		t.Errorf("итог по простой стратегии = %v, ожидалось 8.5", view.Score)
	}
}

func TestUnknownStrategy(t *testing.T) {
	_, err := container.New(container.Config{
		DataPath: filepath.Join(t.TempDir(), "pos.json"),
		Strategy: "unknown",
	})
	if err == nil {
		t.Fatal("ожидалась ошибка для неизвестной стратегии")
	}
}

func TestUnknownEvaluationAndStudent(t *testing.T) {
	app, _ := newContainer(t, "weighted")

	if _, err := app.App.FinalScore("s-unknown"); !errors.Is(err, domain.ErrStudentNotFound) {
		t.Errorf("FinalScore неизвестного студента: %v", err)
	}
	if _, err := app.App.UpdateEvaluation("e-unknown", 5, ""); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("Update неизвестной оценки: %v", err)
	}
	if err := app.App.CancelEvaluation("e-unknown"); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Errorf("Cancel неизвестной оценки: %v", err)
	}
}

func TestFinalScoreMissingCriterionCountsAsZero(t *testing.T) {
	app, _ := newContainer(t, "weighted")

	student, err := app.App.AddStudent("Студент")
	if err != nil {
		t.Fatalf("AddStudent: %v", err)
	}
	criterion1, err := app.App.AddCriterion("Тест", 10, 2)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	criterion2, err := app.App.AddCriterion("Проект", 10, 3)
	if err != nil {
		t.Fatalf("AddCriterion: %v", err)
	}
	if _, err := app.App.AssignEvaluation(string(student.ID()), string(criterion1.ID()), 8, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}

	view, err := app.App.FinalScore(string(student.ID()))
	if err != nil {
		t.Fatalf("FinalScore: %v", err)
	}
	if !almostEqual(view.Score, 3.2) {
		t.Errorf("итог = %v, ожидалось 3.2", view.Score)
	}
	if view.Graded != 1 || view.Total != 2 {
		t.Errorf("покрытие = %d/%d, ожидалось 1/2", view.Graded, view.Total)
	}

	if _, err := app.App.AssignEvaluation(string(student.ID()), string(criterion2.ID()), 9, ""); err != nil {
		t.Fatalf("AssignEvaluation: %v", err)
	}
	view, err = app.App.FinalScore(string(student.ID()))
	if err != nil {
		t.Fatalf("FinalScore: %v", err)
	}
	if !almostEqual(view.Score, 8.6) {
		t.Errorf("итог после второй оценки = %v, ожидалось 8.6", view.Score)
	}
}

func TestCriterionValidationThroughService(t *testing.T) {
	app, _ := newContainer(t, "weighted")

	if _, err := app.App.AddCriterion("", 10, 1); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("пустое имя: %v", err)
	}
	if _, err := app.App.AddCriterion("Тест", 0, 1); !errors.Is(err, domain.ErrMaxScoreNonPositive) {
		t.Errorf("нулевой максимум: %v", err)
	}
	if _, err := app.App.AddCriterion("Тест", 10, 0); !errors.Is(err, domain.ErrWeightNonPositive) {
		t.Errorf("нулевой вес: %v", err)
	}
}
