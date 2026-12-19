package validator

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestFlatten_NotKeyword(t *testing.T) {
	sch, err := getValidator("agent")
	if err != nil {
		t.Fatalf("getValidator(agent): %v", err)
	}
	doc := map[string]any{
		"role":    "implement",
		"model":   "claude-sonnet-4-6",
		"harness": map[string]any{"type": "claude-code", "model": "claude-opus-4-6"},
	}
	err = sch.Validate(doc)
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		t.Fatalf("expected *jsonschema.ValidationError for model+harness both set, got %T (%v)", err, err)
	}
	errs := flattenValidationError("agent.yaml", "agent", nil, ve)
	found := false
	for _, e := range errs {
		if e.Keyword == "not" && strings.Contains(e.SchemaPath, "modelXorHarnessOptional") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no flattened error with Keyword=not and SchemaPath containing modelXorHarnessOptional: %+v", errs)
	}
}
