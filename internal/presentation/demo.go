package presentation

import (
	"fmt"
	"io"

	"github.com/Polsky75/hse-pos/internal/application"
)

func RunDemo(app *application.Service, out io.Writer, reportPath string) error {
	fmt.Fprintln(out, "Демонстрационный сценарий ПОС")

	ivan, err := app.AddStudent("Иван Петров")
	if err != nil {
		return err
	}
	anna, err := app.AddStudent("Анна Смирнова")
	if err != nil {
		return err
	}

	test, err := app.AddCriterion("Тест", 10, 2)
	if err != nil {
		return err
	}
	project, err := app.AddCriterion("Проект", 10, 3)
	if err != nil {
		return err
	}
	attendance, err := app.AddCriterion("Посещаемость", 5, 1)
	if err != nil {
		return err
	}

	fmt.Fprintf(out, "Студенты: %s, %s\n", ivan.Name(), anna.Name())
	fmt.Fprintf(out, "Критерии: %s, %s, %s\n", test.Name(), project.Name(), attendance.Name())

	grades := []struct {
		student   string
		criterion string
		score     float64
		comment   string
	}{
		{ivan.ID().String(), test.ID().String(), 8, "хорошо"},
		{ivan.ID().String(), project.ID().String(), 9, "отлично"},
		{anna.ID().String(), test.ID().String(), 10, "отлично"},
		{anna.ID().String(), project.ID().String(), 10, "отлично"},
		{anna.ID().String(), attendance.ID().String(), 5, "посещала всё"},
	}
	for _, grade := range grades {
		if _, err := app.AssignEvaluation(grade.student, grade.criterion, grade.score, grade.comment); err != nil {
			return err
		}
	}

	views, err := app.Evaluations()
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Оценки:")
	for _, view := range views {
		fmt.Fprintf(out, "  %s — %s: %.2f из %.2f %s\n",
			view.StudentName, view.CriterionName, view.Score, view.MaxScore, view.Comment)
	}

	scores, err := app.AllFinalScores()
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Итоги:")
	for _, view := range scores {
		fmt.Fprintf(out, "  %s — %.2f из 10 (оценено критериев: %d из %d)\n",
			view.StudentName, view.Score, view.Graded, view.Total)
	}

	exported, err := app.ExportFinalScores(reportPath)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Итоги экспортированы в %s (записей: %d)\n", reportPath, len(exported))
	return nil
}
