package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/datacenter"
	"mingli.local/platform/internal/rules"
)

// maxImportRequestBytes leaves room for multipart boundaries and the small
// text fields around a file that is itself limited to 5 MiB.
const maxImportRequestBytes = datacenter.MaxImportFileBytes + (1 << 20)

func (h *handler) dataActorFromRequest(r *http.Request) datacenter.Actor {
	principal := principalFromContext(r.Context())
	return datacenter.Actor{
		UserID: principal.User.ID, Email: principal.User.Email,
		RequestID: httpx.RequestIDFromContext(r.Context()), IP: clientIP(r),
	}
}

// writeDataError maps datacenter business errors onto the existing API error
// envelope and delegates everything else to the shared service error mapping.
func (h *handler) writeDataError(w http.ResponseWriter, r *http.Request, err error) {
	var dataErr *datacenter.Error
	if errors.As(err, &dataErr) {
		status := dataErr.Status
		if status == 0 {
			status = http.StatusUnprocessableEntity
		}
		httpx.WriteError(w, r, status, dataErr.Code, dataErr.Message, dataErr.Details)
		return
	}
	h.writeServiceError(w, r, err)
}

// ------------------------------------------------------------------ sources

func (h *handler) dataListSources(w http.ResponseWriter, r *http.Request) {
	items, err := h.data.ListSources(r.Context())
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[datacenter.Source]{Items: items, Total: len(items)})
}

func (h *handler) dataCreateSource(w http.ResponseWriter, r *http.Request) {
	var req datacenter.SourceInput
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	source, err := h.data.CreateSource(r.Context(), h.dataActorFromRequest(r), req)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, source)
}

func (h *handler) dataGetSource(w http.ResponseWriter, r *http.Request) {
	source, err := h.data.GetSource(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, source)
}

func (h *handler) dataUpdateSource(w http.ResponseWriter, r *http.Request) {
	var req datacenter.SourcePatch
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	source, err := h.data.UpdateSource(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"), req)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, source)
}

// dataDeleteSource exposes delete protection explicitly: sources are retained
// as authorization evidence, so this endpoint never removes a row. Referenced
// sources return 409 source_in_use; unreferenced ones return 409
// source_retention_required. Callers should change authorizationStatus instead.
func (h *handler) dataDeleteSource(w http.ResponseWriter, r *http.Request) {
	if err := h.data.DeleteSource(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id")); err != nil {
		h.writeDataError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ----------------------------------------------------------------- datasets

func (h *handler) dataListDatasets(w http.ResponseWriter, r *http.Request) {
	items, err := h.data.ListDatasets(r.Context())
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[datacenter.Dataset]{Items: items, Total: len(items)})
}

func (h *handler) dataGetDataset(w http.ResponseWriter, r *http.Request) {
	dataset, err := h.data.GetDataset(r.Context(), routeParam(r, "key"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dataset)
}

// dataDatasetImpactResponse mirrors the read-only ADM-11 data impact view:
// dataset counts plus rule references by dataRefs, modules and fields. The
// history block stays explicitly unsupported while R1 engines do not consume
// reference records.
type dataDatasetImpactResponse struct {
	Dataset        datacenter.Dataset      `json:"dataset"`
	Rules          []rules.DataImpactRule  `json:"rules"`
	Modules        []string                `json:"modules"`
	AffectedFields []string                `json:"affectedFields"`
	PublishedRules int                     `json:"publishedRules"`
	AutoRecompute  bool                    `json:"autoRecompute"`
	History        rules.DataImpactHistory `json:"history"`
	Note           string                  `json:"note"`
}

func datasetImpactView(dataset datacenter.Dataset, impact rules.DataImpact) dataDatasetImpactResponse {
	return dataDatasetImpactResponse{
		Dataset: dataset, Rules: impact.Rules, Modules: impact.Modules,
		AffectedFields: impact.AffectedFields, PublishedRules: impact.PublishedRules,
		AutoRecompute: impact.AutoRecompute, History: impact.History, Note: impact.Note,
	}
}

func (h *handler) dataDatasetImpact(w http.ResponseWriter, r *http.Request) {
	dataset, err := h.data.GetDataset(r.Context(), routeParam(r, "key"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	impact, err := h.rules.ImpactForDataRef(r.Context(), dataset.Key)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, datasetImpactView(dataset, impact))
}

// ------------------------------------------------------------------ records

func (h *handler) dataListRecords(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	filter := datacenter.RecordFilter{
		Dataset: strings.TrimSpace(query.Get("dataset")), Query: strings.TrimSpace(query.Get("query")),
		ReviewStatus: strings.TrimSpace(query.Get("reviewStatus")), Limit: limit, Offset: offset,
	}
	if raw := strings.TrimSpace(query.Get("active")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "active 参数必须为 true 或 false", nil)
			return
		}
		filter.Active = &parsed
	}
	items, total, err := h.data.ListRecords(r.Context(), filter)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[datacenter.Record]{Items: items, Total: total})
}

func (h *handler) dataCreateRecord(w http.ResponseWriter, r *http.Request) {
	var req datacenter.RecordInput
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	record, err := h.data.CreateRecord(r.Context(), h.dataActorFromRequest(r), req)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, record)
}

