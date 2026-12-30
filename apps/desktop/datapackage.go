package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DataPackageSchemaV1 is the only package schema this build accepts.
	DataPackageSchemaV1 = "mingli.data-package/v1"

	// MaxDataPackageBytes is the hard download/import size limit (8 MiB).
	MaxDataPackageBytes = 8 << 20
	// MaxDataPackageRecords bounds a package so parsing stays cheap.
	MaxDataPackageRecords = 5000

	// DefaultDownloadTimeout bounds a single download request.
	DefaultDownloadTimeout = 20 * time.Second

	DefaultDataPackageLimit        = 50
	MaxDataPackageLimit            = 200
	DefaultDataPackageHistoryLimit = 20
	MaxDataPackageHistoryLimit     = 50

	dataPackageSourceStatus = "local-download"
	dataPackageSourceLabel  = "本地下载数据包（用户提供的 URL；非云同步）"
)

var (
	// ErrNoDataPackage is returned when no local package is installed.
	ErrNoDataPackage = errors.New("尚未安装本地数据包")
	// ErrDataPackageIntegrity is returned when the stored bytes no longer match
	// the recorded SHA-256; records are not served in that case.
	ErrDataPackageIntegrity = errors.New("本地数据包完整性校验失败，已拒绝读取记录")
)

// DataPackage is the verifiable JSON document accepted by
// DownloadDataPackage. Extra unknown fields are ignored for forward
// compatibility; schemaVersion must be exactly DataPackageSchemaV1.
type DataPackage struct {
	SchemaVersion  string               `json:"schemaVersion"`
	PackageVersion string               `json:"packageVersion"`
	CreatedAt      string               `json:"createdAt"`
	Source         string               `json:"source,omitempty"`
	License        string               `json:"license,omitempty"`
	Datasets       []DataPackageDataset `json:"datasets"`
	GoldenExamples []json.RawMessage    `json:"goldenExamples,omitempty"`
}

// DataPackageDataset groups records under a stable dataset key.
type DataPackageDataset struct {
	Key     string              `json:"key"`
	Records []DataPackageRecord `json:"records"`
}

// DataPackageRecord is one keyed JSON payload. Payload must be valid JSON.
type DataPackageRecord struct {
	Key     string          `json:"key"`
	Payload json.RawMessage `json:"payload"`
}

// DatasetSummary describes one dataset of the installed package.
type DatasetSummary struct {
	Key         string `json:"key"`
	RecordCount int    `json:"recordCount"`
}

// DataPackageStatus is the local data-source state shown in Status and the UI.
// It never describes cloud sync: R1 has no account, upload or sync.
type DataPackageStatus struct {
	Installed          bool             `json:"installed"`
	PackageVersion     string           `json:"packageVersion"`
	Integrity          string           `json:"integrity"` // verified | invalid | none
	IntegrityMessage   string           `json:"integrityMessage"`
	SourceStatus       string           `json:"sourceStatus"` // local-download | none
	SourceLabel        string           `json:"sourceLabel"`
	Source             string           `json:"source"`
	License            string           `json:"license"`
	SourceURL          string           `json:"sourceUrl"`
	DownloadedAt       string           `json:"downloadedAt"`
	PackageCreatedAt   string           `json:"packageCreatedAt"`
	SchemaVersion      string           `json:"schemaVersion"`
	ExpectedSHA256     string           `json:"expectedSha256"`
	StoredSHA256       string           `json:"storedSha256"`
	RecomputedSHA256   string           `json:"recomputedSha256"`
	RecordCount        int              `json:"recordCount"`
	DatasetCount       int              `json:"datasetCount"`
	Datasets           []DatasetSummary `json:"datasets"`
	GoldenExampleCount int              `json:"goldenExampleCount"`
}

// DataPackageQuery filters the records of the active package offline.
type DataPackageQuery struct {
	DatasetKey string `json:"datasetKey"`
	KeyQuery   string `json:"keyQuery"`
	Limit      int    `json:"limit"`
}

// DataPackageRecordView is one decrypted? (data packages are not personal
// data) record payload returned from SQLite.
type DataPackageRecordView struct {
	DatasetKey string `json:"datasetKey"`
	Key        string `json:"key"`
	Payload    string `json:"payload"`
}

