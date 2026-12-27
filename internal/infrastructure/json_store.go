package infrastructure

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/Polsky75/hse-pos/internal/domain"
)

type studentRecord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type criterionRecord struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	MaxScore float64 `json:"max_score"`
	Weight   float64 `json:"weight"`
}

type evaluationRecord struct {
	ID          string    `json:"id"`
	StudentID   string    `json:"student_id"`
	CriterionID string    `json:"criterion_id"`
	Score       float64   `json:"score"`
	Comment     string    `json:"comment,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type fileState struct {
	Students    []studentRecord    `json:"students"`
	Criteria    []criterionRecord  `json:"criteria"`
	Evaluations []evaluationRecord `json:"evaluations"`
}

type JSONFile struct {
	path string
	mu   sync.Mutex
}

func NewJSONFile(path string) *JSONFile {
	return &JSONFile{path: path}
}

func (f *JSONFile) load() (fileState, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) {
		return fileState{}, nil
	}
	if err != nil {
		return fileState{}, fmt.Errorf("прочитать %s: %w", f.path, err)
	}
	var state fileState
	if err := json.Unmarshal(data, &state); err != nil {
		return fileState{}, fmt.Errorf("разобрать %s: %w", f.path, err)
	}
	return state, nil
}

func (f *JSONFile) save(state fileState) error {
	directory := filepath.Dir(f.path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("создать каталог %s: %w", directory, err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("сериализовать данные: %w", err)
	}
	temp, err := os.CreateTemp(directory, ".pos-*.tmp")
	if err != nil {
		return fmt.Errorf("создать временный файл: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)

	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("записать данные: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("закрыть временный файл: %w", err)
	}
	if err := os.Chmod(tempName, 0o644); err != nil {
		return fmt.Errorf("выставить права файла: %w", err)
	}
	if err := os.Rename(tempName, f.path); err != nil {
		return fmt.Errorf("заменить %s: %w", f.path, err)
	}
	return nil
}

type JSONStudentRepository struct {
	file *JSONFile
}

func NewStudentRepository(file *JSONFile) *JSONStudentRepository {
	return &JSONStudentRepository{file: file}
}

func (r *JSONStudentRepository) Save(student domain.Student) error {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return err
	}
	record := studentRecord{ID: string(student.ID()), Name: student.Name()}
	found := false
	for i := range state.Students {
		if state.Students[i].ID == record.ID {
			state.Students[i] = record
			found = true
			break
		}
	}
	if !found {
		state.Students = append(state.Students, record)
	}
	return r.file.save(state)
}

func (r *JSONStudentRepository) GetByID(id domain.StudentID) (domain.Student, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return domain.Student{}, err
	}
	for _, record := range state.Students {
		if record.ID == string(id) {
			return studentFromRecord(record)
		}
	}
	return domain.Student{}, domain.ErrStudentNotFound
}

func (r *JSONStudentRepository) List() ([]domain.Student, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return nil, err
	}
	students := make([]domain.Student, 0, len(state.Students))
	for _, record := range state.Students {
		student, err := studentFromRecord(record)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	sort.Slice(students, func(i, j int) bool {
		if students[i].Name() != students[j].Name() {
			return students[i].Name() < students[j].Name()
		}
		return students[i].ID() < students[j].ID()
	})
	return students, nil
}

func studentFromRecord(record studentRecord) (domain.Student, error) {
	id, err := domain.NewStudentID(record.ID)
	if err != nil {
		return domain.Student{}, err
	}
	student, err := domain.NewStudent(id, record.Name)
	if err != nil {
		return domain.Student{}, err
	}
	return student, nil
}

type JSONRubricRepository struct {
	file *JSONFile
}

func NewRubricRepository(file *JSONFile) *JSONRubricRepository {
	return &JSONRubricRepository{file: file}
}

func (r *JSONRubricRepository) Load() (*domain.Rubric, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return nil, err
	}
	return rubricFromState(state)
}

func rubricFromState(state fileState) (*domain.Rubric, error) {
	rubric := domain.NewRubric()
	for _, record := range state.Criteria {
		id, err := domain.NewCriterionID(record.ID)
		if err != nil {
			return nil, err
		}
		criterion, err := domain.NewCriterion(id, record.Name, record.MaxScore, record.Weight)
		if err != nil {
			return nil, err
		}
		if err := rubric.AddCriterion(criterion); err != nil {
			return nil, fmt.Errorf("критерий %s: %w", record.ID, err)
		}
	}
	return rubric, nil
}

func (r *JSONRubricRepository) Save(rubric *domain.Rubric) error {
	if rubric == nil {
		return domain.ErrNilRubric
	}
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return err
	}
	criteria := rubric.Criteria()
	records := make([]criterionRecord, 0, len(criteria))
	for _, criterion := range criteria {
		records = append(records, criterionRecord{
			ID:       string(criterion.ID()),
			Name:     criterion.Name(),
			MaxScore: criterion.MaxScore().Value(),
			Weight:   criterion.Weight().Value(),
		})
	}
	state.Criteria = records
	return r.file.save(state)
}

type JSONEvaluationRepository struct {
	file *JSONFile
}

func NewEvaluationRepository(file *JSONFile) *JSONEvaluationRepository {
	return &JSONEvaluationRepository{file: file}
}

func (r *JSONEvaluationRepository) Save(evaluation domain.Evaluation) error {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return err
	}
	record := evaluationRecord{
		ID:          string(evaluation.ID()),
		StudentID:   string(evaluation.StudentID()),
		CriterionID: string(evaluation.CriterionID()),
		Score:       evaluation.Score().Value(),
		Comment:     evaluation.Comment(),
		CreatedAt:   evaluation.CreatedAt(),
	}
	found := false
	for i := range state.Evaluations {
		if state.Evaluations[i].ID == record.ID {
			state.Evaluations[i] = record
			found = true
			break
		}
	}
	if !found {
		state.Evaluations = append(state.Evaluations, record)
	}
	return r.file.save(state)
}

func (r *JSONEvaluationRepository) GetByID(id domain.EvaluationID) (domain.Evaluation, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return domain.Evaluation{}, err
	}
	rubric, err := rubricFromState(state)
	if err != nil {
		return domain.Evaluation{}, err
	}
	for _, record := range state.Evaluations {
		if record.ID == string(id) {
			return evaluationFromRecord(record, rubric)
		}
	}
	return domain.Evaluation{}, domain.ErrEvaluationNotFound
}

func (r *JSONEvaluationRepository) List() ([]domain.Evaluation, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return nil, err
	}
	rubric, err := rubricFromState(state)
	if err != nil {
		return nil, err
	}
	evaluations := make([]domain.Evaluation, 0, len(state.Evaluations))
	for _, record := range state.Evaluations {
		evaluation, err := evaluationFromRecord(record, rubric)
		if err != nil {
			return nil, err
		}
		evaluations = append(evaluations, evaluation)
	}
	sortEvaluations(evaluations)
	return evaluations, nil
}

func (r *JSONEvaluationRepository) ListByStudent(studentID domain.StudentID) ([]domain.Evaluation, error) {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return nil, err
	}
	rubric, err := rubricFromState(state)
	if err != nil {
		return nil, err
	}
	evaluations := make([]domain.Evaluation, 0)
	for _, record := range state.Evaluations {
		if record.StudentID != string(studentID) {
			continue
		}
		evaluation, err := evaluationFromRecord(record, rubric)
		if err != nil {
			return nil, err
		}
		evaluations = append(evaluations, evaluation)
	}
	sortEvaluations(evaluations)
	return evaluations, nil
}

func (r *JSONEvaluationRepository) Delete(id domain.EvaluationID) error {
	r.file.mu.Lock()
	defer r.file.mu.Unlock()

	state, err := r.file.load()
	if err != nil {
		return err
	}
	filtered := make([]evaluationRecord, 0, len(state.Evaluations))
	found := false
	for _, record := range state.Evaluations {
		if record.ID == string(id) {
			found = true
			continue
		}
		filtered = append(filtered, record)
	}
	if !found {
		return domain.ErrEvaluationNotFound
	}
	state.Evaluations = filtered
	return r.file.save(state)
}

func evaluationFromRecord(record evaluationRecord, rubric *domain.Rubric) (domain.Evaluation, error) {
	id, err := domain.NewEvaluationID(record.ID)
	if err != nil {
		return domain.Evaluation{}, err
	}
	studentID, err := domain.NewStudentID(record.StudentID)
	if err != nil {
		return domain.Evaluation{}, err
	}
	criterionID, err := domain.NewCriterionID(record.CriterionID)
	if err != nil {
		return domain.Evaluation{}, err
	}
	criterion, exists := rubric.Criterion(criterionID)
	if !exists {
		return domain.Evaluation{}, domain.ErrCriterionNotFound
	}
	return domain.NewEvaluationFactory().Create(
		id,
		studentID,
		criterion,
		record.Score,
		record.Comment,
		record.CreatedAt,
	)
}

func sortEvaluations(evaluations []domain.Evaluation) {
	sort.Slice(evaluations, func(i, j int) bool {
		if !evaluations[i].CreatedAt().Equal(evaluations[j].CreatedAt()) {
			return evaluations[i].CreatedAt().Before(evaluations[j].CreatedAt())
		}
		return evaluations[i].ID() < evaluations[j].ID()
	})
}
