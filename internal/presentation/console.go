package presentation

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Polsky75/hse-pos/internal/application"
)

const defaultReportPath = "data/final-scores.csv"

type Console struct {
	app     *application.Service
	scanner *bufio.Scanner
	out     io.Writer
}

func NewConsole(app *application.Service, in io.Reader, out io.Writer) *Console {
	return &Console{app: app, scanner: bufio.NewScanner(in), out: out}
}

func (c *Console) Run() error {
	fmt.Fprintln(c.out, "ПОС — Преподавательская Оценка Студентов")
	for {
		fmt.Fprintln(c.out)
		fmt.Fprintln(c.out, "1. Добавить студента")
		fmt.Fprintln(c.out, "2. Показать студентов")
		fmt.Fprintln(c.out, "3. Добавить критерий")
		fmt.Fprintln(c.out, "4. Показать критерии")
		fmt.Fprintln(c.out, "5. Выставить оценку")
		fmt.Fprintln(c.out, "6. Показать оценки")
		fmt.Fprintln(c.out, "7. Исправить оценку")
		fmt.Fprintln(c.out, "8. Отменить оценку")
		fmt.Fprintln(c.out, "9. Итог по студенту")
		fmt.Fprintln(c.out, "10. Итоги всех студентов")
		fmt.Fprintln(c.out, "11. Экспорт итогов в CSV")
		fmt.Fprintln(c.out, "0. Выход")

		choice, ok := c.read("Выбор: ")
		if !ok {
			return c.scanner.Err()
		}
		switch choice {
		case "0":
			fmt.Fprintln(c.out, "Выход.")
			return nil
		case "1":
			c.addStudent()
		case "2":
			c.showStudents()
		case "3":
			c.addCriterion()
		case "4":
			c.showCriteria()
		case "5":
			c.assignEvaluation()
		case "6":
			c.showEvaluations()
		case "7":
			c.updateEvaluation()
		case "8":
			c.cancelEvaluation()
		case "9":
			c.finalScore()
		case "10":
			c.allFinalScores()
		case "11":
			c.exportFinalScores()
		default:
			fmt.Fprintln(c.out, "Неизвестная команда.")
		}
	}
}

func (c *Console) read(prompt string) (string, bool) {
	fmt.Fprint(c.out, prompt)
	if !c.scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(c.scanner.Text()), true
}

func (c *Console) readFloat(prompt string) (float64, bool) {
	raw, ok := c.read(prompt)
	if !ok {
		return 0, false
	}
	raw = strings.ReplaceAll(raw, ",", ".")
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		fmt.Fprintln(c.out, "Нужно число.")
		return 0, false
	}
	return value, true
}

func (c *Console) fail(err error) {
	fmt.Fprintf(c.out, "Ошибка: %v\n", err)
}

func (c *Console) addStudent() {
	name, ok := c.read("Имя студента: ")
	if !ok {
		return
	}
	student, err := c.app.AddStudent(name)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Студент добавлен: %s (%s)\n", student.Name(), student.ID())
}

func (c *Console) showStudents() bool {
	students, err := c.app.Students()
	if err != nil {
		c.fail(err)
		return false
	}
	if len(students) == 0 {
		fmt.Fprintln(c.out, "Студентов нет.")
		return true
	}
	fmt.Fprintln(c.out, "Студенты:")
	for _, student := range students {
		fmt.Fprintf(c.out, "  %s  %s\n", student.ID(), student.Name())
	}
	return true
}

func (c *Console) addCriterion() {
	name, ok := c.read("Название критерия: ")
	if !ok {
		return
	}
	maxScore, ok := c.readFloat("Максимальный балл: ")
	if !ok {
		return
	}
	weight, ok := c.readFloat("Вес критерия: ")
	if !ok {
		return
	}
	criterion, err := c.app.AddCriterion(name, maxScore, weight)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Критерий добавлен: %s (%s), максимум %.2f, вес %.2f\n",
		criterion.Name(), criterion.ID(), criterion.MaxScore().Value(), criterion.Weight().Value())
}

