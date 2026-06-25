package main

import (
	"strings"
	"testing"
	"time"
)

// renderString renders a report without colour so we can assert on plain text.
func renderString(r *Report) string {
	var b strings.Builder
	renderReport(&b, r, false)
	return b.String()
}

func TestRender_BonusCheckIsNotAFail(t *testing.T) {
	r := &Report{
		Target: "https://example.com/", Profile: "personal", Grade: "B", Score: 84,
		PagesScanned: 1, ScannedAt: time.Now(),
		Checks: []CheckResult{
			{ID: "sitemap", Title: "sitemap.xml present", Layer: "discovery", Weight: 2, Score: 0,
				Remedy: "add a sitemap"},
			{ID: "agent-skills", Title: "publishes an agent-skills index", Layer: "discovery",
				Weight: 0, Score: 0, Bonus: true, Remedy: "publish an index"},
		},
	}
	out := renderString(r)

	// A missing scored check is a real FAIL.
	if !strings.Contains(out, "FAIL") {
		t.Error("a scored check at score 0 should render FAIL")
	}
	// A missing bonus check must read as BONUS, never FAIL.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "agent-skills index") {
			if strings.Contains(line, "FAIL") {
				t.Errorf("bonus check rendered as FAIL: %q", line)
			}
			if !strings.Contains(line, "BONUS") {
				t.Errorf("bonus check should be marked BONUS: %q", line)
			}
		}
	}
}

func TestStatus_BonusNeverFails(t *testing.T) {
	if mark, _ := status(0, true); mark != "BONUS" {
		t.Errorf("unearned bonus mark = %q, want BONUS", mark)
	}
	if mark, _ := status(0, false); mark != "FAIL" {
		t.Errorf("unearned scored mark = %q, want FAIL", mark)
	}
	if mark, _ := status(1, true); mark != "BONUS" {
		t.Errorf("earned bonus mark = %q, want BONUS", mark)
	}
}
