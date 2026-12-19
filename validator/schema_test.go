package validator

import "testing"

func TestCompileEmbeddedSchemas(t *testing.T) {
	if _, err := getValidator("root"); err != nil {
		t.Fatalf("compiling root schema: %v", err)
	}
	if _, err := getValidator("agent"); err != nil {
		t.Fatalf("compiling agent schema: %v", err)
	}
}
