package application

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Polsky75/hse-pos/internal/domain"
)

var (
	ErrMissingDependency = errors.New("не хватает зависимости сервиса")
	ErrEmptyExportPath   = errors.New("путь экспорта не задан")
)

type Service struct {
	students    StudentRepository
	rubric      RubricRepository
	evaluations EvaluationRepository
	grading     *domain.GradingService
	calculator  domain.ScoreCalculator
	exporter    FinalScoreExporter
}

func NewService(
	students StudentRepository,
	rubric RubricRepository,
	evaluations EvaluationRepository,
	grading *domain.GradingService,
	calculator domain.ScoreCalculator,
	exporter FinalScoreExporter,
) (*Service, error) {
	if students == nil || rubric == nil || evaluations == nil ||
		grading == nil || calculator == nil || exporter == nil {
		return nil, ErrMissingDependency
	}
	return &Service{
		students:    students,
		rubric:      rubric,
		evaluations: evaluations,
		grading:     grading,
		calculator:  calculator,
		exporter:    exporter,
	}, nil
}

func newID(prefix string) (string, error) {
	buffer := make([]byte, 6)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("сгенерировать идентификатор: %w", err)
	}
	return prefix + "-" + hex.EncodeToString(buffer), nil
}

func (s *Service) AddStudent(name string) (domain.Student, error) {
	idValue, err := newID("s")
	if err != nil {
		return domain.Student{}, err
	}
	id, err := domain.NewStudentID(idValue)
	if err != nil {
		return domain.Student{}, err
	}
	student, err := domain.NewStudent(id, name)
	if err != nil {
		return domain.Student{}, err
	}
	if err := s.students.Save(student); err != nil {
		return domain.Student{}, err
	}
	return student, nil
}

func (s *Service) Students() ([]domain.Student, error) {
	return s.students.List()
}

func (s *Service) AddCriterion(name string, maxScore, weight float64) (domain.Criterion, error) {
	idValue, err := newID("c")
	if err != nil {
		return domain.Criterion{}, err
	}
	id, err := domain.NewCriterionID(idValue)
	if err != nil {
		return domain.Criterion{}, err
	}
	criterion, err := domain.NewCriterion(id, name, maxScore, weight)
	if err != nil {
		return domain.Criterion{}, err
	}

	rubric, err := s.rubric.Load()
	if err != nil {
		return domain.Criterion{}, err
	}
	if err := rubric.AddCriterion(criterion); err != nil {
		return domain.Criterion{}, err
	}
	if err := s.rubric.Save(rubric); err != nil {
		return domain.Criterion{}, err
	}
	return criterion, nil
}

func (s *Service) Criteria() ([]domain.Criterion, error) {
	rubric, err := s.rubric.Load()
	if err != nil {
		return nil, err
	}
	return rubric.Criteria(), nil
}

func (s *Service) AssignEvaluation(
	studentIDValue, criterionIDValue string,
	score float64,
	comment string,
) (domain.Evaluation, error) {
	studentID, err := domain.NewStudentID(studentIDValue)
	if err != nil {
		return domain.Evaluation{}, err
	}
	criterionID, err := domain.NewCriterionID(criterionIDValue)
	if err != nil {
		return domain.Evaluation{}, err
	}

	if _, err := s.students.GetByID(studentID); err != nil {
		return domain.Evaluation{}, err
	}

	rubric, err := s.rubric.Load()
	if err != nil {
		return domain.Evaluation{}, err
	}
	existing, err := s.evaluations.ListByStudent(studentID)
	if err != nil {
		return domain.Evaluation{}, err
	}

	idValue, err := newID("e")
	if err != nil {
		return domain.Evaluation{}, err
	}
	id, err := domain.NewEvaluationID(idValue)
	if err != nil {
		return domain.Evaluation{}, err
	}

	evaluation, err := s.grading.Assign(
		id,
		studentID,
		criterionID,
		score,
		comment,
		time.Now(),
		rubric,
		existing,
	)
	if err != nil {
		return domain.Evaluation{}, err
	}
	if err := s.evaluations.Save(evaluation); err != nil {
		return domain.Evaluation{}, err
	}
	return evaluation, nil
}

