package cron

import (
	"fmt"
	"sync"
	"time"
)

type TaskType struct {
	Name     string
	Interval time.Duration
	Prompt   string
}

type Scheduler struct {
	mu     sync.Mutex
	tasks  []TaskType
	stopCh chan struct{}
	agent  AgentRunner
}

type AgentRunner interface {
	Run(input string, maxSteps int) (string, error)
}

func NewScheduler(agent AgentRunner) *Scheduler {
	return &Scheduler{
		stopCh: make(chan struct{}),
		agent:  agent,
	}
}

func (s *Scheduler) Register(name string, interval time.Duration, prompt string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks = append(s.tasks, TaskType{
		Name:     name,
		Interval: interval,
		Prompt:   prompt,
	})
}

func (s *Scheduler) Start() {
	for _, task := range s.tasks {
		go s.runLoop(task)
	}
}

func (s *Scheduler) runLoop(task TaskType) {
	jitter := time.Duration(time.Now().UnixNano() % int64(task.Interval/10))
	time.Sleep(jitter)

	ticker := time.NewTicker(task.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			result, err := s.agent.Run(task.Prompt, 5)
			if err != nil {
				fmt.Printf("[cron:%s] error: %v\n", task.Name, err)
			} else {
				fmt.Printf("[cron:%s] %s\n", task.Name, result)
			}
		case <-s.stopCh:
			return
		}
	}
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
}
