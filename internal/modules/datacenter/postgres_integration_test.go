package datacenter

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/internal/infrastructure/database"
)

// TestPostgresReferenceDataFlow exercises the PostgreSQL dialect of migration
// 0003 and the PostgreSQL-specific SQL paths (FOR UPDATE locking, boolean
// parameters, LIKE ESCAPE, JSON seed). It runs only when a disposable
// PostgreSQL test database is supplied through DATACENTER_POSTGRES_TEST_DSN; a
// separate variable keeps it from colliding with the R0 foundation test that
// resets the same public schema. The test drops and recreates public schema in
// the supplied database, so never point it at real data.
func TestPostgresReferenceDataFlow(t *testing.T) {
	dsn := os.Getenv("DATACENTER_POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("DATACENTER_POSTGRES_TEST_DSN is not set")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, "postgres", dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE`); err != nil {
		t.Fatalf("drop schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA public`); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	if err := database.Migrate(ctx, db, "postgres"); err != nil {
		t.Fatalf("postgres migrations: %v", err)
	}
	now := time.Now().UTC()
	for _, email := range []string{"admin-1@example.test", "admin-2@example.test"} {
		if _, err := db.ExecContext(ctx, db.Rebind(`INSERT INTO users (id, email, password_hash, display_name, status, created_at, updated_at) VALUES (?, ?, 'x', '合成管理员', 'active', ?, ?)`),
			strings.Split(email, "@")[0], email, now, now); err != nil {
			t.Fatalf("seed user: %v", err)
		}
	}
	service := NewService(db, "postgres")
	actor1 := testActor("admin-1", "admin-1@example.test")
	actor2 := testActor("admin-2", "admin-2@example.test")

	// Seed schemas are present and empty.
	datasets, err := service.ListDatasets(ctx)
	if err != nil || len(datasets) != 7 {
		t.Fatalf("postgres datasets=%d err=%v", len(datasets), err)
	}

	source, err := service.CreateSource(ctx, actor1, SourceInput{
		Code: "synthetic-pg-01", Name: "合成 PostgreSQL 来源", Kind: SourceKindDictionary,
		AuthorizationStatus: AuthorizationAuthorized, SourceVersion: "2026.1",
		LicenseName: "合成许可", LicenseURL: "https://example.test/license",
	})
	if err != nil {
		t.Fatalf("create source: %v", err)
	}

	// Record lifecycle: create -> edit -> submit -> approve by second admin ->
	// retire -> reactivate.
	record, err := service.CreateRecord(ctx, actor1, RecordInput{
		DatasetID: DatasetHanzi, Key: "明", SourceID: source.ID, Payload: mustJSON(t, syntheticHanziPayload()),
	})
	if err != nil {
		t.Fatalf("create hanzi record: %v", err)
	}
	editedPayload := syntheticHanziPayload()
	editedPayload["notes"] = "合成 PostgreSQL 编辑"
	record, err = service.UpdateRecord(ctx, actor1, record.ID, RecordPatch{Payload: ptrRaw(mustJSON(t, editedPayload))})
	if err != nil || record.Version != 2 {
		t.Fatalf("update record: version=%d err=%v", record.Version, err)
	}
	record, err = service.SubmitRecord(ctx, actor1, record.ID)
	if err != nil || record.ReviewStatus != ReviewInReview || record.Version != 3 {
		t.Fatalf("submit record: %+v err=%v", record, err)
	}
	if _, err := service.ReviewRecord(ctx, actor1, record.ID, ReviewInput{Decision: "approve"}); err == nil {
		t.Fatalf("self review must be rejected")
	} else {
		expectErrorCode(t, err, 422, "self_review_forbidden")
	}
	record, err = service.ReviewRecord(ctx, actor2, record.ID, ReviewInput{Decision: "approve", Note: "合成通过"})
	if err != nil || record.ReviewStatus != ReviewApproved || record.Version != 4 {
		t.Fatalf("approve record: %+v err=%v", record, err)
	}
	record, err = service.RetireRecord(ctx, actor1, record.ID)
	if err != nil || record.Active || record.Version != 5 {
		t.Fatalf("retire record: %+v err=%v", record, err)
	}
	record, err = service.ReactivateRecord(ctx, actor1, record.ID)
	if err != nil || !record.Active || record.Version != 6 {
		t.Fatalf("reactivate record: %+v err=%v", record, err)
	}
	history, err := service.ListVersions(ctx, record.ID)
	if err != nil || len(history) != 6 {
		t.Fatalf("history=%d err=%v", len(history), err)
	}

	// Import preview/apply/rollback against PostgreSQL (FOR UPDATE + JSON).
	importData := []byte("key,sourceId,headword,definition\n" +
		"pg-d1," + source.ID + ",合成词头甲,合成释义甲\n" +
		"pg-d2," + source.ID + ",合成词头乙,合成释义乙\n")
	input := ImportInput{FileName: "synthetic-pg.csv", Data: importData, DatasetID: DatasetDictionary, Format: FormatCSV}
	preview, err := service.PreviewImport(ctx, input)
	if err != nil || preview.ValidRows != 2 || preview.ErrorRows != 0 || len(preview.PreviewDigest) != 64 {
		t.Fatalf("postgres preview: %+v err=%v", preview, err)
	}
	input.PreviewDigest = preview.PreviewDigest
	batch, err := service.ApplyImport(ctx, actor1, input)
	if err != nil || batch.AppliedRows != 2 || len(batch.Rows) != 2 {
		t.Fatalf("postgres apply: %+v err=%v", batch, err)
	}
	// A stale digest (data state changed by the apply itself) must conflict.
	stale := input
	if _, err := service.ApplyImport(ctx, actor1, stale); err == nil {
		t.Fatalf("re-applying with a stale digest must conflict")
	} else {
		expectErrorCode(t, err, 409, "preview_digest_mismatch")
	}
	rolledBack, err := service.RollbackImport(ctx, actor2, batch.ID)
	if err != nil || rolledBack.Rollback == nil || len(rolledBack.Rollback.Retired) != 2 {
		t.Fatalf("postgres rollback: %+v err=%v", rolledBack, err)
	}

	// List filters (boolean parameter + LIKE ESCAPE) and export.
	records, total, err := service.ListRecords(ctx, RecordFilter{Dataset: DatasetHanzi, Query: "明", Limit: 20})
	if err != nil || total != 1 || len(records) != 1 {
		t.Fatalf("postgres record query: total=%d err=%v", total, err)
	}
	// The batch-created records were retired by the rollback above, so the
	// boolean active=false filter must return both.
	active := false
	_, activeTotal, err := service.ListRecords(ctx, RecordFilter{Dataset: DatasetDictionary, Active: &active, Limit: 20})
	if err != nil || activeTotal != 2 {
		t.Fatalf("postgres active filter: total=%d err=%v", activeTotal, err)
	}
	file, err := service.Export(ctx, DatasetHanzi, FormatJSON)
	if err != nil || !strings.Contains(string(file.Data), `"char": "明"`) {
		t.Fatalf("postgres export: err=%v file=%s", err, file.Data)
	}
}

func ptrRaw(value []byte) *json.RawMessage {
	raw := json.RawMessage(value)
	return &raw
}
