package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

const (
	serviceOpTimeout    = 5 * time.Second
	installOpTimeout    = 30 * time.Second
	downloadURLMaxRunes = 2048
)

// Status is the snapshot rendered by the R1 desktop dashboard. The original
// R0 fields (appVersion, schemaVersion, samplecalc versions, database path,
// diagnostic count, offline flag, local time) are preserved; R1 adds local
// data counts, calendar core versions, the device-key source and the state of
// the locally downloaded data package. No key material is ever included.
type Status struct {
	AppVersion               string            `json:"appVersion"`
	SchemaVersion            string            `json:"schemaVersion"`
	AlgorithmVersion         string            `json:"algorithmVersion"`
	RuleVersion              string            `json:"ruleVersion"`
	CalendarAlgorithmVersion string            `json:"calendarAlgorithmVersion"`
	CalendarRuleVersion      string            `json:"calendarRuleVersion"`
	CalendarLibrary          string            `json:"calendarLibrary"`
	CalendarTimezoneData     string            `json:"calendarTimezoneData"`
	LocalDatabasePath        string            `json:"localDatabasePath"`
	DiagnosticCount          int               `json:"diagnosticCount"`
	OfflineMode              bool              `json:"offlineMode"`
	LocalTime                string            `json:"localTime"`
	ProfileCount             int               `json:"profileCount"`
	CalendarRecordCount      int               `json:"calendarRecordCount"`
	VerificationRunCount     int               `json:"verificationRunCount"`
	EncryptionKeySource      string            `json:"encryptionKeySource"`
	DataPackage              DataPackageStatus `json:"dataPackage"`
}

// PlatformService is the only Wails-bound service. R0 diagnostic methods are
// preserved; R1 adds encrypted local profiles, offline calendar snapshots,
// offline verification runs and a locally downloaded, SHA-256-verified data
// package. The only method that touches the network is DownloadDataPackage
// (and only for the user-supplied http/https URL); it never opens a listener,
// uploads data, or contacts a cloud API.
type PlatformService struct {
	mu    sync.Mutex
	store *Store

	// Download knobs. Defaults are production values; tests may override them
	// to exercise timeout and size limits without waiting or allocating 8 MiB.
	downloadClient   *http.Client
	downloadTimeout  time.Duration
	maxDownloadBytes int64
}

// NewPlatformService returns a service whose SQLite handle is opened lazily.
// Open failure is therefore reported through Status and every data method to
// the UI instead of crashing the window at startup; later calls retry.
func NewPlatformService() *PlatformService {
	return &PlatformService{
		downloadClient:   newDefaultDownloadClient(),
		downloadTimeout:  DefaultDownloadTimeout,
		maxDownloadBytes: MaxDataPackageBytes,
	}
}

// prepare opens the local database eagerly during application startup so the
// first UI call does not pay for migration. Failure is non-fatal: the UI shows
// the connection error and retries on demand.
func (s *PlatformService) prepare() error {
	_, err := s.ensureStore()
	return err
}

// shutdown closes the local database when the application exits.
func (s *PlatformService) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store != nil {
		_ = s.store.Close()
		s.store = nil
	}
}

func (s *PlatformService) ensureStore() (*Store, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.store != nil {
		return s.store, nil
	}
	path, err := DefaultDatabasePath()
	if err != nil {
		return nil, fmt.Errorf("本地数据库不可用: %w", err)
	}
	store, err := OpenStore(path)
	if err != nil {
		return nil, fmt.Errorf("本地数据库不可用: %w", err)
	}
	s.store = store
	return store, nil
}

