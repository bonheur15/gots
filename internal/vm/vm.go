package vm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"

	"gots/internal/bytecode"
)

type State struct {
	Globals  map[string]string
	Output   io.Writer
	Steps    int
	MaxSteps int
}

type Exception struct{ Value string }

func Run(ctx context.Context, state *State, code []bytecode.Instruction, constants []string) (string, *Exception, error) {
	stack := make([]string, 0, 8)
	for pc := 0; pc < len(code); pc++ {
		ins := code[pc]
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		state.Steps++
		if state.MaxSteps > 0 && state.Steps > state.MaxSteps {
			return "", &Exception{"execution limit exceeded"}, nil
		}
		pop := func() (string, error) {
			if len(stack) == 0 {
				return "", errors.New("stack underflow")
			}
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			return v, nil
		}
		switch ins.Op {
		case bytecode.OpConst:
			if ins.Arg < 0 || ins.Arg >= len(constants) {
				return "", nil, fmt.Errorf("bad constant at pc %d", pc)
			}
			stack = append(stack, constants[ins.Arg])
		case bytecode.OpLoad:
			v, ok := state.Globals[ins.Name]
			if !ok {
				return "", &Exception{ins.Name + " is not defined"}, nil
			}
			stack = append(stack, v)
		case bytecode.OpStore:
			v, err := pop()
			if err != nil {
				return "", nil, err
			}
			state.Globals[ins.Name] = v
		case bytecode.OpAdd, bytecode.OpSub, bytecode.OpMul, bytecode.OpDiv:
			r, err := pop()
			if err != nil {
				return "", nil, err
			}
			l, err := pop()
			if err != nil {
				return "", nil, err
			}
			lv, le := strconv.ParseFloat(l, 64)
			rv, re := strconv.ParseFloat(r, 64)
			if le != nil || re != nil {
				if ins.Op == bytecode.OpAdd {
					stack = append(stack, l+r)
				} else {
					return "", &Exception{"operands must be numbers"}, nil
				}
			} else {
				var out float64
				switch ins.Op {
				case bytecode.OpAdd:
					out = lv + rv
				case bytecode.OpSub:
					out = lv - rv
				case bytecode.OpMul:
					out = lv * rv
				case bytecode.OpDiv:
					out = lv / rv
				}
				stack = append(stack, fmt.Sprint(out))
			}
		case bytecode.OpPrint:
			v, err := pop()
			if err != nil {
				return "", nil, err
			}
			if _, err := fmt.Fprintln(state.Output, v); err != nil {
				return "", nil, err
			}
			// JavaScript console methods return undefined. Keep a sentinel on
			// the VM stack so the enclosing expression statement can discard it.
			stack = append(stack, "")
		case bytecode.OpPop:
			if _, err := pop(); err != nil {
				return "", nil, err
			}
		case bytecode.OpReturn:
			if len(stack) == 0 {
				return "", nil, nil
			}
			return stack[len(stack)-1], nil, nil
		case bytecode.OpNeg:
			v, err := pop()
			if err != nil {
				return "", nil, err
			}
			n, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return "", &Exception{"operand must be a number"}, nil
			}
			stack = append(stack, fmt.Sprint(-n))
		case bytecode.OpNot:
			v, err := pop()
			if err != nil {
				return "", nil, err
			}
			stack = append(stack, strconv.FormatBool(!truthy(v)))
		case bytecode.OpEq, bytecode.OpNe, bytecode.OpLt, bytecode.OpGt, bytecode.OpLe, bytecode.OpGe:
			r, err := pop()
			if err != nil {
				return "", nil, err
			}
			l, err := pop()
			if err != nil {
				return "", nil, err
			}
			result := compare(ins.Op, l, r)
			stack = append(stack, strconv.FormatBool(result))
		case bytecode.OpJump:
			if ins.Arg < 0 || ins.Arg >= len(code) {
				return "", nil, fmt.Errorf("bad jump at pc %d", pc)
			}
			pc = ins.Arg - 1
		case bytecode.OpJumpIfFalse:
			v, err := pop()
			if err != nil {
				return "", nil, err
			}
			if !truthy(v) {
				if ins.Arg < 0 || ins.Arg >= len(code) {
					return "", nil, fmt.Errorf("bad conditional jump at pc %d", pc)
				}
				pc = ins.Arg - 1
			}
		}
	}
	return "", nil, nil
}

func truthy(v string) bool {
	if v == "" || v == "false" || v == "null" || v == "undefined" {
		return false
	}
	if n, err := strconv.ParseFloat(v, 64); err == nil {
		return n != 0 && !math.IsNaN(n)
	}
	return true
}

func compare(op bytecode.Op, left, right string) bool {
	ln, le := strconv.ParseFloat(left, 64)
	rn, re := strconv.ParseFloat(right, 64)
	if le == nil && re == nil {
		switch op {
		case bytecode.OpEq:
			return ln == rn
		case bytecode.OpNe:
			return ln != rn
		case bytecode.OpLt:
			return ln < rn
		case bytecode.OpGt:
			return ln > rn
		case bytecode.OpLe:
			return ln <= rn
		case bytecode.OpGe:
			return ln >= rn
		}
	}
	switch op {
	case bytecode.OpEq:
		return left == right
	case bytecode.OpNe:
		return left != right
	case bytecode.OpLt:
		return left < right
	case bytecode.OpGt:
		return left > right
	case bytecode.OpLe:
		return left <= right
	case bytecode.OpGe:
		return left >= right
	}
	return false
}
