package validator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateTree_SymlinkNotFollowed(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "software-factory.yaml")
	if err := os.WriteFile(target, []byte("csfsVersion: \"0.1\"\n"), 0o644); err != nil {
		t.Fatalf("writing target: %v", err)
	}

	agentsDir := filepath.Join(dir, "agents", "sneaky")
	if err := os.MkdirAll(agentsDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	link := filepath.Join(agentsDir, "agent.md")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("os.Symlink unavailable on this host: %v", err)
	}

	errs, err := ValidateTree(dir)
	if err != nil {
		t.Fatalf("ValidateTree: %v", err)
	}

	var symlinkErrs Errors
	for _, e := range errs {
		if e.Keyword == "symlink" {
			symlinkErrs = append(symlinkErrs, e)
		}
	}
	if len(symlinkErrs) != 1 {
		t.Fatalf("got %d symlink errors, want 1: %+v", len(symlinkErrs), errs)
	}
	wantRel, _ := filepath.Rel(dir, link)
	if symlinkErrs[0].File != wantRel {
		t.Fatalf("symlink error File = %q, want %q", symlinkErrs[0].File, wantRel)
	}

	// The symlinked agent.md must not have been read as though it were the
	// linked-to software-factory.yaml: no "root" schema errors should
	// appear for it (csfsVersion-only is invalid as an agent, but it must
	// not be reported as a root-schema violation either).
	for _, e := range errs {
		if e.SchemaPath != "" && e.File == wantRel && e.Keyword != "symlink" {
			t.Fatalf("symlink target was read through: %+v", e)
		}
	}
}

func TestValidateTree_SymlinkedDirectoryNotFollowed(t *testing.T) {
	dir := t.TempDir()

	realAgentsDir := filepath.Join(dir, "real-agents", "lead")
	if err := os.MkdirAll(realAgentsDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	invalidAgent := filepath.Join(realAgentsDir, "agent.md")
	if err := os.WriteFile(invalidAgent, []byte("---\nrole: not-a-valid-role\n---\nDo the thing.\n"), 0o644); err != nil {
		t.Fatalf("writing invalid agent fixture: %v", err)
	}

	link := filepath.Join(dir, "agents")
	if err := os.Symlink(filepath.Join(dir, "real-agents"), link); err != nil {
		t.Skipf("os.Symlink unavailable on this host: %v", err)
	}

	errs, err := ValidateTree(dir)
	if err != nil {
		t.Fatalf("ValidateTree: %v", err)
	}

	var symlinkErrs Errors
	for _, e := range errs {
		if e.Keyword == "symlink" {
			symlinkErrs = append(symlinkErrs, e)
		}
	}
	wantRel, _ := filepath.Rel(dir, link)
	if len(symlinkErrs) != 1 || symlinkErrs[0].File != wantRel {
		t.Fatalf("got symlink errors %+v, want exactly one naming %q", symlinkErrs, wantRel)
	}

	for _, e := range errs {
		if e.Keyword != "symlink" {
			t.Fatalf("a file inside the symlinked directory was read through: %+v", e)
		}
	}
}
