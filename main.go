package main

import (
	"fmt"
	"log"
	"os"

	"ollama-proxy/config"
	"ollama-proxy/database"
	"ollama-proxy/web"
)

func main() {
	cfg := config.Load()

	if err := database.Init(cfg); err != nil {
		log.Fatalf("database init error: %v", err)
	}

	dbInfo := cfg.DBPath
	if cfg.DBDriver == "postgres" {
		dbInfo = "postgres (DSN from DB_DSN)"
	}

	fmt.Printf(`
  ╔═══════════════════════════════════╗
  ║         Ollama Proxy              ║
  ║  Proxy + Admin Panel              ║
  ╚═══════════════════════════════════╝

  Admin panel : http://localhost:%d/admin/
  Proxy       : http://localhost:%d/api/*  /v1/*
  DB driver   : %s
  Database    : %s

`, cfg.Port, cfg.Port, cfg.DBDriver, dbInfo)

	srv := web.NewServer(cfg)
	if err := srv.Run(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
