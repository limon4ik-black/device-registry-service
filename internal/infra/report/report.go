package report

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type Generator struct {
	outputDir string
}

func NewGenerator(outputDir string) *Generator {
	return &Generator{outputDir: outputDir}
}

func (g *Generator) Generate(ctx context.Context, unitGUID string, messages []domain.DeviceMessage) error {
	if len(messages) == 0 {
		return nil
	}
	_ = os.MkdirAll(g.outputDir, 0755)

	filename := filepath.Join(g.outputDir, fmt.Sprintf("%s.rtf", unitGUID))

	var s string
	s += "{\\rtf1\\ansi\\deff0\n"
	s += fmt.Sprintf("\\b Device:\\b0  %s\\par\n", unitGUID)
	s += fmt.Sprintf("\\b Generated:\\b0  %s\\par\\par\n", time.Now().Format(time.RFC3339))
	s += fmt.Sprintf("\\b Messages:\\b0  %d\\par\\par\n", len(messages))

	for i, msg := range messages {
		s += fmt.Sprintf("%d. [%s] %s - %s (level %d)\\par\n", i+1, msg.Class, msg.MsgID, msg.Text, msg.Level)
	}

	s += "}"

	return os.WriteFile(filename, []byte(s), 0644)
}
