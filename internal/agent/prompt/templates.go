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

const AskSchema = `{"type":"object","additionalProperties":false,"required":["Answer","Discover"],"properties":{"Answer":{"type":"string","enum":["YES","NO","UNKNOWN","IRRELEVANT","PARTIAL","INVALID"]},"Discover":{"type":"array","items":{"type":"integer"}}}}`
const SolveSchema = `{"type":"object","additionalProperties":false,"required":["Grades","Causal"],"properties":{"Grades":{"type":"array","items":{"type":"string","enum":["MATCHED","PARTIAL","MISSING","CONTRADICTED"]}},"Causal":{"type":"boolean"}}}`
const DraftSchema = `{"type":"object","additionalProperties":false,"required":["Facts","HintOrder","HintLimit","Pass"],"properties":{"Facts":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["Text","Weight","Core","Hint"],"properties":{"Text":{"type":"string"},"Weight":{"type":"integer"},"Core":{"type":"boolean"},"Hint":{"type":"string"}}}},"HintOrder":{"type":"array","items":{"type":"integer"}},"HintLimit":{"type":"integer"},"Pass":{"type":"integer"}}}`
