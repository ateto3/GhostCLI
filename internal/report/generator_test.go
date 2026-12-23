package report

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReport_AllFormats(t *testing.T) {
	dir := t.TempDir()
	r := NewReport("Test Report")
	r.AddFinding(Finding{
		Title:       "SQL Injection",
		Severity:    "High",
		Endpoint:    "http://example.com/login",
		Description: "Found SQLi in login form",
		Remediation: "Use prepared statements",
		Evidence:    "Error: SQL syntax",
	})

	// JSON
	jsonPath := filepath.Join(dir, "report.json")
	if err := r.SaveJSON(jsonPath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(jsonPath); os.IsNotExist(err) {
		t.Error("JSON not created")
	}

	// Markdown
	mdPath := filepath.Join(dir, "report.md")
	if err := r.SaveMarkdown(mdPath); err != nil {
		t.Fatal(err)
	}

	// PDF
	pdfPath := filepath.Join(dir, "report.pdf")
	if err := r.SavePDF(pdfPath); err != nil {
		t.Fatal(err)
	}
}

func TestSuggestPatch(t *testing.T) {
	f := Finding{Remediation: ""}
	result := SuggestPatch(f, "Apply parameterized queries patch")
	if result != "Apply parameterized queries patch" {
		t.Error("expected AI response as patch")
	}

	f.Remediation = "Use stored procedures"
	result = SuggestPatch(f, "anything")
	if result != "Use stored procedures" {
		t.Error("expected explicit remediation")
	}
}
