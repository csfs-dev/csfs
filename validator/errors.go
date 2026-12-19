package validator

import "strings"

// Error is one validation failure, in ajv's vocabulary so it can be matched
// against conformance/invalid/expectations.json without translation.
type Error struct {
	// File is the path as given to ValidateFile or ValidateTree.
	File string
	// Line is 1-based; 0 when not known (e.g. JSON, or whole-document errors).
	Line int
	// InstancePath is ajv's form, e.g. "/pipeline/stages", "" for the
	// document root.
	InstancePath string
	// SchemaPath is ajv's form, e.g. "#/$defs/stageName/not",
	// "#/allOf/0/then/required".
	SchemaPath string
	// Keyword is the ajv vocabulary name, e.g. "required", "not",
	// "false schema".
	Keyword string
	Message string
}

// String formats e as the CLI's text line: "<file>: <instancePath>:
// <keyword>: <message>".
func (e Error) String() string {
	return e.File + ": " + e.InstancePath + ": " + e.Keyword + ": " + e.Message
}

// Errors is zero or more validation failures. A nil or empty Errors means
// the document is valid. Errors implements error so it can be returned
// where a single error is more convenient; the zero value's Error() is "".
type Errors []Error

func (errs Errors) Error() string {
	lines := make([]string, len(errs))
	for i, e := range errs {
		lines[i] = e.String()
	}
	return strings.Join(lines, "\n")
}
