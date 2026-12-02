package migrations

import _ "embed"

// SQL is the schema migration, embedded so the binary can run it on boot
// regardless of the working directory (required on serverless platforms).
//
//go:embed schema.sql
var SQL string
