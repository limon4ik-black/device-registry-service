package app

import (
	"context"
	"testing"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type mockParser struct {
	messages []domain.DeviceMessage
	err      error
}

func (p *mockParser) Parse(ctx context.Context, path string) ([]domain.DeviceMessage, []domain.ParseError, error) {
	return p.messages, nil, p.err
}

type mockDeviceRepo struct {
	saved []*domain.DeviceMessage
}

func (r *mockDeviceRepo) Save(ctx context.Context, msg *domain.DeviceMessage) error {
	r.saved = append(r.saved, msg)
	return nil
}

func (r *mockDeviceRepo) FindByUnitGUID(ctx context.Context, guid string, limit, offset int) ([]domain.DeviceMessage, int, error) {
	return nil, 0, nil
}

type mockFileRepo struct {
	processed bool
	marked    bool
}

func (r *mockFileRepo) IsProcessed(ctx context.Context, filename string) (bool, error) {
	return r.processed, nil
}

func (r *mockFileRepo) MarkProcessed(ctx context.Context, filename string) error {
	r.marked = true
	return nil
}

type mockErrorRepo struct{}

func (r *mockErrorRepo) Save(ctx context.Context, err *domain.ParseError) error {
	return nil
}

type mockReport struct {
	called bool
}

func (r *mockReport) Generate(ctx context.Context, unitGUID string, messages []domain.DeviceMessage) error {
	r.called = true
	return nil
}

func TestProcessFileUseCase_Execute(t *testing.T) {
	ctx := context.Background()

	messages := []domain.DeviceMessage{
		{UnitGUID: "unit1", MsgID: "msg1", Text: "test", Class: "alarm", Level: 100},
	}

	parser := &mockParser{messages: messages}
	deviceRepo := &mockDeviceRepo{}
	fileRepo := &mockFileRepo{}
	errorRepo := &mockErrorRepo{}
	reportGen := &mockReport{}

	uc := NewProcessFileUseCase(parser, deviceRepo, fileRepo, errorRepo, reportGen)

	err := uc.Execute(ctx, "file1.tsv")
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	if !fileRepo.marked {
		t.Errorf("File was not marked as processed")
	}
	if len(deviceRepo.saved) != 1 {
		t.Errorf("Expected 1 message saved, got %d", len(deviceRepo.saved))
	}
	if !reportGen.called {
		t.Errorf("Report.Generate was not called")
	}
}

func TestProcessFileUseCase_AlreadyProcessed(t *testing.T) {
	fileRepo := &mockFileRepo{processed: true}
	uc := NewProcessFileUseCase(&mockParser{}, &mockDeviceRepo{}, fileRepo, &mockErrorRepo{}, &mockReport{})
	err := uc.Execute(context.Background(), "file.tsv")
	if err != nil {
		t.Errorf("Expected no error for already processed file, got %v", err)
	}
	if fileRepo.marked {
		t.Errorf("MarkProcessed should not be called for already processed file")
	}
}
