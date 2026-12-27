package domain

import "strings"

type StudentID string

func NewStudentID(value string) (StudentID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrEmptyID
	}
	return StudentID(value), nil
}

func (id StudentID) String() string { return string(id) }

type CriterionID string

func NewCriterionID(value string) (CriterionID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrEmptyID
	}
	return CriterionID(value), nil
}

func (id CriterionID) String() string { return string(id) }

type EvaluationID string

func NewEvaluationID(value string) (EvaluationID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrEmptyID
	}
	return EvaluationID(value), nil
}

func (id EvaluationID) String() string { return string(id) }
