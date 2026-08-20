package gots

import (
	"context"
	"io"

	"gots/internal/bytecode"
)

type SourceKind uint8

const (
	SourceScript SourceKind = iota
	SourceModule
)

type SourceSyntax uint8

const (
	SyntaxJavaScript SourceSyntax = iota
	SyntaxTypeScript
	SyntaxTSX
)

type Source struct {
	Name   string
	Text   string
	Kind   SourceKind
	Syntax SourceSyntax
}

type Limits struct {
	MaxSourceBytes int
	MaxSteps       int
}

type Permissions struct {
	ReadPaths  []string
	WritePaths []string
	EnvNames   []string
	NetHosts   []string
}

type Options struct {
	Stdout      io.Writer
	Stderr      io.Writer
	Permissions Permissions
	Limits      Limits
}

type CompileOptions struct{}
type BuildOptions struct {
	OutDir string
	Emit   string // go, binary, or both
}

type HostFunction func(context.Context, []Value) (Value, error)

type Program struct {
	Name   string
	Code   []bytecode.Instruction
	Consts []Value
}

type Artifact struct {
	Directory string
	Binary    string
}