func (c *Console) showCriteria() bool {
	criteria, err := c.app.Criteria()
	if err != nil {
		c.fail(err)
		return false
	}
	if len(criteria) == 0 {
		fmt.Fprintln(c.out, "Критериев нет.")
		return true
	}
	fmt.Fprintln(c.out, "Критерии:")
	for _, criterion := range criteria {
		fmt.Fprintf(c.out, "  %s  %s  максимум %.2f  вес %.2f\n",
			criterion.ID(), criterion.Name(), criterion.MaxScore().Value(), criterion.Weight().Value())
	}
	return true
}

func (c *Console) assignEvaluation() {
	if !c.showStudents() || !c.showCriteria() {
		return
	}
	studentID, ok := c.read("ID студента: ")
	if !ok {
		return
	}
	criterionID, ok := c.read("ID критерия: ")
	if !ok {
		return
	}
	score, ok := c.readFloat("Балл: ")
	if !ok {
		return
	}
	comment, ok := c.read("Комментарий (необязательно): ")
	if !ok {
		return
	}
	evaluation, err := c.app.AssignEvaluation(studentID, criterionID, score, comment)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Оценка выставлена: %s, балл %.2f\n",
		evaluation.ID(), evaluation.Score().Value())
}

func (c *Console) showEvaluations() bool {
	views, err := c.app.Evaluations()
	if err != nil {
		c.fail(err)
		return false
	}
	if len(views) == 0 {
		fmt.Fprintln(c.out, "Оценок нет.")
		return true
	}
	fmt.Fprintln(c.out, "Оценки:")
	for _, view := range views {
		fmt.Fprintf(c.out, "  %s  %s — %s: %.2f из %.2f  %s\n",
			view.ID, view.StudentName, view.CriterionName, view.Score, view.MaxScore, view.Comment)
	}
	return true
}

func (c *Console) updateEvaluation() {
	if !c.showEvaluations() {
		return
	}
	evaluationID, ok := c.read("ID оценки: ")
	if !ok {
		return
	}
	score, ok := c.readFloat("Новый балл: ")
	if !ok {
		return
	}
	comment, ok := c.read("Новый комментарий (необязательно): ")
	if !ok {
		return
	}
	evaluation, err := c.app.UpdateEvaluation(evaluationID, score, comment)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Оценка %s изменена: балл %.2f\n",
		evaluation.ID(), evaluation.Score().Value())
}

func (c *Console) cancelEvaluation() {
	if !c.showEvaluations() {
		return
	}
	evaluationID, ok := c.read("ID оценки: ")
	if !ok {
		return
	}
	if err := c.app.CancelEvaluation(evaluationID); err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Оценка %s отменена.\n", evaluationID)
}

func (c *Console) finalScore() {
	if !c.showStudents() {
		return
	}
	studentID, ok := c.read("ID студента: ")
	if !ok {
		return
	}
	view, err := c.app.FinalScore(studentID)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Итог: %s — %.2f из 10 (оценено критериев: %d из %d)\n",
		view.StudentName, view.Score, view.Graded, view.Total)
}

func (c *Console) allFinalScores() {
	views, err := c.app.AllFinalScores()
	if err != nil {
		c.fail(err)
		return
	}
	if len(views) == 0 {
		fmt.Fprintln(c.out, "Студентов нет.")
		return
	}
	fmt.Fprintln(c.out, "Итоги:")
	for _, view := range views {
		fmt.Fprintf(c.out, "  %s (%s): %.2f из 10, оценено %d из %d\n",
			view.StudentName, view.StudentID, view.Score, view.Graded, view.Total)
	}
}

func (c *Console) exportFinalScores() {
	path, ok := c.read(fmt.Sprintf("Файл (Enter — %s): ", defaultReportPath))
	if !ok {
		return
	}
	if path == "" {
		path = defaultReportPath
	}
	rows, err := c.app.ExportFinalScores(path)
	if err != nil {
		c.fail(err)
		return
	}
	fmt.Fprintf(c.out, "Итоги экспортированы в %s (записей: %d)\n", path, len(rows))
}
