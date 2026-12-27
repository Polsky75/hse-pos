package domain

import "time"

type GradingService struct {
	factory EvaluationFactory
}

func NewGradingService(factory EvaluationFactory) (*GradingService, error) {
	if factory == nil {
		return nil, ErrInvalidFactory
	}
	return &GradingService{factory: factory}, nil
}

func (s *GradingService) Assign(
	id EvaluationID,
	studentID StudentID,
	criterionID CriterionID,
	value float64,
	comment string,
	createdAt time.Time,
	rubric *Rubric,
	existing []Evaluation,
) (Evaluation, error) {
	if rubric == nil {
		return Evaluation{}, ErrNilRubric
	}
	criterion, exists := rubric.Criterion(criterionID)
	if !exists {
		return Evaluation{}, ErrCriterionNotFound
	}
	for _, evaluation := range existing {
		if evaluation.CriterionID() == criterionID {
			return Evaluation{}, ErrEvaluationExists
		}
	}
	return s.factory.Create(id, studentID, criterion, value, comment, createdAt)
}

func (s *GradingService) Update(
	current Evaluation,
	value float64,
	comment string,
	rubric *Rubric,
) (Evaluation, error) {
	if rubric == nil {
		return Evaluation{}, ErrNilRubric
	}
	criterion, exists := rubric.Criterion(current.CriterionID())
	if !exists {
		return Evaluation{}, ErrCriterionNotFound
	}
	return s.factory.Update(current, criterion, value, comment)
}