// DataPackageRecordPage is a bounded offline query result.
type DataPackageRecordPage struct {
	PackageVersion string                  `json:"packageVersion"`
	DatasetKey     string                  `json:"datasetKey"`
	KeyQuery       string                  `json:"keyQuery"`
	Total          int                     `json:"total"`
	Limit          int                     `json:"limit"`
	Items          []DataPackageRecordView `json:"items"`
	Datasets       []DatasetSummary        `json:"datasets"`
}

// DataPackageHistoryItem is one installation record. Raw package bytes are
// kept in SQLite for verification but never returned through the bindings.
type DataPackageHistoryItem struct {
	ID               string `json:"id"`
	PackageVersion   string `json:"packageVersion"`
	SchemaVersion    string `json:"schemaVersion"`
	SourceURL        string `json:"sourceUrl"`
	DownloadedAt     string `json:"downloadedAt"`
	PackageCreatedAt string `json:"packageCreatedAt"`
	ExpectedSHA256   string `json:"expectedSha256"`
	StoredSHA256     string `json:"storedSha256"`
	Integrity        string `json:"integrity"`
	IntegrityMessage string `json:"integrityMessage"`
	IsActive         bool   `json:"isActive"`
	SourceStatus     string `json:"sourceStatus"`
	Source           string `json:"source"`
	License          string `json:"license"`
	RecordCount      int    `json:"recordCount"`
	DatasetCount     int    `json:"datasetCount"`
}

type dataPackageRow struct {
	ID               string
	SchemaVersion    string
	PackageVersion   string
	PackageCreatedAt string
	SourceURL        string
	DownloadedAt     string
	ExpectedSHA256   string
	OriginalSHA256   string
	RawContent       []byte
	SourceStatus     string
	Source           string
	License          string
	GoldenExamples   string
	DatasetCount     int
	RecordCount      int
}

// normalizePackageURL accepts only absolute http/https URLs without embedded
// credentials. The URL is executed by Go, never by the Vue frontend.
func normalizePackageURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", inputError("数据包 URL 不能为空")
	}
	if utf8.RuneCountInString(trimmed) > downloadURLMaxRunes {
		return "", inputError("数据包 URL 不能超过 2048 个字符")
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", inputError("数据包 URL 格式无效")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", inputError("数据包 URL 仅支持 http/https 协议")
	}
	if parsed.Host == "" || parsed.Hostname() == "" {
		return "", inputError("数据包 URL 缺少主机名")
	}
	if parsed.User != nil {
		return "", inputError("数据包 URL 不能包含用户名或密码")
	}
	parsed.Scheme = scheme
	return parsed.String(), nil
}

// normalizeExpectedSHA256 requires exactly 64 hexadecimal characters.
func normalizeExpectedSHA256(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return "", inputError("SHA-256 校验值不能为空")
	}
	if len(normalized) != 64 {
		return "", inputError("SHA-256 校验值必须为 64 位十六进制字符串")
	}
	if _, err := hex.DecodeString(normalized); err != nil {
		return "", inputError("SHA-256 校验值必须为 64 位十六进制字符串")
	}
	return normalized, nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// parseDataPackage validates the complete document before any database write.
