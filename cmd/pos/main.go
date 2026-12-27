package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Polsky75/hse-pos/internal/container"
	"github.com/Polsky75/hse-pos/internal/presentation"
)

func main() {
	dataPath := flag.String("data", "data/pos.json", "файл данных")
	reportPath := flag.String("report", "data/final-scores.csv", "файл экспорта итогов")
	strategy := flag.String("strategy", "weighted", "правило итога: weighted или simple")
	demo := flag.Bool("demo", false, "запустить демонстрационный сценарий и выйти")
	flag.Parse()

	strategyName := strings.TrimSpace(*strategy)
	if strategyName == "" {
		strategyName = "weighted"
	}

	if *demo {
		runDemo(strategyName, *reportPath)
		return
	}

	app, err := container.New(container.Config{DataPath: *dataPath, Strategy: strategyName})
	if err != nil {
		fail(err)
	}
	fmt.Printf("Стратегия расчёта: %s\n", strategyName)
	console := presentation.NewConsole(app.App, os.Stdin, os.Stdout)
	if err := console.Run(); err != nil {
		fail(err)
	}
}

func runDemo(strategyName, reportPath string) {
	directory, err := os.MkdirTemp("", "pos-demo-*")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(directory)

	app, err := container.New(container.Config{
		DataPath: filepath.Join(directory, "demo.json"),
		Strategy: strategyName,
	})
	if err != nil {
		fail(err)
	}
	fmt.Printf("Стратегия расчёта: %s (демо-данные во временном файле)\n", strategyName)
	if err := presentation.RunDemo(app.App, os.Stdout, reportPath); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
	os.Exit(1)
}
