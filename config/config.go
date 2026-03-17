package config

import (
	"flag"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           int
	DBDriver       string // sqlite | postgres
	DBPath         string // sqlite only
	DBDSN          string // postgres only
	Secret         string
	MaxBodyLogSize int64
	LogLevel       string
}

func Load() *Config {
	// support --env-file flag before full flag.Parse so user can point to any .env location
	envFile := ".env"
	for i, arg := range os.Args[1:] {
		if arg == "--env-file" || arg == "-env-file" {
			if i+1 < len(os.Args[1:]) {
				envFile = os.Args[i+2]
			}
		}
	}

	if err := godotenv.Load(envFile); err != nil && !os.IsNotExist(err) {
		log.Printf("[config] .env not loaded: %v", err)
	}

	cfg := &Config{}

	flag.String("env-file", ".env", "path to .env file")
	flag.IntVar(&cfg.Port, "port", envInt("PORT", 8080), "proxy + admin panel port")
	flag.StringVar(&cfg.DBDriver, "db-driver", envStr("DB_DRIVER", "sqlite"), "database driver: sqlite or postgres")
	flag.StringVar(&cfg.DBPath, "db", envStr("DB_PATH", "./ollama-proxy.db"), "SQLite database file path (sqlite only)")
	flag.StringVar(&cfg.DBDSN, "db-dsn", envStr("DB_DSN", ""), "PostgreSQL DSN, e.g. postgres://user:pass@host:5432/dbname?sslmode=disable (postgres only)")
	flag.StringVar(&cfg.Secret, "secret", envStr("SECRET", "change-me-in-production"), "session cookie secret key")
	flag.Int64Var(&cfg.MaxBodyLogSize, "max-body-log", envInt64("MAX_BODY_LOG", 65536), "max request/response body size stored in log (bytes)")
	flag.StringVar(&cfg.LogLevel, "log-level", envStr("LOG_LEVEL", "info"), "log level: debug, info, warn, error")

	flag.Parse()
	return cfg
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func envInt64(key string, def int64) int64 {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
	}
	return def
}
