package domain

import "errors"

var (
	ErrEmptyID             = errors.New("идентификатор не может быть пустым")
	ErrEmptyName           = errors.New("имя не может быть пустым")
	ErrInvalidNumber       = errors.New("число должно быть конечным")
	ErrMaxScoreNonPositive = errors.New("максимальный балл должен быть больше нуля")
	ErrWeightNonPositive   = errors.New("вес должен быть больше нуля")
	ErrNegativeScore       = errors.New("балл не может быть отрицательным")
	ErrScoreOutOfRange     = errors.New("балл выходит за пределы критерия")
	ErrCriterionExists     = errors.New("критерий с таким названием уже есть")
	ErrCriterionNotFound   = errors.New("критерий не найден")
	ErrStudentNotFound     = errors.New("студент не найден")
	ErrEvaluationNotFound  = errors.New("оценка не найдена")
	ErrEvaluationExists    = errors.New("оценка по этому критерию уже выставлена")
	ErrCriterionMismatch   = errors.New("оценка относится к другому критерию")
	ErrEmptyRubric         = errors.New("рубрикатор пуст")
	ErrNilRubric           = errors.New("рубрикатор не задан")
	ErrInvalidStrategy     = errors.New("не задана стратегия расчёта итога")
	ErrInvalidFactory      = errors.New("не задана фабрика оценок")
	ErrInvalidCalculator   = errors.New("не задан калькулятор итога")
	ErrInvalidPrecision    = errors.New("точность округления должна быть от 0 до 6")
	ErrInvalidFinalScore   = errors.New("итоговый балл должен быть в диапазоне 0..10")
)
