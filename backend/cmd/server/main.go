package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/api"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/config"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/database"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/model"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/scheduler"
	"github.com/yaoshi/k8s-inspection-platform/backend/internal/service"
)

func main() {
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")

	cfg := config.Load()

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
