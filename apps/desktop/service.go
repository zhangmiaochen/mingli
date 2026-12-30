package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"mingli.local/platform/pkg/core/samplecalc"
)

const serviceOpTimeout = 5 * time.Second

// Status is the snapshot rendered by the R0 desktop dashboard.
type Status struct {
	AppVersion        string `json:"appVersion"`
	SchemaVersion     string `json:"schemaVersion"`
	AlgorithmVersion  string `json:"algorithmVersion"`
	RuleVersion       string `json:"ruleVersion"`
	LocalDatabasePath string `json:"localDatabasePath"`
	DiagnosticCount   int    `json:"diagnosticCount"`
	OfflineMode       bool   `json:"offlineMode"`
	LocalTime         string `json:"localTime"`
}

// PlatformService is the only Wails-bound service. It exposes three local
// operations and never opens a network listener or contacts a remote API.
type PlatformService struct {
	mu    sync.Mutex
	store *Store
}

// NewPlatformService returns a service whose SQLite handle is opened lazily.
// Open failure is therefore reported through Status/RecordCheck/ListChecks to
// the UI instead of crashing the window at startup; later calls retry.
func NewPlatformService() *PlatformService {
	return &PlatformService{}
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
// with the local diagnostic count. The algorithm/rule versions come from the
// shared mingli.local/platform/pkg/core/samplecalc package, proving the desktop
// app reuses the root Go core rather than duplicating version constants.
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
	return Status{
		AppVersion:        AppVersion,
		SchemaVersion:     SchemaVersion,
		AlgorithmVersion:  samplecalc.AlgorithmVersion,
		RuleVersion:       samplecalc.RuleVersion,
		LocalDatabasePath: store.Path(),
		DiagnosticCount:   count,
		OfflineMode:       true,
		LocalTime:         time.Now().Format(time.RFC3339),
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
