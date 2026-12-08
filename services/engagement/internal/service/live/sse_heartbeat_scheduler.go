package live

import (
	"context"
	"sync"
	"time"
)

type SseHeartbeatScheduler struct {
	interval time.Duration
	
	mu       sync.Mutex
	tasks    map[string]*heartbeatTask
	stopChan chan struct{}
}

type heartbeatTask struct {
	channel   string
	key       string
	sendFunc  func(channel, key, message string) error
	stopChan  chan struct{}
}

func NewSseHeartbeatScheduler(interval time.Duration) *SseHeartbeatScheduler {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &SseHeartbeatScheduler{
		interval: interval,
		tasks:    make(map[string]*heartbeatTask),
		stopChan: make(chan struct{}),
	}
}

func (s *SseHeartbeatScheduler) Start(ctx context.Context) {
	go s.run(ctx)
}

func (s *SseHeartbeatScheduler) Stop() {
	close(s.stopChan)
}

func (s *SseHeartbeatScheduler) run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			s.sendHeartbeats()
		case <-s.stopChan:
			// Stop all tasks
			s.mu.Lock()
			for _, task := range s.tasks {
				close(task.stopChan)
			}
			s.mu.Unlock()
			return
		case <-ctx.Done():
			return
		}
	}
}

func (s *SseHeartbeatScheduler) sendHeartbeats() {
	s.mu.Lock()
	tasks := make([]*heartbeatTask, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	s.mu.Unlock()
	
	for _, task := range tasks {
		select {
		case <-task.stopChan:
			// Task stopped, remove it
			s.mu.Lock()
			delete(s.tasks, task.channel+":"+task.key)
			s.mu.Unlock()
		default:
			err := task.sendFunc(task.channel, task.key, ": heartbeat\n\n")
			if err != nil {
				// Remove failed task
				s.mu.Lock()
				delete(s.tasks, task.channel+":"+task.key)
				s.mu.Unlock()
			}
		}
	}
}

func (s *SseHeartbeatScheduler) Register(channel, key string, sendFunc func(channel, key, message string) error) {
	taskID := channel + ":" + key
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	// Stop existing task if any
	if existing, ok := s.tasks[taskID]; ok {
		close(existing.stopChan)
	}
	
	s.tasks[taskID] = &heartbeatTask{
		channel:  channel,
		key:      key,
		sendFunc: sendFunc,
		stopChan: make(chan struct{}),
	}
}

func (s *SseHeartbeatScheduler) Unregister(channel, key string) {
	taskID := channel + ":" + key
	
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if task, ok := s.tasks[taskID]; ok {
		close(task.stopChan)
		delete(s.tasks, taskID)
	}
}

func (s *SseHeartbeatScheduler) GetActiveCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.tasks)
}