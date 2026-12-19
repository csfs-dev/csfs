package validator

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// ValidateTree walks root and validates every file selectSchemaRef
// recognizes as a CSFS file (silently skipping the rest, e.g. SPEC.md,
// stages/*.md, README.md). filepath.WalkDir never follows a symlink; this
// additionally reports every symlink it finds as an Error naming it
// (SPEC.md section 2.1, strengthened by this issue from "SHOULD NOT" to an
// error), rather than silently ignoring it or reading through it.
func ValidateTree(root string, opts ...Option) (Errors, error) {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}

	var all Errors
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if d.Type()&fs.ModeSymlink != 0 {
			all = append(all, Error{File: rel, Keyword: "symlink", Message: fmt.Sprintf("symlink not followed: %s", rel)})
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		ref, ok := selectSchemaRef(rel)
		if !ok {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		errs, err := validateContent(rel, ref, data, cfg)
		if err != nil {
			return err
		}
		all = append(all, errs...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return all, nil
}
