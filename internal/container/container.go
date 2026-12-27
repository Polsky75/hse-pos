package container

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Polsky75/hse-pos/internal/application"
	"github.com/Polsky75/hse-pos/internal/domain"
	"github.com/Polsky75/hse-pos/internal/infrastructure"
)

const roundingPrecision = 2

type Config struct {
	DataPath string
	Strategy string
}

type Container struct {
	App *application.Service
}

func New(config Config) (*Container, error) {
	if strings.TrimSpace(config.DataPath) == "" {
		return nil, errors.New("путь к файлу данных не задан")
	}

	strategyName := strings.ToLower(strings.TrimSpace(config.Strategy))
	if strategyName == "" {
		strategyName = "weighted"
	}

	var strategy domain.FinalScoreStrategy
	switch strategyName {
	case "weighted":
		strategy = domain.WeightedStrategy{}
	case "simple":
		strategy = domain.SimpleStrategy{}
	default:
		return nil, fmt.Errorf("неизвестная стратегия %q: доступны weighted и simple", config.Strategy)
	}

	base, err := domain.NewFinalScoreService(strategy)
	if err != nil {
		return nil, err
	}
	calculator, err := domain.NewRoundedScoreCalculator(base, roundingPrecision)
	if err != nil {
		return nil, err
	}

	file := infrastructure.NewJSONFile(config.DataPath)
	students := infrastructure.NewStudentRepository(file)
	rubric := infrastructure.NewRubricRepository(file)
	evaluations := infrastructure.NewEvaluationRepository(file)
	exporter := infrastructure.NewCSVExporter()

	grading, err := domain.NewGradingService(domain.NewEvaluationFactory())
	if err != nil {
		return nil, err
	}

	service, err := application.NewService(
		students,
		rubric,
		evaluations,
		grading,
		calculator,
		exporter,
	)
	if err != nil {
		return nil, err
	}
	return &Container{App: service}, nil
}
