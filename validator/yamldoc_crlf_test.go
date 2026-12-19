package validator

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadYAML_CRLF(t *testing.T) {
	fixture := filepath.Join("..", "examples", "minimal", "software-factory.yaml")
	lf, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	crlf := []byte(strings.ReplaceAll(string(lf), "\n", "\r\n"))

	lfValue, _, lfErrs := loadYAML("f.yaml", lf)
	if len(lfErrs) != 0 {
		t.Fatalf("LF fixture: unexpected errors: %+v", lfErrs)
	}
	crlfValue, _, crlfErrs := loadYAML("f.yaml", crlf)
	if len(crlfErrs) != 0 {
		t.Fatalf("CRLF fixture: unexpected errors: %+v", crlfErrs)
	}
	if !reflect.DeepEqual(lfValue, crlfValue) {
		t.Fatalf("CRLF decoded value differs from LF:\nLF:   %#v\nCRLF: %#v", lfValue, crlfValue)
	}
}
