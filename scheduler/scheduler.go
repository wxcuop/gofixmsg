// Package scheduler provides cron-like runtime actions and FIX session schedule windows.
package scheduler

import (
	"encoding/json"
	"log"
	"sync"
	"time"
)

// ConfigReader provides read access to INI configuration sections.
type ConfigReader interface {
	Get(section, key string) string
}

// ScheduleTask represents a single scheduled task from config
type ScheduleTask struct {
	Time   string `json:"time"`   // HH:MM format
	Action string `json:"action"` // start, stop/logout, reset, reset_start
}

// RuntimeScheduler manages config-driven scheduled actions
type RuntimeScheduler struct {
	tasks    []ScheduleTask
	mu       sync.RWMutex
	done     chan struct{}
	running  bool
	handlers map[string]func() // action handlers: start, stop, reset, reset_start
	lastRun  map[string]string // key: time|action -> YYYY-MM-DD HH:MM
}

// NewRuntimeScheduler creates a new scheduler (not started)
func NewRuntimeScheduler() *RuntimeScheduler {
	return &RuntimeScheduler{
		handlers: make(map[string]func()),
		lastRun:  make(map[string]string),
	}
}

// Load parses [Scheduler] schedules JSON from ConfigReader.
func (s *RuntimeScheduler) Load(mgr ConfigReader) error {
	if mgr == nil {
		return nil
	}
	schedulesJSON := mgr.Get("Scheduler", "schedules")
	if schedulesJSON == "" {
		s.mu.Lock()
		s.tasks = []ScheduleTask{}
		s.mu.Unlock()
		return nil
	}

	var tasks []ScheduleTask
	if err := json.Unmarshal([]byte(schedulesJSON), &tasks); err != nil {
		return err
	}

	s.mu.Lock()
	s.tasks = tasks
	s.mu.Unlock()
	return nil
}

// RegisterAction registers a handler for an action name
func (s *RuntimeScheduler) RegisterAction(name string, fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[name] = fn
}

// Start begins the scheduler loop (runs in a goroutine)
func (s *RuntimeScheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	done := make(chan struct{})
	s.done = done
	s.running = true
	s.mu.Unlock()

	go s.run(done)
}

// Stop halts the scheduler
func (s *RuntimeScheduler) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	done := s.done
	s.running = false
	s.mu.Unlock()
	if done != nil {
		close(done)
	}
}

// run is the main scheduler loop (runs once per minute)
func (s *RuntimeScheduler) run(done chan struct{}) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			s.checkAndExecute()
		}
	}
}

// checkAndExecute checks if any scheduled tasks should run now
func (s *RuntimeScheduler) checkAndExecute() {
	now := time.Now()
	nowMinute := now.Truncate(time.Minute)

	s.mu.Lock()
	tasks := make([]ScheduleTask, len(s.tasks))
	copy(tasks, s.tasks)

	var toRun []func()
	for _, task := range tasks {
		t, err := time.Parse("15:04", task.Time)
		if err != nil {
			log.Printf("scheduler: invalid time format in task: %v", task)
			continue
		}
		taskTime := time.Date(now.Year(), now.Month(), now.Day(),
			t.Hour(), t.Minute(), 0, 0, now.Location())
		delta := nowMinute.Sub(taskTime)
		if delta >= 0 && delta <= time.Minute {
			slotKey := task.Time + "|" + task.Action
			slotVal := taskTime.Format("2006-01-02 15:04")
			if s.lastRun == nil {
				s.lastRun = make(map[string]string)
			}
			if s.lastRun[slotKey] == slotVal {
				continue
			}
			fn, ok := s.handlers[task.Action]
			if !ok {
				log.Printf("scheduler: unknown action: %s", task.Action)
				continue
			}
			s.lastRun[slotKey] = slotVal
			toRun = append(toRun, fn)
		}
	}
	s.mu.Unlock()

	for _, fn := range toRun {
		go func(f func()) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("scheduler: handler panicked: %v", r)
				}
			}()
			f()
		}(fn)
	}
}

// GetTasks returns a copy of currently loaded tasks (for testing)
func (s *RuntimeScheduler) GetTasks() []ScheduleTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]ScheduleTask, len(s.tasks))
	copy(tasks, s.tasks)
	return tasks
}

// ScheduleAfter runs f after duration d in a new goroutine (original simple scheduler)
func ScheduleAfter(d time.Duration, f func()) {
	go func() { time.Sleep(d); f() }()
}
