package datacenter

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ImportTemplate renders a header-only CSV/XLSX template for one dataset. The
// template carries schema structure only: no reference rows and no placeholder
// business values are written. CSV and XLSX use the same header as an export
// (`key`, `sourceId`, field keys) so an exported file can also be re-imported,
// and the XLSX adds a separate "字段说明" sheet with label/type/required/help
// guidance for operators. The importer reads the first sheet only, so the guide
// sheet is never treated as data.
func (s *Service) ImportTemplate(ctx context.Context, datasetKey, format string) (ExportFile, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = FormatCSV
	}
	if format != FormatCSV && format != FormatXLSX {
		return ExportFile{}, fieldValidationError([]FieldError{fieldError("format", "invalid_enum", "导入模板格式 format 必须为 csv 或 xlsx")})
	}
	datasetKey = strings.TrimSpace(datasetKey)
	if datasetKey == "" {
		return ExportFile{}, fieldValidationError([]FieldError{fieldError("dataset", "missing_required", "数据集 dataset 为必填项")})
	}
	dataset, fields, err := s.loadDataset(ctx, s.db, datasetKey)
	if err != nil {
		return ExportFile{}, err
	}
	baseName := "mingli-import-template-" + dataset.Key
	if format == FormatCSV {
		var buffer bytes.Buffer
		writer := csv.NewWriter(&buffer)
		if err := writer.Write(exportHeader(fields)); err != nil {
			return ExportFile{}, fmt.Errorf("write import template header: %w", err)
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return ExportFile{}, fmt.Errorf("flush import template: %w", err)
		}
		return ExportFile{FileName: baseName + ".csv", ContentType: contentTypeCSV, Data: buffer.Bytes()}, nil
	}
	data, err := renderImportTemplateXLSX(fields)
	if err != nil {
		return ExportFile{}, err
	}
	return ExportFile{FileName: baseName + ".xlsx", ContentType: contentTypeXLSX, Data: data}, nil
}

func renderImportTemplateXLSX(fields []FieldSchema) ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	const dataSheet = "data"
	const guideSheet = "字段说明"
	if err := file.SetSheetName("Sheet1", dataSheet); err != nil {
		return nil, fmt.Errorf("prepare template data sheet: %w", err)
	}
	header := make([]any, 0, len(fields)+2)
	for _, name := range exportHeader(fields) {
		header = append(header, name)
	}
	if err := file.SetSheetRow(dataSheet, "A1", &header); err != nil {
		return nil, fmt.Errorf("write template header: %w", err)
	}
	if _, err := file.NewSheet(guideSheet); err != nil {
		return nil, fmt.Errorf("prepare template guide sheet: %w", err)
	}
	guideHeader := []any{"字段 key", "中文名称", "类型", "必填", "说明", "可选项"}
	if err := file.SetSheetRow(guideSheet, "A1", &guideHeader); err != nil {
		return nil, fmt.Errorf("write template guide header: %w", err)
	}
	guideRows := [][]any{
		{"key", "记录键", "text", "是", "记录主键，须满足该数据集的键规则，并在同一文件内唯一", "—"},
		{"sourceId", "来源", "text", "否（未设置默认来源时每行必须提供）", "已登记数据来源的记录 ID；也可在导入面板选择默认来源", "—"},
	}
	for _, field := range fields {
		required := "否"
		if field.Required {
			required = "是"
		}
		options := "—"
		if len(field.Options) > 0 {
			parts := make([]string, 0, len(field.Options))
			for _, option := range field.Options {
				parts = append(parts, option.Value+"（"+option.Label+"）")
			}
			options = strings.Join(parts, "、")
		}
		guideRows = append(guideRows, []any{field.Key, field.Label, field.Type, required, field.Help, options})
	}
	for index, row := range guideRows {
		cell, err := excelize.CoordinatesToCellName(1, index+2)
		if err != nil {
			return nil, fmt.Errorf("template guide cell: %w", err)
		}
		if err := file.SetSheetRow(guideSheet, cell, &row); err != nil {
			return nil, fmt.Errorf("write template guide row: %w", err)
		}
	}
	lastDataColumn, err := excelize.ColumnNumberToName(len(fields) + 2)
	if err != nil {
		return nil, fmt.Errorf("compute template column: %w", err)
	}
	if err := file.SetColWidth(dataSheet, "A", lastDataColumn, 18); err != nil {
		return nil, fmt.Errorf("size template data columns: %w", err)
	}
	if err := file.SetColWidth(guideSheet, "A", "F", 24); err != nil {
		return nil, fmt.Errorf("size template guide columns: %w", err)
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("render import template xlsx: %w", err)
	}
	return buffer.Bytes(), nil
}
