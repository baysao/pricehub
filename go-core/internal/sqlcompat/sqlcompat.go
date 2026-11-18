// Package sqlcompat holds the few SQL fragments that differ on the dev-only
// pgsqlite backend (DB_ENGINE=pgsqlite, see cmd/core/pgsqlite.go). Production
// runs PostgreSQL and never calls UsePgsqlite, so the defaults are the
// PostgreSQL forms.
package sqlcompat

// ForUpdate is appended to row-locking SELECTs. SQLite has no row locks (one
// writer at a time), and pgsqlite passes FOR UPDATE through as a syntax error.
var ForUpdate = " FOR UPDATE"

// UsePgsqlite switches the fragments to their pgsqlite forms. Call it once at
// startup, before any query runs.
func UsePgsqlite() {
	ForUpdate = ""
}
