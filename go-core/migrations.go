// Package core carries the embedded migration source: //go:embed paths are
// package-relative, and cmd/core cannot reach up into go-core/migrations, so
// the FS is declared here at the module root and imported by main.
package core

import "embed"

//go:embed migrations/*.sql
var MigrationsFS embed.FS
