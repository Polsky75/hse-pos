package domain

import "math"

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

type MaxScore struct {
	value float64
}

func NewMaxScore(value float64) (MaxScore, error) {
	if !isFinite(value) {
		return MaxScore{}, ErrInvalidNumber
	}
	if value <= 0 {
		return MaxScore{}, ErrMaxScoreNonPositive
	}
	return MaxScore{value: value}, nil
}

func (m MaxScore) Value() float64 { return m.value }

type Weight struct {
	value float64
}

func NewWeight(value float64) (Weight, error) {
	if !isFinite(value) {
		return Weight{}, ErrInvalidNumber
	}
	if value <= 0 {
		return Weight{}, ErrWeightNonPositive
	}
	return Weight{value: value}, nil
}

func (w Weight) Value() float64 { return w.value }

type Score struct {
	value float64
}

func NewScore(value float64) (Score, error) {
	if !isFinite(value) {
		return Score{}, ErrInvalidNumber
	}
	if value < 0 {
		return Score{}, ErrNegativeScore
	}
	return Score{value: value}, nil
}

func NewBoundedScore(value float64, max MaxScore) (Score, error) {
	if max.value <= 0 {
		return Score{}, ErrMaxScoreNonPositive
	}
	score, err := NewScore(value)
	if err != nil {
		return Score{}, err
	}
	if score.value > max.value {
		return Score{}, ErrScoreOutOfRange
	}
	return score, nil
}

func (s Score) Value() float64 { return s.value }

type FinalScore struct {
	value float64
}

const finalScoreEpsilon = 1e-9

func NewFinalScore(value float64) (FinalScore, error) {
	if !isFinite(value) {
		return FinalScore{}, ErrInvalidNumber
	}
	if value < 0 || value > 10 {
		if value >= -finalScoreEpsilon && value <= 10+finalScoreEpsilon {
			if value < 0 {
				value = 0
			}
			if value > 10 {
				value = 10
			}
		} else {
			return FinalScore{}, ErrInvalidFinalScore
		}
	}
	return FinalScore{value: value}, nil
}

func (s FinalScore) Value() float64 { return s.value }
