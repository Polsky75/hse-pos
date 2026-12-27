package domain

func scoresByCriterion(evaluations []Evaluation) map[CriterionID]float64 {
	result := make(map[CriterionID]float64, len(evaluations))
	for _, evaluation := range evaluations {
		result[evaluation.CriterionID()] = evaluation.Score().Value()
	}
	return result
}

type WeightedStrategy struct{}

func (WeightedStrategy) Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error) {
	if rubric == nil {
		return FinalScore{}, ErrNilRubric
	}
	criteria := rubric.Criteria()
	if len(criteria) == 0 {
		return FinalScore{}, ErrEmptyRubric
	}

	scores := scoresByCriterion(evaluations)
	totalWeight := 0.0
	weightedSum := 0.0
	for _, criterion := range criteria {
		weight := criterion.Weight().Value()
		totalWeight += weight
		weightedSum += weight * scores[criterion.ID()] / criterion.MaxScore().Value()
	}
	return NewFinalScore(10 * weightedSum / totalWeight)
}

type SimpleStrategy struct{}

func (SimpleStrategy) Calculate(rubric *Rubric, evaluations []Evaluation) (FinalScore, error) {
	if rubric == nil {
		return FinalScore{}, ErrNilRubric
	}
	criteria := rubric.Criteria()
	if len(criteria) == 0 {
		return FinalScore{}, ErrEmptyRubric
	}

	scores := scoresByCriterion(evaluations)
	sum := 0.0
	for _, criterion := range criteria {
		sum += scores[criterion.ID()] / criterion.MaxScore().Value()
	}
	return NewFinalScore(10 * sum / float64(len(criteria)))
}
