package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newR1TestService(t *testing.T) (*PlatformService, string) {
	t.Helper()
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "service", "desktop.db")
	t.Setenv("MINGLI_DESKTOP_DB", path)
	service := NewPlatformService()
	t.Cleanup(service.shutdown)
	absPath, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("filepath.Abs(%q): %v", path, err)
	}
	return service, absPath
}

func testPackageBytes(t *testing.T, version string) []byte {
	t.Helper()
	pkg := DataPackage{
		SchemaVersion:  DataPackageSchemaV1,
		PackageVersion: version,
		CreatedAt:      "2026-12-30T00:00:00Z",
		Source:         "合成测试来源（非真实资料）",
		License:        "CC0-1.0 合成测试许可",
		Datasets: []DataPackageDataset{
			{Key: "calendar-notes", Records: []DataPackageRecord{
				{Key: "note-001", Payload: json.RawMessage(`{"title":"合成资料一","tags":["a","b"]}`)},
				{Key: "note-002", Payload: json.RawMessage(`{"title":"合成资料二","count":2}`)},
			}},
			{Key: "glossary", Records: []DataPackageRecord{
				{Key: "term-001", Payload: json.RawMessage(`{"term":"合成术语","note":"仅用于本地数据包测试"}`)},
			}},
		},
		GoldenExamples: []json.RawMessage{
			json.RawMessage(`{"id":"金样例-1","expected":"合成"}`),
			json.RawMessage(`{"id":"金样例-2","expected":"合成"}`),
		},
	}
	raw, err := json.Marshal(pkg)
	if err != nil {
		t.Fatalf("marshal test package: %v", err)
	}
	return raw
}

func packageServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/package.json" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestParseDataPackageValidation(t *testing.T) {
	valid := testPackageBytes(t, "2026.12.30-test")
	pkg, err := parseDataPackage(valid)
	if err != nil {
		t.Fatalf("parseDataPackage(valid) error = %v", err)
	}
	if pkg.PackageVersion != "2026.12.30-test" || len(pkg.Datasets) != 2 || countPackageRecords(pkg) != 3 {
		t.Errorf("parsed package summary = %+v", pkg)
	}
	if len(pkg.GoldenExamples) != 2 {
		t.Errorf("golden examples = %d, want 2", len(pkg.GoldenExamples))
	}

	tooMany := make([]DataPackageRecord, 0, MaxDataPackageRecords+1)
	for i := 0; i < MaxDataPackageRecords+1; i++ {
		tooMany = append(tooMany, DataPackageRecord{Key: fmt.Sprintf("r-%05d", i), Payload: json.RawMessage(`{"n":1}`)})
	}
	tooManyRaw, err := json.Marshal(DataPackage{
		SchemaVersion: DataPackageSchemaV1, PackageVersion: "too-many", CreatedAt: "2026-12-30T00:00:00Z",
		Datasets: []DataPackageDataset{{Key: "big", Records: tooMany}},
	})
	if err != nil {
		t.Fatalf("marshal too-many package: %v", err)
	}

	cases := []struct {
		name    string
		raw     []byte
		wantSub string
	}{
		{name: "not json", raw: []byte(`{"schemaVersion":`), wantSub: "合法的 JSON"},
		{name: "empty object", raw: []byte(`{}`), wantSub: "不支持的数据包格式"},
		{name: "wrong schema string", raw: []byte(`{"schemaVersion":"mingli.data-package/v2","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}]}`), wantSub: "不支持的数据包格式"},
		{name: "numeric schema", raw: []byte(`{"schemaVersion":1,"packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}]}`), wantSub: "不支持的数据包格式"},
		{name: "missing package version", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}]}`), wantSub: "packageVersion"},
		{name: "bad createdAt", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"yesterday","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}]}`), wantSub: "createdAt"},
		{name: "no datasets", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[]}`), wantSub: "至少需要包含一个数据集"},
		{name: "empty dataset key", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"  ","records":[{"key":"r","payload":{}}]}]}`), wantSub: "数据集的 key"},
		{name: "duplicate dataset key", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r1","payload":{}}]},{"key":"d","records":[{"key":"r2","payload":{}}]}]}`), wantSub: "数据集 key 重复"},
		{name: "empty dataset records", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[]}]}`), wantSub: "不能为空"},
		{name: "empty record key", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"","payload":{}}]}]}`), wantSub: "记录 key"},
		{name: "duplicate record key", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}},{"key":"r","payload":{}}]}]}`), wantSub: "记录 key 重复"},
		{name: "invalid payload", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r"}]}]}`), wantSub: "payload 必须是合法 JSON"},
		{name: "invalid golden examples", raw: []byte(`{"schemaVersion":"mingli.data-package/v1","packageVersion":"1","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}],"goldenExamples":"not-an-array"}`), wantSub: "goldenExamples"},
		{name: "too many records", raw: tooManyRaw, wantSub: "记录数超过上限"},
		{name: "trailing garbage", raw: append(append([]byte{}, valid...), []byte(" trailing")...), wantSub: "合法的 JSON"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := parseDataPackage(tc.raw); err == nil {
				t.Fatalf("parseDataPackage(%s) succeeded, want error", tc.name)
			} else if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestNormalizePackageURLAndExpectedSHA(t *testing.T) {
	validURLs := map[string]string{
		"https://example.com/package.json":     "https://example.com/package.json",
		" http://127.0.0.1:8080/pkg.json?x=1 ": "http://127.0.0.1:8080/pkg.json?x=1",
		"HTTP://example.com/a/b.json#frag":     "http://example.com/a/b.json#frag",
	}
	for input, want := range validURLs {
		got, err := normalizePackageURL(input)
		if err != nil {
			t.Errorf("normalizePackageURL(%q) error = %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("normalizePackageURL(%q) = %q, want %q", input, got, want)
		}
	}
	invalidURLs := map[string]string{
		"":                                     "不能为空",
		"ftp://example.com/pkg.json":           "http/https",
		"file:///C:/Windows/pkg.json":          "http/https",
		"javascript:alert(1)":                  "http/https",
		"http://":                              "主机名",
		"https:///pkg.json":                    "主机名",
		"https://user:pass@example.com/p.json": "用户名或密码",
		"https://example.com/" + strings.Repeat("a", 2100): "2048",
	}
	for input, wantSub := range invalidURLs {
		if _, err := normalizePackageURL(input); err == nil {
			t.Errorf("normalizePackageURL(%q) succeeded, want error", input)
		} else if !strings.Contains(err.Error(), wantSub) {
			t.Errorf("normalizePackageURL(%q) error = %q, want substring %q", input, err.Error(), wantSub)
		}
	}

	validSHA := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789ABCDEF"
	got, err := normalizeExpectedSHA256("  " + validSHA + "  ")
	if err != nil {
		t.Fatalf("normalizeExpectedSHA256(valid) error = %v", err)
	}
	if got != strings.ToLower(validSHA) {
		t.Errorf("normalized SHA = %q, want lowercase", got)
	}
	for _, bad := range []string{"", "abc", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("g", 64)} {
		if _, err := normalizeExpectedSHA256(bad); err == nil {
			t.Errorf("normalizeExpectedSHA256(%q) succeeded, want error", bad)
		}
	}
}

func TestDownloadDataPackageSuccessAndOfflineQuery(t *testing.T) {
	service, _ := newR1TestService(t)
	raw := testPackageBytes(t, "2026.12.30-r1-test")
	expected := sha256Hex(raw)
	server := packageServer(t, raw)
	url := server.URL + "/package.json"

	before, err := service.GetDataPackageStatus()
	if err != nil {
		t.Fatalf("GetDataPackageStatus() before download error = %v", err)
	}
	if before.Installed || before.Integrity != "none" || before.RecordCount != 0 {
		t.Errorf("status before download = %+v", before)
	}

	status, err := service.DownloadDataPackage(url, expected)
	if err != nil {
		t.Fatalf("DownloadDataPackage() error = %v", err)
	}
	if !status.Installed || status.PackageVersion != "2026.12.30-r1-test" || status.Integrity != "verified" {
		t.Errorf("status after download = %+v", status)
	}
	if status.RecordCount != 3 || status.DatasetCount != 2 || len(status.Datasets) != 2 {
		t.Errorf("package counts = %+v", status)
	}
	if status.SourceStatus != dataPackageSourceStatus || !strings.Contains(status.SourceLabel, "本地") || !strings.Contains(status.SourceLabel, "非云同步") {
		t.Errorf("source status label = %q / %q", status.SourceStatus, status.SourceLabel)
	}
	if status.SourceURL != url || status.ExpectedSHA256 != expected || status.StoredSHA256 != expected || status.RecomputedSHA256 != expected {
		t.Errorf("package provenance = %+v", status)
	}
	if status.Source != "合成测试来源（非真实资料）" || status.License != "CC0-1.0 合成测试许可" || status.GoldenExampleCount != 2 {
		t.Errorf("package metadata = %+v", status)
	}
	if status.SchemaVersion != DataPackageSchemaV1 || status.PackageCreatedAt != "2026-12-30T00:00:00Z" {
		t.Errorf("package schema/createdAt = %q / %q", status.SchemaVersion, status.PackageCreatedAt)
	}
	if _, err := time.Parse(time.RFC3339Nano, status.DownloadedAt); err != nil {
		t.Errorf("downloadedAt %q is not RFC3339: %v", status.DownloadedAt, err)
	}
	datasetCounts := map[string]int{}
	for _, dataset := range status.Datasets {
		datasetCounts[dataset.Key] = dataset.RecordCount
	}
	if datasetCounts["calendar-notes"] != 2 || datasetCounts["glossary"] != 1 {
		t.Errorf("dataset counts = %+v", datasetCounts)
	}

	page, err := service.ListDataPackageRecords(DataPackageQuery{})
	if err != nil {
		t.Fatalf("ListDataPackageRecords(all) error = %v", err)
	}
	if page.PackageVersion != "2026.12.30-r1-test" || page.Total != 3 || len(page.Items) != 3 {
		t.Errorf("record page = %+v", page)
	}
	if page.Items[0].DatasetKey != "calendar-notes" || page.Items[0].Key != "note-001" || !json.Valid([]byte(page.Items[0].Payload)) {
		t.Errorf("first record = %+v", page.Items[0])
	}
	if len(page.Datasets) != 2 {
		t.Errorf("page datasets = %+v", page.Datasets)
	}
	byDataset, err := service.ListDataPackageRecords(DataPackageQuery{DatasetKey: "glossary"})
	if err != nil {
		t.Fatalf("ListDataPackageRecords(dataset) error = %v", err)
	}
	if byDataset.Total != 1 || len(byDataset.Items) != 1 || byDataset.Items[0].Key != "term-001" {
		t.Errorf("dataset filter page = %+v", byDataset)
	}
	byKey, err := service.ListDataPackageRecords(DataPackageQuery{KeyQuery: "002"})
	if err != nil {
		t.Fatalf("ListDataPackageRecords(key query) error = %v", err)
	}
	if byKey.Total != 1 || len(byKey.Items) != 1 || byKey.Items[0].Key != "note-002" {
		t.Errorf("key query page = %+v", byKey)
	}
	limited, err := service.ListDataPackageRecords(DataPackageQuery{Limit: 1})
	if err != nil {
		t.Fatalf("ListDataPackageRecords(limit) error = %v", err)
	}
	if limited.Total != 3 || len(limited.Items) != 1 || limited.Limit != 1 {
		t.Errorf("limit page = %+v", limited)
	}
	if _, err := service.ListDataPackageRecords(DataPackageQuery{DatasetKey: "missing"}); err == nil {
		t.Error("ListDataPackageRecords(missing dataset) succeeded, want error")
	} else if !strings.Contains(err.Error(), "数据集不存在") {
		t.Errorf("missing dataset error = %q", err.Error())
	}

	history, err := service.ListDataPackageHistory(0)
	if err != nil {
		t.Fatalf("ListDataPackageHistory() error = %v", err)
	}
	if len(history) != 1 || !history[0].IsActive || history[0].Integrity != "verified" || history[0].PackageVersion != "2026.12.30-r1-test" {
		t.Errorf("history = %+v", history)
	}

	// Raw bytes and clear provenance columns are persisted as required.
	store, err := service.ensureStore()
	if err != nil {
		t.Fatalf("ensureStore() error = %v", err)
	}
	ctx := testContext(t)
	var rawBLOB []byte
	var storedSHA, storedExpected, storedVersion, storedURL, sourceStatus string
	var downloadedAt string
	if err := store.db.QueryRowContext(ctx,
		`SELECT raw_content, original_sha256, expected_sha256, package_version, source_url, source_status, downloaded_at
		 FROM local_data_packages WHERE is_active = 1`,
	).Scan(&rawBLOB, &storedSHA, &storedExpected, &storedVersion, &storedURL, &sourceStatus, &downloadedAt); err != nil {
		t.Fatalf("read stored package row: %v", err)
	}
	if !bytes.Equal(rawBLOB, raw) {
		t.Errorf("stored raw_content differs from downloaded bytes (%d vs %d bytes)", len(rawBLOB), len(raw))
	}
	if storedSHA != expected || storedExpected != expected || storedVersion != "2026.12.30-r1-test" ||
		storedURL != url || sourceStatus != dataPackageSourceStatus || downloadedAt != status.DownloadedAt {
		t.Errorf("stored package columns = %q/%q/%q/%q/%q/%q", storedSHA, storedExpected, storedVersion, storedURL, sourceStatus, downloadedAt)
	}

	// The package must stay usable offline after the server is gone.
	server.Close()
	offlineStatus, err := service.Status()
	if err != nil {
		t.Fatalf("Status() offline error = %v", err)
	}
	if !offlineStatus.DataPackage.Installed || offlineStatus.DataPackage.Integrity != "verified" || offlineStatus.DataPackage.PackageVersion != "2026.12.30-r1-test" {
		t.Errorf("offline status data package = %+v", offlineStatus.DataPackage)
	}
	if offlineStatus.ProfileCount != 0 || offlineStatus.CalendarRecordCount != 0 || offlineStatus.VerificationRunCount != 0 || offlineStatus.DiagnosticCount != 0 {
		t.Errorf("offline status counts = %+v", offlineStatus)
	}
	offlinePage, err := service.ListDataPackageRecords(DataPackageQuery{})
	if err != nil {
		t.Fatalf("ListDataPackageRecords() offline error = %v", err)
	}
	if offlinePage.Total != 3 {
		t.Errorf("offline record total = %d, want 3", offlinePage.Total)
	}
}

func TestDownloadFailureLeavesExistingPackageUntouched(t *testing.T) {
	service, _ := newR1TestService(t)
	rawV1 := testPackageBytes(t, "v1-stable")
	shaV1 := sha256Hex(rawV1)
	serverV1 := packageServer(t, rawV1)
	if _, err := service.DownloadDataPackage(serverV1.URL+"/package.json", shaV1); err != nil {
		t.Fatalf("seed DownloadDataPackage() error = %v", err)
	}

	originalTimeout := service.downloadTimeout
	originalMaxBytes := service.maxDownloadBytes
	t.Cleanup(func() {
		service.downloadTimeout = originalTimeout
		service.maxDownloadBytes = originalMaxBytes
	})

	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(slowServer.Close)

	invalidJSON := []byte(`{"schemaVersion":`)
	unsupported := []byte(`{"schemaVersion":"mingli.data-package/v9","packageVersion":"x","createdAt":"2026-12-30T00:00:00Z","datasets":[{"key":"d","records":[{"key":"r","payload":{}}]}]}`)
	tooLargeBody := append(testPackageBytes(t, "too-large"), bytes.Repeat([]byte(" "), 1024)...)

	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "synthetic upstream failure", http.StatusInternalServerError)
	}))
	t.Cleanup(errorServer.Close)
	jsonServer := packageServer(t, invalidJSON)
	schemaServer := packageServer(t, unsupported)
	largeServer := packageServer(t, tooLargeBody)
	closedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := closedServer.URL + "/package.json"
	closedServer.Close()

	cases := []struct {
		name    string
		setup   func()
		url     string
		sha     string
		wantSub string
	}{
		{name: "hash mismatch", url: serverV1.URL + "/package.json", sha: strings.Repeat("0", 64), wantSub: "SHA-256 校验失败"},
		{name: "network error", url: closedURL, sha: strings.Repeat("0", 64), wantSub: "网络错误"},
		{name: "timeout", setup: func() { service.downloadTimeout = 150 * time.Millisecond }, url: slowServer.URL + "/package.json", sha: strings.Repeat("0", 64), wantSub: "超时"},
		{name: "oversize", setup: func() { service.maxDownloadBytes = 1024 }, url: largeServer.URL + "/package.json", sha: sha256Hex(tooLargeBody), wantSub: "大小超过上限"},
		{name: "invalid json", url: jsonServer.URL + "/package.json", sha: sha256Hex(invalidJSON), wantSub: "合法的 JSON"},
		{name: "unsupported schema", url: schemaServer.URL + "/package.json", sha: sha256Hex(unsupported), wantSub: "不支持的数据包格式"},
		{name: "http 500", url: errorServer.URL + "/package.json", sha: strings.Repeat("0", 64), wantSub: "HTTP 500"},
		{name: "empty url", url: "   ", sha: shaV1, wantSub: "URL 不能为空"},
		{name: "non http scheme", url: "file:///C:/synthetic/package.json", sha: shaV1, wantSub: "http/https"},
		{name: "credentials in url", url: "https://user:secret@example.com/package.json", sha: shaV1, wantSub: "用户名或密码"},
		{name: "empty sha", url: serverV1.URL + "/package.json", sha: " ", wantSub: "SHA-256 校验值不能为空"},
		{name: "bad sha", url: serverV1.URL + "/package.json", sha: "not-a-sha", wantSub: "64 位十六进制"},
		{name: "missing endpoint 404", url: serverV1.URL + "/missing.json", sha: shaV1, wantSub: "HTTP 404"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service.downloadTimeout = originalTimeout
			service.maxDownloadBytes = originalMaxBytes
			if tc.setup != nil {
				tc.setup()
			}
			status, err := service.DownloadDataPackage(tc.url, tc.sha)
			if err == nil {
				t.Fatalf("DownloadDataPackage(%s) succeeded: %+v", tc.name, status)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}

			current, statusErr := service.GetDataPackageStatus()
			if statusErr != nil {
				t.Fatalf("GetDataPackageStatus() error = %v", statusErr)
			}
			if !current.Installed || current.PackageVersion != "v1-stable" || current.Integrity != "verified" || current.RecordCount != 3 {
				t.Errorf("failed download changed the active package: %+v", current)
			}
			history, historyErr := service.ListDataPackageHistory(0)
			if historyErr != nil {
				t.Fatalf("ListDataPackageHistory() error = %v", historyErr)
			}
			if len(history) != 1 {
				t.Errorf("failed download added %d history rows, want 1 total", len(history))
			}
		})
	}
}

