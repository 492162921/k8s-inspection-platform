package scheduler

import (
	"log"
	"strings"
	"sync"
	"time"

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
	log.Printf("scheduler: started, registered=%d active task(s)", s.EntryCount())
	s.logRegisteredSnapshot()
	return nil
}

func (s *Scheduler) Stop() {
	log.Printf("scheduler: stopping...")
	ctx := s.cron.Stop()
	<-ctx.Done()
	log.Printf("scheduler: stopped")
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
		log.Printf("scheduler: unregistered task id=%d name=%q", t.ID, t.Name)
	}

	if t.Status != "active" {
		log.Printf("scheduler: not schedule task id=%d name=%q reason=status:%s", t.ID, t.Name, t.Status)
		return
	}
	expr := strings.TrimSpace(t.CronExpr)
	if expr == "" {
		log.Printf("scheduler: not schedule task id=%d name=%q reason=empty cron", t.ID, t.Name)
		return
	}
	taskID := t.ID
	taskName := t.Name
	id, err := s.cron.AddFunc(expr, func() {
		s.fire(taskID, taskName, expr)
	})
	if err != nil {
		log.Printf("scheduler: not schedule task id=%d name=%q cron=%q err=%v", taskID, taskName, expr, err)
		return
	}
	s.entries[taskID] = id
	log.Printf("scheduler: registered task id=%d name=%q cron=%q", taskID, taskName, expr)
}

func (s *Scheduler) RemoveTask(taskID uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entryID, ok := s.entries[taskID]; ok {
		s.cron.Remove(entryID)
		delete(s.entries, taskID)
		log.Printf("scheduler: removed task id=%d", taskID)
	}
}

func (s *Scheduler) fire(taskID uint64, taskName, expr string) {
	s.mu.Lock()
	if s.running[taskID] {
		s.mu.Unlock()
		log.Printf("scheduler: SKIP task id=%d name=%q cron=%q reason=previous_run_in_progress", taskID, taskName, expr)
		return
	}
	s.running[taskID] = true
	s.mu.Unlock()

	start := time.Now()
	log.Printf("scheduler: FIRE start task id=%d name=%q cron=%q at=%s", taskID, taskName, expr, start.Format(time.RFC3339))

	defer func() {
		s.mu.Lock()
		delete(s.running, taskID)
		s.mu.Unlock()
	}()

	insp, err := s.runner.Run(taskID, s.webhook)
	elapsed := time.Since(start)
	if err != nil {
		log.Printf("scheduler: FIRE fail task id=%d name=%q duration=%s err=%v", taskID, taskName, elapsed, err)
		return
	}
	anom := 0
	status := ""
	inspID := uint64(0)
	if insp != nil {
		anom = insp.AnomalyCount
		status = insp.Status
		inspID = insp.ID
	}
	log.Printf("scheduler: FIRE done task id=%d name=%q inspection_id=%d status=%s anomalies=%d duration=%s",
		taskID, taskName, inspID, status, anom, elapsed)

	// 定时巡检完成后自动生成正式报告
	if inspID > 0 {
		reportSvc := &service.ReportService{DB: s.db}
		if report, genErr := reportSvc.Generate(inspID); genErr != nil {
			log.Printf("scheduler: auto-report failed inspection=%d: %v", inspID, genErr)
		} else {
			log.Printf("scheduler: auto-report created report_id=%d inspection=%d title=%q", report.ID, inspID, report.Title)
		}
	}
}

func (s *Scheduler) logRegisteredSnapshot() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, entryID := range s.entries {
		entry := s.cron.Entry(entryID)
		next := "n/a"
		if !entry.Next.IsZero() {
			next = entry.Next.Format(time.RFC3339)
		}
		log.Printf("scheduler: entry task_id=%d next_run=%s", id, next)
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
	s.fire(taskID, "test", "")
}