func (h *handler) dataGetRecord(w http.ResponseWriter, r *http.Request) {
	record, err := h.data.GetRecord(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

func (h *handler) dataUpdateRecord(w http.ResponseWriter, r *http.Request) {
	var req datacenter.RecordPatch
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	record, err := h.data.UpdateRecord(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"), req)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

func (h *handler) dataRecordHistory(w http.ResponseWriter, r *http.Request) {
	items, err := h.data.ListVersions(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[datacenter.RecordVersion]{Items: items, Total: len(items)})
}

func (h *handler) dataSubmitRecord(w http.ResponseWriter, r *http.Request) {
	record, err := h.data.SubmitRecord(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

func (h *handler) dataReviewRecord(w http.ResponseWriter, r *http.Request) {
	var req datacenter.ReviewInput
	if err := httpx.DecodeJSON(w, r, &req, h.cfg.MaxBodyBytes); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_request", "请求内容格式不正确", nil)
		return
	}
	record, err := h.data.ReviewRecord(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"), req)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

func (h *handler) dataRetireRecord(w http.ResponseWriter, r *http.Request) {
	record, err := h.data.RetireRecord(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

func (h *handler) dataReactivateRecord(w http.ResponseWriter, r *http.Request) {
	record, err := h.data.ReactivateRecord(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, record)
}

// ------------------------------------------------------------------ imports

func (h *handler) readImportRequest(w http.ResponseWriter, r *http.Request) (datacenter.ImportInput, bool) {
	fail := func(status int, code, message string, details any) (datacenter.ImportInput, bool) {
		httpx.WriteError(w, r, status, code, message, details)
		return datacenter.ImportInput{}, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImportRequestBytes)
	if err := r.ParseMultipartForm(maxImportRequestBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return fail(http.StatusRequestEntityTooLarge, "file_too_large", "导入请求超过大小限制，导入文件不能超过 5 MiB",
				map[string]any{"maxBytes": datacenter.MaxImportFileBytes})
		}
		return fail(http.StatusBadRequest, "invalid_request", "multipart 请求格式不正确", nil)
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return fail(http.StatusUnprocessableEntity, "validation_failed", "必须上传导入文件 file", map[string]any{"field": "file"})
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, datacenter.MaxImportFileBytes+1))
	if err != nil {
		return fail(http.StatusBadRequest, "invalid_request", "读取导入文件失败", nil)
	}
	if len(data) > datacenter.MaxImportFileBytes {
		return fail(http.StatusRequestEntityTooLarge, "file_too_large", "导入文件不能超过 5 MiB",
			map[string]any{"maxBytes": datacenter.MaxImportFileBytes, "fileSize": len(data)})
	}
	format := strings.ToLower(strings.TrimSpace(r.FormValue("format")))
	datasetID := strings.TrimSpace(r.FormValue("datasetId"))
	if datasetID == "" {
		return fail(http.StatusUnprocessableEntity, "validation_failed", "数据集 datasetId 为必填项", map[string]any{"field": "datasetId"})
	}
	if format == "" {
		return fail(http.StatusUnprocessableEntity, "validation_failed", "导入格式 format 为必填项", map[string]any{"field": "format"})
	}
	var mapping map[string]string
	if raw := strings.TrimSpace(r.FormValue("mapping")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &mapping); err != nil {
			return fail(http.StatusUnprocessableEntity, "invalid_mapping", "mapping 必须是 JSON 对象（源列→目标 key）", nil)
		}
		if mapping == nil {
			mapping = map[string]string{}
		}
	}
	skipInvalidRows := false
	if raw := strings.TrimSpace(r.FormValue("skipInvalidRows")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return fail(http.StatusUnprocessableEntity, "validation_failed", "skipInvalidRows 必须为 true 或 false", map[string]any{"field": "skipInvalidRows"})
		}
		skipInvalidRows = parsed
	}
	input := datacenter.ImportInput{
		FileName: header.Filename, Data: data, DatasetID: datasetID, Format: format,
		Mapping: mapping, SourceID: strings.TrimSpace(r.FormValue("sourceId")),
		SkipInvalidRows: skipInvalidRows, PreviewDigest: strings.TrimSpace(r.FormValue("previewDigest")),
	}
	return input, true
}

func (h *handler) dataPreviewImport(w http.ResponseWriter, r *http.Request) {
	input, ok := h.readImportRequest(w, r)
	if !ok {
		return
	}
	preview, err := h.data.PreviewImport(r.Context(), input)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	dataset, err := h.data.GetDataset(r.Context(), preview.DatasetID)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	impact, err := h.rules.ImpactForDataRef(r.Context(), preview.DatasetID)
	if err != nil {
		h.writeRulesError(w, r, err)
		return
	}
	view := datasetImpactView(dataset, impact)
	httpx.WriteJSON(w, http.StatusOK, dataImportPreviewResponse{ImportPreview: preview, DataImpact: &view})
}

// dataImportPreviewResponse keeps the existing import preview JSON shape and
// adds the read-only ADM-11 dataset impact so operators see rule/module/field
// references before confirming a bulk write.
type dataImportPreviewResponse struct {
	datacenter.ImportPreview
	DataImpact *dataDatasetImpactResponse `json:"dataImpact,omitempty"`
}

func (h *handler) dataApplyImport(w http.ResponseWriter, r *http.Request) {
	input, ok := h.readImportRequest(w, r)
	if !ok {
		return
	}
	batch, err := h.data.ApplyImport(r.Context(), h.dataActorFromRequest(r), input)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, batch)
}

func (h *handler) dataListImports(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := parsePagination(w, r)
	if !ok {
		return
	}
	items, total, err := h.data.ListImportBatches(r.Context(), limit, offset)
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, pageResponse[datacenter.ImportBatch]{Items: items, Total: total})
}

func (h *handler) dataGetImport(w http.ResponseWriter, r *http.Request) {
	batch, err := h.data.GetImportBatch(r.Context(), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, batch)
}

func (h *handler) dataRollbackImport(w http.ResponseWriter, r *http.Request) {
	batch, err := h.data.RollbackImport(r.Context(), h.dataActorFromRequest(r), routeParam(r, "id"))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, batch)
}

// ------------------------------------------------------------------- export

func (h *handler) dataExport(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	file, err := h.data.Export(r.Context(), strings.TrimSpace(query.Get("dataset")), strings.TrimSpace(query.Get("format")))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+file.FileName+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(file.Data)
}

// dataImportTemplate returns a header-only CSV/XLSX template for one dataset.
// It is a read-only helper for preparing imports and never writes reference data.
func (h *handler) dataImportTemplate(w http.ResponseWriter, r *http.Request) {
	file, err := h.data.ImportTemplate(r.Context(), routeParam(r, "key"), strings.TrimSpace(r.URL.Query().Get("format")))
	if err != nil {
		h.writeDataError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+file.FileName+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(file.Data)
}
