package collector

import (
	"fmt"
	"path/filepath"
	"time"

	"pvstation/internal/store"
)

// Task is one collection task binding a string to its inverter.
type Task struct {
	StringID    string `json:"string_id"`
	InverterID  string `json:"inverter_id"`
	IntervalMin int    `json:"interval_min"`
}

// TaskService registers and queries collection tasks.
type TaskService struct {
	store store.Store
	paths store.Paths
	now   func() time.Time
}

// NewTaskService builds a task service over one store.
func NewTaskService(s store.Store, paths store.Paths) *TaskService {
	return &TaskService{store: s, paths: paths, now: time.Now}
}

// Register creates one collection task for a string.
func (t *TaskService) Register(stringID, inverterID string, intervalMin int) (Task, error) {
	if stringID == "" || inverterID == "" || intervalMin <= 0 {
		return Task{}, fmt.Errorf("task identity and interval are required")
	}
	task := Task{
		StringID:    stringID,
		InverterID:  inverterID,
		IntervalMin: intervalMin,
	}
	if err := t.store.Write(t.paths.TaskFile(stringID), task); err != nil {
		return Task{}, err
	}
	return task, nil
}

// Get returns the task of one string.
func (t *TaskService) Get(stringID string) (Task, error) {
	var task Task
	if err := t.store.Read(t.paths.TaskFile(stringID), &task); err != nil {
		return Task{}, err
	}
	return task, nil
}

// List returns every collection task.
func (t *TaskService) List() ([]Task, error) {
	names, err := t.store.List(t.paths.TasksDir())
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(names))
	for _, name := range names {
		var task Task
		if err := t.store.Read(filepath.Join(t.paths.TasksDir(), name), &task); err != nil {
			return nil, err
		}
		out = append(out, task)
	}
	return out, nil
}