func TestDataPackageVersioningKeepsHistoryAndOnlyServesActive(t *testing.T) {
	service, _ := newR1TestService(t)
	store, err := service.ensureStore()
	if err != nil {
		t.Fatalf("ensureStore() error = %v", err)
	}
	// Two downloads inside the same clock tick must still order newest first;
	// this used to fall back to a random UUID tie-break and flake.
	fixed := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return fixed }
	rawV1 := testPackageBytes(t, "v1")
	rawV2 := bytes.Replace(testPackageBytes(t, "v2"), []byte("合成资料一"), []byte("合成资料一-v2"), 1)
	serverV1 := packageServer(t, rawV1)
	serverV2 := packageServer(t, rawV2)
	if _, err := service.DownloadDataPackage(serverV1.URL+"/package.json", sha256Hex(rawV1)); err != nil {
		t.Fatalf("download v1 error = %v", err)
	}
	status, err := service.DownloadDataPackage(serverV2.URL+"/package.json", sha256Hex(rawV2))
	if err != nil {
		t.Fatalf("download v2 error = %v", err)
	}
	if status.PackageVersion != "v2" || status.Integrity != "verified" || status.RecordCount != 3 {
		t.Errorf("status after v2 = %+v", status)
	}
	history, err := service.ListDataPackageHistory(0)
	if err != nil {
		t.Fatalf("ListDataPackageHistory() error = %v", err)
	}
	if len(history) != 2 {
		t.Fatalf("history length = %d, want 2", len(history))
	}
	if history[0].PackageVersion != "v2" || !history[0].IsActive || history[0].Integrity != "verified" {
		t.Errorf("history[0] = %+v", history[0])
	}
	if history[1].PackageVersion != "v1" || history[1].IsActive || history[1].Integrity != "verified" {
		t.Errorf("history[1] = %+v", history[1])
	}
	page, err := service.ListDataPackageRecords(DataPackageQuery{})
	if err != nil {
		t.Fatalf("ListDataPackageRecords() error = %v", err)
	}
	if !strings.Contains(page.Items[0].Payload, "合成资料一-v2") {
		t.Errorf("active records are not from v2: %q", page.Items[0].Payload)
	}
	for _, item := range page.Items {
		if strings.Contains(item.Payload, "合成资料一\"") {
			t.Errorf("v1 payload leaked into active v2 records: %q", item.Payload)
		}
	}

	// A failed upgrade must leave v2 active and history unchanged.
	serverV3 := packageServer(t, testPackageBytes(t, "v3"))
	if _, err := service.DownloadDataPackage(serverV3.URL+"/package.json", strings.Repeat("0", 64)); err == nil {
		t.Fatal("failed v3 download succeeded")
	}
	current, err := service.GetDataPackageStatus()
	if err != nil {
		t.Fatalf("GetDataPackageStatus() error = %v", err)
	}
	if current.PackageVersion != "v2" || current.Integrity != "verified" {
		t.Errorf("active package after failed v3 = %+v", current)
	}
	history, err = service.ListDataPackageHistory(0)
	if err != nil {
		t.Fatalf("ListDataPackageHistory() after failed v3 error = %v", err)
	}
	if len(history) != 2 {
		t.Errorf("history length after failed v3 = %d, want 2", len(history))
	}
}

