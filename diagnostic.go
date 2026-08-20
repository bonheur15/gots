package gots

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

type Diagnostic struct {
	Code, Message      string
	Line, Column       int
	Severity           Severity
	File               string
	EndLine, EndColumn int
	Notes              []string
}

func (d Diagnostic) Error() string { return d.FormatText() }
func (d Diagnostic) FormatText() string {
	severity := d.Severity
	if severity == "" {
		severity = SeverityError
	}
	location := ""
	if d.File != "" {
		location = d.File + ":"
	}
	location += fmt.Sprintf("%d:%d", d.Line, d.Column)
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s: %s: %s", location, severity, d.Code, d.Message)
	for _, note := range d.Notes {
		fmt.Fprintf(&b, "\n  note: %s", note)
	}
	return b.String()
}
func (d Diagnostic) JSON() ([]byte, error) { return json.Marshal(d) }
func FormatDiagnostics(ds []Diagnostic) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = d.FormatText()
	}
	return strings.Join(parts, "\n")
}

func diagnosticsError(ds []Diagnostic) error {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = d.FormatText()
	}
	return &diagnosticsList{message: strings.Join(parts, "\n")}
}

type diagnosticsList struct{ message string }

func (e *diagnosticsList) Error() string { return e.message }
