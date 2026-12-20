package validator

import "testing"

func TestSelectSchemaRef(t *testing.T) {
	cases := []struct {
		path   string
		ref    string
		wantOk bool
	}{
		{"agents/x/agent.md", "agent", true},
		{"conformance/invalid/root--x.yaml", "root", true},
		{"evidence-record.json", "evidence", true},
		{"evidence/run-1/0.dsse.json", "evidence", true},
		{"examples/minimal/evidence/run-1/nested/0.dsse.json", "evidence", true},
		{`examples\minimal\evidence\run-1\0.dsse.json`, "evidence", true},
		{"evidence/x.json", "", false},
		{"notevidence/a.dsse.json", "", false},
		{"foo.dsse.json", "", false},
		{"stages/x.md", "", false},
		{"software-factory.yaml", "root", true},
		{"examples/minimal/software-factory.yaml", "root", true},
		{"triggers/on-pr/trigger.md", "trigger", true},
		{"evaluators/basic/evaluator.md", "evaluator", true},
		{"environments/linux.yaml", "environment", true},
		{"webhooks/github.yaml", "webhook", true},
		{"trials/suite-a/suite.yaml", "trialSuite", true},
		{"trials/suite-a/cases/case-1.yaml", "trialCase", true},
		{"scenarios/suite-a/suite.yaml", "scenarioSuite", true},
		{"scenarios/suite-a/cases/case-1.yaml", "scenarioCase", true},
		{"conformance/valid/agent--import.yaml", "agent", true},
		{"conformance/invalid/evidence--empty-signatures.json", "evidence", true},
		{"conformance/invalid/statement--approver-missing-decision.json", "statement", true},
		{"README.md", "", false},
		{"schema/csfs-0.1.schema.json", "", false},
	}
	for _, c := range cases {
		ref, ok := selectSchemaRef(c.path)
		if ref != c.ref || ok != c.wantOk {
			t.Errorf("selectSchemaRef(%q) = (%q, %v), want (%q, %v)", c.path, ref, ok, c.ref, c.wantOk)
		}
	}
}
