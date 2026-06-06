package todo

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    Status    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TodoWrite struct {
	Dir   string
	tasks []Task
}

func NewTodoWrite(dir string) *TodoWrite {
	os.MkdirAll(dir, 0755)
	return &TodoWrite{Dir: dir, tasks: make([]Task, 0)}
}

func (t *TodoWrite) Update(tasks []Task) error {
	inProgress := 0
	for i := range tasks {
		if tasks[i].ID == "" {
			tasks[i].ID = fmt.Sprintf("task-%d", time.Now().UnixNano())
		}
		if tasks[i].CreatedAt.IsZero() {
			tasks[i].CreatedAt = time.Now()
		}
		tasks[i].UpdatedAt = time.Now()

		if tasks[i].Status == StatusInProgress {
			inProgress++
		}
	}

	if inProgress > 1 {
		return fmt.Errorf("最多 1 个任务处于 in_progress 状态，当前 %d 个", inProgress)
	}

	t.tasks = tasks
	return t.Save()
}

func (t *TodoWrite) List() []Task {
	result := make([]Task, len(t.tasks))
	copy(result, t.tasks)
	return result
}

func (t *TodoWrite) Recap() string {
	total := len(t.tasks)
	done := 0
	var inProgress string
	var pending []string

	for _, task := range t.tasks {
		switch task.Status {
		case StatusCompleted:
			done++
		case StatusInProgress:
			inProgress = task.Title
		case StatusPending:
			pending = append(pending, task.Title)
		}
	}

	return fmt.Sprintf("[%d/%d] 进行中: %s. 待处理: %v.", done, total, inProgress, pending)
}

func (t *TodoWrite) Save() error {
	path := filepath.Join(t.Dir, "todos.json")
	data, err := json.MarshalIndent(t.tasks, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	os.WriteFile(tmpPath, data, 0644)
	return os.Rename(tmpPath, path)
}