// Every failure is user-readable and occurs before the transaction opens, so a
// malformed package can never replace an existing one.
func parseDataPackage(raw []byte) (DataPackage, error) {
	// Validate JSON syntax and the schema marker first so a syntactically valid
	// document with a numeric/unknown schemaVersion is reported as an
	// unsupported format rather than as malformed JSON.
	if !json.Valid(raw) {
		return DataPackage{}, inputError("数据包不是合法的 JSON")
	}
	var header struct {
		SchemaVersion json.RawMessage `json:"schemaVersion"`
	}
	if err := json.Unmarshal(raw, &header); err != nil {
		return DataPackage{}, inputError("数据包不是合法的 JSON")
	}
	var schema string
	if len(header.SchemaVersion) == 0 || json.Unmarshal(header.SchemaVersion, &schema) != nil || schema != DataPackageSchemaV1 {
		return DataPackage{}, inputError("不支持的数据包格式：schemaVersion 必须为 %q", DataPackageSchemaV1)
	}
	var pkg DataPackage
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return DataPackage{}, inputError("数据包字段类型或格式无效：%v", err)
	}
	pkg.PackageVersion = strings.TrimSpace(pkg.PackageVersion)
	if pkg.PackageVersion == "" || utf8.RuneCountInString(pkg.PackageVersion) > 64 {
		return DataPackage{}, inputError("packageVersion 不能为空且不能超过 64 个字符")
	}
	pkg.CreatedAt = strings.TrimSpace(pkg.CreatedAt)
	if _, err := time.Parse(time.RFC3339, pkg.CreatedAt); err != nil {
		return DataPackage{}, inputError("createdAt 必须为 RFC3339 时间")
	}
	pkg.Source = strings.TrimSpace(pkg.Source)
	pkg.License = strings.TrimSpace(pkg.License)
	if utf8.RuneCountInString(pkg.Source) > 200 || utf8.RuneCountInString(pkg.License) > 200 {
		return DataPackage{}, inputError("source/license 不能超过 200 个字符")
	}
	if len(pkg.Datasets) == 0 {
		return DataPackage{}, inputError("数据包至少需要包含一个数据集（datasets）")
	}
	total := 0
	datasetKeys := make(map[string]struct{}, len(pkg.Datasets))
	for i := range pkg.Datasets {
		dataset := &pkg.Datasets[i]
		dataset.Key = strings.TrimSpace(dataset.Key)
		if dataset.Key == "" || utf8.RuneCountInString(dataset.Key) > 80 {
			return DataPackage{}, inputError("第 %d 个数据集的 key 不能为空且不能超过 80 个字符", i+1)
		}
		if _, duplicate := datasetKeys[dataset.Key]; duplicate {
			return DataPackage{}, inputError("数据集 key 重复：%s", dataset.Key)
		}
		datasetKeys[dataset.Key] = struct{}{}
		if len(dataset.Records) == 0 {
			return DataPackage{}, inputError("数据集 %s 不能为空", dataset.Key)
		}
		recordKeys := make(map[string]struct{}, len(dataset.Records))
		for j := range dataset.Records {
			record := &dataset.Records[j]
			record.Key = strings.TrimSpace(record.Key)
			if record.Key == "" || utf8.RuneCountInString(record.Key) > 120 {
				return DataPackage{}, inputError("数据集 %s 的记录 key 不能为空且不能超过 120 个字符", dataset.Key)
			}
			if _, duplicate := recordKeys[record.Key]; duplicate {
				return DataPackage{}, inputError("数据集 %s 中记录 key 重复：%s", dataset.Key, record.Key)
			}
			recordKeys[record.Key] = struct{}{}
			if len(record.Payload) == 0 || !json.Valid(record.Payload) {
				return DataPackage{}, inputError("数据集 %s 的记录 %s 的 payload 必须是合法 JSON", dataset.Key, record.Key)
			}
			total++
			if total > MaxDataPackageRecords {
				return DataPackage{}, inputError("数据包记录数超过上限 %d", MaxDataPackageRecords)
			}
		}
	}
	for i, example := range pkg.GoldenExamples {
		if !json.Valid(example) {
			return DataPackage{}, inputError("goldenExamples 第 %d 项不是合法 JSON", i+1)
		}
	}
	return pkg, nil
}

// fetchDataPackage downloads raw bytes with a hard size bound. It is the only
// network call in the desktop app and is always invoked from Go code.
func fetchDataPackage(ctx context.Context, client *http.Client, rawURL string, maxBytes int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, inputError("无法创建数据包下载请求：%v", err)
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "mingli-desktop/"+AppVersion)

	response, err := client.Do(request)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return nil, inputError("下载数据包超时：服务器未在限定时间内完成响应")
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, inputError("下载数据包超时：服务器未在限定时间内完成响应")
		}
		return nil, inputError("下载数据包失败（网络错误）：%v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, inputError("下载数据包失败：服务器返回 HTTP %d", response.StatusCode)
	}
	if response.ContentLength > maxBytes {
		return nil, inputError("数据包大小超过上限（%d 字节限制）", maxBytes)
	}
	limited := io.LimitReader(response.Body, maxBytes+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return nil, inputError("读取数据包响应失败：%v", err)
	}
	if int64(len(raw)) > maxBytes {
		return nil, inputError("数据包大小超过上限（%d 字节限制）", maxBytes)
	}
	return raw, nil
}

func newDefaultDownloadClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("redirect limit exceeded")
			}
			scheme := strings.ToLower(req.URL.Scheme)
			if scheme != "http" && scheme != "https" {
				return fmt.Errorf("unsupported redirect scheme %q", scheme)
			}
			return nil
		},
	}
}

