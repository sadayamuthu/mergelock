package verdict_test

import (
	"strings"
	"testing"

	"github.com/sadayamuthu/mergelock/internal/verdict"
)

func TestMarkdownKeepsCodeInsideItsSpan(t *testing.T) {
	v := &verdict.Verdict{
		Base: "123abcd", Branches: []string{"a", "b"},
		Findings: []verdict.Finding{{
			Class: "signature_caller", Symbol: "run", UsedIn: "b",
			CallSites: []verdict.Location{
				{File: "a.ts", Line: 1, Text: "`a``b`"},
				{File: "b.ts", Line: 2, Text: " run() "},
				{File: "c.ts", Line: 3, Text: "run(\r\n    1)"},
			},
		}},
	}
	verdict.Finalize(v)
	out := verdict.RenderMarkdown(v)
	for _, want := range []string{"``` `a``b` ```", "`  run()  `", "`run(     1)`"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestRenderMarkdown(t *testing.T) {
	v := &verdict.Verdict{Base: "abbacafe123", Branches: []string{"feat/a", "main"}}
	verdict.Finalize(v)
	if got := verdict.RenderMarkdown(v); got != "✅ **clean** `feat/a` ↔ `main` (base `abbacaf`)\n" {
		t.Errorf("clean markdown = %q", got)
	}
	v.Findings = []verdict.Finding{{
		Class: "duplicate_definition", Severity: verdict.SeverityWarning, Confidence: verdict.ConfidenceMedium,
		Symbol: "slugify", Duplicates: []verdict.Location{{File: "a.ts", Line: 1}, {File: "b.ts", Line: 7}},
		SuggestedAction: "Keep one definition.",
	}}
	verdict.Finalize(v)
	if got := verdict.RenderMarkdown(v); !strings.HasPrefix(got, "⚠️ **warnings**") ||
		!strings.Contains(got, "`a.ts:1`") || !strings.Contains(got, "`b.ts:7`") {
		t.Errorf("warning markdown = %q", got)
	}

	v.Findings = append(v.Findings,
		verdict.Finding{Class: "textual", Severity: verdict.SeverityError, Paths: []string{"notes.txt"},
			Messages: []string{"CONFLICT (content)"}, SuggestedAction: "Resolve both edits."},
		verdict.Finding{Class: "add_add", Severity: verdict.SeverityError, Paths: []string{"new.ts"},
			SuggestedAction: "Pick one version."},
		verdict.Finding{Class: "modify_delete", Severity: verdict.SeverityError, Kind: "deleted_symbol_modified",
			Symbol: "draw", ChangedIn: "main", ChangedAt: &verdict.Location{File: "plot.py", Line: 18},
			UsedIn: "feat/a", ModifiedAt: &verdict.Location{File: "plot.py", Line: 19}, RenamedTo: "paint",
			SuggestedAction: "Decide whether draw survives."},
		verdict.Finding{Class: "signature_caller", Severity: verdict.SeverityError, Symbol: "set",
			OldSignature: "set()", NewSignature: "set(key)", UsedIn: "feat/a",
			CallSites:       []verdict.Location{{File: "src/keys.ts", Line: 3, Text: "set(`id`)"}},
			SuggestedAction: "Update callers."},
	)
	v.Coverage = verdict.Coverage{Unsupported: []string{"read me.rb"}, Partial: []string{"app.py"}}
	v.Notes = []string{"multiple_merge_bases"}
	verdict.Finalize(v)
	out := verdict.RenderMarkdown(v)
	if !strings.HasPrefix(out, "❌ **conflict**") || strings.Count(out, "\n### ") != 5 {
		t.Errorf("expected a conflict and five sections:\n%s", out)
	}
	for _, f := range v.Findings {
		if !strings.Contains(out, "### `"+f.Class+"`") || !strings.Contains(out, f.SuggestedAction) {
			t.Errorf("missing %s or its action:\n%s", f.Class, out)
		}
	}
	for _, want := range []string{"`notes.txt`", "`new.ts`", "CONFLICT (content)", "`slugify`", "`plot.py:18`", "`plot.py:19`",
		"`paint`", "`set()` → `set(key)`", "`src/keys.ts:3`", "``set(`id`)``", "`read me.rb`", "`app.py`", "multiple_merge_bases"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}
