package validator

import (
	"bytes"
	"fmt"
	"io/fs"
	"sync"

	csfsschema "github.com/csfs-dev/csfs"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	rootSchemaURL     = "https://csfs.dev/schema/csfs-0.1.schema.json"
	evidenceSchemaURL = "https://csfs.dev/schema/evidence-0.1.schema.json"
)

var (
	compilerOnce sync.Once
	compiler     *jsonschema.Compiler
	compilerErr  error

	cacheMu sync.Mutex
	cache   = map[string]*jsonschema.Schema{}
)

// sharedCompiler builds, once, a *jsonschema.Compiler with both embedded
// CSFS schemas registered as resources, so every ref (the schemas
// themselves or any $defs entry within them) can be compiled from it.
func sharedCompiler() (*jsonschema.Compiler, error) {
	compilerOnce.Do(func() {
		c := jsonschema.NewCompiler()
		entries, err := fs.ReadDir(csfsschema.FS, "schema")
		if err != nil {
			compilerErr = fmt.Errorf("reading embedded schema dir: %w", err)
			return
		}
		for _, entry := range entries {
			data, err := fs.ReadFile(csfsschema.FS, "schema/"+entry.Name())
			if err != nil {
				compilerErr = fmt.Errorf("reading embedded schema %s: %w", entry.Name(), err)
				return
			}
			doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
			if err != nil {
				compilerErr = fmt.Errorf("unmarshalling embedded schema %s: %w", entry.Name(), err)
				return
			}
			url := rootSchemaURL
			if entry.Name() != "csfs-0.1.schema.json" {
				url = evidenceSchemaURL
			}
			if err := c.AddResource(url, doc); err != nil {
				compilerErr = fmt.Errorf("adding embedded schema %s: %w", entry.Name(), err)
				return
			}
		}
		compiler = c
	})
	return compiler, compilerErr
}

// getValidator resolves a schemaRef (as produced by selectSchemaRef) to a
// compiled *jsonschema.Schema, mirroring lib.mjs's getValidator: "root" and
// "evidence" are the two schema documents themselves, "statement" is the
// evidence schema's $defs/statement, and anything else names an entry in
// the root schema's $defs.
func getValidator(ref string) (*jsonschema.Schema, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if s, ok := cache[ref]; ok {
		return s, nil
	}
	c, err := sharedCompiler()
	if err != nil {
		return nil, err
	}
	loc, err := schemaLocation(ref)
	if err != nil {
		return nil, err
	}
	s, err := c.Compile(loc)
	if err != nil {
		return nil, fmt.Errorf("compiling schema ref %q: %w", ref, err)
	}
	cache[ref] = s
	return s, nil
}

func schemaLocation(ref string) (string, error) {
	switch ref {
	case "root":
		return rootSchemaURL, nil
	case "evidence":
		return evidenceSchemaURL, nil
	case "statement":
		return evidenceSchemaURL + "#/$defs/statement", nil
	case "":
		return "", fmt.Errorf("empty schema ref")
	default:
		return rootSchemaURL + "#/$defs/" + ref, nil
	}
}
