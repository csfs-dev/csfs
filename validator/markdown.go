package validator

import (
	"regexp"
	"strings"
)

// frontMatterPattern mirrors lib.mjs's front-matter fence regex
// (^---\r?\n([\s\S]*?)\r?\n---\r?\n?), ported to Go's RE2 syntax.
var frontMatterPattern = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n?(.*)$`)

// splitFrontMatter splits a CSFS Markdown file into its YAML front matter
// and the Markdown body after the closing fence. ok is false when data has
// no front-matter fence at all.
func splitFrontMatter(data []byte) (frontMatter, body []byte, ok bool) {
	m := frontMatterPattern.FindSubmatch(data)
	if m == nil {
		return nil, nil, false
	}
	return m[1], m[2], true
}

// checkBodyNonEmpty reports SPEC.md section 2.2's rule that an evaluator's
// body (the grading rubric, the text after the front-matter fence) must
// not be empty after trimming whitespace. validate.mjs applies this only
// to evaluator Markdown (validate.mjs:151); callers must only invoke this
// for ref == "evaluator".
func checkBodyNonEmpty(file string, body []byte) Errors {
	if strings.TrimSpace(string(body)) != "" {
		return nil
	}
	return Errors{{File: file, Keyword: "bodyNonEmpty", Message: "evaluator body must not be empty"}}
}
