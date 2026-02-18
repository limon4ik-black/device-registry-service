package app

import (
	"context"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type Parser interface {
	Parse(ctx context.Context, path string) ([]domain.DeviceMessage, []domain.ParseError, error)
}

type ReportGenerator interface {
	Generate(ctx context.Context, unitGUID string, messages []domain.DeviceMessage) error
}
