package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort      string
	AppEnv       string
	DBDriver     string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	DBSSLMode    string
	SQLitePath   string
	JWTSecret    string
	JWTExpireH   int
	KubeDir      string
	AIAPIBase    string
	AIAPIKey     string
	AIModel      string
	AlertWebhook string
}

func Load() *Config {
	expire, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))
	appEnv := getEnv("APP_ENV", "dev")
	dbDriver := getEnv("DB_DRIVER", "")
	if dbDriver == "" {
		// 本地开发默认 SQLite，无需 Docker/PostgreSQL；生产请显式设置 DB_DRIVER=postgres
		if appEnv == "dev" {
			dbDriver = "sqlite"
		} else {
			dbDriver = "postgres"
		}
	}
	return &Config{
		AppPort:      getEnv("APP_PORT", "8080"),
		AppEnv:       appEnv,
		DBDriver:     dbDriver,
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "inspector"),
		DBPassword:   getEnv("DB_PASSWORD", "change_me"),
		DBName:       getEnv("DB_NAME", "k8s_inspection"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		SQLitePath:   getEnv("DB_SQLITE_PATH", "./data/k8s_inspection.db"),
		JWTSecret:    getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTExpireH:   expire,
		KubeDir:      getEnv("KUBE_CONFIG_DIR", "./data/kubeconfigs"),
		AIAPIBase:    getEnv("AI_API_BASE_URL", ""),
		AIAPIKey:     getEnv("AI_API_KEY", ""),
		AIModel:      getEnv("AI_MODEL", ""),
		AlertWebhook: getEnv("ALERT_WEBHOOK_URL", ""),
	}
}

func (c *Config) PostgresDSN() string {
	return "host=" + c.DBHost + " user=" + c.DBUser + " password=" + c.DBPassword +
		" dbname=" + c.DBName + " port=" + c.DBPort + " sslmode=" + c.DBSSLMode + " TimeZone=UTC"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
