package app

import (
	"context"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type ProcessFileUseCase struct {
	parser        Parser
	deviceRepo    domain.DeviceRepository
	fileRepo      domain.ProcessedFileRepository
	errorRepo     domain.ParseErrorRepository
	reportService ReportGenerator
}

func NewProcessFileUseCase(
	parser Parser,
	deviceRepo domain.DeviceRepository,
	fileRepo domain.ProcessedFileRepository,
	errorRepo domain.ParseErrorRepository,
	report ReportGenerator,
) *ProcessFileUseCase {
	return &ProcessFileUseCase{
		parser:        parser,
		deviceRepo:    deviceRepo,
		fileRepo:      fileRepo,
		errorRepo:     errorRepo,
		reportService: report,
	}
}

func (uc *ProcessFileUseCase) Execute(ctx context.Context, path string) error {
	processed, err := uc.fileRepo.IsProcessed(ctx, path)
	if err != nil {
		return err
	}
	if processed {
		return nil
	}

	messages, parseErrors, err := uc.parser.Parse(ctx, path)
	if err != nil {
		return err
	}

	for i := range parseErrors {
		_ = uc.errorRepo.Save(ctx, &parseErrors[i])
	}

	for i := range messages {
		if err := uc.deviceRepo.Save(ctx, &messages[i]); err != nil {
			return err
		}
	}

	grouped := groupByUnitGUID(messages)
	for unitGUID, data := range grouped {
		if err := uc.reportService.Generate(ctx, unitGUID, data); err != nil {
			return err
		}
	}

	return uc.fileRepo.MarkProcessed(ctx, path)
}

func groupByUnitGUID(messages []domain.DeviceMessage) map[string][]domain.DeviceMessage {
	result := make(map[string][]domain.DeviceMessage)
	for _, msg := range messages {
		result[msg.UnitGUID] = append(result[msg.UnitGUID], msg)
	}
	return result
}
