package interpreter

import (
	"fmt"
	"strings"

	"github.com/timepass-lang/timepass/pkg/parser"
)

// ObjectType identifies the runtime type of a value
type ObjectType string

const (
	INTEGER_OBJ  ObjectType = "int"
	FLOAT_OBJ    ObjectType = "float"
	STRING_OBJ   ObjectType = "str"
	BOOL_OBJ     ObjectType = "bool"
	NULL_OBJ     ObjectType = "null"
	LIST_OBJ     ObjectType = "list"
	MAP_OBJ      ObjectType = "map"
	FUNCTION_OBJ ObjectType = "function"
	BUILTIN_OBJ  ObjectType = "builtin"
	STRUCT_DEF_OBJ ObjectType = "struct_def"
	INSTANCE_OBJ   ObjectType = "instance"
	RETURN_OBJ   ObjectType = "return_value"
	BREAK_OBJ    ObjectType = "break"
	CONTINUE_OBJ ObjectType = "continue"
	CHAN_OBJ      ObjectType = "channel"
	ERROR_OBJ    ObjectType = "error"
)

// Object is the base interface for all runtime values
type Object interface {
	Type() ObjectType
	Inspect() string
}

// ── Primitives ────────────────────────────────────────────────────────────────

type Integer struct{ Value int64 }

func (o *Integer) Type() ObjectType { return INTEGER_OBJ }
func (o *Integer) Inspect() string  { return fmt.Sprintf("%d", o.Value) }

type Float struct{ Value float64 }

func (o *Float) Type() ObjectType { return FLOAT_OBJ }
func (o *Float) Inspect() string  { return fmt.Sprintf("%g", o.Value) }

type String struct{ Value string }

func (o *String) Type() ObjectType { return STRING_OBJ }
func (o *String) Inspect() string  { return o.Value }

type Boolean struct{ Value bool }

func (o *Boolean) Type() ObjectType { return BOOL_OBJ }
func (o *Boolean) Inspect() string {
	if o.Value {
		return "true"
	}
	return "false"
}

type Null struct{}

func (o *Null) Type() ObjectType { return NULL_OBJ }
func (o *Null) Inspect() string  { return "null" }

// ── Collections ───────────────────────────────────────────────────────────────

type List struct {
	Elements []Object
}

func (o *List) Type() ObjectType { return LIST_OBJ }
func (o *List) Inspect() string {
	elems := make([]string, len(o.Elements))
	for i, e := range o.Elements {
		elems[i] = inspectRepr(e)
	}
	return "[" + strings.Join(elems, ", ") + "]"
}

type MapEntry struct {
	Key   Object
	Value Object
}

type Map struct {
	Keys    []Object
	Entries map[string]Object // string key for fast lookup
}

func (o *Map) Type() ObjectType { return MAP_OBJ }
func (o *Map) Inspect() string {
	pairs := make([]string, 0)
	for _, k := range o.Keys {
		v := o.Entries[mapKey(k)]
		pairs = append(pairs, fmt.Sprintf("%s: %s", inspectRepr(k), inspectRepr(v)))
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

func mapKey(o Object) string {
	return fmt.Sprintf("%s:%s", o.Type(), o.Inspect())
}

// ── Functions ─────────────────────────────────────────────────────────────────

type Function struct {
	Params []parser.Param
	Body   *parser.BlockStatement
	Env    *Environment
	Name   string
}

func (o *Function) Type() ObjectType { return FUNCTION_OBJ }
func (o *Function) Inspect() string {
	params := make([]string, len(o.Params))
	for i, p := range o.Params {
		if p.Type != "" {
			params[i] = p.Name + ": " + p.Type
		} else {
			params[i] = p.Name
		}
	}
	return fmt.Sprintf("fun(%s) { ... }", strings.Join(params, ", "))
}

type BuiltinFunction func(args ...Object) Object

type Builtin struct {
	Name string
	Fn   BuiltinFunction
}

func (o *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (o *Builtin) Inspect() string  { return fmt.Sprintf("<builtin:%s>", o.Name) }

// ── Struct ───────────────────────────────────────────────────────────────────

type StructDef struct {
	Name   string
	Fields []parser.StructField
}

func (o *StructDef) Type() ObjectType { return STRUCT_DEF_OBJ }
func (o *StructDef) Inspect() string  { return fmt.Sprintf("<struct %s>", o.Name) }

type Instance struct {
	Def    *StructDef
	Fields map[string]Object
}

func (o *Instance) Type() ObjectType { return INSTANCE_OBJ }
func (o *Instance) Inspect() string {
	parts := make([]string, 0)
	for _, f := range o.Def.Fields {
		v, ok := o.Fields[f.Name]
		if !ok {
			v = &Null{}
		}
		parts = append(parts, fmt.Sprintf("%s: %s", f.Name, inspectRepr(v)))
	}
	return fmt.Sprintf("%s{%s}", o.Def.Name, strings.Join(parts, ", "))
}

// ── Control flow sentinels ────────────────────────────────────────────────────

type ReturnValue struct{ Value Object }

func (o *ReturnValue) Type() ObjectType { return RETURN_OBJ }
func (o *ReturnValue) Inspect() string  { return o.Value.Inspect() }

type BreakValue struct{}

func (o *BreakValue) Type() ObjectType { return BREAK_OBJ }
func (o *BreakValue) Inspect() string  { return "break" }

type ContinueValue struct{}

func (o *ContinueValue) Type() ObjectType { return CONTINUE_OBJ }
func (o *ContinueValue) Inspect() string  { return "continue" }

// ── Channel (goroutine communication) ────────────────────────────────────────

type Channel struct {
	Ch   chan Object
	Name string
}

func (o *Channel) Type() ObjectType { return CHAN_OBJ }
func (o *Channel) Inspect() string  { return "<channel>" }

// ── Error ─────────────────────────────────────────────────────────────────────

type Error struct {
	Message string
	Line    int
}

func (o *Error) Type() ObjectType { return ERROR_OBJ }
func (o *Error) Inspect() string  { return "Error: " + o.Message }

// ── Helpers ──────────────────────────────────────────────────────────────────

// inspectRepr returns quoted string for strings, plain inspect for others
func inspectRepr(o Object) string {
	if s, ok := o.(*String); ok {
		return fmt.Sprintf("%q", s.Value)
	}
	return o.Inspect()
}

// Truthy determines the truthiness of an object
func Truthy(o Object) bool {
	switch v := o.(type) {
	case *Boolean:
		return v.Value
	case *Null:
		return false
	case *Integer:
		return v.Value != 0
	case *Float:
		return v.Value != 0
	case *String:
		return v.Value != ""
	case *List:
		return len(v.Elements) > 0
	case *Map:
		return len(v.Keys) > 0
	default:
		return true
	}
}

func newError(line int, format string, args ...interface{}) *Error {
	return &Error{Message: fmt.Sprintf(format, args...), Line: line}
}

func isError(o Object) bool {
	_, ok := o.(*Error)
	return ok
}
