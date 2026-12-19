package validator

import "testing"

func TestReadMarkdown_EmptyBody(t *testing.T) {
	data := []byte("---\nname: Empty rubric\nstages: [implement]\nlabels:\n  - value: approve\n    score: 1.0\n  - value: block\n    score: 0.0\npassingScore: 0.8\n---\n")
	front, body, ok := splitFrontMatter(data)
	if !ok {
		t.Fatalf("splitFrontMatter: no front matter fence found")
	}
	if len(front) == 0 {
		t.Fatalf("front matter is empty")
	}
	errs := checkBodyNonEmpty("f.md", body)
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want 1: %+v", len(errs), errs)
	}
	if errs[0].Keyword != "bodyNonEmpty" {
		t.Fatalf("Keyword = %q, want bodyNonEmpty", errs[0].Keyword)
	}
}

func TestReadMarkdown_NonEmptyBody(t *testing.T) {
	data := []byte("---\nrole: implement\n---\nDo the thing.\n")
	front, body, ok := splitFrontMatter(data)
	if !ok {
		t.Fatalf("splitFrontMatter: no front matter fence found")
	}
	if string(front) != "role: implement" {
		t.Fatalf("front matter = %q", front)
	}
	if errs := checkBodyNonEmpty("f.md", body); len(errs) != 0 {
		t.Fatalf("unexpected errors: %+v", errs)
	}
}

func TestSplitFrontMatter_MissingFence(t *testing.T) {
	if _, _, ok := splitFrontMatter([]byte("no fence here\n")); ok {
		t.Fatalf("expected ok=false when there is no front matter fence")
	}
}
