package datacenter

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	contentTypeCSV  = "text/csv; charset=utf-8"
	contentTypeJSON = "application/json; charset=utf-8"
	contentTypeXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
)

// payloadFieldString renders one payload value for CSV/XLSX: strings stay
// plain, numbers keep their literal form, and list/object JSON fields are
// serialized as compact JSON strings as required by the export contract.
func payloadFieldString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	if trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err == nil {
			return text
		}
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, trimmed); err == nil {
		return compact.String()
	}
	return string(trimmed)
}

// Export renders currently active records for a dataset as CSV, JSON or XLSX.
// CSV/XLSX use `key,sourceId,<field key...>` as the header and JSON-encode
// list/object fields. JSON is an array of flat row objects with an ignored
// `_meta` object so the same file can be imported again.
func (s *Service) Export(ctx context.Context, datasetKey, format string) (ExportFile, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = FormatCSV
	}
	if format != FormatCSV && format != FormatJSON && format != FormatXLSX {
		return ExportFile{}, fieldValidationError([]FieldError{fieldError("format", "invalid_enum", "导出格式 format 必须为 csv、json 或 xlsx")})
	}
	datasetKey = strings.TrimSpace(datasetKey)
	if datasetKey == "" {
		return ExportFile{}, fieldValidationError([]FieldError{fieldError("dataset", "missing_required", "数据集 dataset 为必填项")})
	}
	dataset, fields, err := s.loadDataset(ctx, s.db, datasetKey)
	if err != nil {
		return ExportFile{}, err
	}
	query := s.db.Rebind(`SELECT ` + recordColumns + ` FROM reference_records WHERE dataset_id = ? AND active = ? ORDER BY key ASC`)
	var records []recordRow
	if err := s.db.SelectContext(ctx, &records, query, dataset.Key, true); err != nil {
		return ExportFile{}, fmt.Errorf("load records for export: %w", err)
	}
	sourcesByID, _, err := s.loadSourceLookups(ctx, s.db)
	if err != nil {
		return ExportFile{}, err
	}

	timestamp := time.Now().UTC().Format("20060102T150405Z")
	baseName := fmt.Sprintf("reference-%s-%s", dataset.Key, timestamp)
	switch format {
	case FormatCSV:
		data, err := s.renderCSV(records, fields)
		if err != nil {
			return ExportFile{}, err
		}
		return ExportFile{FileName: baseName + ".csv", ContentType: contentTypeCSV, Data: data}, nil
	case FormatXLSX:
		data, err := s.renderXLSX(records, fields)
		if err != nil {
			return ExportFile{}, err
		}
		return ExportFile{FileName: baseName + ".xlsx", ContentType: contentTypeXLSX, Data: data}, nil
	default:
		data, err := s.renderJSON(records, fields, sourcesByID)
		if err != nil {
			return ExportFile{}, err
		}
		return ExportFile{FileName: baseName + ".json", ContentType: contentTypeJSON, Data: data}, nil
	}
}

func exportHeader(fields []FieldSchema) []string {
	header := make([]string, 0, len(fields)+2)
	header = append(header, "key", "sourceId")
	for _, field := range fields {
		header = append(header, field.Key)
	}
	return header
}

func parsePayloadMap(payloadJSON string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	_ = json.Unmarshal([]byte(payloadJSON), &out)
	return out
}

func (s *Service) renderCSV(records []recordRow, fields []FieldSchema) ([]byte, error) {
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write(exportHeader(fields)); err != nil {
		return nil, fmt.Errorf("write CSV header: %w", err)
	}
	for _, record := range records {
		payload := parsePayloadMap(record.PayloadJSON)
		row := make([]string, 0, len(fields)+2)
		row = append(row, record.Key, record.SourceID)
		for _, field := range fields {
			row = append(row, payloadFieldString(payload[field.Key]))
		}
		if err := writer.Write(row); err != nil {
			return nil, fmt.Errorf("write CSV row: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("flush CSV export: %w", err)
	}
	return buffer.Bytes(), nil
}

func (s *Service) renderXLSX(records []recordRow, fields []FieldSchema) ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	const sheet = "data"
	if err := file.SetSheetName("Sheet1", sheet); err != nil {
		return nil, fmt.Errorf("prepare XLSX sheet: %w", err)
	}
	header := make([]any, 0, len(fields)+2)
	for _, name := range exportHeader(fields) {
		header = append(header, name)
	}
	if err := file.SetSheetRow(sheet, "A1", &header); err != nil {
		return nil, fmt.Errorf("write XLSX header: %w", err)
	}
	for index, record := range records {
		payload := parsePayloadMap(record.PayloadJSON)
		row := make([]any, 0, len(fields)+2)
		row = append(row, record.Key, record.SourceID)
		for _, field := range fields {
			raw, present := payload[field.Key]
			if !present || len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
				row = append(row, "")
				continue
			}
			if field.Type == "number" {
				trimmed := bytes.TrimSpace(raw)
				var number json.Number
				if err := json.Unmarshal(trimmed, &number); err == nil {
					if value, err := number.Float64(); err == nil {
						row = append(row, value)
						continue
					}
				}
			}
			row = append(row, payloadFieldString(raw))
		}
		cell, err := excelize.CoordinatesToCellName(1, index+2)
		if err != nil {
			return nil, fmt.Errorf("compute XLSX cell: %w", err)
		}
		if err := file.SetSheetRow(sheet, cell, &row); err != nil {
			return nil, fmt.Errorf("write XLSX row: %w", err)
		}
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("encode XLSX export: %w", err)
	}
	return buffer.Bytes(), nil
}

type exportMeta struct {
	RecordID     string    `json:"recordId"`
	DatasetID    string    `json:"datasetId"`
	SourceCode   string    `json:"sourceCode"`
	SourceName   string    `json:"sourceName"`
	ReviewStatus string    `json:"reviewStatus"`
	Active       bool      `json:"active"`
	Version      int       `json:"version"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (s *Service) renderJSON(records []recordRow, fields []FieldSchema, sources map[string]sourceLookup) ([]byte, error) {
	items := make([]map[string]json.RawMessage, 0, len(records))
	for _, record := range records {
		item := parsePayloadMap(record.PayloadJSON)
		// Only schema fields are exported as payload columns; unknown/stale
		// keys are dropped so the file stays importable.
		clean := make(map[string]json.RawMessage, len(fields)+3)
		for _, field := range fields {
			if value, present := item[field.Key]; present {
				clean[field.Key] = value
			}
		}
		keyJSON, _ := json.Marshal(record.Key)
		sourceJSON, _ := json.Marshal(record.SourceID)
		clean["key"] = keyJSON
		clean["sourceId"] = sourceJSON
		source := sources[record.SourceID]
		meta := exportMeta{
			RecordID: record.ID, DatasetID: record.DatasetID,
			SourceCode: source.Code, SourceName: source.Name,
			ReviewStatus: record.ReviewStatus, Active: record.Active, Version: record.Version,
			CreatedAt: record.CreatedAt, UpdatedAt: record.UpdatedAt,
		}
		metaJSON, err := json.Marshal(meta)
		if err != nil {
			return nil, fmt.Errorf("encode export metadata: %w", err)
		}
		clean["_meta"] = metaJSON
		items = append(items, clean)
	}
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode JSON export: %w", err)
	}
	return append(data, '\n'), nil
}