// Status reports application, schema and Go core version information together
// with local data counts. The samplecalc versions prove the R0 core is still
// reused; the calendar versions come from pkg/core/calendar. The data package
// state is re-verified from its original bytes on every call.
func (s *PlatformService) Status() (Status, error) {
	store, err := s.ensureStore()
	if err != nil {
		return Status{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	count, err := store.CountChecks(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("读取本地状态失败: %w", err)
	}
	profiles, err := store.countLocalProfiles(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("读取本地状态失败: %w", err)
	}
	calendarRecords, err := store.countCalendarRecords(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("读取本地状态失败: %w", err)
	}
	verificationRuns, err := store.countVerificationRuns(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("读取本地状态失败: %w", err)
	}
	packageStatus, err := store.DataPackageStatus(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("读取本地数据包状态失败: %w", err)
	}
	return Status{
		AppVersion:               AppVersion,
		SchemaVersion:            SchemaVersion,
		AlgorithmVersion:         samplecalc.AlgorithmVersion,
		RuleVersion:              samplecalc.RuleVersion,
		CalendarAlgorithmVersion: calendar.AlgorithmVersion,
		CalendarRuleVersion:      calendar.RuleVersion,
		CalendarLibrary:          calendar.LibraryVersion,
		CalendarTimezoneData:     calendar.TimezoneSource,
		LocalDatabasePath:        store.Path(),
		DiagnosticCount:          count,
		OfflineMode:              true,
		LocalTime:                time.Now().Format(time.RFC3339),
		ProfileCount:             profiles,
		CalendarRecordCount:      calendarRecords,
		VerificationRunCount:     verificationRuns,
		EncryptionKeySource:      store.EncryptionKeySource(),
		DataPackage:              packageStatus,
	}, nil
}

// RecordCheck stores one trimmed diagnostic note (1..80 runes) in local
// SQLite. Input validation failures are returned as user-readable errors.
func (s *PlatformService) RecordCheck(note string) (CheckRecord, error) {
	store, err := s.ensureStore()
	if err != nil {
		return CheckRecord{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	record, err := store.RecordCheck(ctx, note)
	if err != nil {
		if errors.Is(err, ErrNoteEmpty) || errors.Is(err, ErrNoteTooLong) {
			return CheckRecord{}, err
		}
		return CheckRecord{}, fmt.Errorf("写入本地诊断记录失败: %w", err)
	}
	return record, nil
}

// ListChecks returns up to limit records, newest first. A non-positive limit
// defaults to 50 and anything above 50 is capped.
func (s *PlatformService) ListChecks(limit int) ([]CheckRecord, error) {
	store, err := s.ensureStore()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	records, err := store.ListChecks(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("读取本地诊断记录失败: %w", err)
	}
	return records, nil
}

// CreateProfile validates the profile and its first birth version, encrypts
// both payloads with AES-256-GCM (AAD bound to each record id) and stores them
// atomically in local SQLite.
func (s *PlatformService) CreateProfile(input ProfileInput, birth BirthInput) (ProfileDetail, error) {
	store, err := s.ensureStore()
	if err != nil {
		return ProfileDetail{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.CreateProfile(ctx, input, birth)
}

// ListProfiles decrypts the local profiles for display. A wrong device key or
// tampered row fails the whole call.
func (s *PlatformService) ListProfiles() ([]ProfileSummary, error) {
	store, err := s.ensureStore()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.ListProfiles(ctx)
}

// GetProfile returns a profile with all immutable birth versions.
func (s *PlatformService) GetProfile(profileID string) (ProfileDetail, error) {
	store, err := s.ensureStore()
	if err != nil {
		return ProfileDetail{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.GetProfile(ctx, profileID)
}

// DeleteProfile removes a profile and cascades its birth versions and
// associated calendar records.
func (s *PlatformService) DeleteProfile(profileID string) error {
	store, err := s.ensureStore()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.DeleteProfile(ctx, profileID)
}

// AddBirthVersion appends an immutable birth-information version.
func (s *PlatformService) AddBirthVersion(profileID string, birth BirthInput) (BirthVersion, error) {
	store, err := s.ensureStore()
	if err != nil {
		return BirthVersion{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.AddBirthVersion(ctx, profileID, birth)
}

// ConvertCalendar is the pure offline conversion used for previews. It calls
// pkg/core/calendar directly; no database, network or AI is involved.
func (s *PlatformService) ConvertCalendar(input calendar.Input) (calendar.Result, error) {
	return calendar.Convert(input)
}

// SaveCalendarRecord converts the input and stores an immutable encrypted
// snapshot. The saved result never changes when rules or libraries upgrade.
func (s *PlatformService) SaveCalendarRecord(input calendar.Input, profileID string) (CalendarRecord, error) {
	store, err := s.ensureStore()
	if err != nil {
		return CalendarRecord{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.SaveCalendarRecord(ctx, input, profileID)
}

// ListCalendarRecords filters decrypted calendar summaries by profile and/or
// creation time and resolved local date.
func (s *PlatformService) ListCalendarRecords(query CalendarRecordQuery) ([]CalendarRecordSummary, error) {
	store, err := s.ensureStore()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return store.ListCalendarRecords(ctx, query)
}

// GetCalendarRecord returns a stored snapshot exactly as saved.
func (s *PlatformService) GetCalendarRecord(id string) (CalendarRecord, error) {
	store, err := s.ensureStore()
	if err != nil {
		return CalendarRecord{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.GetCalendarRecord(ctx, id)
}

// RunOfflineVerification executes the built-in golden suite and persists it.
// It works with the network disabled and never contacts a remote service.
func (s *PlatformService) RunOfflineVerification() (VerificationRun, error) {
	store, err := s.ensureStore()
	if err != nil {
		return VerificationRun{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return store.RunOfflineVerification(ctx)
}

// ListVerificationRuns returns persisted offline verification runs newest
// first (default 10, max 50).
func (s *PlatformService) ListVerificationRuns(limit int) ([]VerificationRun, error) {
	store, err := s.ensureStore()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.ListVerificationRuns(ctx, limit)
}

// GetDataPackageStatus reports the active local data package and its live
// integrity state. It performs no network access.
func (s *PlatformService) GetDataPackageStatus() (DataPackageStatus, error) {
	store, err := s.ensureStore()
	if err != nil {
		return DataPackageStatus{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceOpTimeout)
	defer cancel()
	return store.DataPackageStatus(ctx)
}

// DownloadDataPackage downloads a local data package from a user-supplied
// http/https URL, verifies its SHA-256 against expectedSHA256, validates the
// JSON document and only then installs it in one transaction. Any failure
// (network, timeout, size, checksum, JSON, schema) leaves the previously
// installed package untouched. This is a local download, not cloud sync.
func (s *PlatformService) DownloadDataPackage(rawURL string, expectedSHA256 string) (DataPackageStatus, error) {
	store, err := s.ensureStore()
	if err != nil {
		return DataPackageStatus{}, err
	}
	normalizedURL, err := normalizePackageURL(rawURL)
	if err != nil {
		return DataPackageStatus{}, err
	}
	expected, err := normalizeExpectedSHA256(expectedSHA256)
	if err != nil {
		return DataPackageStatus{}, err
	}

	timeout := s.downloadTimeout
	if timeout <= 0 {
		timeout = DefaultDownloadTimeout
	}
	maxBytes := s.maxDownloadBytes
	if maxBytes <= 0 {
		maxBytes = MaxDataPackageBytes
	}
	client := s.downloadClient
	if client == nil {
		client = newDefaultDownloadClient()
	}

	downloadCtx, cancelDownload := context.WithTimeout(context.Background(), timeout)
	defer cancelDownload()
	raw, err := fetchDataPackage(downloadCtx, client, normalizedURL, maxBytes)
	if err != nil {
		return DataPackageStatus{}, err
	}

	actual := sha256Hex(raw)
	if actual != expected {
		return DataPackageStatus{}, inputError("数据包 SHA-256 校验失败：期望 %s，实际 %s；未写入本地数据包", expected, actual)
	}
	pkg, err := parseDataPackage(raw)
	if err != nil {
		return DataPackageStatus{}, err
	}
	// Defense in depth: make sure the parsed document still hashes to the
	// exact bytes that were verified (parseDataPackage never mutates raw).
	if sha256Hex(raw) != expected {
		return DataPackageStatus{}, inputError("数据包校验状态异常，已拒绝写入本地数据包")
	}

	installCtx, cancelInstall := context.WithTimeout(context.Background(), installOpTimeout)
	defer cancelInstall()
	if err := store.InstallDataPackage(installCtx, pkg, raw, normalizedURL, expected, actual); err != nil {
		return DataPackageStatus{}, fmt.Errorf("写入本地数据包失败: %w", err)
	}
	return store.DataPackageStatus(installCtx)
}

// ListDataPackageRecords queries records of the active local data package
// offline. An invalid package is refused rather than served.
func (s *PlatformService) ListDataPackageRecords(query DataPackageQuery) (DataPackageRecordPage, error) {
	store, err := s.ensureStore()
	if err != nil {
		return DataPackageRecordPage{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return store.ListDataPackageRecords(ctx, query)
}

// ListDataPackageHistory lists previous local package installations (audit
// trail; R1 switches the active package only through a successful download).
func (s *PlatformService) ListDataPackageHistory(limit int) ([]DataPackageHistoryItem, error) {
	store, err := s.ensureStore()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return store.ListDataPackageHistory(ctx, limit)
}
