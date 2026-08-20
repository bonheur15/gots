package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"gots"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version":
		fmt.Println("gots 0.1.0")
	case "run":
		run(os.Args[2:])
	case "check":
		check(os.Args[2:])
	case "build":
		build(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	script := fs.Bool("script", false, "parse as a script")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "gots run: expected one entry file")
		os.Exit(2)
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	kind := gots.SourceModule
	if *script {
		kind = gots.SourceScript
	}
	e, _ := gots.New(gots.Options{})
	_, ex, err := e.RunSource(context.Background(), gots.Source{Name: fs.Arg(0), Text: string(b), Kind: kind})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if ex != nil {
		fmt.Fprintln(os.Stderr, ex)
		os.Exit(1)
	}
}

func check(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	jsonOut := fs.Bool("json", false, "JSON diagnostics")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "gots check: expected one entry file")
		os.Exit(2)
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	e, _ := gots.New(gots.Options{})
	_, ds := e.Compile(context.Background(), gots.Source{Name: fs.Arg(0), Text: string(b), Kind: gots.SourceModule}, gots.CompileOptions{})
	if *jsonOut {
		_ = json.NewEncoder(os.Stdout).Encode(ds)
	} else {
		for _, d := range ds {
			fmt.Fprintf(os.Stdout, "%s:%d:%d: %s\n", d.Code, d.Line, d.Column, d.Message)
		}
	}
	if len(ds) > 0 {
		os.Exit(1)
	}
}

func build(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	out := fs.String("out", "gots-build", "output directory")
	emit := fs.String("emit", "both", "go, binary, or both")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "gots build: expected one entry file")
		os.Exit(2)
	}
	e, _ := gots.New(gots.Options{})
	_, ds, err := e.Build(context.Background(), fs.Arg(0), gots.BuildOptions{OutDir: *out, Emit: *emit})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(ds) > 0 {
		for _, d := range ds {
			fmt.Fprintln(os.Stderr, d.Message)
		}
		os.Exit(1)
	}
	fmt.Println(*out)
}

func usage() { fmt.Fprintln(os.Stderr, "usage: gots {run|check|build|version}") }
