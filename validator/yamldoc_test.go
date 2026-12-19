package validator

import (
	"strings"
	"testing"
)

func TestLoadYAML_DuplicateKey(t *testing.T) {
	data := []byte("a: 1\nb: 2\na: 3\n")
	_, _, errs := loadYAML("f.yaml", data)
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %+v", len(errs), errs)
	}
	if errs[0].Keyword != "duplicate-key" {
		t.Fatalf("Keyword = %q, want duplicate-key", errs[0].Keyword)
	}
	if errs[0].Line != 3 {
		t.Fatalf("Line = %d, want 3", errs[0].Line)
	}
	if !strings.Contains(errs[0].Message, "3") {
		t.Fatalf("Message = %q, want it to name line 3", errs[0].Message)
	}
}

func TestLoadYAML_DuplicateKeyInNestedMapping(t *testing.T) {
	data := []byte("a: 1\nb:\n  c: 2\n  d: 3\n  c: 4\n")
	_, _, errs := loadYAML("f.yaml", data)
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %+v", len(errs), errs)
	}
	if errs[0].Keyword != "duplicate-key" {
		t.Fatalf("Keyword = %q, want duplicate-key", errs[0].Keyword)
	}
	if errs[0].Line != 5 {
		t.Fatalf("Line = %d, want 5", errs[0].Line)
	}
}

func TestLoadYAML_NoDuplicates(t *testing.T) {
	data := []byte("a: 1\nb:\n  c: 2\n")
	v, lines, errs := loadYAML("f.yaml", data)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("decoded value is %T, want map[string]any", v)
	}
	if m["a"] != 1 {
		t.Fatalf("a = %v, want 1", m["a"])
	}
	if lines["/a"] != 1 {
		t.Fatalf("line of /a = %d, want 1", lines["/a"])
	}
	if lines["/b/c"] != 3 {
		t.Fatalf("line of /b/c = %d, want 3", lines["/b/c"])
	}
}
