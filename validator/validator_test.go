package validator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateFile_ValidExample(t *testing.T) {
	errs, err := ValidateFile(filepath.Join("..", "examples", "minimal", "software-factory.yaml"))
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}

func TestValidateFile_InvalidExample(t *testing.T) {
	errs, err := ValidateFile(filepath.Join("..", "conformance", "invalid", "agent--model-and-harness.yaml"))
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	found := false
	for _, e := range errs {
		if e.Keyword == "not" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a 'not' error, got %+v", errs)
	}
}

func TestValidateFile_MissingPath(t *testing.T) {
	if _, err := ValidateFile(filepath.Join("..", "conformance", "invalid", "does-not-exist.yaml")); err == nil {
		t.Fatalf("expected an error for a missing path")
	}
}

func TestValidateFile_NotACsfsFile(t *testing.T) {
	if _, err := ValidateFile(filepath.Join("..", "README.md")); err == nil {
		t.Fatalf("expected an error for a path selectSchemaRef does not recognize")
	}
}

func TestValidateFile_DuplicateKeyInMarkdownFrontMatter(t *testing.T) {
	agentDir := filepath.Join(t.TempDir(), "agents", "lead")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(agentDir, "agent.md")
	data := []byte("---\nrole: lead\nrole: custom\n---\nDo the thing.\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	errs, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 1 || errs[0].Keyword != "duplicate-key" {
		t.Fatalf("expected a single duplicate-key error, got: %+v", errs)
	}
}

func TestValidateFile_AgentEmptyBodyIsValid(t *testing.T) {
	agentDir := filepath.Join(t.TempDir(), "agents", "lead")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(agentDir, "agent.md")
	data := []byte("---\nrole: lead\n---\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	errs, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("bodyNonEmpty applies only to evaluator files (spec.md section 2.2, validate.mjs:151); an empty-body agent.md must validate clean, got: %+v", errs)
	}
}
