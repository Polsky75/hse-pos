package domain

import "sort"

type Rubric struct {
	criteria map[CriterionID]Criterion
}

func NewRubric() *Rubric {
	return &Rubric{criteria: make(map[CriterionID]Criterion)}
}

func (r *Rubric) AddCriterion(criterion Criterion) error {
	if r.criteria == nil {
		r.criteria = make(map[CriterionID]Criterion)
	}
	if criterion.ID() == "" {
		return ErrEmptyID
	}
	if criterion.Name() == "" {
		return ErrEmptyName
	}
	if criterion.MaxScore().Value() <= 0 {
		return ErrMaxScoreNonPositive
	}
	if criterion.Weight().Value() <= 0 {
		return ErrWeightNonPositive
	}
	if _, exists := r.criteria[criterion.ID()]; exists {
		return ErrCriterionExists
	}
	for _, existing := range r.criteria {
		if existing.Name() == criterion.Name() {
			return ErrCriterionExists
		}
	}
	r.criteria[criterion.ID()] = criterion
	return nil
}

func (r *Rubric) Criterion(id CriterionID) (Criterion, bool) {
	criterion, exists := r.criteria[id]
	return criterion, exists
}

func (r *Rubric) Criteria() []Criterion {
	result := make([]Criterion, 0, len(r.criteria))
	for _, criterion := range r.criteria {
		result = append(result, criterion)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Name() != result[j].Name() {
			return result[i].Name() < result[j].Name()
		}
		return result[i].ID() < result[j].ID()
	})
	return result
}

func (r *Rubric) Len() int {
	return len(r.criteria)
}
