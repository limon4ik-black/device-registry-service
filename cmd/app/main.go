package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/limon4ik-black/device-registry-service/internal/app"
	"github.com/limon4ik-black/device-registry-service/internal/config"
	"github.com/limon4ik-black/device-registry-service/internal/db"
	"github.com/limon4ik-black/device-registry-service/internal/infra/http"
	"github.com/limon4ik-black/device-registry-service/internal/infra/parser"
	"github.com/limon4ik-black/device-registry-service/internal/infra/report"
	"github.com/limon4ik-black/device-registry-service/internal/infra/storage"
	"github.com/limon4ik-black/device-registry-service/internal/infra/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := os.MkdirAll(cfg.InputDir, 0755); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		log.Fatal(err)
	}

	pool, err := db.NewPool(cfg.Database)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	deviceRepo := storage.NewDeviceRepository(pool)
	errorRepo := storage.NewParseErrorRepository(pool)
	fileRepo := storage.NewProcessedFileRepository(pool)
	tsvParser := parser.NewTSV()
	reportGen := report.NewGenerator(cfg.OutputDir)

	uc := app.NewProcessFileUseCase(tsvParser, deviceRepo, fileRepo, errorRepo, reportGen)

	checkProcessed := func(path string) bool {
		ok, _ := fileRepo.IsProcessed(context.Background(), path)
		return ok
	}
	processFile := func(ctx context.Context, path string) error {
		return uc.Execute(ctx, path)
	}
	mon := worker.NewFileMonitor(cfg.InputDir, cfg.ScanInterval, checkProcessed, processFile)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Printf("monitor: %s", cfg.InputDir)
		mon.Start(ctx)
	}()

	srv := http.NewServer(cfg.ServerPort, deviceRepo)
	go func() {
		log.Printf("api :%d", cfg.ServerPort)
		_ = srv.Start()
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig

	log.Println("shutting down...")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("stopped")
}
