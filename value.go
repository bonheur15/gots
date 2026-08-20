package gots

import "fmt"

// Value is the public representation of a JavaScript value for the initial
// embedding API. The representation is intentionally opaque so the runtime
// can evolve without breaking callers.
type Value struct {
	kind valueKind
	num  float64
	str  string
	bool bool
}

type valueKind uint8

const (
	valueUndefined valueKind = iota
	valueNull
	valueNumber
	valueString
	valueBoolean
)

func Undefined() Value                    { return Value{kind: valueUndefined} }
func Null() Value                         { return Value{kind: valueNull} }
func Number(v float64) Value              { return Value{kind: valueNumber, num: v} }
func String(v string) Value               { return Value{kind: valueString, str: v} }
func Boolean(v bool) Value                { return Value{kind: valueBoolean, bool: v} }
func (v Value) IsUndefined() bool         { return v.kind == valueUndefined }
func (v Value) AsNumber() (float64, bool) { return v.num, v.kind == valueNumber }
func (v Value) AsString() (string, bool)  { return v.str, v.kind == valueString }
func (v Value) AsBoolean() (bool, bool)   { return v.bool, v.kind == valueBoolean }

func (v Value) String() string {
	switch v.kind {
	case valueNull:
		return "null"
	case valueNumber:
		return fmt.Sprint(v.num)
	case valueString:
		return v.str
	case valueBoolean:
		return fmt.Sprint(v.bool)
	default:
		return "undefined"
	}
}

// Exception represents an uncaught JavaScript exception.
type Exception struct {
	Value Value
	Stack []Frame
}

type Frame struct {
	File   string
	Line   int
	Column int
}

func (e *Exception) Error() string {
	if e == nil {
		return ""
	}
	return "uncaught exception: " + e.Value.String()
}
