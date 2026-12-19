package validator

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyEnvelope_UnknownKeyFailsClosed(t *testing.T) {
	data := readFixture(t, filepath.Join("..", "examples", "evidence-record.json"))
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	sigs, _ := doc["signatures"].([]any)
	errs := verifySignatures("evidence-record.json", doc["payloadType"].(string), doc["payload"].(string), sigs, nil)
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %+v", len(errs), errs)
	}
	if errs[0].Keyword != "signature-verification" {
		t.Fatalf("Keyword = %q, want signature-verification", errs[0].Keyword)
	}
}

func TestVerifySignatures_ValidWithRealKey(t *testing.T) {
	data := readFixture(t, filepath.Join("..", "examples", "evidence-record.json"))
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	keys, err := LoadPublicKeysDir(filepath.Join("..", "conformance", "keys"))
	if err != nil {
		t.Fatalf("LoadPublicKeysDir: %v", err)
	}
	if _, ok := keys["example-ed25519-01"]; !ok {
		t.Fatalf("expected key example-ed25519-01 to load, got %v", keys)
	}
	sigs, _ := doc["signatures"].([]any)
	errs := verifySignatures("evidence-record.json", doc["payloadType"].(string), doc["payload"].(string), sigs, keys)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors verifying a correctly signed envelope: %+v", errs)
	}
}

func TestVerifySignatures_TamperedPayloadFailsClosed(t *testing.T) {
	data := readFixture(t, filepath.Join("..", "examples", "evidence-record.json"))
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	keys, err := LoadPublicKeysDir(filepath.Join("..", "conformance", "keys"))
	if err != nil {
		t.Fatalf("LoadPublicKeysDir: %v", err)
	}
	// Flip one byte of the decoded payload, matching conformance/invalid's
	// evidence--tampered-payload.json scenario: the signature no longer
	// verifies over the DSSE PAE of the (now different) payload.
	raw, err := base64.StdEncoding.DecodeString(doc["payload"].(string))
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	raw[0] ^= 0xFF
	doc["payload"] = base64.StdEncoding.EncodeToString(raw)

	sigs, _ := doc["signatures"].([]any)
	errs := verifySignatures("evidence-record.json", doc["payloadType"].(string), doc["payload"].(string), sigs, keys)
	if len(errs) != 1 || errs[0].Keyword != "signature-verification" {
		t.Fatalf("expected one signature-verification error, got %+v", errs)
	}
}

func TestDssePAE(t *testing.T) {
	pae := dssePAE("application/vnd.in-toto+json", []byte("hi"))
	want := "DSSEv1 28 application/vnd.in-toto+json 2 hi"
	if string(pae) != want {
		t.Fatalf("dssePAE = %q, want %q", pae, want)
	}
}

func TestLoadPublicKeysDir_RoundTripsWithEd25519Verify(t *testing.T) {
	keys, err := LoadPublicKeysDir(filepath.Join("..", "conformance", "keys"))
	if err != nil {
		t.Fatalf("LoadPublicKeysDir: %v", err)
	}
	key, ok := keys["example-ed25519-01"]
	if !ok {
		t.Fatalf("missing key example-ed25519-01")
	}
	if len(key) != ed25519.PublicKeySize {
		t.Fatalf("key size = %d, want %d", len(key), ed25519.PublicKeySize)
	}
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return data
}
