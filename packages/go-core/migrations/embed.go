// Package migrations embeds per-module SQL migration files (docs/architecture/platform.md section 4.2).
package migrations

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

//go:embed */*.sql
var FS embed.FS

// Module returns a migrate.Module for the embedded directory name (e.g. "platform").
// It panics if the directory does not exist or contains no files.
func Module(name string) migrate.Module {
	sub, err := fs.Sub(FS, name)
	if err != nil {
		panic(fmt.Sprintf("migrations: module %q: %v", name, err))
	}
	entries, err := fs.ReadDir(sub, ".")
	if err != nil || len(entries) == 0 {
		panic(fmt.Sprintf("migrations: module %q not found or empty", name))
	}
	return migrate.Module{
		Name: name,
		FS:   sub,
	}
}
