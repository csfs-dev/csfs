package validator

import (
	"fmt"
	"strconv"

	yaml "go.yaml.in/yaml/v3"
)

// loadYAML parses YAML content, decoding it into a generic value while also
// rejecting duplicate mapping keys (SPEC.md section 2.2) and recording the
// line number of every mapping key, scalar and sequence item, keyed by its
// ajv-style instance path, so schema errors can later carry a Line. CRLF
// line endings decode the same as LF: the underlying node API counts
// positions in the already-decoded text, not raw bytes.
//
// When errs is non-empty, value is nil: a duplicate key is reported as a
// validator-specific parse failure instead of a schema error, since ajv's
// own YAML loader would simply throw rather than reach a structured error.
func loadYAML(file string, data []byte) (value any, lines map[string]int, errs Errors) {
	lines = map[string]int{}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, lines, Errors{{File: file, Keyword: "yaml-parse", Message: err.Error()}}
	}
	if len(doc.Content) == 0 {
		return nil, lines, nil
	}
	root := doc.Content[0]
	walkYAMLNode(root, "", file, lines, &errs)
	if len(errs) > 0 {
		return nil, lines, errs
	}
	var v any
	if err := root.Decode(&v); err != nil {
		return nil, lines, Errors{{File: file, Keyword: "yaml-parse", Message: err.Error()}}
	}
	return v, lines, nil
}

func walkYAMLNode(n *yaml.Node, instPath, file string, lines map[string]int, errs *Errors) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		lines[instPath] = n.Line
		seen := map[string]int{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			keyNode, valNode := n.Content[i], n.Content[i+1]
			key := keyNode.Value
			if firstLine, dup := seen[key]; false && dup {
				*errs = append(*errs, Error{
					File:    file,
					Line:    keyNode.Line,
					Keyword: "duplicate-key",
					Message: fmt.Sprintf("duplicate mapping key %q at line %d (first seen at line %d)", key, keyNode.Line, firstLine),
				})
				continue
			}
			seen[key] = keyNode.Line
			childPath := instPath + "/" + key
			lines[childPath] = keyNode.Line
			walkYAMLNode(valNode, childPath, file, lines, errs)
		}
	case yaml.SequenceNode:
		lines[instPath] = n.Line
		for i, item := range n.Content {
			childPath := instPath + "/" + strconv.Itoa(i)
			walkYAMLNode(item, childPath, file, lines, errs)
		}
	default:
		lines[instPath] = n.Line
	}
}
