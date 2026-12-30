package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var desktopDesignDocTableLine = regexp.MustCompile("(?m)^- `([a-z0-9_]+)`$")

// TestDesktopSchemaInventoryMatchesDatabaseDesign keeps the local SQLite table
// list in docs/database-design.md aligned with the schema created by OpenStore.
func TestDesktopSchemaInventoryMatchesDatabaseDesign(t *testing.T) {
	useTestEncryptionKey(t)
	store, err := OpenStore(filepath.Join(t.TempDir(), "schema-doc.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	rows, err := store.db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name LIKE 'local_%' ORDER BY name`)
	if err != nil {
		t.Fatalf("list local tables: %v", err)
	}
	var actual []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan local table: %v", err)
		}
		actual = append(actual, name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("iterate local tables: %v", err)
	}
	_ = rows.Close()
	sort.Strings(actual)

	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "database-design.md"))
	if err != nil {
		t.Fatalf("read database design document: %v", err)
	}
	documented := desktopDesignDocTableNames(t, string(doc), "schema-desktop-tables")
	if !reflect.DeepEqual(actual, documented) {
		t.Fatalf("database-design.md desktop table list is out of sync with schema.go:\n  migrated:    %v\n  documented:  %v", actual, documented)
	}
}

func desktopDesignDocTableNames(t *testing.T, doc, marker string) []string {
	t.Helper()
	start := "<!-- " + marker + ":start -->"
	end := "<!-- " + marker + ":end -->"
	startIndex := strings.Index(doc, start)
	endIndex := strings.Index(doc, end)
	if startIndex < 0 || endIndex < 0 || endIndex < startIndex {
		t.Fatalf("database design document is missing the %s marker block", marker)
	}
	section := doc[startIndex+len(start) : endIndex]
	matches := desktopDesignDocTableLine.FindAllStringSubmatch(section, -1)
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
