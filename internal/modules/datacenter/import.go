package datacenter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/xuri/excelize/v2"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
)

type rawTable struct {
	Columns []string
	Rows    []map[string]any
}

type importRunRow struct {
	row      int
	key      string
	sourceID string
	payload  json.RawMessage
	action   string
	errors   []FieldError
}

type importRun struct {
	preview       ImportPreview
	rows          []importRunRow
	datasetKey    string
	existing      map[string]recordRow
	defaultSource string
	mapping       map[string]string
	skip          bool
	fileSHA256    string
	fileSize      int
}

func invalidFileError(message string) *Error {
	return newError(http.StatusUnprocessableEntity, "invalid_file", message, nil)
}

func invalidMappingError(message string) *Error {
	return newError(http.StatusUnprocessableEntity, "invalid_mapping", message, nil)
}

func trimStrings(values []string) []string {
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = strings.TrimSpace(value)
	}
	return out
}

func validHeader(cells []string) ([]string, error) {
	header := trimStrings(cells)
	for len(header) > 0 && header[len(header)-1] == "" {
		header = header[:len(header)-1]
	}
	if len(header) == 0 {
		return nil, invalidFileError("文件首行必须是非空表头")
	}
	seen := map[string]bool{}
	for index, name := range header {
		if name == "" {
			return nil, invalidFileError(fmt.Sprintf("表头第 %d 列为空，请填写列名", index+1))
		}
		if seen[name] {
			return nil, invalidFileError(fmt.Sprintf("表头存在重复列名：%s", name))
		}
		seen[name] = true
	}
	return header, nil
}

// rowCells normalizes a data row to the header width. Trailing empty cells are
// ignored; extra non-empty cells are a structural error.
func rowCells(cells []string, width int) ([]string, error) {
	out := make([]string, width)
	for i := 0; i < width; i++ {
		if i < len(cells) {
			out[i] = cells[i]
		}
	}
	for i := width; i < len(cells); i++ {
		if strings.TrimSpace(cells[i]) != "" {
			return nil, fmt.Errorf("data row has %d cells but header has %d columns", len(cells), width)
		}
	}
	return out, nil
}

func allEmpty(cells []string) bool {
	for _, cell := range cells {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func parseCSVTable(data []byte) (*rawTable, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, invalidFileError("CSV 文件为空")
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, invalidFileError("CSV 解析失败：" + err.Error())
	}
	if len(records) == 0 {
		return nil, invalidFileError("CSV 文件为空")
	}
	records[0][0] = strings.TrimPrefix(records[0][0], "\ufeff")
	header, err := validHeader(records[0])
	if err != nil {
		return nil, err
	}
	table := &rawTable{Columns: header}
	for index, record := range records[1:] {
		if len(record) == 0 || allEmpty(record) {
			continue
		}
		cells, err := rowCells(record, len(header))
		if err != nil {
			return nil, invalidFileError(fmt.Sprintf("CSV 第 %d 行：%s", index+2, err.Error()))
		}
		row := make(map[string]any, len(header))
		for i, name := range header {
			row[name] = cells[i]
		}
		table.Rows = append(table.Rows, row)
		if len(table.Rows) > MaxImportRows {
			return nil, newError(http.StatusUnprocessableEntity, "too_many_rows",
				fmt.Sprintf("导入文件数据行不能超过 %d 行", MaxImportRows),
				map[string]any{"maxRows": MaxImportRows})
		}
	}
	return table, nil
}

func parseXLSXTable(data []byte) (*rawTable, error) {
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, invalidFileError("XLSX 解析失败：" + err.Error())
	}
	defer func() { _ = file.Close() }()
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, invalidFileError("XLSX 中没有工作表")
	}
	records, err := file.GetRows(sheets[0])
	if err != nil {
		return nil, invalidFileError("XLSX 读取失败：" + err.Error())
	}
	if len(records) == 0 {
		return nil, invalidFileError("XLSX 首个工作表为空")
	}
	header, err := validHeader(records[0])
	if err != nil {
		return nil, err
	}
	table := &rawTable{Columns: header}
	for index, record := range records[1:] {
		if len(record) == 0 || allEmpty(record) {
			continue
		}
		cells, err := rowCells(record, len(header))
		if err != nil {
			return nil, invalidFileError(fmt.Sprintf("XLSX 第 %d 行：%s", index+2, err.Error()))
		}
		row := make(map[string]any, len(header))
		for i, name := range header {
			row[name] = cells[i]
		}
		table.Rows = append(table.Rows, row)
		if len(table.Rows) > MaxImportRows {
			return nil, newError(http.StatusUnprocessableEntity, "too_many_rows",
				fmt.Sprintf("导入文件数据行不能超过 %d 行", MaxImportRows),
				map[string]any{"maxRows": MaxImportRows})
		}
	}
	return table, nil
}

func parseJSONTable(data []byte) (*rawTable, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, invalidFileError("JSON 文件为空")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var top any
	if err := decoder.Decode(&top); err != nil {
		return nil, invalidFileError("JSON 解析失败：" + err.Error())
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, invalidFileError("JSON 文件只能包含一个顶层数组")
	}
	items, ok := top.([]any)
	if !ok {
		return nil, invalidFileError("JSON 顶层必须是对象数组")
	}
	if len(items) > MaxImportRows {
		return nil, newError(http.StatusUnprocessableEntity, "too_many_rows",
			fmt.Sprintf("导入文件数据行不能超过 %d 行（当前 %d 行）", MaxImportRows, len(items)),
			map[string]any{"maxRows": MaxImportRows, "totalRows": len(items)})
	}
	table := &rawTable{}
	seenColumns := map[string]bool{}
	rows := make([]map[string]any, 0, len(items))
	for index, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			return nil, invalidFileError(fmt.Sprintf("JSON 第 %d 行必须是对象", index+1))
		}
		row := make(map[string]any, len(object))
		for name, value := range object {
			if name == "_meta" {
				continue
			}
			if !seenColumns[name] {
				seenColumns[name] = true
				table.Columns = append(table.Columns, name)
			}
			row[name] = value
		}
		rows = append(rows, row)
	}
	// JSON objects are unordered; expose a deterministic column order so
	// previews of the same file are stable.
	sort.Strings(table.Columns)
	table.Rows = rows
	return table, nil
}

