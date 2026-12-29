package verdict

import (
	"fmt"
	"strings"
)

// RenderMarkdown formats a verdict for a GitHub pull request comment.
func RenderMarkdown(v *Verdict) string {
	var b strings.Builder
	icon := map[Result]string{Clean: "✅", Warnings: "⚠️", Conflict: "❌"}
	fmt.Fprintf(&b, "%s **%s** %s (base %s)\n", icon[v.Result], v.Result, codeList(v.Branches, " ↔ "), codeSpan(short(v.Base)))
	for _, f := range v.Findings {
		subject := codeSpan(f.Symbol)
		if f.Symbol == "" {
			subject = codeList(f.Paths, ", ")
		}
		fmt.Fprintf(&b, "\n### %s %s\n\n", codeSpan(f.Class), subject)
		fmt.Fprintf(&b, "- Severity **%s** · confidence **%s**\n", f.Severity, f.Confidence)
		if f.Kind != "" {
			fmt.Fprintf(&b, "- Kind %s\n", codeSpan(f.Kind))
		}
		if f.ChangedAt != nil {
			fmt.Fprintf(&b, "- Changed in %s at %s\n", codeSpan(f.ChangedIn), markdownLocation(*f.ChangedAt))
		}
		if f.OldSignature != "" {
			fmt.Fprintf(&b, "- %s → %s\n", codeSpan(f.OldSignature), codeSpan(f.NewSignature))
		}
		if f.RenamedTo != "" {
			fmt.Fprintf(&b, "- Renamed to %s\n", codeSpan(f.RenamedTo))
		}
		if f.ModifiedAt != nil {
			fmt.Fprintf(&b, "- Modified in %s at %s\n", codeSpan(f.UsedIn), markdownLocation(*f.ModifiedAt))
		}
		for _, cs := range f.CallSites {
			fmt.Fprintf(&b, "- Call in %s at %s — %s\n", codeSpan(f.UsedIn), markdownLocation(cs), codeSpan(cs.Text))
		}
		for _, d := range f.Duplicates {
			fmt.Fprintf(&b, "- Defined at %s\n", markdownLocation(d))
		}
		for _, m := range f.Messages {
			fmt.Fprintf(&b, "- Git %s\n", codeSpan(m))
		}
		fmt.Fprintf(&b, "\n**Suggested action** %s\n", codeSpan(f.SuggestedAction))
	}
	if len(v.Coverage.Unsupported) > 0 {
		fmt.Fprintf(&b, "\n**Unsupported files** %s\n", codeList(v.Coverage.Unsupported, ", "))
	}
	if len(v.Coverage.Partial) > 0 {
		fmt.Fprintf(&b, "\n**Partially parsed files** %s\n", codeList(v.Coverage.Partial, ", "))
	}
	for _, n := range v.Notes {
		fmt.Fprintf(&b, "\n**Note** %s\n", codeSpan(n))
	}
	return b.String()
}

func markdownLocation(l Location) string {
	return codeSpan(fmt.Sprintf("%s:%d", l.File, l.Line))
}

func codeList(items []string, sep string) string {
	spans := make([]string, len(items))
	for i, item := range items {
		spans[i] = codeSpan(item)
	}
	return strings.Join(spans, sep)
}

var markdownBreaks = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")

// Keep repository text on one line. The delimiter has to be longer than
// any run of backticks in the content, including template literals.
func codeSpan(s string) string {
	if s == "" {
		return ""
	}
	s = markdownBreaks.Replace(s)
	longest, run := 0, 0
	for _, c := range s {
		if c == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	delim := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") ||
		(strings.HasPrefix(s, " ") && strings.HasSuffix(s, " ") && strings.Trim(s, " ") != "") {
		s = " " + s + " "
	}
	return delim + s + delim
}
