package parser

import (
	"context"
	"os"
	"testing"
)

func TestMapRecord(t *testing.T) {
	record := []string{
		"", "G-044322", "G-044322", "01749246-95f6-57db-b7c3-2ae0e8be671f",
		"msg1", "Test message", "", "alarm", "100", "LOCAL", "", "", "", "", "",
	}

	msg, err := mapRecord(record)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.UnitGUID != "01749246-95f6-57db-b7c3-2ae0e8be671f" {
		t.Errorf("unexpected UnitGUID: %s", msg.UnitGUID)
	}
	if msg.Level != 100 {
		t.Errorf("unexpected Level: %d", msg.Level)
	}

	record[3] = ""
	_, err = mapRecord(record)
	if err == nil {
		t.Errorf("expected error for empty unit_guid")
	}
}

func TestParseFileWithEmptyFields(t *testing.T) {
	parser := NewTSV()

	tmp := t.TempDir() + "/test.tsv"
	content := "0\tG-044322\tG-044322\t\tmsg1\ttext\t\talarm\t100\tLOCAL\t\t\t\t\t\n"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	messages, errors, err := parser.Parse(context.Background(), tmp)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(messages) != 0 {
		t.Errorf("expected 0 messages, got %d", len(messages))
	}
	if len(errors) != 1 {
		t.Errorf("expected 1 parse error, got %d", len(errors))
	}
}
