package taskqueue

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type TaskStatus string

const (
	TaskPending    TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
	TaskCompleted  TaskStatus = "completed"
	TaskBlocked    TaskStatus = "blocked"
)

type Task struct {
	ID        string     `json:"id"`
	Status    TaskStatus `json:"status"`
	Data      any        `json:"data"`
	Blocks    []string   `json:"blocks"`
	BlockedBy []string   `json:"blocked_by"`
}

type FileQueue struct {
	mu  sync.Mutex
	Dir string
}

func NewFileQueue(dir string) *FileQueue {
	os.MkdirAll(dir, 0755)
	return &FileQueue{Dir: dir}
}

func (q *FileQueue) Create(task Task) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	path := filepath.Join(q.Dir, task.ID+".json")
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("task %s already exists", task.ID)
	}

	data, _ := json.MarshalIndent(task, "", "  ")
	return os.WriteFile(path, data, 0644)
}

func (q *FileQueue) Claim(id string) (*Task, error) {
	q.mu.Lock()
	defer q.mu.Unlock()

	path := filepath.Join(q.Dir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var task Task
	if json.Unmarshal(data, &task) != nil {
		return nil, fmt.Errorf("invalid task file")
	}

	if task.Status != TaskPending {
		return nil, fmt.Errorf("task %s is %s", id, task.Status)
	}

	task.Status = TaskInProgress
	newData, _ := json.MarshalIndent(task, "", "  ")
	os.WriteFile(path, newData, 0644)

	return &task, nil
}

func (q *FileQueue) Complete(id string, data any) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	path := filepath.Join(q.Dir, id+".json")
	fileData, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var task Task
	if json.Unmarshal(fileData, &task) != nil {
		return fmt.Errorf("invalid task file")
	}

	task.Status = TaskCompleted
	task.Data = data
	newData, _ := json.MarshalIndent(task, "", "  ")
	os.WriteFile(path, newData, 0644)

	for _, blockedTaskID := range task.Blocks {
		q.unblock(blockedTaskID)
	}

	return nil
}

func (q *FileQueue) unblock(id string) {
	path := filepath.Join(q.Dir, id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}

	var task Task
	if json.Unmarshal(data, &task) != nil {
		return
	}

	task.Status = TaskPending
	newData, _ := json.MarshalIndent(task, "", "  ")
	os.WriteFile(path, newData, 0644)
}
