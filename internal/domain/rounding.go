package domain

import "math"

type RoundedScoreCalculator struct {
	base      ScoreCalculator
	precision int
}

func NewRoundedScoreCalculator(base ScoreCalculator, precision int) (*RoundedScoreCalculator, error) {
	if base == nil {
		return nil, ErrInvalidCalculator
	}
	if precision < 0 || precision > 6 {
		return nil, ErrInvalidPrecision
	}
	return &RoundedScoreCalculator{base: base, precision: precision}, nil
}

func (r *RoundedScoreCalculator) Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error) {
	score, err := r.base.Calculate(rubric, evaluations)
	if err != nil {
		return FinalScore{}, err
	}
	factor := math.Pow10(r.precision)
	rounded := math.Round(score.Value()*factor) / factor
	return NewFinalScore(rounded)
}
