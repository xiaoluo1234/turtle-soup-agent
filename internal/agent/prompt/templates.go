package prompt

import (
	_ "embed"
)

//go:embed judge.md
var Question string

//go:embed evaluator.md
var Solution string

//go:embed analyzer.md
var Analysis string
