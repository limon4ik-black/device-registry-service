package parser

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

const expectedFields = 15

type TSVParser struct{}

func NewTSV() *TSVParser {
	return &TSVParser{}
}

func (p *TSVParser) Parse(ctx context.Context, path string) ([]domain.DeviceMessage, []domain.ParseError, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = -1

	var messages []domain.DeviceMessage
	var parseErrors []domain.ParseError
	lineNumber := 0

	for {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		default:
		}
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			parseErrors = append(parseErrors, domain.ParseError{
				ID: uuid.NewString(), FileName: path, Line: lineNumber, ErrorMsg: err.Error(),
			})
			continue
		}
		lineNumber++
		if len(record) != expectedFields {
			parseErrors = append(parseErrors, domain.ParseError{
				ID: uuid.NewString(), FileName: path, Line: lineNumber, ErrorMsg: "invalid number of fields",
			})
			continue
		}
		msg, err := mapRecord(record)
		if err != nil {
			parseErrors = append(parseErrors, domain.ParseError{
				ID: uuid.NewString(), FileName: path, Line: lineNumber, ErrorMsg: err.Error(),
			})
			continue
		}
		messages = append(messages, msg)
	}
	return messages, parseErrors, nil
}

func mapRecord(record []string) (domain.DeviceMessage, error) {
	if strings.TrimSpace(record[3]) == "" {
		return domain.DeviceMessage{}, errors.New("unit_guid is empty")
	}
	level, err := strconv.Atoi(record[8])
	if err != nil {
		return domain.DeviceMessage{}, errors.New("invalid level value")
	}
	return domain.DeviceMessage{
		ID: uuid.NewString(),
		MQTT: strings.TrimSpace(record[1]), UnitGUID: strings.TrimSpace(record[3]), Inventory: strings.TrimSpace(record[2]),
		MsgID: strings.TrimSpace(record[4]), Text: strings.TrimSpace(record[5]), Class: strings.TrimSpace(record[7]),
		Level: level, Area: strings.TrimSpace(record[9]), Address: strings.TrimSpace(record[10]),
	}, nil
}
