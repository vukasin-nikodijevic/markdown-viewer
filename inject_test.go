package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// A markdown file (or a diff of one) may contain a literal </script>. The
// page injects tab data as JSON inside a <script> block, so a raw "</script>"
// in that data would close the tag early and break the page. Go's
// json.Marshal escapes "<" and ">" into the unicode escape sequences
// \\u003c and \\u003e, which is transparent to JS (it decodes back) but
// neutralizes the breakout. These tests pin that property down.
func TestBuildPageInjectsDiffSafely(t *testing.T) {
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	file := filepath.Join(repo, "doc.md")
	writeFile(t, file, "before\n")
	gitIn(t, repo, "add", "doc.md")
	gitIn(t, repo, "commit", "-qm", "init")
	// The change introduces a literal </script> into both the file and its diff.
	writeFile(t, file, "before\n</script>alert(1)\nafter\n")

	page := buildPage([]openTab{{id: 1, path: file}})

	if !strings.Contains(page, "initTabs([") {
		t.Fatal("page missing initTabs injection")
	}
	// The diff payload must be present.
	if !strings.Contains(page, `"Status":"ok"`) {
		t.Error("page missing diff payload (Status:ok)")
	}
	// The page's own closing tag is the only raw </script>; anything from the
	// injected data must be escaped, so a raw occurrence would be a breakout.
	if n := strings.Count(page, "</script>"); n != 1 {
		t.Errorf("page has %d raw </script> occurrences, want 1 (template only)", n)
	}
	// The escaped form json.Marshal produces must be present, proving the
	// </script> made it in (escaped) rather than being dropped.
	if !strings.Contains(page, `\u003c/script\u003e`) {
		t.Error("escaped </script> not found in page")
	}
}
