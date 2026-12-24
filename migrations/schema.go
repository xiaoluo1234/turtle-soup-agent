package migrations

import _ "embed"

//go:embed 001_initial.sql
var Initial string

//go:embed 002_library.sql
var Library string
