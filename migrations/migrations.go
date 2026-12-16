package migrations

import "embed"

// FS содержит все .sql-файлы, вшитые в бинарник при сборке.
//
//go:embed *.sql
var FS embed.FS
