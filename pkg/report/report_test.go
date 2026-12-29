package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewAndAdd(t *testing.T) {
	r := New("TestPkg")
	if r.Package != "TestPkg" {
		t.Fatalf("expected package TestPkg, got %q", r.Package)
	}
	r.Add(SeverityInfo, "Task1", "mapped")
	r.Add(SeverityApproximated, "PC1", "sorted")
	r.Add(SeverityManualReview, "Conn1", "review")
	r.Add(SeverityUnsupported, "Script1", "manual")
	if len(r.Findings) != 4 {
		t.Fatalf("expected 4 findings, got %d", len(r.Findings))
	}
}

func TestWriteJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.report.json")
	r := New("PkgJSON")
	r.Add(SeverityManualReview, "DB1", "check credentials")
	if err := r.WriteJSON(path); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	var decoded Report
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}
	if decoded.Package != "PkgJSON" || len(decoded.Findings) != 1 {
		t.Fatalf("unexpected decoded report: %+v", decoded)
	}
}

func TestWriteMarkdownEmptyAndPopulated(t *testing.T) {
	dir := t.TempDir()
	emptyPath := filepath.Join(dir, "empty.md")
	if err := New("CleanPkg").WriteMarkdown(emptyPath); err != nil {
		t.Fatalf("WriteMarkdown failed: %v", err)
	}
	b, _ := os.ReadFile(emptyPath)
	if !strings.Contains(string(b), "All components mapped cleanly.") {
		t.Errorf("expected clean message, got:\n%s", string(b))
	}
	fullPath := filepath.Join(dir, "full.md")
	full := New("DirtyPkg")
	full.Add(SeverityUnsupported, "MyScript", "needs manual work")
	if err := full.WriteMarkdown(fullPath); err != nil {
		t.Fatalf("WriteMarkdown failed: %v", err)
	}
	b, _ = os.ReadFile(fullPath)
	if !strings.Contains(string(b), "UNSUPPORTED") || !strings.Contains(string(b), "`MyScript`") {
		t.Errorf("unexpected markdown:\n%s", string(b))
	}
}
