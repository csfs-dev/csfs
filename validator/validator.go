package validator

import (
	"bytes"
	"crypto/ed25519"
	"fmt"
	"os"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// config holds the options a caller sets via Option.
type config struct {
	keys map[string]ed25519.PublicKey
}

// Option configures ValidateFile or ValidateTree.
type Option func(*config)

// WithPublicKeys supplies the Ed25519 public keys, keyed by keyid, that a
// DSSE evidence record's signatures may be verified against (SPEC.md
// section 7 names no trust root). Without this option, every evidence
// signature fails closed as a normal Error{Keyword: "signature-verification"}.
func WithPublicKeys(keys map[string]ed25519.PublicKey) Option {
	return func(c *config) { c.keys = keys }
}

// ValidateFile validates a single CSFS file, chosen as YAML, JSON or
// Markdown by its extension and matched to a schema by its path (see
// selectSchemaRef). The returned error is a real I/O or usage error (path
// missing or unreadable, a directory given here, or a path selectSchemaRef
// does not recognize as a CSFS file); a validation failure is always a
// non-empty Errors with this error nil.
func ValidateFile(path string, opts ...Option) (Errors, error) {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s: is a directory, not a file", path)
	}

	ref, ok := selectSchemaRef(path)
	if !ok {
		return nil, fmt.Errorf("%s: not a recognized CSFS file", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return validateContent(path, ref, data, cfg)
}

// validateContent runs the file-kind-specific load (YAML, JSON or
// Markdown front matter + body) and then schema validation, for both
// ValidateFile and ValidateTree.
func validateContent(file, ref string, data []byte, cfg *config) (Errors, error) {
	switch {
	case ref == "evidence":
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return Errors{{File: file, Keyword: "parse-error", Message: err.Error()}}, nil
		}
		return validateEvidenceDoc(file, nil, doc, cfg.keys)

	case strings.HasSuffix(file, ".json"):
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return Errors{{File: file, Keyword: "parse-error", Message: err.Error()}}, nil
		}
		return validateAgainstSchema(file, ref, nil, doc)

	case strings.HasSuffix(file, ".md"):
		front, body, ok := splitFrontMatter(data)
		if !ok {
			return Errors{{File: file, Keyword: "parse-error", Message: "missing YAML frontmatter fence"}}, nil
		}
		value, lines, yamlErrs := loadYAML(file, front)
		if len(yamlErrs) > 0 {
			return yamlErrs, nil
		}
		errs, err := validateAgainstSchema(file, ref, lines, value)
		if err != nil {
			return nil, err
		}
		if ref == "evaluator" {
			errs = append(errs, checkBodyNonEmpty(file, body)...)
		}
		return errs, nil

	default:
		value, lines, yamlErrs := loadYAML(file, data)
		if len(yamlErrs) > 0 {
			return yamlErrs, nil
		}
		return validateAgainstSchema(file, ref, lines, value)
	}
}

func validateAgainstSchema(file, ref string, lines map[string]int, value any) (Errors, error) {
	sch, err := getValidator(ref)
	if err != nil {
		return nil, err
	}
	verr := sch.Validate(value)
	if verr == nil {
		return nil, nil
	}
	ve, ok := verr.(*jsonschema.ValidationError)
	if !ok {
		return nil, verr
	}
	return flattenValidationError(file, ref, lines, ve), nil
}
