package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	validExample   = "../../examples/minimal/software-factory.yaml"
	validTree      = "../../examples/minimal"
	invalidFixture = "../../conformance/invalid/root--missing-csfsversion.yaml"
	signedEvidence = "../../conformance/valid/evidence--minimal.json"
	keysDir        = "../../conformance/keys"
)

// alwaysErrWriter is an io.Writer that always fails, for exercising the
// CLI's handling of an output write failure.
type alwaysErrWriter struct{}

func (alwaysErrWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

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

func TestRun_DirectoryTree(t *testing.T) {
	t.Run("valid tree", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{validTree}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("run() = %d, want 0 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
		}
	})

	t.Run("tree with an invalid file", func(t *testing.T) {
		dir := t.TempDir()
		invalidContent, err := os.ReadFile(invalidFixture)
		if err != nil {
			t.Fatalf("reading fixture: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, "software-factory.yaml"), invalidContent, 0o644); err != nil {
			t.Fatalf("writing fixture into tree: %v", err)
		}

		var stdout, stderr bytes.Buffer
		code := run([]string{dir}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("run() = %d, want 1 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "software-factory.yaml") {
			t.Errorf("stdout = %q, want it to name software-factory.yaml", stdout.String())
		}
	})
}

func TestRun_UnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: chmod 000 does not stop root from reading the file")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "software-factory.yaml")
	if err := os.WriteFile(path, []byte("csfsVersion: \"0.1\"\n"), 0o644); err != nil {
		t.Fatalf("writing fixture: %v", err)
	}
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	var stdout, stderr bytes.Buffer
	code := run([]string{path}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("run() = %d, want 2 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on an I/O error", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Error("expected an error message on stderr")
	}
}

func TestRun_KeysFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"missing directory", []string{"--keys", "does-not-exist-keys-dir", validExample}},
		{"empty value", []string{"--keys", "", validExample}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(c.args, &stdout, &stderr)
			if code != 2 {
				t.Fatalf("run(%v) = %d, want 2 (stdout=%q stderr=%q)", c.args, code, stdout.String(), stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty on a usage/key-loading error", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Error("expected an error message on stderr")
			}
		})
	}

	t.Run("malformed .pub file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bad.pub"), []byte("not a valid PEM key\n"), 0o644); err != nil {
			t.Fatalf("writing malformed key: %v", err)
		}

		var stdout, stderr bytes.Buffer
		code := run([]string{"--keys", dir, validExample}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("run() = %d, want 2 (stdout=%q stderr=%q)", code, stdout.String(), stderr.String())
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout = %q, want empty on a key-loading error", stdout.String())
		}
		if stderr.Len() == 0 {
			t.Error("expected an error message on stderr")
		}
	})
}

func TestRun_ArgumentErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"extra positional argument", []string{validExample, "extra-arg"}},
		{"flag placed after the path", []string{validExample, "--json"}},
		{"help flag", []string{"-h"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(c.args, &stdout, &stderr)
			if code != 2 {
				t.Fatalf("run(%v) = %d, want 2 (stdout=%q stderr=%q)", c.args, code, stdout.String(), stderr.String())
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout = %q, want empty on a usage error", stdout.String())
			}
		})
	}
}

func TestRun_StdoutStderrSeparation(t *testing.T) {
	t.Run("validation errors go only to stdout", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{invalidFixture}, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("run() = %d, want 1", code)
		}
		if stdout.Len() == 0 {
			t.Error("expected validation errors on stdout")
		}
		if stderr.Len() != 0 {
			t.Errorf("stderr = %q, want empty when the only problem is validation errors", stderr.String())
		}
	})

	t.Run("usage error goes only to stderr", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("run() = %d, want 2", code)
		}
		if stdout.Len() != 0 {
			t.Errorf("stdout = %q, want empty on a usage error", stdout.String())
		}
		if stderr.Len() == 0 {
			t.Error("expected a usage message on stderr")
		}
	})
}

func TestRun_JSONMatchesText(t *testing.T) {
	var textOut, textErr bytes.Buffer
	if code := run([]string{invalidFixture}, &textOut, &textErr); code != 1 {
		t.Fatalf("text run() = %d, want 1 (stderr=%q)", code, textErr.String())
	}
	textLines := strings.Split(strings.TrimRight(textOut.String(), "\n"), "\n")

	var jsonOut, jsonErr bytes.Buffer
	if code := run([]string{"--json", invalidFixture}, &jsonOut, &jsonErr); code != 1 {
		t.Fatalf("json run() = %d, want 1 (stderr=%q)", code, jsonErr.String())
	}
	var jsonErrs []map[string]any
	if err := json.Unmarshal(jsonOut.Bytes(), &jsonErrs); err != nil {
		t.Fatalf("stdout is not a JSON array: %v", err)
	}

	if len(jsonErrs) != len(textLines) {
		t.Fatalf("json has %d errors, text has %d lines", len(jsonErrs), len(textLines))
	}
	for i, e := range jsonErrs {
		file, _ := e["file"].(string)
		instancePath, _ := e["instancePath"].(string)
		keyword, _ := e["keyword"].(string)
		message, _ := e["message"].(string)
		want := file + ": " + instancePath + ": " + keyword + ": " + message
		if textLines[i] != want {
			t.Errorf("line %d: text = %q, want %q (from JSON element)", i, textLines[i], want)
		}
	}
}

func TestRun_StdoutWriteFailure(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{invalidFixture}, alwaysErrWriter{}, &stderr)
	if code != 2 {
		t.Fatalf("run() = %d, want 2 (stderr=%q)", code, stderr.String())
	}
	if stderr.Len() == 0 {
		t.Error("expected an error message on stderr")
	}
}
