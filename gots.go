package gots

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	"gots/internal/source"
	"gots/internal/syntax/parser"
	"gots/internal/vm"
)

type Engine struct {
	options Options
	globals map[string]Value
	host    map[string]HostFunction
}

func New(options Options) (*Engine, error) {
	if options.Stdout == nil {
		options.Stdout = os.Stdout
	}
	if options.Stderr == nil {
		options.Stderr = os.Stderr
	}
	return &Engine{options: options, globals: make(map[string]Value), host: make(map[string]HostFunction)}, nil
}

func (e *Engine) DefineGlobal(name string, value Value) error {
	if name == "" {
		return errors.New("gots: empty global name")
	}
	e.globals[name] = value
	return nil
}

func (e *Engine) DefineFunction(name string, fn HostFunction) error {
	if name == "" || fn == nil {
		return errors.New("gots: invalid host function")
	}
	e.host[name] = fn
	return nil
}

func (e *Engine) Compile(ctx context.Context, source Source, _ CompileOptions) (*Program, []Diagnostic) {
	if err := ctx.Err(); err != nil {
		return nil, []Diagnostic{{Code: "GOTS0001", Message: err.Error()}}
	}
	if e.options.Limits.MaxSourceBytes > 0 && len(source.Text) > e.options.Limits.MaxSourceBytes {
		return nil, []Diagnostic{{Code: "GOTS0002", Message: "source exceeds configured limit"}}
	}
	return compileSource(source)
}

func (e *Engine) Run(ctx context.Context, program *Program) (Value, *Exception, error) {
	if program == nil {
		return Undefined(), nil, errors.New("gots: nil program")
	}
	return runProgram(ctx, e, program)
}

func (e *Engine) RunSource(ctx context.Context, source Source) (Value, *Exception, error) {
	p, diagnostics := e.Compile(ctx, source, CompileOptions{})
	if len(diagnostics) != 0 {
		return Undefined(), nil, diagnosticsError(diagnostics)
	}
	return e.Run(ctx, p)
}

func (e *Engine) Build(ctx context.Context, entry string, options BuildOptions) (*Artifact, []Diagnostic, error) {
	data, err := os.ReadFile(entry)
	if err != nil {
		return nil, nil, err
	}
	name := filepath.Base(entry)
	if options.OutDir == "" {
		options.OutDir = "gots-build"
	}
	if options.Emit == "" {
		options.Emit = "both"
	}
	if options.Emit != "go" && options.Emit != "binary" && options.Emit != "both" {
		return nil, nil, errors.New("gots: emit must be go, binary, or both")
	}
	if _, diagnostics := e.Compile(ctx, Source{Name: name, Text: string(data), Kind: SourceModule}, CompileOptions{}); len(diagnostics) != 0 {
		return nil, diagnostics, nil
	}
	if err := os.MkdirAll(options.OutDir, 0o755); err != nil {
		return nil, nil, err
	}
	moduleRoot, _ := os.Getwd()
	main := fmt.Sprintf("package main\n\nimport (\n  \"context\"\n  \"log\"\n  \"gots\"\n)\n\nfunc main() {\n  e, err := gots.New(gots.Options{})\n  if err != nil { log.Fatal(err) }\n  _, ex, err := e.RunSource(context.Background(), gots.Source{Name: %q, Text: %q, Kind: gots.SourceModule})\n  if err != nil { log.Fatal(err) }\n  if ex != nil { log.Fatal(ex) }\n}\n", name, string(data))
	mainPath := filepath.Join(options.OutDir, "main.go")
	if err := os.WriteFile(mainPath, []byte(main), 0o644); err != nil {
		return nil, nil, err
	}
	mod := fmt.Sprintf("module generated\n\ngo 1.25\n\nrequire gots v0.0.0\n\nreplace gots => %s\n", filepath.ToSlash(moduleRoot))
	if err := os.WriteFile(filepath.Join(options.OutDir, "go.mod"), []byte(mod), 0o644); err != nil {
		return nil, nil, err
	}
	a := &Artifact{Directory: options.OutDir}
	if options.Emit == "binary" || options.Emit == "both" {
		bin := filepath.Join(options.OutDir, "app"+exeSuffix())
		cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", bin, ".")
		cmd.Dir = options.OutDir
		cmd.Stdout, cmd.Stderr = e.options.Stdout, e.options.Stderr
		if err := cmd.Run(); err != nil {
			return a, nil, err
		}
		a.Binary = bin
	}
	return a, nil, nil
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func compileSource(src Source) (*Program, []Diagnostic) {
	if diagnostics := validateSource(src); len(diagnostics) != 0 {
		return nil, diagnostics
	}
	code, constants, ds := parser.Compile(source.New(src.Name, src.Text))
	if len(ds) != 0 {
		out := make([]Diagnostic, len(ds))
		for i, d := range ds {
			out[i] = Diagnostic{Code: d.Code, Message: d.Message, Line: d.Line, Column: d.Column}
		}
		return nil, out
	}
	values := make([]Value, len(constants))
	for i, c := range constants {
		if n, err := strconv.ParseFloat(c, 64); err == nil {
			values[i] = Number(n)
		} else {
			values[i] = String(c)
		}
	}
	return &Program{Name: src.Name, Code: code, Consts: values}, nil
}

func runProgram(ctx context.Context, e *Engine, p *Program) (Value, *Exception, error) {
	globals := make(map[string]string, len(e.globals))
	for k, v := range e.globals {
		globals[k] = v.String()
	}
	constants := make([]string, len(p.Consts))
	for i, v := range p.Consts {
		constants[i] = v.String()
	}
	result, ex, err := vm.Run(ctx, &vm.State{Globals: globals, Output: e.options.Stdout, MaxSteps: e.options.Limits.MaxSteps}, p.Code, constants)
	if err != nil {
		return Undefined(), nil, err
	}
	if ex != nil {
		return Undefined(), &Exception{Value: String(ex.Value)}, nil
	}
	if result == "" || result == "undefined" {
		return Undefined(), nil, nil
	}
	if result == "null" {
		return Null(), nil, nil
	}
	if result == "true" {
		return Boolean(true), nil, nil
	}
	if result == "false" {
		return Boolean(false), nil, nil
	}
	if n, err := strconv.ParseFloat(result, 64); err == nil {
		return Number(n), nil, nil
	}
	return String(result), nil, nil
}
