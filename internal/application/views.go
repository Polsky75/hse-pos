package application

import "time"

type EvaluationView struct {
	ID            string
	StudentID     string
	StudentName   string
	CriterionID   string
	CriterionName string
	Score         float64
	MaxScore      float64
	Comment       string
	CreatedAt     time.Time
}

type FinalScoreView struct {
	StudentID   string
	StudentName string
	Score       float64
	Graded      int
	Total       int
}
