package scheduler_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/scheduler"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/testutil"
)

type slowRunner struct {
	calls atomic.Int32
	block chan struct{}
}

func (r *slowRunner) Run(taskID uint64, alertWebhook string) (*model.Inspection, error) {
	r.calls.Add(1)
	if r.block != nil {
		<-r.block
	}
	return &model.Inspection{TaskID: taskID, Status: "success"}, nil
}

func TestSyncTask_RegistersActiveOnly(t *testing.T) {
	db := testutil.NewTestDB(t)
	s := scheduler.NewWithRunner(db, "", &slowRunner{})
	_ = s.Start()
	defer s.Stop()

	active := &model.Task{Name: "a", ClusterID: 1, CronExpr: "*/5 * * * *", Status: "active"}
	paused := &model.Task{Name: "p", ClusterID: 1, CronExpr: "*/5 * * * *", Status: "paused"}
	_ = db.Create(active).Error
	_ = db.Create(paused).Error

	s.SyncTask(active)
	s.SyncTask(paused)
	if s.EntryCount() != 1 {
		t.Fatalf("want 1 entry, got %d", s.EntryCount())
	}

	active.Status = "paused"
	s.SyncTask(active)
	if s.EntryCount() != 0 {
		t.Fatalf("paused should unregister, got %d", s.EntryCount())
	}
}

func TestSyncTask_InvalidCronSkipped(t *testing.T) {
	db := testutil.NewTestDB(t)
	s := scheduler.NewWithRunner(db, "", &slowRunner{})
	_ = s.Start()
	defer s.Stop()

	bad := &model.Task{Name: "bad", ClusterID: 1, CronExpr: "not-a-cron", Status: "active"}
	_ = db.Create(bad).Error
	s.SyncTask(bad)
	if s.EntryCount() != 0 {
		t.Fatalf("invalid cron must not register")
	}
}

func TestFire_SkipsWhenRunning(t *testing.T) {
	db := testutil.NewTestDB(t)
	block := make(chan struct{})
	runner := &slowRunner{block: block}
	s := scheduler.NewWithRunner(db, "", runner)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.TriggerForTest(42)
	}()

	// wait until first run holds the lock
	deadline := time.Now().Add(2 * time.Second)
	for runner.calls.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if runner.calls.Load() != 1 {
		t.Fatal("first run did not start")
	}

	s.TriggerForTest(42) // should skip
	if runner.calls.Load() != 1 {
		t.Fatalf("overlap should skip, calls=%d", runner.calls.Load())
	}

	close(block)
	wg.Wait()
}
