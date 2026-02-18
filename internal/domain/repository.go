package domain

import "context"

type DeviceRepository interface {
	Save(ctx context.Context, msg *DeviceMessage) error
	FindByUnitGUID(ctx context.Context, guid string, limit, offset int) ([]DeviceMessage, int, error)
}

type ParseErrorRepository interface {
	Save(ctx context.Context, err *ParseError) error
}

type ProcessedFileRepository interface {
	IsProcessed(ctx context.Context, filename string) (bool, error)
	MarkProcessed(ctx context.Context, filename string) error
}
