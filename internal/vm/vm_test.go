package vm

import (
	"bytes"
	"context"
	"gots/internal/bytecode"
	"testing"
)

func TestRun(t *testing.T) {
	var out bytes.Buffer
	code := []bytecode.Instruction{{Op: bytecode.OpConst, Arg: 0}, {Op: bytecode.OpConst, Arg: 1}, {Op: bytecode.OpAdd}, {Op: bytecode.OpPrint}, {Op: bytecode.OpPop}, {Op: bytecode.OpReturn}}
	result, ex, err := Run(context.Background(), &State{Output: &out}, code, []string{"2", "3"})
	if err != nil || ex != nil || result != "" || out.String() != "5\n" {
		t.Fatalf("result=%q ex=%v err=%v out=%q", result, ex, err, out.String())
	}
}