func parseImportTable(format string, data []byte) (*rawTable, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	switch format {
	case FormatCSV:
		return parseCSVTable(data)
	case FormatJSON:
		return parseJSONTable(data)
	case FormatXLSX:
		return parseXLSXTable(data)
	default:
		return nil, fieldValidationError([]FieldError{fieldError("format", "invalid_enum", "导入格式 format 必须为 csv、json 或 xlsx")})
	}
}

// resolveMapping returns the effective source-column -> target map. When no
// mapping is supplied, columns are matched against `key` / `sourceId`, field
// keys and Chinese field labels. A supplied mapping is authoritative: source
// columns not listed are ignored.
func resolveMapping(columns []string, fields []FieldSchema, requested map[string]string, hasRows bool) (map[string]string, error) {
	columnSet := make(map[string]bool, len(columns))
	for _, column := range columns {
		columnSet[column] = true
	}
	fieldByKey := make(map[string]FieldSchema, len(fields))
	fieldByLabel := make(map[string]FieldSchema, len(fields))
	for _, field := range fields {
		fieldByKey[strings.ToLower(field.Key)] = field
		fieldByLabel[field.Label] = field
	}
	reserved := func(target string) bool { return target == "key" || target == "sourceId" }
	validTarget := func(target string) bool {
		if reserved(target) {
			return true
		}
		_, ok := fieldByKey[strings.ToLower(target)]
		return ok
	}
	canonicalTarget := func(target string) string {
		if reserved(target) {
			return target
		}
		if field, ok := fieldByKey[strings.ToLower(target)]; ok {
			return field.Key
		}
		return target
	}
	mapping := make(map[string]string)
	if len(requested) > 0 {
		for source, target := range requested {
			source = strings.TrimSpace(source)
			target = strings.TrimSpace(target)
			if !columnSet[source] {
				return nil, invalidMappingError(fmt.Sprintf("mapping 中的源列不存在：%s", source))
			}
			if target == "" || !validTarget(target) {
				return nil, invalidMappingError(fmt.Sprintf("mapping 的目标不在数据集 schema 中：%s", target))
			}
			target = canonicalTarget(target)
			for existingSource, existingTarget := range mapping {
				if existingTarget == target && existingSource != source {
					return nil, invalidMappingError(fmt.Sprintf("多个源列映射到同一目标：%s", target))
				}
			}
			mapping[source] = target
		}
	} else {
		for _, column := range columns {
			lower := strings.ToLower(column)
			target := ""
			switch lower {
			case "key", "recordkey", "记录键", "主键":
				target = "key"
			case "sourceid", "source_id", "来源id":
				target = "sourceId"
			default:
				if field, ok := fieldByKey[lower]; ok {
					target = field.Key
				} else if field, ok := fieldByLabel[strings.TrimSpace(column)]; ok {
					target = field.Key
				}
			}
			if target == "" {
				continue
			}
			for existingSource, existingTarget := range mapping {
				if existingTarget == target {
					return nil, invalidMappingError(fmt.Sprintf("自动映射出现重复目标 %s（源列 %s、%s），请显式提供 mapping", target, existingSource, column))
				}
			}
			mapping[column] = target
		}
	}
	if hasRows {
		hasKey := false
		for _, target := range mapping {
			if target == "key" {
				hasKey = true
				break
			}
		}
		if !hasKey {
			return nil, invalidMappingError("缺少 key 列映射；请提供包含 key 目标的 mapping")
		}
	}
	return mapping, nil
}

func inverseMapping(mapping map[string]string) map[string]string {
	out := make(map[string]string, len(mapping))
	for source, target := range mapping {
		out[target] = source
	}
	return out
}

func topLevelField(field string) string {
	if index := strings.IndexAny(field, "[."); index >= 0 {
		return field[:index]
	}
	return field
}

type sourceLookup struct {
	ID                  string `db:"id"`
	Code                string `db:"code"`
	Name                string `db:"name"`
	AuthorizationStatus string `db:"authorization_status"`
}

func (s *Service) loadSourceLookups(ctx context.Context, q database.Querier) (map[string]sourceLookup, map[string]sourceLookup, error) {
	query := q.Rebind(`SELECT id, code, name, authorization_status FROM data_sources`)
	var rows []sourceLookup
	if err := q.SelectContext(ctx, &rows, query); err != nil {
		return nil, nil, fmt.Errorf("load data sources: %w", err)
	}
	byID := make(map[string]sourceLookup, len(rows))
	byCode := make(map[string]sourceLookup, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
		byCode[row.Code] = row
	}
	return byID, byCode, nil
}

func (s *Service) loadDatasetRecords(ctx context.Context, q database.Querier, datasetKey string, lock bool) ([]recordRow, map[string]recordRow, error) {
	query := `SELECT ` + recordColumns + ` FROM reference_records WHERE dataset_id = ? ORDER BY key ASC`
	if lock && s.driver == "postgres" {
		query += ` FOR UPDATE`
	}
	var rows []recordRow
	if err := q.SelectContext(ctx, &rows, q.Rebind(query), datasetKey); err != nil {
		return nil, nil, fmt.Errorf("load dataset records: %w", err)
	}
	byKey := make(map[string]recordRow, len(rows))
	for _, row := range rows {
		byKey[row.Key] = row
	}
	return rows, byKey, nil
}

