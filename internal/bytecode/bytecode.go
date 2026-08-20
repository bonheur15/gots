package bytecode

type Op uint8

const (
	OpConst Op = iota
	OpLoad
	OpStore
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpPrint
	OpPop
	OpReturn
	OpNeg
	OpNot
	OpEq
	OpNe
	OpLt
	OpGt
	OpLe
	OpGe
	OpJump
	OpJumpIfFalse
)

type Instruction struct {
	Op   Op
	Arg  int
	Name string
}
