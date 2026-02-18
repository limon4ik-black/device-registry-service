package worker

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type FileMonitor struct {
	watchDir    string
	interval    time.Duration
	processed   map[string]bool
	mu          sync.Mutex
	checkFunc   func(string) bool
	processFunc func(context.Context, string) error
	queue       chan string
}

func NewFileMonitor(
	watchDir string,
	interval time.Duration,
	checkProcessed func(string) bool,
	processFunc func(context.Context, string) error,
) *FileMonitor {
	return &FileMonitor{
		watchDir:    watchDir,
		interval:    interval,
		processed:   make(map[string]bool),
		checkFunc:   checkProcessed,
		processFunc: processFunc,
		queue:       make(chan string, 100),
	}
}

func (m *FileMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	go m.worker(ctx)

	m.scan(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.scan(ctx)
		}
	}
}

func (m *FileMonitor) scan(ctx context.Context) {
	entries, err := os.ReadDir(m.watchDir)
	if err != nil {
		log.Printf("read dir %s: %v", m.watchDir, err)
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".tsv") {
			continue
		}
		fullPath := filepath.Join(m.watchDir, e.Name())
		if m.checkFunc(fullPath) {
			continue
		}
		m.mu.Lock()
		if m.processed[fullPath] {
			m.mu.Unlock()
			continue
		}
		m.mu.Unlock()

		m.queue <- fullPath

		m.mu.Lock()
		m.processed[fullPath] = true
		m.mu.Unlock()
	}
}

func (m *FileMonitor) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case file := <-m.queue:
			log.Printf("processing: %s", file)
			if err := m.processFunc(ctx, file); err != nil {
				log.Printf("process %s: %v", file, err)
			}
		}
	}
}
