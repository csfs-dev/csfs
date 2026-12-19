package validator

import "testing"

func TestError_String(t *testing.T) {
	e := Error{File: "f.yaml", InstancePath: "/a", Keyword: "required", Message: "m"}
	if got, want := e.String(), "f.yaml: /a: required: m"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestErrors_Error(t *testing.T) {
	errs := Errors{
		{File: "a.yaml", InstancePath: "/x", Keyword: "required", Message: "m1"},
		{File: "a.yaml", InstancePath: "/y", Keyword: "const", Message: "m2"},
	}
	want := "a.yaml: /x: required: m1\na.yaml: /y: const: m2"
	if got := errs.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	var empty Errors
	if empty.Error() != "" {
		t.Fatalf("empty Errors.Error() = %q, want empty", empty.Error())
	}
}
