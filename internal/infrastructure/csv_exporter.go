package infrastructure

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Polsky75/hse-pos/internal/application"
)

type CSVExporter struct{}

func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

func (e *CSVExporter) Export(path string, rows []application.FinalScoreView) (err error) {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("создать каталог %s: %w", directory, err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("создать %s: %w", path, err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("закрыть %s: %w", path, closeErr)
		}
	}()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{
		"student_id", "student_name", "final_score", "graded_criteria", "total_criteria",
	}); err != nil {
		return fmt.Errorf("записать заголовок CSV: %w", err)
	}
	for _, row := range rows {
		if err := writer.Write([]string{
			row.StudentID,
			row.StudentName,
			strconv.FormatFloat(row.Score, 'f', 2, 64),
			strconv.Itoa(row.Graded),
			strconv.Itoa(row.Total),
		}); err != nil {
			return fmt.Errorf("записать строку CSV: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("записать CSV: %w", err)
	}
	return nil
}
