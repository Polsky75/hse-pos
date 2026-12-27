package domain

import "strings"

type Criterion struct {
	id       CriterionID
	name     string
	maxScore MaxScore
	weight   Weight
}

func NewCriterion(id CriterionID, name string, maxScore, weight float64) (Criterion, error) {
	if id == "" {
		return Criterion{}, ErrEmptyID
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return Criterion{}, ErrEmptyName
	}
	max, err := NewMaxScore(maxScore)
	if err != nil {
		return Criterion{}, err
	}
	w, err := NewWeight(weight)
	if err != nil {
		return Criterion{}, err
	}
	return Criterion{id: id, name: name, maxScore: max, weight: w}, nil
}

func (c Criterion) ID() CriterionID { return c.id }

func (c Criterion) Name() string { return c.name }

func (c Criterion) MaxScore() MaxScore { return c.maxScore }

func (c Criterion) Weight() Weight { return c.weight }

func (c Criterion) ScoreFor(value float64) (Score, error) {
	return NewBoundedScore(value, c.maxScore)
}
