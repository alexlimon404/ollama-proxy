package database

import (
	"crypto/rand"
	"fmt"
	"log"

	"ollama-proxy/config"
	"ollama-proxy/database/model"
	"ollama-proxy/util"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.Config) error {
	var err error

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	switch cfg.DBDriver {
	case "postgres":
		if cfg.DBDSN == "" {
			return fmt.Errorf("DB_DSN is required when DB_DRIVER=postgres")
		}
		DB, err = gorm.Open(postgres.Open(cfg.DBDSN), gormCfg)
	case "sqlite", "":
		DB, err = gorm.Open(sqlite.Open(cfg.DBPath), gormCfg)
		if err == nil {
			DB.Exec("PRAGMA journal_mode=WAL;")
			DB.Exec("PRAGMA foreign_keys=ON;")
		}
	default:
		return fmt.Errorf("unsupported DB_DRIVER %q — use sqlite or postgres", cfg.DBDriver)
	}

	if err != nil {
		return err
	}

	if err := DB.AutoMigrate(
		&model.User{},
		&model.OllamaService{},
		&model.RequestLog{},
	); err != nil {
		return err
	}

	seed()
	return nil
}

func seed() {
	var count int64
	DB.Model(&model.User{}).Count(&count)
	if count > 0 {
		return
	}

	password := randomPassword(8)
	hash, err := util.HashPassword(password)
	if err != nil {
		log.Fatal("failed to hash default password:", err)
	}
	DB.Create(&model.User{Username: "admin", Password: hash})
	log.Printf("\n"+
		"  ┌─────────────────────────────────────┐\n"+
		"  │  Admin account created               │\n"+
		"  │  Login    : admin                    │\n"+
		"  │  Password : %-24s│\n"+
		"  │  Change it after first login!        │\n"+
		"  └─────────────────────────────────────┘\n", password)
}

// randomPassword generates a numeric password of n digits.
func randomPassword(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	digits := make([]byte, n)
	for i, v := range b {
		digits[i] = '0' + v%10
	}
	return string(digits)
}
