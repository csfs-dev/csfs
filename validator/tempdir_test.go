package validator

import (
	"os"
	"path/filepath"
	"testing"
)

// TestValidateFile_FromTempDir proves the embedded schemas (A6) really
// are embedded: validation must not depend on the caller's current
// working directory being inside, or near, this repository.
func TestValidateFile_FromTempDir(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "examples", "minimal", "software-factory.yaml"))
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	dir := t.TempDir()
	copyPath := filepath.Join(dir, "software-factory.yaml")
	if err := os.WriteFile(copyPath, data, 0o644); err != nil {
		t.Fatalf("writing copy: %v", err)
	}

	errs, err := ValidateFile(copyPath)
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}