// recomputeIntegrity re-hashes the stored bytes and compares both the original
// stored hash and the user-supplied expected hash recorded at download time.
func (row dataPackageRow) recomputeIntegrity() (recomputed string, ok bool, message string) {
	recomputed = sha256Hex(row.RawContent)
	if recomputed != row.OriginalSHA256 {
		return recomputed, false, "已存数据包内容与入库时的 SHA-256 不一致，内容可能已被篡改"
	}
	if row.OriginalSHA256 != row.ExpectedSHA256 {
		return recomputed, false, "入库记录的 SHA-256 与期望校验值不一致"
	}
	return recomputed, true, ""
}

func (s *Store) activeDataPackage(ctx context.Context) (*dataPackageRow, error) {
	var row dataPackageRow
	err := s.db.QueryRowContext(ctx,
		`SELECT id, schema_version, package_version, package_created_at, source_url, downloaded_at,
		        expected_sha256, original_sha256, raw_content, source_status, source, license,
		        golden_examples, dataset_count, record_count
		 FROM local_data_packages WHERE is_active = 1`,
	).Scan(
		&row.ID, &row.SchemaVersion, &row.PackageVersion, &row.PackageCreatedAt, &row.SourceURL, &row.DownloadedAt,
		&row.ExpectedSHA256, &row.OriginalSHA256, &row.RawContent, &row.SourceStatus, &row.Source, &row.License,
		&row.GoldenExamples, &row.DatasetCount, &row.RecordCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取本地数据包状态失败: %w", err)
	}
	return &row, nil
}

// checkActivePackageAtOpen is the cold-start integrity check. Its result is
// retained on the store (and visible to tests); DataPackageStatus re-hashes
// live so tampering after startup is caught too.
func (s *Store) checkActivePackageAtOpen(ctx context.Context) openPackageCheck {
	row, err := s.activeDataPackage(ctx)
	if err != nil {
		return openPackageCheck{Checked: false, OK: false, Reason: err.Error()}
	}
	if row == nil {
		return openPackageCheck{Checked: true, OK: true}
	}
	_, ok, message := row.recomputeIntegrity()
	return openPackageCheck{Checked: true, PackageID: row.ID, OK: ok, Reason: message}
}

func (s *Store) datasetSummaries(ctx context.Context, packageID string) ([]DatasetSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT dataset_key, COUNT(*) FROM local_data_package_records
		 WHERE package_id = ? GROUP BY dataset_key ORDER BY dataset_key ASC`, packageID)
	if err != nil {
		return nil, fmt.Errorf("读取本地数据包数据集失败: %w", err)
	}
	defer rows.Close()
	datasets := make([]DatasetSummary, 0)
	for rows.Next() {
		var item DatasetSummary
		if err := rows.Scan(&item.Key, &item.RecordCount); err != nil {
			return nil, fmt.Errorf("读取本地数据包数据集失败: %w", err)
		}
		datasets = append(datasets, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历本地数据包数据集失败: %w", err)
	}
	return datasets, nil
}

// DataPackageStatus reports the active package and its live integrity state.
// The original bytes are re-hashed every time, so Status reflects tampering
// that happened after startup as well as at cold start.
func (s *Store) DataPackageStatus(ctx context.Context) (DataPackageStatus, error) {
	row, err := s.activeDataPackage(ctx)
	if err != nil {
		return DataPackageStatus{}, err
	}
	if row == nil {
		return DataPackageStatus{
			Installed:    false,
			Integrity:    "none",
			SourceStatus: "none",
			SourceLabel:  "尚未安装本地数据包",
			Datasets:     []DatasetSummary{},
		}, nil
	}
	datasets, err := s.datasetSummaries(ctx, row.ID)
	if err != nil {
		return DataPackageStatus{}, err
	}
	recomputed, ok, message := row.recomputeIntegrity()
	status := DataPackageStatus{
		Installed:        true,
		PackageVersion:   row.PackageVersion,
		Integrity:        "verified",
		SourceStatus:     row.SourceStatus,
		SourceLabel:      dataPackageSourceLabel,
		Source:           row.Source,
		License:          row.License,
		SourceURL:        row.SourceURL,
		DownloadedAt:     row.DownloadedAt,
		PackageCreatedAt: row.PackageCreatedAt,
		SchemaVersion:    row.SchemaVersion,
		ExpectedSHA256:   row.ExpectedSHA256,
		StoredSHA256:     row.OriginalSHA256,
		RecomputedSHA256: recomputed,
		RecordCount:      row.RecordCount,
		DatasetCount:     row.DatasetCount,
		Datasets:         datasets,
	}
	if !ok {
		status.Integrity = "invalid"
		status.IntegrityMessage = message
	}
	if row.SourceStatus == dataPackageSourceStatus {
		status.SourceLabel = dataPackageSourceLabel
	}
	var examples []json.RawMessage
	if err := json.Unmarshal([]byte(row.GoldenExamples), &examples); err == nil {
		status.GoldenExampleCount = len(examples)
	}
	if status.Datasets == nil {
		status.Datasets = []DatasetSummary{}
	}
	return status, nil
}

// InstallDataPackage stores a fully validated, hash-verified package in one
// transaction. On any error the transaction rolls back and the previously
// active package stays untouched.
func (s *Store) InstallDataPackage(ctx context.Context, pkg DataPackage, raw []byte, sourceURL, expectedSHA, actualSHA string) error {
	recomputed := sha256Hex(raw)
	if recomputed != actualSHA || recomputed != expectedSHA {
		return errors.New("数据包内容与校验和不一致，拒绝写入")
	}
	if actualSHA != expectedSHA {
		return errors.New("数据包校验和不一致，拒绝写入")
	}
	golden, err := json.Marshal(pkg.GoldenExamples)
	if err != nil {
		return fmt.Errorf("序列化 goldenExamples 失败: %w", err)
	}
	if len(pkg.GoldenExamples) == 0 {
		golden = []byte("[]")
	}
	id, err := newRecordID()
	if err != nil {
		return err
	}
	downloadedAt := s.timestamp()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("无法开始写入本地数据包: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `UPDATE local_data_packages SET is_active = 0 WHERE is_active = 1`); err != nil {
		return fmt.Errorf("停用旧数据包失败: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO local_data_packages(
			id, is_active, schema_version, package_version, package_created_at, source_url, downloaded_at,
			expected_sha256, original_sha256, raw_content, source_status, source, license, golden_examples,
			dataset_count, record_count
		) VALUES(?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, pkg.SchemaVersion, pkg.PackageVersion, pkg.CreatedAt, sourceURL, downloadedAt,
		expectedSHA, actualSHA, raw, dataPackageSourceStatus, pkg.Source, pkg.License, string(golden),
		len(pkg.Datasets), countPackageRecords(pkg),
	); err != nil {
		return fmt.Errorf("写入本地数据包失败: %w", err)
	}
	for _, dataset := range pkg.Datasets {
		for _, record := range dataset.Records {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO local_data_package_records(package_id, dataset_key, record_key, payload)
				 VALUES(?, ?, ?, ?)`,
				id, dataset.Key, record.Key, string(record.Payload),
			); err != nil {
				return fmt.Errorf("写入本地数据包记录失败: %w", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交本地数据包失败: %w", err)
	}
	return nil
}

