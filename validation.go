package gots

import (
	"path/filepath"

	"gots/internal/bind"
	"gots/internal/source"
	syntaxparser "gots/internal/syntax/parser"
)

func validateSource(src Source) []Diagnostic {
	mode := syntaxparser.ModeJavaScript
	switch src.Syntax {
	case SyntaxTypeScript:
		mode = syntaxparser.ModeTypeScript
	case SyntaxTSX:
		mode = syntaxparser.ModeTSX
	default:
		switch filepath.Ext(src.Name) {
		case ".ts", ".mts":
			mode = syntaxparser.ModeTypeScript
		case ".tsx":
			mode = syntaxparser.ModeTSX
		}
	}
	tree, parseDiagnostics := syntaxparser.Parse(source.New(src.Name, src.Text), syntaxparser.ParseOptions{Mode: mode, Module: src.Kind == SourceModule})
	result := make([]Diagnostic, 0, len(parseDiagnostics))
	for _, d := range parseDiagnostics {
		result = append(result, Diagnostic{Code: d.Code, Message: d.Message, File: src.Name, Line: d.Line, Column: d.Column, EndLine: d.Line, EndColumn: d.Column})
	}
	if tree == nil {
		return result
	}
	bound := bind.Analyze(tree)
	for _, d := range bound.Diagnostics {
		pos := source.New(src.Name, src.Text).Locate(d.Span.Start)
		result = append(result, Diagnostic{Code: d.Code, Message: d.Message, File: src.Name, Line: pos.Line, Column: pos.Column})
	}
	return result
}
