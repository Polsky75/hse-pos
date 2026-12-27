package domain

import (
	"strings"
	"time"
)

type Evaluation struct {
	id          EvaluationID
	studentID   StudentID
	criterionID CriterionID
	score       Score
	comment     string
	createdAt   time.Time
}

func newEvaluation(
	id EvaluationID,
	studentID StudentID,
	criterionID CriterionID,
	score Score,
	comment string,
	createdAt time.Time,
) Evaluation {
	return Evaluation{
		id:          id,
		studentID:   studentID,
		criterionID: criterionID,
		score:       score,
		comment:     strings.TrimSpace(comment),
		createdAt:   createdAt,
	}
}

func (e Evaluation) ID() EvaluationID { return e.id }

func (e Evaluation) StudentID() StudentID { return e.studentID }

func (e Evaluation) CriterionID() CriterionID { return e.criterionID }

func (e Evaluation) Score() Score { return e.score }

func (e Evaluation) Comment() string { return e.comment }

func (e Evaluation) CreatedAt() time.Time { return e.createdAt }

type EvaluationFactory interface {
	Create(
		id EvaluationID,
		studentID StudentID,
		criterion Criterion,
		value float64,
		comment string,
		createdAt time.Time,
	) (Evaluation, error)
	Update(
		current Evaluation,
		criterion Criterion,
		value float64,
		comment string,
	) (Evaluation, error)
}

type evaluationFactory struct{}

func NewEvaluationFactory() EvaluationFactory {
	return evaluationFactory{}
}

func (evaluationFactory) Create(
	id EvaluationID,
	studentID StudentID,
	criterion Criterion,
	value float64,
	comment string,
	createdAt time.Time,
) (Evaluation, error) {
	if id == "" || studentID == "" || criterion.ID() == "" {
		return Evaluation{}, ErrEmptyID
	}
	if criterion.Name() == "" {
		return Evaluation{}, ErrEmptyName
	}
	if criterion.MaxScore().Value() <= 0 {
		return Evaluation{}, ErrMaxScoreNonPositive
	}
	if criterion.Weight().Value() <= 0 {
		return Evaluation{}, ErrWeightNonPositive
	}
	score, err := criterion.ScoreFor(value)
	if err != nil {
		return Evaluation{}, err
	}
	return newEvaluation(id, studentID, criterion.ID(), score, comment, createdAt), nil
}

func (evaluationFactory) Update(
	current Evaluation,
	criterion Criterion,
	value float64,
	comment string,
) (Evaluation, error) {
	if criterion.ID() != current.CriterionID() {
		return Evaluation{}, ErrCriterionMismatch
	}
	if criterion.MaxScore().Value() <= 0 {
		return Evaluation{}, ErrMaxScoreNonPositive
	}
	score, err := criterion.ScoreFor(value)
	if err != nil {
		return Evaluation{}, err
	}
	return newEvaluation(
		current.id,
		current.studentID,
		current.criterionID,
		score,
		comment,
		current.createdAt,
	), nil
}
