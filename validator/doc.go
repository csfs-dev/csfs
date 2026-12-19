// Package validator validates CSFS v0.1 files (software-factory.yaml and
// every resource kind it can reference) against the schemas embedded by
// the github.com/csfs-dev/csfs module, plus the extra rules
// conformance/validate.mjs applies beyond plain JSON Schema: duplicate
// YAML mapping keys, a non-empty Markdown evaluator body, the supported
// csfsVersion, and DSSE evidence signature verification.
//
// ValidateFile validates one file; ValidateTree walks a directory and
// validates every file it recognizes as a CSFS file, reporting (without
// following) any symlink it finds along the way. Both return a structured
// Errors slice for validation failures, reserving the Go error return for
// a real I/O or usage problem.
package validator
