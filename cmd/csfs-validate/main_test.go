package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

const (
	validExample   = "../../examples/minimal/software-factory.yaml"
	invalidFixture = "../../conformance/invalid/root--missing-csfsversion.yaml"
	signedEvidence = "../../conformance/valid/evidence--minimal.json"
	keysDir        = "../../conformance/keys"
)

func TestRun_ExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"valid file", []string{validExample}, 0},
		{"invalid file", []string{invalidFixture}, 1},
		{"missing path", []string{"does-not-exist.yaml"}, 2},
		{"unknown flag", []string{"--bogus", validExample}, 2},
		{"wrong arg count", []string{}, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(c.args, &stdout, &stderr)
			if got != c.want {
				t.Errorf("run(%v) = %d, want %d (stdout=%q stderr=%q)", c.args, got, c.want, stdout.String(), stderr.String())
			}
		})
	}
}

func TestRun_TextFormat(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{invalidFixture}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1 (stderr=%q)", code, stderr.String())
	}
	lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
	if len(lines) == 0 || lines[0] == "" {
		t.Fatalf("expected at least one text line, got stdout=%q", stdout.String())
	}
	for _, line := range lines {
		parts := strings.SplitN(line, ": ", 4)
		if len(parts) != 4 {
			t.Errorf("line %q does not match '<file>: <instancePath>: <keyword>: <message>'", line)
			continue
		}
		if parts[0] != invalidFixture {
			t.Errorf("line %q: file = %q, want %q", line, parts[0], invalidFixture)
		}
	}
}

func TestRun_JSONFormat(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json", validExample}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("run() = %d, want 0 (stderr=%q)", code, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != "[]" {
			t.Errorf("stdout = %q, want %q", got, "[]")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json", invalidFixture}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("run() = %d, want 1 (stderr=%q)", code, stderr.String())
		}
		var errs []map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &errs); err != nil {
			t.Fatalf("stdout is not a JSON array: %v (stdout=%q)", err, stdout.String())
		}
		if len(errs) == 0 {
			t.Fatal("expected at least one JSON error object")
		}
		for _, e := range errs {
			if e["keyword"] == nil || e["keyword"] == "" {
				t.Errorf("error object missing keyword: %v", e)
			}
			if e["file"] != invalidFixture {
				t.Errorf("error object file = %v, want %q", e["file"], invalidFixture)
			}
		}
	})
}

func TestRun_Keys(t *testing.T) {
	t.Run("fails closed without keys", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--json", signedEvidence}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("run() = %d, want 1 (stderr=%q)", code, stderr.String())
		}
		var errs []map[string]any
		if err := json.Unmarshal(stdout.Bytes(), &errs); err != nil {
			t.Fatalf("stdout is not a JSON array: %v", err)
		}
		found := false
		for _, e := range errs {
			if e["keyword"] == "signature-verification" {
				found = true
			}
		}
		if !found {
			t.Errorf("expected a signature-verification error, got %v", errs)
		}
	})

	t.Run("passes with trusted keys", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"--keys", keysDir, signedEvidence}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("run() = %d, want 0 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
		}
	})
}
