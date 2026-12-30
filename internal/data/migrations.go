// Package data embeds storage migrations and, in later stages, owns access to
// versioned base datasets. It contains no network or AI dependencies.
package data

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed migrations/sqlite/*.sql migrations/postgres/*.sql
var migrations embed.FS

type Migration struct {
	Version string
	SQL     string
}

// Migrations returns the ordered migration set for a supported database.
func Migrations(driver string) ([]Migration, error) {
	if driver != "sqlite" && driver != "postgres" {
		return nil, fmt.Errorf("unsupported database driver %q", driver)
	}
	entries, err := fs.ReadDir(migrations, "migrations/"+driver)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	out := make([]Migration, 0, len(names))
	for _, name := range names {
		blob, err := migrations.ReadFile("migrations/" + driver + "/" + name)
		if err != nil {
			return nil, err
		}
		out = append(out, Migration{Version: strings.TrimSuffix(name, ".sql"), SQL: string(blob)})
	}
	return out, nil
}