func countPackageRecords(pkg DataPackage) int {
	total := 0
	for _, dataset := range pkg.Datasets {
		total += len(dataset.Records)
	}
	return total
}

func normalizeDataPackageQuery(query DataPackageQuery) (DataPackageQuery, error) {
	query.DatasetKey = strings.TrimSpace(query.DatasetKey)
	if query.DatasetKey != "" && utf8.RuneCountInString(query.DatasetKey) > 80 {
		return DataPackageQuery{}, inputError("数据集 key 不能超过 80 个字符")
	}
	query.KeyQuery = strings.TrimSpace(query.KeyQuery)
	if utf8.RuneCountInString(query.KeyQuery) > 120 {
		return DataPackageQuery{}, inputError("记录 key 查询条件不能超过 120 个字符")
	}
	if query.Limit <= 0 {
		query.Limit = DefaultDataPackageLimit
	}
	if query.Limit > MaxDataPackageLimit {
		query.Limit = MaxDataPackageLimit
	}
	return query, nil
}

// ListDataPackageRecords queries records of the active package fully offline.
// If the stored bytes fail their integrity check, no records are returned.
func (s *Store) ListDataPackageRecords(ctx context.Context, query DataPackageQuery) (DataPackageRecordPage, error) {
	query, err := normalizeDataPackageQuery(query)
	if err != nil {
		return DataPackageRecordPage{}, err
	}
	row, err := s.activeDataPackage(ctx)
	if err != nil {
		return DataPackageRecordPage{}, err
	}
	if row == nil {
		return DataPackageRecordPage{}, ErrNoDataPackage
	}
	if _, ok, message := row.recomputeIntegrity(); !ok {
		return DataPackageRecordPage{}, fmt.Errorf("%w：%s", ErrDataPackageIntegrity, message)
	}
	datasets, err := s.datasetSummaries(ctx, row.ID)
	if err != nil {
		return DataPackageRecordPage{}, err
	}
	knownDataset := query.DatasetKey == ""
	for _, dataset := range datasets {
		if dataset.Key == query.DatasetKey {
			knownDataset = true
			break
		}
	}
	if !knownDataset {
		return DataPackageRecordPage{}, inputError("数据集不存在：%s", query.DatasetKey)
	}

	where := ` WHERE package_id = ?`
	args := []any{row.ID}
	if query.DatasetKey != "" {
		where += ` AND dataset_key = ?`
		args = append(args, query.DatasetKey)
	}
	if query.KeyQuery != "" {
		where += ` AND instr(record_key, ?) > 0`
		args = append(args, query.KeyQuery)
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM local_data_package_records`+where, args...).Scan(&total); err != nil {
		return DataPackageRecordPage{}, fmt.Errorf("统计本地数据包记录失败: %w", err)
	}
	page := DataPackageRecordPage{
		PackageVersion: row.PackageVersion,
		DatasetKey:     query.DatasetKey,
		KeyQuery:       query.KeyQuery,
		Total:          total,
		Limit:          query.Limit,
		Items:          make([]DataPackageRecordView, 0),
		Datasets:       datasets,
	}
	recordArgs := append(append([]any{}, args...), query.Limit)
	rows, err := s.db.QueryContext(ctx,
		`SELECT dataset_key, record_key, payload FROM local_data_package_records`+where+
			` ORDER BY dataset_key ASC, record_key ASC LIMIT ?`, recordArgs...)
	if err != nil {
		return DataPackageRecordPage{}, fmt.Errorf("查询本地数据包记录失败: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item DataPackageRecordView
		if err := rows.Scan(&item.DatasetKey, &item.Key, &item.Payload); err != nil {
			return DataPackageRecordPage{}, fmt.Errorf("读取本地数据包记录失败: %w", err)
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return DataPackageRecordPage{}, fmt.Errorf("遍历本地数据包记录失败: %w", err)
	}
	return page, nil
}

// ListDataPackageHistory returns installation metadata newest first, with the
// integrity of every stored package re-verified from its original bytes.
// Packages are insert-only, so rowid breaks equal downloaded_at ties
// deterministically even when two downloads land in the same Windows clock
// tick; a random UUID tie-break could otherwise place the older package first.
func (s *Store) ListDataPackageHistory(ctx context.Context, limit int) ([]DataPackageHistoryItem, error) {
	if limit <= 0 {
		limit = DefaultDataPackageHistoryLimit
	}
	if limit > MaxDataPackageHistoryLimit {
		limit = MaxDataPackageHistoryLimit
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, schema_version, package_version, package_created_at, source_url, downloaded_at,
		        expected_sha256, original_sha256, raw_content, source_status, source, license,
		        dataset_count, record_count, is_active
		FROM local_data_packages ORDER BY downloaded_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询本地数据包历史失败: %w", err)
	}
	defer rows.Close()
	history := make([]DataPackageHistoryItem, 0, limit)
	for rows.Next() {
		var row dataPackageRow
		var isActive int
		if err := rows.Scan(
			&row.ID, &row.SchemaVersion, &row.PackageVersion, &row.PackageCreatedAt, &row.SourceURL, &row.DownloadedAt,
			&row.ExpectedSHA256, &row.OriginalSHA256, &row.RawContent, &row.SourceStatus, &row.Source, &row.License,
			&row.DatasetCount, &row.RecordCount, &isActive,
		); err != nil {
			return nil, fmt.Errorf("读取本地数据包历史失败: %w", err)
		}
		_, ok, message := row.recomputeIntegrity()
		integrity := "verified"
		if !ok {
			integrity = "invalid"
		}
		history = append(history, DataPackageHistoryItem{
			ID:               row.ID,
			PackageVersion:   row.PackageVersion,
			SchemaVersion:    row.SchemaVersion,
			SourceURL:        row.SourceURL,
			DownloadedAt:     row.DownloadedAt,
			PackageCreatedAt: row.PackageCreatedAt,
			ExpectedSHA256:   row.ExpectedSHA256,
			StoredSHA256:     row.OriginalSHA256,
			Integrity:        integrity,
			IntegrityMessage: message,
			IsActive:         isActive == 1,
			SourceStatus:     row.SourceStatus,
			Source:           row.Source,
			License:          row.License,
			RecordCount:      row.RecordCount,
			DatasetCount:     row.DatasetCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历本地数据包历史失败: %w", err)
	}
	return history, nil
}
