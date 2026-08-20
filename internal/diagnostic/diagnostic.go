package diagnostic

import (
	"encoding/json"
	"fmt"
)

type Diagnostic struct {
	Code, Message      string
	Line, Column       int
	Severity           string
	File               string
	EndLine, EndColumn int
	Notes              []string
}

func (d Diagnostic) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", d.Code, d.Line, d.Column, d.Message)
}

func (d Diagnostic) JSON() ([]byte, error) { return json.Marshal(d) }
