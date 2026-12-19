package validator

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// fixtureFile is one file discovered under examples/, conformance/valid/
// or conformance/invalid/ that selectSchemaRef recognizes as a CSFS file.
type fixtureFile struct {
	label string // e.g. "examples/minimal/software-factory.yaml", for the subtest name
	path  string // e.g. "../examples/minimal/software-factory.yaml", to pass to ValidateFile
}

// discoverFixtures walks root and returns every file selectSchemaRef
// recognizes, sorted by label, so TestConformance's subtests are
// discovered at test time rather than hardcoded (A1): a file
// conformance/validate.mjs does not validate (e.g. stages/*.md) is
// excluded the same way ValidateTree would skip it.
func discoverFixtures(t *testing.T, root, labelPrefix string) []fixtureFile {
	t.Helper()
	var out []fixtureFile
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if _, ok := selectSchemaRef(rel); !ok {
			return nil
		}
		out = append(out, fixtureFile{
			label: labelPrefix + "/" + filepath.ToSlash(rel),
			path:  path,
		})
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", root, err)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].label < out[j].label })
	return out
}

// expectation is one conformance/invalid/expectations.json entry: the ajv
// error every fixture must fail WITH (a field left zero-value is not
// checked), or, for a Markdown fixture whose frontmatter is intentionally
// schema-valid, whether the body is expected non-empty.
type expectation struct {
	Keyword              string `json:"keyword"`
	InstancePathIncludes string `json:"instancePathIncludes"`
	SchemaPathIncludes   string `json:"schemaPathIncludes"`
	BodyNonEmpty         *bool  `json:"bodyNonEmpty"`
}

func loadExpectations(t *testing.T) map[string]expectation {
	t.Helper()
	path := filepath.Join("..", "conformance", "invalid", "expectations.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	out := map[string]expectation{}
	for name, msg := range raw {
		if name == "_comment" {
			continue
		}
		var e expectation
		if err := json.Unmarshal(msg, &e); err != nil {
			t.Fatalf("unmarshal expectation %q: %v", name, err)
		}
		out[name] = e
	}
	return out
}

// errorsMatchExpectation mirrors validate.mjs's errorsMatch: some error in
// errs must satisfy every field exp sets (a zero-value field is not
// checked).
func errorsMatchExpectation(errs Errors, exp expectation) bool {
	for _, e := range errs {
		if exp.Keyword != "" && e.Keyword != exp.Keyword {
			continue
		}
		if exp.InstancePathIncludes != "" && !strings.Contains(e.InstancePath, exp.InstancePathIncludes) {
			continue
		}
		if exp.SchemaPathIncludes != "" && !strings.Contains(e.SchemaPath, exp.SchemaPathIncludes) {
			continue
		}
		return true
	}
	return false
}

// TestConformance is the parity test against csfs's reference ajv
// validator: every examples/ and conformance/valid/ file must validate
// clean (A2), and every conformance/invalid/ file must fail for the
// reason conformance/invalid/expectations.json names (A3). Both groups'
// subtests are discovered at test time (A1), not hardcoded, so this test
// reports exactly as many subtests as there are fixture files recognized
// by selectSchemaRef.
func TestConformance(t *testing.T) {
	keys, err := LoadPublicKeysDir(filepath.Join("..", "conformance", "keys"))
	if err != nil {
		t.Fatalf("loading conformance keys: %v", err)
	}

	t.Run("valid", func(t *testing.T) {
		fixtures := discoverFixtures(t, filepath.Join("..", "examples"), "examples")
		fixtures = append(fixtures, discoverFixtures(t, filepath.Join("..", "conformance", "valid"), "conformance/valid")...)
		sort.Slice(fixtures, func(i, j int) bool { return fixtures[i].label < fixtures[j].label })

		for _, f := range fixtures {
			f := f
			t.Run(f.label, func(t *testing.T) {
				errs, err := ValidateFile(f.path, WithPublicKeys(keys))
				if err != nil {
					t.Fatalf("ValidateFile(%s): %v", f.path, err)
				}
				if len(errs) != 0 {
					t.Fatalf("expected zero errors, got:\n%s", errs.Error())
				}
			})
		}
	})

	t.Run("invalid", func(t *testing.T) {
		expectations := loadExpectations(t)
		fixtures := discoverFixtures(t, filepath.Join("..", "conformance", "invalid"), "conformance/invalid")

		for _, f := range fixtures {
			f := f
			t.Run(f.label, func(t *testing.T) {
				name := strings.TrimPrefix(f.label, "conformance/invalid/")
				exp, ok := expectations[name]
				if !ok {
					t.Fatalf("no entry in conformance/invalid/expectations.json for %s", name)
				}

				errs, err := ValidateFile(f.path, WithPublicKeys(keys))
				if err != nil {
					t.Fatalf("ValidateFile(%s): %v", f.path, err)
				}

				if exp.BodyNonEmpty != nil {
					hasBodyErr := false
					for _, e := range errs {
						if e.Keyword == "bodyNonEmpty" {
							hasBodyErr = true
						}
					}
					wantErr := !*exp.BodyNonEmpty
					if hasBodyErr != wantErr {
						t.Fatalf("bodyNonEmpty check: want error present=%v, got errors:\n%s", wantErr, errs.Error())
					}
					return
				}

				if len(errs) == 0 {
					t.Fatalf("expected validation to fail, but it passed")
				}
				if !errorsMatchExpectation(errs, exp) {
					t.Fatalf("failed, but not for the expected reason: expected %+v, got:\n%s", exp, errs.Error())
				}
			})
		}
	})
}

// TestExpectationsCrossCheck is A4: every expectations.json key (besides
// _comment) must name a file that exists in conformance/invalid/, and
// every file there must have an entry.
func TestExpectationsCrossCheck(t *testing.T) {
	expectations := loadExpectations(t)

	invalidDir := filepath.Join("..", "conformance", "invalid")
	entries, err := os.ReadDir(invalidDir)
	if err != nil {
		t.Fatalf("reading %s: %v", invalidDir, err)
	}
	files := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || e.Name() == "expectations.json" {
			continue
		}
		files[e.Name()] = true
	}

	for name := range expectations {
		if !files[name] {
			t.Errorf("expectations.json names %q, which does not exist in conformance/invalid/", name)
		}
	}
	for name := range files {
		if _, ok := expectations[name]; !ok {
			t.Errorf("conformance/invalid/%s has no entry in expectations.json", name)
		}
	}
}
