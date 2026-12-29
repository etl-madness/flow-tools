package report

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Severity string

const (
	SeverityInfo         Severity = "INFO"
	SeverityApproximated Severity = "APPROXIMATED"
	SeverityManualReview Severity = "MANUAL_REVIEW"
	SeverityUnsupported  Severity = "UNSUPPORTED"
)

type Finding struct {
	Severity Severity `json:"severity"`
	Object   string   `json:"object"`
	Message  string   `json:"message"`
}

type Report struct {
	Package  string    `json:"package"`
	Findings []Finding `json:"findings"`
}

func New(pkgName string) *Report {
	return &Report{Package: pkgName}
}

func (r *Report) Add(sev Severity, object, msg string) {
	r.Findings = append(r.Findings, Finding{
		Severity: sev,
		Object:   object,
		Message:  msg,
	})
}

func (r *Report) WriteJSON(path string) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (r *Report) WriteMarkdown(path string) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# Migration Report: %s\n\n", r.Package)
	fmt.Fprintf(&b, "Total findings: **%d**\n\n", len(r.Findings))
	if len(r.Findings) == 0 {
		b.WriteString("All components mapped cleanly.\n")
	} else {
		b.WriteString("| Severity | Object | Message |\n")
		b.WriteString("| :--- | :--- | :--- |\n")
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "| %s | `%s` | %s |\n", f.Severity, f.Object, f.Message)
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
