package report

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

func TestReportGenerate(t *testing.T) {
	dir := t.TempDir()
	gen := NewGenerator(dir)

	messages := []domain.DeviceMessage{
		{UnitGUID: "unit1", MsgID: "m1", Text: "Test", Class: "alarm", Level: 10},
	}
	err := gen.Generate(context.Background(), "unit1", messages)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	content, _ := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if !strings.Contains(string(content), "unit1") {
		t.Errorf("file content missing unitGUID")
	}
	if !strings.Contains(string(content), "m1") {
		t.Errorf("file content missing message ID")
	}
	if !strings.Contains(string(content), "Test") {
		t.Errorf("file content missing message text")
	}
}
