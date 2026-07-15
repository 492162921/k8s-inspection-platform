package scheduler

import (
	"log"
	"strings"
	"sync"

	"github.com/robfig/cron/v3"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
	"gorm.io/gorm"
)

// Runner 执行巡检（可替换以便单测）
type Runner interface {
	Run(taskID uint64, alertWebhook string) (*model.Inspection, error)
}

// Scheduler 进程内 Cron 调度：active 任务按表达式触发；重叠执行则跳过。
type Scheduler struct {
	db      *gorm.DB
	webhook string
	runner  Runner
	cron    *cron.Cron

	mu      sync.Mutex
	entries map[uint64]cron.EntryID
	running map[uint64]bool
}

func New(db *gorm.DB, webhook string) *Scheduler {
	return NewWithRunner(db, webhook, &service.InspectionService{DB: db})
}

func NewWithRunner(db *gorm.DB, webhook string, runner Runner) *Scheduler {
	return &Scheduler{
		db:      db,
		webhook: webhook,
		runner:  runner,
		cron:    cron.New(),
		entries: make(map[uint64]cron.EntryID),
		running: make(map[uint64]bool),
	}
}

// Start 加载库中 active 任务并启动 cron。
func (s *Scheduler) Start() error {
	var tasks []model.Task
	if err := s.db.Where("status = ?", "active").Find(&tasks).Error; err != nil {
		return err
	}
	for i := range tasks {
		s.SyncTask(&tasks[i])
	}
	s.cron.Start()
	log.Printf("scheduler started: %d active task(s) registered", s.EntryCount())
	return nil
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
}

// SyncTask 按任务当前状态增删改调度条目。
func (s *Scheduler) SyncTask(t *model.Task) {
	if t == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if entryID, ok := s.entries[t.ID]; ok {
		s.cron.Remove(entryID)
		delete(s.entries, t.ID)
	}

	if t.Status != "active" {
		return
	}
	expr := strings.TrimSpace(t.CronExpr)
	if expr == "" {
		return
	}
	taskID := t.ID
	id, err := s.cron.AddFunc(expr, func() {
		s.fire(taskID)
	})
	if err != nil {
		log.Printf("scheduler: skip task %d invalid cron %q: %v", taskID, expr, err)
		return
	}
	s.entries[taskID] = id
}

func (s *Scheduler) RemoveTask(taskID uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entryID, ok := s.entries[taskID]; ok {
		s.cron.Remove(entryID)
		delete(s.entries, taskID)
	}
}

func (s *Scheduler) fire(taskID uint64) {
	s.mu.Lock()
	if s.running[taskID] {
		s.mu.Unlock()
		log.Printf("scheduler: skip task %d (previous run still in progress)", taskID)
		return
	}
	s.running[taskID] = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.running, taskID)
		s.mu.Unlock()
	}()

	if _, err := s.runner.Run(taskID, s.webhook); err != nil {
		log.Printf("scheduler: task %d run failed: %v", taskID, err)
	}
}

// EntryCount 已注册任务数（测试用）
func (s *Scheduler) EntryCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.entries)
}

// TriggerForTest 直接触发 fire（测试用）
func (s *Scheduler) TriggerForTest(taskID uint64) {
	s.fire(taskID)
}
