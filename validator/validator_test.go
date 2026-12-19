package validator

import (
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
