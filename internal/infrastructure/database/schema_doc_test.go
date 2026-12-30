package database_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"mingli.local/platform/internal/infrastructure/database"
)

var designDocTableLine = regexp.MustCompile("(?m)^- `([a-z0-9_]+)`$")

// TestSchemaInventoryMatchesDatabaseDesign keeps docs/database-design.md and
// the real migrated schema in sync. It intentionally checks names only: field
// and constraint reviews still belong in the migration and design-document
// review itself.
func TestSchemaInventoryMatchesDatabaseDesign(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, "sqlite", filepath.Join(t.TempDir(), "schema-doc.db"))
	if err != nil {
		t.Fatalf("open schema doc db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(ctx, db, "sqlite"); err != nil {
		t.Fatalf("migrate schema doc db: %v", err)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatalf("list migrated tables: %v", err)
	}
	var actual []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan migrated table: %v", err)
		}
		actual = append(actual, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("iterate migrated tables: %v", err)
	}
	_ = rows.Close()
	sort.Strings(actual)

	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "database-design.md"))
	if err != nil {
		t.Fatalf("read database design document: %v", err)
	}
	documented := designDocTableNames(t, string(doc), "schema-app-tables")
	if !reflect.DeepEqual(actual, documented) {
		t.Fatalf("database-design.md root table list is out of sync with migrations:\n  migrated:    %v\n  documented:  %v", actual, documented)
	}
}

func designDocTableNames(t *testing.T, doc, marker string) []string {
	t.Helper()
	start := "<!-- " + marker + ":start -->"
	end := "<!-- " + marker + ":end -->"
	startIndex := strings.Index(doc, start)
	endIndex := strings.Index(doc, end)
	if startIndex < 0 || endIndex < 0 || endIndex < startIndex {
		t.Fatalf("database design document is missing the %s marker block", marker)
	}
	section := doc[startIndex+len(start) : endIndex]
	matches := designDocTableLine.FindAllStringSubmatch(section, -1)
	if len(matches) == 0 {
		t.Fatalf("database design document marker %s has no table entries", marker)
	}
	tables := make([]string, 0, len(matches))
	for _, match := range matches {
		tables = append(tables, match[1])
	}
	sort.Strings(tables)
	for index := 1; index < len(tables); index++ {
		if tables[index] == tables[index-1] {
			t.Fatalf("database design document lists table %q more than once", tables[index])
		}
	}
	return tables
}
