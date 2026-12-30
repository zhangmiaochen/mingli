// Command dbbackup creates and verifies a consistent SQLite snapshot for R0
// backup/restore drills. PostgreSQL backup remains environment-specific until
// OPEN-12 is confirmed.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"mingli.local/platform/internal/infrastructure/database"
)

type report struct {
	Source          string `json:"source"`
	Target          string `json:"target"`
	Integrity       string `json:"integrity"`
	UserTables      int    `json:"userTables"`
	VerifiedAt      string `json:"verifiedAt"`
	TargetSizeBytes int64  `json:"targetSizeBytes"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "dbbackup:", err)
		os.Exit(1)
	}
}

func run() error {
	var source, target string
	flag.StringVar(&source, "source", "", "existing SQLite database path")
	flag.StringVar(&target, "target", "", "new snapshot path (must not exist)")
	flag.Parse()
	if source == "" || target == "" {
		return errors.New("-source and -target are required")
	}
	sourceAbs, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	targetAbs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if _, err := os.Stat(sourceAbs); err != nil {
		return fmt.Errorf("source database: %w", err)
	}
	if _, err := os.Stat(targetAbs); err == nil {
		return fmt.Errorf("target already exists: %s", targetAbs)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetAbs), 0o755); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	sourceDB, err := database.Open(ctx, "sqlite", sourceAbs)
	if err != nil {
		return err
	}
	if _, err := sourceDB.ExecContext(ctx, `VACUUM INTO ?`, targetAbs); err != nil {
		_ = sourceDB.Close()
		return fmt.Errorf("vacuum snapshot: %w", err)
	}
	if err := sourceDB.Close(); err != nil {
		return err
	}
	restored, err := database.Open(ctx, "sqlite", targetAbs)
	if err != nil {
		return fmt.Errorf("open snapshot for verification: %w", err)
	}
	defer func() { _ = restored.Close() }()
	var integrity string
	if err := restored.GetContext(ctx, &integrity, `PRAGMA integrity_check`); err != nil {
		return fmt.Errorf("verify snapshot integrity: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("snapshot integrity check failed: %s", integrity)
	}
	var tables int
	if err := restored.GetContext(ctx, &tables, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`); err != nil {
		return fmt.Errorf("count snapshot tables: %w", err)
	}
	info, err := os.Stat(targetAbs)
	if err != nil {
		return err
	}
	out, err := json.MarshalIndent(report{
		Source: sourceAbs, Target: targetAbs, Integrity: integrity, UserTables: tables,
		VerifiedAt: time.Now().UTC().Format(time.RFC3339), TargetSizeBytes: info.Size(),
	}, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(out))
	return nil
}