func (s *Service) Evaluations() ([]EvaluationView, error) {
	students, err := s.students.List()
	if err != nil {
		return nil, err
	}
	rubric, err := s.rubric.Load()
	if err != nil {
		return nil, err
	}
	evaluations, err := s.evaluations.List()
	if err != nil {
		return nil, err
	}

	studentNames := make(map[domain.StudentID]string, len(students))
	for _, student := range students {
		studentNames[student.ID()] = student.Name()
	}

	views := make([]EvaluationView, 0, len(evaluations))
	for _, evaluation := range evaluations {
		studentName, ok := studentNames[evaluation.StudentID()]
		if !ok {
			return nil, domain.ErrStudentNotFound
		}
		criterion, ok := rubric.Criterion(evaluation.CriterionID())
		if !ok {
			return nil, domain.ErrCriterionNotFound
		}
		views = append(views, EvaluationView{
			ID:            string(evaluation.ID()),
			StudentID:     string(evaluation.StudentID()),
			StudentName:   studentName,
			CriterionID:   string(evaluation.CriterionID()),
			CriterionName: criterion.Name(),
			Score:         evaluation.Score().Value(),
			MaxScore:      criterion.MaxScore().Value(),
			Comment:       evaluation.Comment(),
			CreatedAt:     evaluation.CreatedAt(),
		})
	}

	sort.Slice(views, func(i, j int) bool {
		if views[i].StudentName != views[j].StudentName {
			return views[i].StudentName < views[j].StudentName
		}
		if views[i].CriterionName != views[j].CriterionName {
			return views[i].CriterionName < views[j].CriterionName
		}
		return views[i].CreatedAt.Before(views[j].CreatedAt)
	})
	return views, nil
}

func (s *Service) UpdateEvaluation(evaluationIDValue string, score float64, comment string) (domain.Evaluation, error) {
	id, err := domain.NewEvaluationID(evaluationIDValue)
	if err != nil {
		return domain.Evaluation{}, err
	}
	current, err := s.evaluations.GetByID(id)
	if err != nil {
		return domain.Evaluation{}, err
	}
	rubric, err := s.rubric.Load()
	if err != nil {
		return domain.Evaluation{}, err
	}
	updated, err := s.grading.Update(current, score, comment, rubric)
	if err != nil {
		return domain.Evaluation{}, err
	}
	if err := s.evaluations.Save(updated); err != nil {
		return domain.Evaluation{}, err
	}
	return updated, nil
}

func (s *Service) CancelEvaluation(evaluationIDValue string) error {
	id, err := domain.NewEvaluationID(evaluationIDValue)
	if err != nil {
		return err
	}
	return s.evaluations.Delete(id)
}

func (s *Service) FinalScore(studentIDValue string) (FinalScoreView, error) {
	studentID, err := domain.NewStudentID(studentIDValue)
	if err != nil {
		return FinalScoreView{}, err
	}
	student, err := s.students.GetByID(studentID)
	if err != nil {
		return FinalScoreView{}, err
	}
	rubric, err := s.rubric.Load()
	if err != nil {
		return FinalScoreView{}, err
	}
	evaluations, err := s.evaluations.ListByStudent(studentID)
	if err != nil {
		return FinalScoreView{}, err
	}
	score, err := s.calculator.Calculate(rubric, evaluations)
	if err != nil {
		return FinalScoreView{}, err
	}
	return FinalScoreView{
		StudentID:   string(student.ID()),
		StudentName: student.Name(),
		Score:       score.Value(),
		Graded:      gradedCount(rubric, evaluations),
		Total:       rubric.Len(),
	}, nil
}

func (s *Service) AllFinalScores() ([]FinalScoreView, error) {
	students, err := s.students.List()
	if err != nil {
		return nil, err
	}
	rubric, err := s.rubric.Load()
	if err != nil {
		return nil, err
	}
	allEvaluations, err := s.evaluations.List()
	if err != nil {
		return nil, err
	}

	byStudent := make(map[domain.StudentID][]domain.Evaluation, len(students))
	for _, evaluation := range allEvaluations {
		byStudent[evaluation.StudentID()] = append(byStudent[evaluation.StudentID()], evaluation)
	}

	views := make([]FinalScoreView, 0, len(students))
	for _, student := range students {
		evaluations := byStudent[student.ID()]
		score, err := s.calculator.Calculate(rubric, evaluations)
		if err != nil {
			return nil, err
		}
		views = append(views, FinalScoreView{
			StudentID:   string(student.ID()),
			StudentName: student.Name(),
			Score:       score.Value(),
			Graded:      gradedCount(rubric, evaluations),
			Total:       rubric.Len(),
		})
	}

	sort.Slice(views, func(i, j int) bool {
		if views[i].StudentName != views[j].StudentName {
			return views[i].StudentName < views[j].StudentName
		}
		return views[i].StudentID < views[j].StudentID
	})
	return views, nil
}

func (s *Service) ExportFinalScores(path string) ([]FinalScoreView, error) {
	if strings.TrimSpace(path) == "" {
		return nil, ErrEmptyExportPath
	}
	rows, err := s.AllFinalScores()
	if err != nil {
		return nil, err
	}
	if err := s.exporter.Export(path, rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func gradedCount(rubric *domain.Rubric, evaluations []domain.Evaluation) int {
	graded := make(map[domain.CriterionID]struct{}, len(evaluations))
	for _, evaluation := range evaluations {
		if _, exists := rubric.Criterion(evaluation.CriterionID()); exists {
			graded[evaluation.CriterionID()] = struct{}{}
		}
	}
	return len(graded)
}
