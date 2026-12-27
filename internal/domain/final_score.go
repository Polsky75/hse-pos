package domain

type ScoreCalculator interface {
	Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error)
}

type FinalScoreStrategy interface {
	Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error)
}

type FinalScoreService struct {
	strategy FinalScoreStrategy
}

func NewFinalScoreService(strategy FinalScoreStrategy) (*FinalScoreService, error) {
	if strategy == nil {
		return nil, ErrInvalidStrategy
	}
	return &FinalScoreService{strategy: strategy}, nil
}

func (s *FinalScoreService) Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error) {
	if rubric == nil {
		return FinalScore{}, ErrNilRubric
	}
	return s.strategy.Calculate(rubric, evaluations)
}
