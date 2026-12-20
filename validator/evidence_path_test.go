package validator

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"testing"
)

func evidencePathFixture(t *testing.T, fixture string) (string, string) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "evidence", "run-1", "0.dsse.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create evidence directory: %v", err)
	}
	data := readFixture(t, fixture)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write evidence record: %v", err)
	}
	return root, path
}

func evidenceTestKeys(t *testing.T) map[string]ed25519.PublicKey {
	t.Helper()
	keys, err := LoadPublicKeysDir(filepath.Join("..", "conformance", "keys"))
	if err != nil {
		t.Fatalf("LoadPublicKeysDir: %v", err)
	}
	return keys
}

func TestValidateFile_EvidencePathSignedRecord(t *testing.T) {
	_, path := evidencePathFixture(t, filepath.Join("..", "examples", "evidence-record.json"))
	errs, err := ValidateFile(path, WithPublicKeys(evidenceTestKeys(t)))
	if err != nil {
		t.Fatalf("ValidateFile: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("valid signed evidence record: %+v", errs)
	}
}

func TestValidateTree_EvidencePath(t *testing.T) {
	keys := evidenceTestKeys(t)
	for _, tc := range []struct {
		name, fixture, wantKeyword string
	}{
		{"valid", filepath.Join("..", "examples", "evidence-record.json"), ""},
		{"tampered", filepath.Join("..", "conformance", "invalid", "evidence--tampered-payload.json"), "signature-verification"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := evidencePathFixture(t, tc.fixture)
			errs, err := ValidateTree(root, WithPublicKeys(keys))
			if err != nil {
				t.Fatalf("ValidateTree: %v", err)
			}
			if tc.wantKeyword == "" {
				if len(errs) != 0 {
					t.Fatalf("valid signed evidence record: %+v", errs)
				}
				return
			}
			for _, e := range errs {
				if e.File == filepath.Join("evidence", "run-1", "0.dsse.json") && e.Keyword == tc.wantKeyword {
					return
				}
			}
			t.Fatalf("expected %s error for tampered evidence record, got %+v", tc.wantKeyword, errs)
		})
	}
}
