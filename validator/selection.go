package validator

import (
	"path"
	"regexp"
	"strings"
)

// pathRules mirrors validate.mjs's resource discovery: file-path shapes relative
// to a tree root that select a schema, independent of
// the filename-prefix convention conformance/ fixtures use. stages/*.md is
// deliberately absent: validate.mjs never validates it either.
var pathRules = []struct {
	pattern *regexp.Regexp
	ref     string
}{
	{regexp.MustCompile(`(^|/)software-factory\.yaml$`), "root"},
	{regexp.MustCompile(`(^|/)evidence/.+\.dsse\.json$`), "evidence"},
	{regexp.MustCompile(`(^|/)agents/[^/]+/agent\.md$`), "agent"},
	{regexp.MustCompile(`(^|/)triggers/[^/]+/trigger\.md$`), "trigger"},
	{regexp.MustCompile(`(^|/)evaluators/[^/]+/evaluator\.md$`), "evaluator"},
	{regexp.MustCompile(`(^|/)environments/[^/]+\.yaml$`), "environment"},
	{regexp.MustCompile(`(^|/)webhooks/[^/]+\.yaml$`), "webhook"},
	{regexp.MustCompile(`(^|/)trials/[^/]+/suite\.yaml$`), "trialSuite"},
	{regexp.MustCompile(`(^|/)trials/[^/]+/cases/[^/]+$`), "trialCase"},
	{regexp.MustCompile(`(^|/)scenarios/[^/]+/suite\.yaml$`), "scenarioSuite"},
	{regexp.MustCompile(`(^|/)scenarios/[^/]+/cases/[^/]+$`), "scenarioCase"},
}

// selectSchemaRef mirrors validate.mjs's schema selection: by hardcoded
// basename, then by path shape, then (for every conformance/valid and
// conformance/invalid fixture) by the basename prefix before the first
// "--", exactly as validate.mjs:221,231 does with
// filename.split("--")[0]. ok is false when relPath names no CSFS file.
func selectSchemaRef(relPath string) (ref string, ok bool) {
	p := strings.ReplaceAll(relPath, "\\", "/")
	base := path.Base(p)

	if base == "evidence-record.json" {
		return "evidence", true
	}
	for _, rule := range pathRules {
		if rule.pattern.MatchString(p) {
			return rule.ref, true
		}
	}
	if idx := strings.Index(base, "--"); idx > 0 {
		return base[:idx], true
	}
	return "", false
}
