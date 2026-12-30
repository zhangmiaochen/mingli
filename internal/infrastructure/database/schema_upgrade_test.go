package database_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/internal/data"
	"mingli.local/platform/internal/infrastructure/database"
)

// TestSchemaUpgradePreservesLegacyReferenceRows starts a database at migration
// 0006 with existing hanzi/knowledge rows, then applies 0007 and 0008 through
// the production Migrate path. The data rows must be untouched while the
// dataset schemas advance and keep valid, extended JSON.
func TestSchemaUpgradePreservesLegacyReferenceRows(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, "sqlite", filepath.Join(t.TempDir(), "upgrade.db"))
	if err != nil {
		t.Fatalf("open upgrade db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY, applied_at TIMESTAMP NOT NULL)`); err != nil {
		t.Fatalf("create migration ledger: %v", err)
	}
	migrations, err := data.Migrations("sqlite")
	if err != nil {
		t.Fatalf("read sqlite migrations: %v", err)
	}
	applied := 0
	for _, migration := range migrations {
		if migration.Version > "0006_reference_schema_v2" {
			continue
		}
		for _, statement := range splitSQLForUpgrade(migration.SQL) {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatalf("apply migration %s: %v", migration.Version, err)
			}
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, migration.Version, time.Now().UTC()); err != nil {
			t.Fatalf("record migration %s: %v", migration.Version, err)
		}
		applied++
	}
	if applied != 6 {
		t.Fatalf("applied %d migrations up to 0006, want 6", applied)
	}

	var hanziVersion, knowledgeVersion string
	if err := db.GetContext(ctx, &hanziVersion, `SELECT schema_version FROM reference_datasets WHERE key = 'hanzi'`); err != nil {
		t.Fatalf("read pre-upgrade hanzi schema: %v", err)
	}
	if err := db.GetContext(ctx, &knowledgeVersion, `SELECT schema_version FROM reference_datasets WHERE key = 'knowledge'`); err != nil {
		t.Fatalf("read pre-upgrade knowledge schema: %v", err)
	}
	if hanziVersion != "2" || knowledgeVersion != "1" {
		t.Fatalf("pre-upgrade schema versions = hanzi %q / knowledge %q, want 2 / 1", hanziVersion, knowledgeVersion)
	}

	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx, `INSERT INTO data_sources
		(id, code, name, kind, authorization_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"legacy-source", "legacy-source", "升级回归合成来源", "dictionary", "authorized", now, now); err != nil {
		t.Fatalf("seed legacy source: %v", err)
	}
	legacyHanzi := `{"char":"明","notes":"legacy","strokeSystems":[{"system":"modern","strokes":8,"source":"legacy"}],"categories":["high_frequency"],"wuxing":[{"method":"meaning","element":"火","school":"legacy","source":"legacy"}]}`
	legacyKnowledge := `{"title":"legacy knowledge","content":"legacy content","tags":["legacy"]}`
	for _, record := range []struct {
		id, dataset, key, payload string
	}{
		{"legacy-hanzi", "hanzi", "明", legacyHanzi},
		{"legacy-knowledge", "knowledge", "legacy-knowledge", legacyKnowledge},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO reference_records
			(id, dataset_id, key, payload_json, source_id, version, review_status, active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, 'approved', TRUE, ?, ?)`,
			record.id, record.dataset, record.key, record.payload, "legacy-source", now, now); err != nil {
			t.Fatalf("seed legacy record %s: %v", record.id, err)
		}
	}

	if err := database.Migrate(ctx, db, "sqlite"); err != nil {
		t.Fatalf("upgrade to latest migrations: %v", err)
	}

	var versions []string
	if err := db.SelectContext(ctx, &versions, `SELECT version FROM schema_migrations ORDER BY version`); err != nil {
		t.Fatalf("read migration ledger after upgrade: %v", err)
	}
	if len(versions) != len(migrations) {
		t.Fatalf("ledger has %d versions after upgrade, want %d: %v", len(versions), len(migrations), versions)
	}
	joined := strings.Join(versions, ",")
	if !strings.Contains(joined, "0007_reference_schema_v3") || !strings.Contains(joined, "0008_reference_schema_hanzi_v3") {
		t.Fatalf("upgrade did not record 0007/0008: %v", versions)
	}

	for dataset, wantVersion := range map[string]string{"hanzi": "3", "knowledge": "3", "classics": "2"} {
		var got string
		if err := db.GetContext(ctx, &got, `SELECT schema_version FROM reference_datasets WHERE key = ?`, dataset); err != nil {
			t.Fatalf("read upgraded schema version for %s: %v", dataset, err)
		}
		if got != wantVersion {
			t.Fatalf("%s schema_version after upgrade = %q, want %q", dataset, got, wantVersion)
		}
	}

	// The JSON is rewritten by 0007/0008 via string concatenation/replacement,
	// so prove it still parses and now documents the new optional fields.
	var hanziFieldsJSON, knowledgeFieldsJSON string
	if err := db.GetContext(ctx, &hanziFieldsJSON, `SELECT fields_json FROM reference_datasets WHERE key = 'hanzi'`); err != nil {
		t.Fatalf("read upgraded hanzi fields: %v", err)
	}
	if err := db.GetContext(ctx, &knowledgeFieldsJSON, `SELECT fields_json FROM reference_datasets WHERE key = 'knowledge'`); err != nil {
		t.Fatalf("read upgraded knowledge fields: %v", err)
	}
	for dataset, raw := range map[string]string{"hanzi": hanziFieldsJSON, "knowledge": knowledgeFieldsJSON} {
		var fields []struct {
			Key  string `json:"key"`
			Help string `json:"help"`
		}
		if err := json.Unmarshal([]byte(raw), &fields); err != nil {
			t.Fatalf("%s fields_json is not valid JSON after upgrade: %v", dataset, err)
		}
		byKey := map[string]string{}
		for _, field := range fields {
			byKey[field.Key] = field.Help
		}
		if dataset == "hanzi" {
			for _, token := range []string{"sourceVersion", "status", "updatedAt"} {
				if !strings.Contains(byKey["strokeSystems"], token) {
					t.Fatalf("upgraded hanzi strokeSystems help missing %s: %s", token, byKey["strokeSystems"])
				}
			}
		}
		if dataset == "knowledge" && !strings.Contains(byKey["relatedEntries"], "dataset") {
			t.Fatalf("upgraded knowledge relatedEntries help missing dataset: %s", byKey["relatedEntries"])
		}
	}

	// Existing payloads and the legacy source must be byte-for-byte untouched.
	for id, want := range map[string]string{"legacy-hanzi": legacyHanzi, "legacy-knowledge": legacyKnowledge} {
		var got string
		if err := db.GetContext(ctx, &got, `SELECT payload_json FROM reference_records WHERE id = ?`, id); err != nil {
			t.Fatalf("read legacy record %s: %v", id, err)
		}
		if got != want {
			t.Fatalf("legacy record %s payload was changed by upgrade:\n got: %s\nwant: %s", id, got, want)
		}
	}
	var recordCount, sourceCount int
	if err := db.GetContext(ctx, &recordCount, `SELECT COUNT(*) FROM reference_records`); err != nil {
		t.Fatalf("count legacy records: %v", err)
	}
	if err := db.GetContext(ctx, &sourceCount, `SELECT COUNT(*) FROM data_sources`); err != nil {
		t.Fatalf("count legacy sources: %v", err)
	}
	if recordCount != 2 || sourceCount != 1 {
		t.Fatalf("after upgrade records=%d sources=%d, want 2 / 1", recordCount, sourceCount)
	}
}

func splitSQLForUpgrade(sqlText string) []string {
	var cleaned strings.Builder
	for _, line := range strings.Split(sqlText, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		cleaned.WriteString(line)
		cleaned.WriteByte('\n')
	}
	parts := strings.Split(cleaned.String(), ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
