package application

import "github.com/Polsky75/hse-pos/internal/domain"

type StudentRepository interface {
	Save(domain.Student) error
	GetByID(domain.StudentID) (domain.Student, error)
	List() ([]domain.Student, error)
}

type RubricRepository interface {
	Load() (*domain.Rubric, error)
	Save(*domain.Rubric) error
}

type EvaluationRepository interface {
	Save(domain.Evaluation) error
	GetByID(domain.EvaluationID) (domain.Evaluation, error)
	List() ([]domain.Evaluation, error)
	ListByStudent(domain.StudentID) ([]domain.Evaluation, error)
	Delete(domain.EvaluationID) error
}

type FinalScoreExporter interface {
	Export(path string, rows []FinalScoreView) error
}
