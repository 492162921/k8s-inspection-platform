package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/api"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/config"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/database"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/scheduler"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
)

func main() {
	loadDotEnv()

	cfg := config.Load()
	if strings.TrimSpace(cfg.AlertWebhook) == "" {
		log.Printf("config: ALERT_WEBHOOK_URL is empty (webhook push disabled)")
	} else {
		log.Printf("config: ALERT_WEBHOOK_URL is set (webhook push enabled)")
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	if err := db.AutoMigrate(
		&model.Role{}, &model.User{}, &model.Cluster{}, &model.Rule{},
		&model.Task{}, &model.Inspection{}, &model.InspectionDetail{},
		&model.Alert{}, &model.Report{},
	); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	if err := service.Seed(db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	if err := os.MkdirAll(cfg.KubeDir, 0o700); err != nil {
		log.Fatalf("kube dir: %v", err)
	}

	sched := scheduler.New(db, cfg.AlertWebhook)
	if err := sched.Start(); err != nil {
		log.Fatalf("scheduler: %v", err)
	}
	defer sched.Stop()

	r := api.NewRouter(cfg, db, sched)
	addr := ":" + cfg.AppPort
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

// loadDotEnv 从多个常见位置加载环境变量（兼容从仓库根目录或 backend 目录启动）。
func loadDotEnv() {
	candidates := []string{
		".env",
		filepath.Join("..", ".env"),
		filepath.Join("backend", ".env"),
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, ".env"),
			filepath.Join(dir, "..", ".env"),
			filepath.Join(dir, "..", "..", ".env"),
		)
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(wd, ".env"),
			filepath.Join(wd, "..", ".env"),
			filepath.Join(wd, "backend", ".env"),
		)
	}
	seen := map[string]bool{}
	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		if st, err := os.Stat(abs); err != nil || st.IsDir() {
			continue
		}
		if err := godotenv.Load(abs); err == nil {
			log.Printf("config: loaded env file %s", abs)
			return
		}
	}
	log.Printf("config: no .env file found in search paths")
}
