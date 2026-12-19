package validator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateFile_WrongCsfsVersion(t *testing.T) {
	errs, err := ValidateFile(filepath.Join("..", "conformance", "invalid", "root--wrong-csfsversion.yaml"))
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	found := false
	for _, e := range errs {
		if e.Keyword == "const" && strings.Contains(e.Message, "0.1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a const error naming 0.1, got %+v", errs)
	}
}

func TestValidateFile_XExtension(t *testing.T) {
	data := []byte(`csfsVersion: "0.1"
name: x-extension-example
x-acme: root-level-extension
repositories:
  - owner: acme
    name: widget
    x-acme: nested-extension
agentDefaults:
  model: claude-sonnet-4-6
`)
	path := filepath.Join(t.TempDir(), "software-factory.yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}

	errs, err := ValidateFile(path)
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("x- keys at root and nested must be accepted, got: %+v", errs)
	}
}