func TestColdStartIntegrityVerification(t *testing.T) {
	useTestEncryptionKey(t)
	path := filepath.Join(t.TempDir(), "coldstart", "desktop.db")
	store, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() error = %v", err)
	}
	ctx := testContext(t)
	raw := testPackageBytes(t, "cold-start-v1")
	pkg, err := parseDataPackage(raw)
	if err != nil {
		t.Fatalf("parseDataPackage() error = %v", err)
	}
	sha := sha256Hex(raw)
	if err := store.InstallDataPackage(ctx, pkg, raw, "https://example.invalid/package.json", sha, sha); err != nil {
		t.Fatalf("InstallDataPackage() error = %v", err)
	}
	if !store.openPackage.Checked || !store.openPackage.OK {
		t.Errorf("openPackage after install = %+v", store.openPackage)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Clean cold start: the re-hash succeeds and Status reports verified.
	clean, err := OpenStore(path)
	if err != nil {
		t.Fatalf("clean reopen OpenStore() error = %v", err)
	}
	if !clean.openPackage.Checked || !clean.openPackage.OK || clean.openPackage.PackageID == "" {
		t.Errorf("clean cold-start package check = %+v", clean.openPackage)
	}
	status, err := clean.DataPackageStatus(ctx)
	if err != nil {
		t.Fatalf("DataPackageStatus() clean error = %v", err)
	}
	if !status.Installed || status.Integrity != "verified" || status.PackageVersion != "cold-start-v1" {
		t.Errorf("clean status = %+v", status)
	}
	if err := clean.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Tamper with the stored original bytes while the app is closed.
	db := rawSQLiteHandle(t, path)
	var stored []byte
	if err := db.QueryRow(`SELECT raw_content FROM local_data_packages WHERE is_active = 1`).Scan(&stored); err != nil {
		t.Fatalf("read raw_content: %v", err)
	}
	tampered := append(append([]byte{}, stored...), 'X')
	if _, err := db.Exec(`UPDATE local_data_packages SET raw_content = ? WHERE is_active = 1`, tampered); err != nil {
		t.Fatalf("tamper raw_content: %v", err)
	}
	_ = db.Close()

	reopened, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() after tamper error = %v (the database must still open)", err)
	}
	if !reopened.openPackage.Checked || reopened.openPackage.OK {
		t.Errorf("cold-start check did not detect tampering: %+v", reopened.openPackage)
	}
	if !strings.Contains(reopened.openPackage.Reason, "SHA-256") {
		t.Errorf("cold-start reason = %q, want SHA-256 mismatch", reopened.openPackage.Reason)
	}
	badStatus, err := reopened.DataPackageStatus(ctx)
	if err != nil {
		t.Fatalf("DataPackageStatus() tampered error = %v", err)
	}
	if badStatus.Integrity != "invalid" || badStatus.PackageVersion != "cold-start-v1" ||
		!strings.Contains(badStatus.IntegrityMessage, "SHA-256") {
		t.Errorf("tampered status = %+v", badStatus)
	}
	if _, err := reopened.ListDataPackageRecords(ctx, DataPackageQuery{}); !errors.Is(err, ErrDataPackageIntegrity) {
		t.Errorf("ListDataPackageRecords() on tampered package error = %v, want ErrDataPackageIntegrity", err)
	}
	history, err := reopened.ListDataPackageHistory(ctx, 0)
	if err != nil {
		t.Fatalf("ListDataPackageHistory() tampered error = %v", err)
	}
	if len(history) != 1 || history[0].Integrity != "invalid" || !strings.Contains(history[0].IntegrityMessage, "SHA-256") {
		t.Errorf("tampered history = %+v", history)
	}

	// A database helper Status-equivalent call also reports invalid; the
	// service layer is covered in the service test.
	if err := reopened.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	// Tampering only with the recorded expected hash must also be detected.
	db = rawSQLiteHandle(t, path)
	if _, err := db.Exec(`UPDATE local_data_packages SET expected_sha256 = ? WHERE is_active = 1`, strings.Repeat("f", 64)); err != nil {
		t.Fatalf("tamper expected_sha256: %v", err)
	}
	if _, err := db.Exec(`UPDATE local_data_packages SET raw_content = ? WHERE is_active = 1`, stored); err != nil {
		t.Fatalf("restore raw_content: %v", err)
	}
	_ = db.Close()
	reopenedAgain, err := OpenStore(path)
	if err != nil {
		t.Fatalf("OpenStore() after expected-hash tamper error = %v", err)
	}
	defer reopenedAgain.Close()
	if reopenedAgain.openPackage.OK {
		t.Errorf("expected-hash tampering was not detected: %+v", reopenedAgain.openPackage)
	}
	statusAgain, err := reopenedAgain.DataPackageStatus(ctx)
	if err != nil {
		t.Fatalf("DataPackageStatus() after expected-hash tamper error = %v", err)
	}
	if statusAgain.Integrity != "invalid" || !strings.Contains(statusAgain.IntegrityMessage, "期望校验值") {
		t.Errorf("status after expected-hash tamper = %+v", statusAgain)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestOfflineOperationsNeverTouchTheNetwork(t *testing.T) {
	service, _ := newR1TestService(t)
	var calls int32
	service.downloadClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		atomic.AddInt32(&calls, 1)
		return nil, errors.New("network disabled in offline test")
	})}

	profile, err := service.CreateProfile(validProfileInput(), validBirthInput())
	if err != nil {
		t.Fatalf("CreateProfile() error = %v", err)
	}
	if _, err := service.ConvertCalendar(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai")); err != nil {
		t.Fatalf("ConvertCalendar() error = %v", err)
	}
	if _, err := service.SaveCalendarRecord(exactCalendarInput(2024, 2, 10, "08:30", "Asia/Shanghai"), profile.ID); err != nil {
		t.Fatalf("SaveCalendarRecord() error = %v", err)
	}
	run, err := service.RunOfflineVerification()
	if err != nil {
		t.Fatalf("RunOfflineVerification() error = %v", err)
	}
	if !run.Passed || run.FailedCount != 0 || run.Total == 0 {
		t.Errorf("offline verification run = %+v", run)
	}
	if _, err := service.ListVerificationRuns(5); err != nil {
		t.Fatalf("ListVerificationRuns() error = %v", err)
	}
	if _, err := service.ListProfiles(); err != nil {
		t.Fatalf("ListProfiles() error = %v", err)
	}
	if _, err := service.ListCalendarRecords(CalendarRecordQuery{}); err != nil {
		t.Fatalf("ListCalendarRecords() error = %v", err)
	}
	if _, err := service.GetDataPackageStatus(); err != nil {
		t.Fatalf("GetDataPackageStatus() error = %v", err)
	}
	if _, err := service.ListDataPackageRecords(DataPackageQuery{}); !errors.Is(err, ErrNoDataPackage) {
		t.Errorf("ListDataPackageRecords() without a package error = %v, want ErrNoDataPackage", err)
	}
	if _, err := service.Status(); err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 0 {
		t.Errorf("offline operations made %d network request(s), want 0", got)
	}
}

func TestDownloadDataPackageRequiresNoFakeDefaults(t *testing.T) {
	service, _ := newR1TestService(t)
	if _, err := service.DownloadDataPackage("", ""); err == nil {
		t.Fatal("DownloadDataPackage(empty, empty) succeeded, want validation error")
	} else if !strings.Contains(err.Error(), "URL 不能为空") {
		t.Errorf("empty download error = %q, want URL validation", err.Error())
	}
	if _, err := service.DownloadDataPackage("https://example.invalid/package.json", ""); err == nil {
		t.Fatal("DownloadDataPackage(empty sha) succeeded, want validation error")
	} else if !strings.Contains(err.Error(), "SHA-256 校验值不能为空") {
		t.Errorf("empty sha error = %q", err.Error())
	}
	status, err := service.GetDataPackageStatus()
	if err != nil {
		t.Fatalf("GetDataPackageStatus() error = %v", err)
	}
	if status.Installed {
		t.Errorf("validation failures installed a package: %+v", status)
	}
}