func (s *Service) buildImportRun(ctx context.Context, q database.Querier, in ImportInput, lock bool) (*importRun, error) {
	format := strings.ToLower(strings.TrimSpace(in.Format))
	if format != FormatCSV && format != FormatJSON && format != FormatXLSX {
		return nil, fieldValidationError([]FieldError{fieldError("format", "invalid_enum", "导入格式 format 必须为 csv、json 或 xlsx")})
	}
	if len(in.Data) > MaxImportFileBytes {
		return nil, newError(http.StatusRequestEntityTooLarge, "file_too_large",
			fmt.Sprintf("导入文件不能超过 %d MiB", MaxImportFileBytes>>20),
			map[string]any{"maxBytes": MaxImportFileBytes, "fileSize": len(in.Data)})
	}
	datasetKey := strings.TrimSpace(in.DatasetID)
	if datasetKey == "" {
		return nil, fieldValidationError([]FieldError{fieldError("datasetId", "missing_required", "数据集 datasetId 为必填项")})
	}
	_, fields, err := s.loadDataset(ctx, q, datasetKey)
	if err != nil {
		return nil, err
	}
	sourcesByID, sourcesByCode, err := s.loadSourceLookups(ctx, q)
	if err != nil {
		return nil, err
	}
	defaultSourceID := ""
	if requested := strings.TrimSpace(in.SourceID); requested != "" {
		source, ok := sourcesByID[requested]
		if !ok {
			source, ok = sourcesByCode[requested]
		}
		if !ok {
			return nil, notFound("默认数据源不存在")
		}
		defaultSourceID = source.ID
	}
	existingRows, existingByKey, err := s.loadDatasetRecords(ctx, q, datasetKey, lock)
	if err != nil {
		return nil, err
	}

	table, err := parseImportTable(format, in.Data)
	if err != nil {
		return nil, err
	}
	// Header-only files (for example an unfilled import template) carry no rows
	// to validate or write; reject them instead of producing an empty batch.
	if len(table.Rows) == 0 {
		return nil, newError(http.StatusUnprocessableEntity, "empty_file",
			"导入文件没有数据行，请填写数据后重新上传",
			map[string]any{"datasetId": datasetKey, "totalRows": 0})
	}
	effective, err := resolveMapping(table.Columns, fields, in.Mapping, len(table.Rows) > 0)
	if err != nil {
		return nil, err
	}
	targetColumns := inverseMapping(effective)

	run := &importRun{
		datasetKey: datasetKey, existing: existingByKey, defaultSource: defaultSourceID,
		mapping: effective, skip: in.SkipInvalidRows, fileSize: len(in.Data),
	}
	sum := sha256.Sum256(in.Data)
	run.fileSHA256 = hex.EncodeToString(sum[:])

	preview := ImportPreview{
		DatasetID: datasetKey, Format: format, FileName: filepath.Base(in.FileName),
		Columns: table.Columns, Mapping: effective, TotalRows: len(table.Rows),
		Errors: []FieldError{}, Rows: []ImportPreviewRow{}, SkipInvalidRows: in.SkipInvalidRows,
		SourceID: defaultSourceID,
	}
	if preview.Columns == nil {
		preview.Columns = []string{}
	}
	if preview.Mapping == nil {
		preview.Mapping = map[string]string{}
	}

	seenKeys := map[string]int{}
	validRows := 0
	errorRows := 0
	for index, rawRow := range table.Rows {
		rowNumber := index + 1
		row := importRunRow{row: rowNumber}
		rowErrors := make([]FieldError, 0)
		addRowError := func(field, column, code, message string) {
			rowErrors = append(rowErrors, FieldError{Row: rowNumber, Key: row.key, Column: column, Field: field, Code: code, Message: message})
		}

		// ---- key
		keyColumn := targetColumns["key"]
		keyCell, keyPresent := rawRow[keyColumn]
		key := ""
		if !keyPresent || keyCell == nil {
			addRowError("key", keyColumn, "missing_required", "缺少记录 key")
		} else if text, ok := keyCell.(string); !ok {
			addRowError("key", keyColumn, "invalid_type", "key 列必须是文本")
		} else {
			key = strings.TrimSpace(text)
			if key == "" {
				addRowError("key", keyColumn, "missing_required", "缺少记录 key")
			}
		}
		row.key = key
		if len(rowErrors) > 0 {
			row.errors = rowErrors
			run.rows = append(run.rows, row)
			preview.Errors = append(preview.Errors, rowErrors...)
			errorRows++
			continue
		}
		if firstRow, duplicate := seenKeys[key]; duplicate {
			addRowError("key", keyColumn, "duplicate_key", fmt.Sprintf("记录 key %s 与第 %d 行重复，同一文件内不允许重复 key", key, firstRow))
			row.errors = rowErrors
			run.rows = append(run.rows, row)
			preview.Errors = append(preview.Errors, rowErrors...)
			errorRows++
			continue
		}
		seenKeys[key] = rowNumber

		// ---- source: row cell, then default, then existing record for updates
		sourceColumn := targetColumns["sourceId"]
		sourceCell, sourcePresent := rawRow[sourceColumn]
		sourceID := ""
		if sourcePresent && sourceCell != nil {
			text, ok := sourceCell.(string)
			if !ok {
				addRowError("sourceId", sourceColumn, "invalid_type", "sourceId 列必须是文本（来源 id 或 code）")
			} else if trimmed := strings.TrimSpace(text); trimmed != "" {
				if source, found := sourcesByID[trimmed]; found {
					sourceID = source.ID
				} else if source, found := sourcesByCode[trimmed]; found {
					sourceID = source.ID
				} else {
					addRowError("sourceId", sourceColumn, "source_not_found", fmt.Sprintf("来源不存在：%s（需为已登记数据源的 id 或 code）", trimmed))
				}
			}
		}
		if sourceID == "" && defaultSourceID != "" {
			sourceID = defaultSourceID
		}
		if sourceID == "" {
			if record, ok := existingByKey[key]; ok {
				sourceID = record.SourceID
			} else {
				hasSourceError := false
				for _, item := range rowErrors {
					if item.Field == "sourceId" {
						hasSourceError = true
						break
					}
				}
				if !hasSourceError {
					addRowError("sourceId", sourceColumn, "missing_required", "缺少来源 sourceId；可通过默认来源、sourceId 列提供，或在更新既有记录时沿用原来源")
				}
			}
		}

		// ---- payload fields
		payloadMap := make(map[string]any)
		failedFields := map[string]bool{}
		for _, field := range fields {
			column, mapped := targetColumns[field.Key]
			if !mapped {
				continue
			}
			cell, present := rawRow[column]
			if !present || cell == nil {
				continue
			}
			switch field.Type {
			case "text", "textarea", "select":
				text, ok := cell.(string)
				if !ok {
					failedFields[field.Key] = true
					addRowError(field.Key, column, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是文本", field.Key, field.Label))
					continue
				}
				text = strings.TrimSpace(text)
				if text != "" {
					payloadMap[field.Key] = text
				}
			case "number":
				switch value := cell.(type) {
				case string:
					trimmed := strings.TrimSpace(value)
					if trimmed == "" {
						continue
					}
					number, parseErr := strconv.ParseFloat(trimmed, 64)
					if parseErr != nil || math.IsNaN(number) || math.IsInf(number, 0) {
						failedFields[field.Key] = true
						addRowError(field.Key, column, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是数字", field.Key, field.Label))
						continue
					}
					payloadMap[field.Key] = number
				default:
					number, ok := jsonNumberFloat(value)
					if !ok {
						failedFields[field.Key] = true
						addRowError(field.Key, column, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是数字", field.Key, field.Label))
						continue
					}
					payloadMap[field.Key] = number
				}
			case "json":
				switch value := cell.(type) {
				case string:
					trimmed := strings.TrimSpace(value)
					if trimmed == "" {
						continue
					}
					parsed, parseErr := parseJSONValue([]byte(trimmed))
					if parseErr != nil {
						failedFields[field.Key] = true
						addRowError(field.Key, column, "invalid_json", fmt.Sprintf("字段 %s（%s）的 JSON 解析失败：%s", field.Key, field.Label, parseErr.Error()))
						continue
					}
					payloadMap[field.Key] = parsed
				default:
					payloadMap[field.Key] = value
				}
			}
		}
		payloadRaw, marshalErr := json.Marshal(payloadMap)
		if marshalErr != nil {
			row.errors = append(rowErrors, FieldError{Row: rowNumber, Key: key, Code: "invalid_json", Message: "payload 无法序列化为 JSON"})
			run.rows = append(run.rows, row)
			preview.Errors = append(preview.Errors, row.errors...)
			errorRows++
			continue
		}
		normalizedKey, normalizedPayload, validationErrs := normalizeRecordInput(datasetKey, fields, key, payloadRaw)
		if len(validationErrs) > 0 {
			for _, item := range validationErrs {
				top := topLevelField(item.Field)
				if failedFields[top] {
					continue
				}
				item.Row = rowNumber
				item.Key = normalizedKey
				item.Column = targetColumns[top]
				rowErrors = append(rowErrors, item)
			}
		}
		if len(rowErrors) > 0 {
			row.errors = rowErrors
			run.rows = append(run.rows, row)
			preview.Errors = append(preview.Errors, rowErrors...)
			errorRows++
			continue
		}

		row.key = normalizedKey
		row.sourceID = sourceID
		row.payload = normalizedPayload
		if record, ok := existingByKey[normalizedKey]; ok {
			row.action = "update"
			preview.Impact.Update++
			if len(preview.Rows) < PreviewRowLimit {
				preview.Rows = append(preview.Rows, ImportPreviewRow{
					Row: rowNumber, Key: normalizedKey, SourceID: sourceID, Payload: normalizedPayload,
					Action: "update", RecordID: record.ID, CurrentVersion: record.Version,
				})
			}
		} else {
			row.action = "create"
			preview.Impact.Create++
			if len(preview.Rows) < PreviewRowLimit {
				preview.Rows = append(preview.Rows, ImportPreviewRow{
					Row: rowNumber, Key: normalizedKey, SourceID: sourceID, Payload: normalizedPayload, Action: "create",
				})
			}
		}
		validRows++
		run.rows = append(run.rows, row)
	}

	preview.ValidRows = validRows
	preview.ErrorRows = errorRows
	preview.Impact.ValidRows = validRows
	preview.Impact.ErrorRows = errorRows
	preview.Impact.SkippedRows = errorRows
	preview.RowsTruncated = validRows > len(preview.Rows)
	preview.CanApply = errorRows == 0 || in.SkipInvalidRows

	// Digest binds the exact file, mapping, dataset, default source, skip
	// option and the current state of every record in this dataset so a stale
	// preview (another batch/edit happened meanwhile) can never be applied.
	state := make([]digestState, 0, len(existingRows))
	for _, record := range existingRows {
		state = append(state, digestState{Key: record.Key, Version: record.Version})
	}
	sort.Slice(state, func(i, j int) bool { return state[i].Key < state[j].Key })
	digestInput := struct {
		DatasetID       string            `json:"datasetId"`
		Format          string            `json:"format"`
		Mapping         map[string]string `json:"mapping"`
		SourceID        string            `json:"sourceId"`
		SkipInvalidRows bool              `json:"skipInvalidRows"`
		FileSHA256      string            `json:"fileSha256"`
		State           []digestState     `json:"state"`
	}{
		DatasetID: datasetKey, Format: format, Mapping: effective, SourceID: defaultSourceID,
		SkipInvalidRows: in.SkipInvalidRows, FileSHA256: run.fileSHA256, State: state,
	}
	canonical, err := json.Marshal(digestInput)
	if err != nil {
		return nil, fmt.Errorf("encode preview digest input: %w", err)
	}
	digestSum := sha256.Sum256(canonical)
	preview.PreviewDigest = hex.EncodeToString(digestSum[:])
	run.preview = preview
	return run, nil
}

type digestState struct {
	Key     string `json:"key"`
	Version int    `json:"version"`
}

// PreviewImport validates an upload without writing anything to the database.
func (s *Service) PreviewImport(ctx context.Context, in ImportInput) (ImportPreview, error) {
	run, err := s.buildImportRun(ctx, s.db, in, false)
	if err != nil {
		return ImportPreview{}, err
	}
	return run.preview, nil
}

// ApplyImport validates the upload again, checks that the preview digest still
// matches the current file/mapping/data state, then writes one batch, its row
// details, the new record versions and audit entries in a single transaction.
func (s *Service) ApplyImport(ctx context.Context, actor Actor, in ImportInput) (ImportBatch, error) {
	providedDigest := strings.TrimSpace(in.PreviewDigest)
	if providedDigest == "" {
		return ImportBatch{}, fieldValidationError([]FieldError{fieldError("previewDigest", "missing_required", "必须提供 previewDigest，请先调用导入预览")})
	}
	var batchID string
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		run, err := s.buildImportRun(ctx, tx, in, true)
		if err != nil {
			return err
		}
		if run.preview.PreviewDigest != providedDigest {
			return newError(http.StatusConflict, "preview_digest_mismatch",
				"导入预览摘要与当前文件、映射或数据状态不一致，请重新预览后再导入",
				map[string]any{"provided": providedDigest, "current": run.preview.PreviewDigest})
		}
		if run.preview.ErrorRows > 0 && !in.SkipInvalidRows {
			return newError(http.StatusUnprocessableEntity, "import_has_errors",
				fmt.Sprintf("导入文件存在 %d 行错误，未导入任何数据；请修正后重试，或显式勾选跳过错误行", run.preview.ErrorRows),
				map[string]any{
					"datasetId": run.datasetKey, "totalRows": run.preview.TotalRows,
					"validRows": run.preview.ValidRows, "errorRows": run.preview.ErrorRows,
					"errors": run.preview.Errors,
				})
		}
		now := s.now()
		batchID = ids.New()
		mappingJSON, err := json.Marshal(run.mapping)
		if err != nil {
			return fmt.Errorf("encode import mapping: %w", err)
		}
		insertBatch := tx.Rebind(`INSERT INTO reference_import_batches
			(id, dataset_id, format, file_name, file_size, file_sha256, preview_digest, source_id, mapping_json,
			 skip_invalid_rows, status, total_rows, valid_rows, error_rows, applied_rows, skipped_rows,
			 created_by, created_by_email, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insertBatch, batchID, run.datasetKey, run.preview.Format,
			run.preview.FileName, run.fileSize, run.fileSHA256, run.preview.PreviewDigest,
			nullableID(run.defaultSource), string(mappingJSON), in.SkipInvalidRows, BatchStatusApplied,
			run.preview.TotalRows, run.preview.ValidRows, run.preview.ErrorRows,
			run.preview.ValidRows, run.preview.ErrorRows, nullableID(actor.UserID), actor.Email, now); err != nil {
			return fmt.Errorf("insert import batch: %w", err)
		}

		applied, skipped := 0, 0
		for _, row := range run.rows {
			if len(row.errors) > 0 {
				errorsJSON, err := json.Marshal(row.errors)
				if err != nil {
					return fmt.Errorf("encode skipped row errors: %w", err)
				}
				insertRow := tx.Rebind(`INSERT INTO reference_import_rows
					(id, batch_id, row_number, status, record_id, key, action, before_version, after_version,
					 before_snapshot_json, errors_json, created_at)
					VALUES (?, ?, ?, ?, NULL, ?, '', 0, 0, '', ?, ?)`)
				if _, err := tx.ExecContext(ctx, insertRow, ids.New(), batchID, row.row, RowStatusSkipped,
					row.key, string(errorsJSON), now); err != nil {
					return fmt.Errorf("insert skipped import row: %w", err)
				}
				skipped++
				continue
			}
			state := recordState{
				Key: row.key, PayloadJSON: string(row.payload), SourceID: row.sourceID,
				ReviewStatus: ReviewDraft, Active: true,
				ContentAuthorID: actor.UserID, ContentAuthorEmail: actor.Email,
			}
			recordID := ""
			action := ""
			beforeVersion := 0
			afterVersion := 0
			beforeSnapshot := ""
			if existing, ok := run.existing[row.key]; ok {
				latest, err := s.loadLatestVersion(ctx, tx, existing.ID, true)
				if err != nil {
					return err
				}
				beforeState := stateFromRow(existing, latest.ContentAuthorID, latest.ContentAuthorEmail)
				snapshotJSON, err := json.Marshal(beforeState.snapshot(existing.Version))
				if err != nil {
					return fmt.Errorf("encode before snapshot: %w", err)
				}
				beforeSnapshot = string(snapshotJSON)
				beforeVersion = existing.Version
				afterVersion = existing.Version + 1
				update := tx.Rebind(`UPDATE reference_records SET key = ?, payload_json = ?, source_id = ?, version = ?,
					review_status = 'draft', active = ?, submitted_by = NULL, submitted_at = NULL,
					reviewed_by = NULL, reviewed_by_email = '', reviewed_at = NULL, review_note = '',
					retired_by = NULL, retired_at = NULL, updated_by = ?, updated_by_email = ?, updated_at = ? WHERE id = ?`)
				if _, err := tx.ExecContext(ctx, update, state.Key, state.PayloadJSON, state.SourceID, afterVersion,
					true, nullableID(actor.UserID), actor.Email, now, existing.ID); err != nil {
					return fmt.Errorf("update imported record: %w", err)
				}
				if err := s.insertVersion(ctx, tx, existing.ID, afterVersion, ActionImported, state, actor, batchID, now); err != nil {
					return err
				}
				recordID = existing.ID
				action = "updated"
				if err := s.recordAudit(ctx, tx, actor, "data.record.updated", "reference_record", recordID, map[string]any{
					"datasetId": run.datasetKey, "key": state.Key, "version": afterVersion,
					"changedFields": []string{"payload", "sourceId", "reviewStatus"}, "sourceId": state.SourceID, "importId": batchID,
				}); err != nil {
					return err
				}
			} else {
				recordID = ids.New()
				afterVersion = 1
				insert := tx.Rebind(`INSERT INTO reference_records
					(id, dataset_id, key, payload_json, source_id, version, review_status, active,
					 created_by, created_by_email, updated_by, updated_by_email, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, 1, 'draft', ?, ?, ?, ?, ?, ?, ?)`)
				if _, err := tx.ExecContext(ctx, insert, recordID, run.datasetKey, state.Key, state.PayloadJSON,
					state.SourceID, true, nullableID(actor.UserID), actor.Email, nullableID(actor.UserID), actor.Email, now, now); err != nil {
					return fmt.Errorf("insert imported record: %w", err)
				}
				if err := s.insertVersion(ctx, tx, recordID, 1, ActionImported, state, actor, batchID, now); err != nil {
					return err
				}
				action = "created"
				if err := s.recordAudit(ctx, tx, actor, "data.record.created", "reference_record", recordID, map[string]any{
					"datasetId": run.datasetKey, "key": state.Key, "version": 1, "sourceId": state.SourceID, "importId": batchID,
				}); err != nil {
					return err
				}
			}
			insertRow := tx.Rebind(`INSERT INTO reference_import_rows
				(id, batch_id, row_number, status, record_id, key, action, before_version, after_version,
				 before_snapshot_json, errors_json, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '[]', ?)`)
			if _, err := tx.ExecContext(ctx, insertRow, ids.New(), batchID, row.row, RowStatusApplied, recordID,
				state.Key, action, beforeVersion, afterVersion, beforeSnapshot, now); err != nil {
				return fmt.Errorf("insert applied import row: %w", err)
			}
			applied++
		}
		if err := s.recordAudit(ctx, tx, actor, "data.import.applied", "reference_import", batchID, map[string]any{
			"importId": batchID, "datasetId": run.datasetKey, "format": run.preview.Format,
			"fileName": run.preview.FileName, "fileSha256": run.fileSHA256, "previewDigest": run.preview.PreviewDigest,
			"sourceId": run.defaultSource, "skipInvalidRows": in.SkipInvalidRows,
			"totalRows": run.preview.TotalRows, "validRows": run.preview.ValidRows, "errorRows": run.preview.ErrorRows,
			"appliedRows": applied, "skippedRows": skipped,
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return ImportBatch{}, err
	}
	return s.GetImportBatch(ctx, batchID)
}

// ---------------------------------------------------------------- batch reads

type batchRow struct {
	ID                string     `db:"id"`
	DatasetID         string     `db:"dataset_id"`
	Format            string     `db:"format"`
	FileName          string     `db:"file_name"`
	FileSize          int        `db:"file_size"`
	FileSHA256        string     `db:"file_sha256"`
	PreviewDigest     string     `db:"preview_digest"`
	SourceID          string     `db:"source_id"`
	MappingJSON       string     `db:"mapping_json"`
	SkipInvalidRows   bool       `db:"skip_invalid_rows"`
	Status            string     `db:"status"`
	TotalRows         int        `db:"total_rows"`
	ValidRows         int        `db:"valid_rows"`
	ErrorRows         int        `db:"error_rows"`
	AppliedRows       int        `db:"applied_rows"`
	SkippedRows       int        `db:"skipped_rows"`
	CreatedBy         string     `db:"created_by"`
	CreatedByEmail    string     `db:"created_by_email"`
	CreatedAt         time.Time  `db:"created_at"`
	RolledBackBy      string     `db:"rolled_back_by"`
	RolledBackByEmail string     `db:"rolled_back_by_email"`
	RolledBackAt      *time.Time `db:"rolled_back_at"`
}

const batchColumns = `id, dataset_id, format, file_name, file_size, file_sha256, preview_digest,
	COALESCE(source_id, '') AS source_id, mapping_json, skip_invalid_rows, status,
	total_rows, valid_rows, error_rows, applied_rows, skipped_rows,
	COALESCE(created_by, '') AS created_by, created_by_email, created_at,
	COALESCE(rolled_back_by, '') AS rolled_back_by, rolled_back_by_email, rolled_back_at`

func (r batchRow) toBatch() (ImportBatch, error) {
	mapping := map[string]string{}
	if strings.TrimSpace(r.MappingJSON) != "" {
		if err := json.Unmarshal([]byte(r.MappingJSON), &mapping); err != nil {
			return ImportBatch{}, fmt.Errorf("decode import mapping: %w", err)
		}
	}
	return ImportBatch{
		ID: r.ID, DatasetID: r.DatasetID, Format: r.Format, FileName: r.FileName, FileSize: r.FileSize,
		FileSHA256: r.FileSHA256, PreviewDigest: r.PreviewDigest, SourceID: r.SourceID, Mapping: mapping,
		SkipInvalidRows: r.SkipInvalidRows, Status: r.Status, TotalRows: r.TotalRows, ValidRows: r.ValidRows,
		ErrorRows: r.ErrorRows, AppliedRows: r.AppliedRows, SkippedRows: r.SkippedRows,
		CreatedBy: r.CreatedBy, CreatedByEmail: r.CreatedByEmail, CreatedAt: r.CreatedAt,
		RolledBackBy: r.RolledBackBy, RolledBackByEmail: r.RolledBackByEmail, RolledBackAt: r.RolledBackAt,
	}, nil
}

type importRowDB struct {
	ID                      string    `db:"id"`
	BatchID                 string    `db:"batch_id"`
	RowNumber               int       `db:"row_number"`
	Status                  string    `db:"status"`
	RecordID                string    `db:"record_id"`
	Key                     string    `db:"key"`
	Action                  string    `db:"action"`
	BeforeVersion           int       `db:"before_version"`
	AfterVersion            int       `db:"after_version"`
	BeforeSnapshotJSON      string    `db:"before_snapshot_json"`
	ErrorsJSON              string    `db:"errors_json"`
	RollbackStatus          string    `db:"rollback_status"`
	RollbackReason          string    `db:"rollback_reason"`
	RollbackVersion         int       `db:"rollback_version"`
	RollbackObservedVersion int       `db:"rollback_observed_version"`
	CreatedAt               time.Time `db:"created_at"`
}

const importRowColumns = `id, batch_id, row_number, status, COALESCE(record_id, '') AS record_id, key, action,
	before_version, after_version, before_snapshot_json, errors_json,
	rollback_status, rollback_reason, rollback_version, rollback_observed_version, created_at`

func (s *Service) loadBatch(ctx context.Context, q database.Querier, id string, forUpdate bool) (batchRow, error) {
	query := `SELECT ` + batchColumns + ` FROM reference_import_batches WHERE id = ?`
	if forUpdate && s.driver == "postgres" {
		query += ` FOR UPDATE`
	}
	var row batchRow
	if err := q.GetContext(ctx, &row, q.Rebind(query), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return batchRow{}, notFound("导入批次不存在")
		}
		return batchRow{}, fmt.Errorf("load import batch: %w", err)
	}
	return row, nil
}

func (s *Service) loadImportRows(ctx context.Context, q database.Querier, batchID string) ([]importRowDB, error) {
	query := q.Rebind(`SELECT ` + importRowColumns + ` FROM reference_import_rows WHERE batch_id = ? ORDER BY row_number ASC`)
	var rows []importRowDB
	if err := q.SelectContext(ctx, &rows, query, batchID); err != nil {
		return nil, fmt.Errorf("load import rows: %w", err)
	}
	return rows, nil
}

func rollbackSummaryFromRows(rows []importRowDB) *RollbackSummary {
	summary := &RollbackSummary{Restored: []RollbackEntry{}, Retired: []RollbackEntry{}, Skipped: []RollbackSkip{}}
	for _, row := range rows {
		switch row.RollbackStatus {
		case RollbackStatusRestored:
			summary.Restored = append(summary.Restored, RollbackEntry{RecordID: row.RecordID, Key: row.Key, Version: row.RollbackVersion})
		case RollbackStatusRetired:
			summary.Retired = append(summary.Retired, RollbackEntry{RecordID: row.RecordID, Key: row.Key, Version: row.RollbackVersion})
		case RollbackStatusSkipped:
			summary.Skipped = append(summary.Skipped, RollbackSkip{
				RecordID: row.RecordID, Key: row.Key, Reason: row.RollbackReason,
				ExpectedVersion: row.AfterVersion, CurrentVersion: row.RollbackObservedVersion,
			})
		}
	}
	return summary
}

// GetImportBatch returns a batch and its row details.
func (s *Service) GetImportBatch(ctx context.Context, id string) (ImportBatch, error) {
	row, err := s.loadBatch(ctx, s.db, id, false)
	if err != nil {
		return ImportBatch{}, err
	}
	batch, err := row.toBatch()
	if err != nil {
		return ImportBatch{}, err
	}
	rows, err := s.loadImportRows(ctx, s.db, id)
	if err != nil {
		return ImportBatch{}, err
	}
	outRows := make([]ImportBatchRow, 0, len(rows))
	for _, item := range rows {
		fieldErrors := []FieldError{}
		if strings.TrimSpace(item.ErrorsJSON) != "" && item.ErrorsJSON != "[]" {
			if err := json.Unmarshal([]byte(item.ErrorsJSON), &fieldErrors); err != nil {
				return ImportBatch{}, fmt.Errorf("decode import row errors: %w", err)
			}
		}
		if fieldErrors == nil {
			fieldErrors = []FieldError{}
		}
		outRows = append(outRows, ImportBatchRow{
			ID: item.ID, Row: item.RowNumber, Status: item.Status, RecordID: item.RecordID, Key: item.Key,
			Action: item.Action, BeforeVersion: item.BeforeVersion, AfterVersion: item.AfterVersion,
			Errors: fieldErrors, RollbackStatus: item.RollbackStatus, RollbackReason: item.RollbackReason,
			RollbackVersion: item.RollbackVersion, RollbackObservedVersion: item.RollbackObservedVersion,
		})
	}
	batch.Rows = outRows
	if batch.Status == BatchStatusRolledBack {
		batch.Rollback = rollbackSummaryFromRows(rows)
	}
	return batch, nil
}

// ListImportBatches returns batch summaries newest first.
func (s *Service) ListImportBatches(ctx context.Context, limit, offset int) ([]ImportBatch, int, error) {
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, validationError("分页参数超出范围")
	}
	var total int
	if err := s.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM reference_import_batches`); err != nil {
		return nil, 0, fmt.Errorf("count import batches: %w", err)
	}
	query := s.db.Rebind(`SELECT ` + batchColumns + ` FROM reference_import_batches ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`)
	var rows []batchRow
	if err := s.db.SelectContext(ctx, &rows, query, limit, offset); err != nil {
		return nil, 0, fmt.Errorf("list import batches: %w", err)
	}
	out := make([]ImportBatch, 0, len(rows))
	for _, row := range rows {
		batch, err := row.toBatch()
		if err != nil {
			return nil, 0, err
		}
		out = append(out, batch)
	}
	return out, total, nil
}

// RollbackImport undoes only the rows of this batch whose record version is
// still exactly the after-version produced by the batch. Rows changed by a
// later import, manual edit, review, retirement or reactivation are reported
// as version_conflict and are left untouched. Records created by the batch are
// deactivated with an appended rolled_back version, never deleted. Records
// updated by the batch are restored to the immutable before snapshot with an
// appended rolled_back version. Other batches' records are not touched.
func (s *Service) RollbackImport(ctx context.Context, actor Actor, id string) (ImportBatch, error) {
	err := database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		batch, err := s.loadBatch(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if batch.Status == BatchStatusRolledBack {
			return newError(http.StatusConflict, "import_already_rolled_back", "该导入批次已经回滚，不能重复回滚",
				map[string]any{"importId": batch.ID, "rolledBackAt": batch.RolledBackAt})
		}
		rows, err := s.loadImportRows(ctx, tx, batch.ID)
		if err != nil {
			return err
		}
		now := s.now()
		for _, item := range rows {
			if item.Status != RowStatusApplied || item.RecordID == "" {
				continue
			}
			updateRow := func(status, reason string, version, observed int) error {
				query := tx.Rebind(`UPDATE reference_import_rows SET rollback_status = ?, rollback_reason = ?,
					rollback_version = ?, rollback_observed_version = ? WHERE id = ?`)
				_, err := tx.ExecContext(ctx, query, status, reason, version, observed, item.ID)
				return err
			}
			record, err := s.loadRecord(ctx, tx, item.RecordID, true)
			if err != nil {
				var notFoundErr *Error
				if errors.As(err, &notFoundErr) && notFoundErr.Status == http.StatusNotFound {
					if err := updateRow(RollbackStatusSkipped, RollbackReasonRecordMissing, 0, 0); err != nil {
						return err
					}
					continue
				}
				return err
			}
			if record.Version != item.AfterVersion {
				if err := updateRow(RollbackStatusSkipped, RollbackReasonVersionConflict, 0, record.Version); err != nil {
					return err
				}
				continue
			}
			latest, err := s.loadLatestVersion(ctx, tx, record.ID, true)
			if err != nil {
				return err
			}
			nextVersion := record.Version + 1
			if item.BeforeVersion == 0 {
				// Record created by this batch: retire it, keep the row and history.
				state := stateFromRow(record, latest.ContentAuthorID, latest.ContentAuthorEmail)
				state.Active = false
				state.RetiredBy = actor.UserID
				state.RetiredAt = &now
				update := tx.Rebind(`UPDATE reference_records SET version = ?, active = ?, retired_by = ?, retired_at = ?,
					updated_by = ?, updated_by_email = ?, updated_at = ? WHERE id = ?`)
				if _, err := tx.ExecContext(ctx, update, nextVersion, false, nullableID(actor.UserID), nullableTime(&now),
					nullableID(actor.UserID), actor.Email, now, record.ID); err != nil {
					return fmt.Errorf("retire rolled-back record: %w", err)
				}
				if err := s.insertVersion(ctx, tx, record.ID, nextVersion, ActionRolledBack, state, actor, batch.ID, now); err != nil {
					return err
				}
				if err := updateRow(RollbackStatusRetired, "", nextVersion, record.Version); err != nil {
					return err
				}
				if err := s.recordAudit(ctx, tx, actor, "data.record.retired", "reference_record", record.ID, map[string]any{
					"datasetId": record.DatasetID, "key": record.Key, "version": nextVersion,
					"rollbackImportId": batch.ID, "reason": "batch_created_record_rolled_back",
				}); err != nil {
					return err
				}
				continue
			}

			// Record updated by this batch: restore the exact before snapshot.
			var snapshot recordSnapshot
			if strings.TrimSpace(item.BeforeSnapshotJSON) == "" {
				return fmt.Errorf("import row %s is missing its before snapshot", item.ID)
			}
			if err := json.Unmarshal([]byte(item.BeforeSnapshotJSON), &snapshot); err != nil {
				return fmt.Errorf("decode before snapshot for import row %s: %w", item.ID, err)
			}
			state := snapshot.state()
			if state.Key == "" {
				state.Key = record.Key
			}
			if state.PayloadJSON == "" {
				return fmt.Errorf("import row %s has an empty before payload snapshot", item.ID)
			}
			update := tx.Rebind(`UPDATE reference_records SET key = ?, payload_json = ?, source_id = ?, version = ?,
				review_status = ?, active = ?, submitted_by = ?, submitted_at = ?,
				reviewed_by = ?, reviewed_by_email = ?, reviewed_at = ?, review_note = ?,
				retired_by = ?, retired_at = ?, updated_by = ?, updated_by_email = ?, updated_at = ? WHERE id = ?`)
			if _, err := tx.ExecContext(ctx, update, state.Key, state.PayloadJSON, state.SourceID, nextVersion,
				state.ReviewStatus, state.Active, nullableID(state.SubmittedBy), nullableTime(state.SubmittedAt),
				nullableID(state.ReviewedBy), state.ReviewedByEmail, nullableTime(state.ReviewedAt), state.ReviewNote,
				nullableID(state.RetiredBy), nullableTime(state.RetiredAt), nullableID(actor.UserID), actor.Email, now, record.ID); err != nil {
				return fmt.Errorf("restore rolled-back record: %w", err)
			}
			if err := s.insertVersion(ctx, tx, record.ID, nextVersion, ActionRolledBack, state, actor, batch.ID, now); err != nil {
				return err
			}
			if err := updateRow(RollbackStatusRestored, "", nextVersion, record.Version); err != nil {
				return err
			}
			if err := s.recordAudit(ctx, tx, actor, "data.record.updated", "reference_record", record.ID, map[string]any{
				"datasetId": record.DatasetID, "key": state.Key, "version": nextVersion,
				"rollbackImportId": batch.ID, "restoredFromVersion": item.BeforeVersion,
				"changedFields": []string{"key", "payload", "sourceId", "reviewStatus", "active"},
			}); err != nil {
				return err
			}
		}
		updateBatch := tx.Rebind(`UPDATE reference_import_batches SET status = ?, rolled_back_by = ?, rolled_back_by_email = ?, rolled_back_at = ? WHERE id = ?`)
		if _, err := tx.ExecContext(ctx, updateBatch, BatchStatusRolledBack, nullableID(actor.UserID), actor.Email, now, batch.ID); err != nil {
			return fmt.Errorf("mark import batch rolled back: %w", err)
		}
		after, err := s.loadImportRows(ctx, tx, batch.ID)
		if err != nil {
			return err
		}
		summary := rollbackSummaryFromRows(after)
		if err := s.recordAudit(ctx, tx, actor, "data.import.rolled_back", "reference_import", batch.ID, map[string]any{
			"importId": batch.ID, "datasetId": batch.DatasetID,
			"restored": len(summary.Restored), "retired": len(summary.Retired), "skipped": len(summary.Skipped),
			"restoredKeys": rollbackKeys(summary.Restored), "retiredKeys": rollbackKeys(summary.Retired),
			"skippedKeys": rollbackSkipKeys(summary.Skipped),
		}); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return ImportBatch{}, err
	}
	return s.GetImportBatch(ctx, id)
}

func rollbackKeys(entries []RollbackEntry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Key)
	}
	return out
}

func rollbackSkipKeys(entries []RollbackSkip) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Key)
	}
	return out
}
