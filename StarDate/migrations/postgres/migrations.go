package postgres

import "embed"

// FS contains forward-only PostgreSQL migrations.
//
//go:embed *.sql
var FS embed.FS
