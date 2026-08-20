// Command dependencycheck enforces the stdlib-only production dependency policy.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type packageInfo struct {
	ImportPath string
	Standard   bool
	Module     *struct{ Path string }
}

func main() {
	cmd := exec.Command("go", "list", "-deps", "-json", "./...")
	out, err := cmd.StdoutPipe()
	if err != nil {
		fail(err)
	}
	if err := cmd.Start(); err != nil {
		fail(err)
	}
	dec := json.NewDecoder(bufio.NewReader(out))
	violations := []string{}
	for {
		var p packageInfo
		err := dec.Decode(&p)
		if err == io.EOF {
			break
		}
		if err != nil {
			fail(err)
		}
		if p.Standard {
			continue
		}
		if p.Module == nil || (p.Module.Path != "gots" && !strings.HasPrefix(p.Module.Path, "gots/")) {
			violations = append(violations, p.ImportPath)
		}
	}
	if err := cmd.Wait(); err != nil {
		fail(err)
	}
	if len(violations) > 0 {
		for _, path := range violations {
			fmt.Println("non-stdlib dependency:", path)
		}
		fail(fmt.Errorf("dependency policy failed"))
	}
	fmt.Println("dependency policy: OK (stdlib + gots only)")
}

func fail(err error) { fmt.Println("dependency policy:", err); os.Exit(1) }
