package interpreter

import (
	"fmt"
	"strings"

	"github.com/timepass-lang/timepass/pkg/parser"
)

// Interpreter evaluates a parsed AST by tree-walking
type Interpreter struct {
	globals *Environment
}

// New creates a new Interpreter with built-ins loaded
func New() *Interpreter {
	env := NewEnvironment()
	// Load all built-ins
	for name, fn := range builtins {
		env.SetLet(name, fn)
	}
	return &Interpreter{globals: env}
}

// Eval evaluates a program in the global environment
func (in *Interpreter) Eval(prog *parser.Program) Object {
	return in.evalProgram(prog, in.globals)
}

// EvalWithEnv evaluates in a given environment (used by REPL)
func (in *Interpreter) EvalWithEnv(prog *parser.Program, env *Environment) Object {
	return in.evalProgram(prog, env)
}

// GlobalEnv returns the global environment
func (in *Interpreter) GlobalEnv() *Environment {
	return in.globals
}

// ── Program / Block ───────────────────────────────────────────────────────────

func (in *Interpreter) evalProgram(prog *parser.Program, env *Environment) Object {
	var result Object = &Null{}
	for _, stmt := range prog.Statements {
		result = in.evalStatement(stmt, env)
		if isError(result) {
			return result
		}
		if rv, ok := result.(*ReturnValue); ok {
			return rv.Value
		}
	}
	return result
}

func (in *Interpreter) evalBlock(block *parser.BlockStatement, env *Environment) Object {
	var result Object = &Null{}
	for _, stmt := range block.Statements {
		result = in.evalStatement(stmt, env)
		if isError(result) {
			return result
		}
		if _, ok := result.(*ReturnValue); ok {
			return result
		}
		if _, ok := result.(*BreakValue); ok {
			return result
		}
		if _, ok := result.(*ContinueValue); ok {
			return result
		}
	}
	return result
}

// ── Statements ────────────────────────────────────────────────────────────────

func (in *Interpreter) evalStatement(stmt parser.Statement, env *Environment) Object {
	switch s := stmt.(type) {
	case *parser.LetStatement:
		return in.evalLetStatement(s, env)
	case *parser.VarStatement:
		return in.evalVarStatement(s, env)
	case *parser.AssignStatement:
		return in.evalAssignStatement(s, env)
	case *parser.ReturnStatement:
		return in.evalReturnStatement(s, env)
	case *parser.ExpressionStatement:
		return in.evalExpression(s.Expression, env)
	case *parser.IfStatement:
		return in.evalIfStatement(s, env)
	case *parser.ForStatement:
		return in.evalForStatement(s, env)
	case *parser.WhileStatement:
		return in.evalWhileStatement(s, env)
	case *parser.FunctionStatement:
		return in.evalFunctionStatement(s, env)
	case *parser.StructStatement:
		return in.evalStructStatement(s, env)
	case *parser.GoStatement:
		return in.evalGoStatement(s, env)
	case *parser.BreakStatement:
		return &BreakValue{}
	case *parser.ContinueStatement:
		return &ContinueValue{}
	case *parser.ImportStatement:
		return in.evalImportStatement(s, env)
	default:
		return newError(0, "unknown statement type: %T", stmt)
	}
}

func (in *Interpreter) evalLetStatement(s *parser.LetStatement, env *Environment) Object {
	val := in.evalExpression(s.Value, env)
	if isError(val) {
		return val
	}
	env.SetLet(s.Name, val)
	return &Null{}
}

func (in *Interpreter) evalVarStatement(s *parser.VarStatement, env *Environment) Object {
	val := in.evalExpression(s.Value, env)
	if isError(val) {
		return val
	}
	env.SetVar(s.Name, val)
	return &Null{}
}

func (in *Interpreter) evalAssignStatement(s *parser.AssignStatement, env *Environment) Object {
	val := in.evalExpression(s.Value, env)
	if isError(val) {
		return val
	}
	return in.assignTo(s.Target, s.Op, val, env)
}

func (in *Interpreter) assignTo(target parser.Expression, op string, val Object, env *Environment) Object {
	switch t := target.(type) {
	case *parser.Identifier:
		current, ok := env.Get(t.Value)
		if !ok {
			return newError(0, "undefined variable: %q", t.Value)
		}
		newVal := applyAssignOp(op, current, val)
		if isError(newVal) {
			return newVal
		}
		if !env.Assign(t.Value, newVal) {
			return newError(0, "cannot assign to undefined variable: %q", t.Value)
		}
	case *parser.IndexExpression:
		container := in.evalExpression(t.Left, env)
		if isError(container) {
			return container
		}
		idx := in.evalExpression(t.Index, env)
		if isError(idx) {
			return idx
		}
		switch c := container.(type) {
		case *List:
			i, ok := idx.(*Integer)
			if !ok {
				return newError(0, "list index must be int")
			}
			index := normalizeIndex(i.Value, len(c.Elements))
			if index < 0 || index >= len(c.Elements) {
				return newError(0, "index out of range: %d", i.Value)
			}
			newVal := applyAssignOp(op, c.Elements[index], val)
			if isError(newVal) {
				return newVal
			}
			c.Elements[index] = newVal
		case *Map:
			k := mapKey(idx)
			if op != "=" {
				if existing, ok := c.Entries[k]; ok {
					val = applyAssignOp(op, existing, val)
					if isError(val) {
						return val
					}
				}
			}
			if _, exists := c.Entries[k]; !exists {
				c.Keys = append(c.Keys, idx)
			}
			c.Entries[k] = val
		default:
			return newError(0, "cannot index %s", container.Type())
		}
	case *parser.DotExpression:
		obj := in.evalExpression(t.Left, env)
		if isError(obj) {
			return obj
		}
		inst, ok := obj.(*Instance)
		if !ok {
			return newError(0, "cannot set field on %s", obj.Type())
		}
		newVal := applyAssignOp(op, inst.Fields[t.Right], val)
		if isError(newVal) {
			return newVal
		}
		inst.Fields[t.Right] = newVal
	default:
		return newError(0, "invalid assignment target")
	}
	return &Null{}
}

func applyAssignOp(op string, current, val Object) Object {
	if op == "=" {
		return val
	}
	binOp := strings.TrimSuffix(op, "=")
	return evalInfix(binOp, current, val, 0)
}

func (in *Interpreter) evalReturnStatement(s *parser.ReturnStatement, env *Environment) Object {
	if s.Value == nil {
		return &ReturnValue{Value: &Null{}}
	}
	val := in.evalExpression(s.Value, env)
	if isError(val) {
		return val
	}
	return &ReturnValue{Value: val}
}

func (in *Interpreter) evalIfStatement(s *parser.IfStatement, env *Environment) Object {
	cond := in.evalExpression(s.Condition, env)
	if isError(cond) {
		return cond
	}
	if Truthy(cond) {
		inner := NewEnclosedEnvironment(env)
		return in.evalBlock(s.Then, inner)
	}
	for _, elif := range s.Elif {
		elifCond := in.evalExpression(elif.Condition, env)
		if isError(elifCond) {
			return elifCond
		}
		if Truthy(elifCond) {
			inner := NewEnclosedEnvironment(env)
			return in.evalBlock(elif.Body, inner)
		}
	}
	if s.Else != nil {
		inner := NewEnclosedEnvironment(env)
		return in.evalBlock(s.Else, inner)
	}
	return &Null{}
}

func (in *Interpreter) evalForStatement(s *parser.ForStatement, env *Environment) Object {
	iterable := in.evalExpression(s.Iterable, env)
	if isError(iterable) {
		return iterable
	}

	var elements []Object
	switch v := iterable.(type) {
	case *List:
		elements = v.Elements
	case *String:
		runes := []rune(v.Value)
		elements = make([]Object, len(runes))
		for i, r := range runes {
			elements[i] = &String{Value: string(r)}
		}
	case *Map:
		elements = make([]Object, len(v.Keys))
		copy(elements, v.Keys)
	case *RangeObj:
		for i := v.Start; i < v.End; i++ {
			elements = append(elements, &Integer{Value: i})
		}
	default:
		return newError(0, "for: %s is not iterable", iterable.Type())
	}

	for _, elem := range elements {
		inner := NewEnclosedEnvironment(env)
		inner.SetVar(s.Iterator, elem)
		result := in.evalBlock(s.Body, inner)
		if isError(result) {
			return result
		}
		if _, ok := result.(*BreakValue); ok {
			break
		}
		if _, ok := result.(*ContinueValue); ok {
			continue
		}
		if _, ok := result.(*ReturnValue); ok {
			return result
		}
	}
	return &Null{}
}

func (in *Interpreter) evalWhileStatement(s *parser.WhileStatement, env *Environment) Object {
	for {
		cond := in.evalExpression(s.Condition, env)
		if isError(cond) {
			return cond
		}
		if !Truthy(cond) {
			break
		}
		inner := NewEnclosedEnvironment(env)
		result := in.evalBlock(s.Body, inner)
		if isError(result) {
			return result
		}
		if _, ok := result.(*BreakValue); ok {
			break
		}
		if _, ok := result.(*ContinueValue); ok {
			continue
		}
		if _, ok := result.(*ReturnValue); ok {
			return result
		}
	}
	return &Null{}
}

func (in *Interpreter) evalFunctionStatement(s *parser.FunctionStatement, env *Environment) Object {
	fn := &Function{
		Name:   s.Name,
		Params: s.Params,
		Body:   s.Body,
		Env:    env,
	}
	env.SetLet(s.Name, fn)
	return &Null{}
}

func (in *Interpreter) evalStructStatement(s *parser.StructStatement, env *Environment) Object {
	def := &StructDef{Name: s.Name, Fields: s.Fields}
	env.SetLet(s.Name, def)
	return &Null{}
}

func (in *Interpreter) evalGoStatement(s *parser.GoStatement, env *Environment) Object {
	enclosedEnv := NewEnclosedEnvironment(env)
	go func() {
		in.evalBlock(s.Body, enclosedEnv)
	}()
	return &Null{}
}

func (in *Interpreter) evalImportStatement(s *parser.ImportStatement, env *Environment) Object {
	// Future: load modules from file system
	return newError(0, "import not yet implemented: %q", s.Path)
}

// ── Expressions ───────────────────────────────────────────────────────────────

func (in *Interpreter) evalExpression(expr parser.Expression, env *Environment) Object {
	switch e := expr.(type) {
	case *parser.IntLiteral:
		return &Integer{Value: e.Value}
	case *parser.FloatLiteral:
		return &Float{Value: e.Value}
	case *parser.StringLiteral:
		return &String{Value: e.Value}
	case *parser.BoolLiteral:
		return &Boolean{Value: e.Value}
	case *parser.NullLiteral:
		return &Null{}
	case *parser.Identifier:
		return in.evalIdentifier(e, env)
	case *parser.ListLiteral:
		return in.evalListLiteral(e, env)
	case *parser.MapLiteral:
		return in.evalMapLiteral(e, env)
	case *parser.FunctionLiteral:
		return &Function{Params: e.Params, Body: e.Body, Env: env}
	case *parser.CallExpression:
		return in.evalCallExpression(e, env)
	case *parser.IndexExpression:
		return in.evalIndexExpression(e, env)
	case *parser.DotExpression:
		return in.evalDotExpression(e, env)
	case *parser.StructLiteral:
		return in.evalStructLiteral(e, env)
	case *parser.InfixExpression:
		return in.evalInfixExpression(e, env)
	case *parser.PrefixExpression:
		return in.evalPrefixExpression(e, env)
	case *parser.RangeExpression:
		return in.evalRangeExpression(e, env)
	case *parser.ChanExpression:
		return &Channel{Ch: make(chan Object, 64)}
	case *parser.SendExpression:
		return in.evalSendExpression(e, env)
	case *parser.ReceiveExpression:
		return in.evalReceiveExpression(e, env)
	default:
		return newError(0, "unknown expression type: %T", expr)
	}
}

func (in *Interpreter) evalIdentifier(e *parser.Identifier, env *Environment) Object {
	if val, ok := env.Get(e.Value); ok {
		return val
	}
	return newError(e.Line, "undefined variable: %q", e.Value)
}

func (in *Interpreter) evalListLiteral(e *parser.ListLiteral, env *Environment) Object {
	elems := make([]Object, 0, len(e.Elements))
	for _, el := range e.Elements {
		v := in.evalExpression(el, env)
		if isError(v) {
			return v
		}
		elems = append(elems, v)
	}
	return &List{Elements: elems}
}

func (in *Interpreter) evalMapLiteral(e *parser.MapLiteral, env *Environment) Object {
	m := &Map{Entries: make(map[string]Object)}
	for _, keyExpr := range e.Keys {
		k := in.evalExpression(keyExpr, env)
		if isError(k) {
			return k
		}
		v := in.evalExpression(e.Pairs[keyExpr], env)
		if isError(v) {
			return v
		}
		mk := mapKey(k)
		if _, exists := m.Entries[mk]; !exists {
			m.Keys = append(m.Keys, k)
		}
		m.Entries[mk] = v
	}
	return m
}

func (in *Interpreter) evalCallExpression(e *parser.CallExpression, env *Environment) Object {
	fn := in.evalExpression(e.Function, env)
	if isError(fn) {
		return fn
	}
	args := in.evalExpressions(e.Args, env)
	if len(args) == 1 && isError(args[0]) {
		return args[0]
	}
	return in.applyFunction(fn, args, e.Line)
}

func (in *Interpreter) evalExpressions(exprs []parser.Expression, env *Environment) []Object {
	var result []Object
	for _, e := range exprs {
		v := in.evalExpression(e, env)
		if isError(v) {
			return []Object{v}
		}
		result = append(result, v)
	}
	return result
}

func (in *Interpreter) applyFunction(fn Object, args []Object, line int) Object {
	switch f := fn.(type) {
	case *Function:
		if len(args) != len(f.Params) {
			return newError(line, "wrong number of arguments: expected %d, got %d",
				len(f.Params), len(args))
		}
		inner := NewEnclosedEnvironment(f.Env)
		for i, param := range f.Params {
			inner.SetVar(param.Name, args[i])
		}
		result := in.evalBlock(f.Body, inner)
		if rv, ok := result.(*ReturnValue); ok {
			return rv.Value
		}
		return result
	case *Builtin:
		result := f.Fn(args...)
		return result
	case *StructDef:
		// Calling a struct as a constructor: Person(field1, field2, ...)
		inst := &Instance{Def: f, Fields: make(map[string]Object)}
		if len(args) != len(f.Fields) {
			return newError(line, "struct %s expects %d fields, got %d",
				f.Name, len(f.Fields), len(args))
		}
		for i, field := range f.Fields {
			inst.Fields[field.Name] = args[i]
		}
		return inst
	default:
		return newError(line, "%s is not callable", fn.Type())
	}
}

func (in *Interpreter) evalIndexExpression(e *parser.IndexExpression, env *Environment) Object {
	left := in.evalExpression(e.Left, env)
	if isError(left) {
		return left
	}
	idx := in.evalExpression(e.Index, env)
	if isError(idx) {
		return idx
	}
	switch container := left.(type) {
	case *List:
		i, ok := idx.(*Integer)
		if !ok {
			return newError(e.Line, "list index must be int, got %s", idx.Type())
		}
		index := normalizeIndex(i.Value, len(container.Elements))
		if index < 0 || index >= len(container.Elements) {
			return newError(e.Line, "index out of range: %d (len=%d)", i.Value, len(container.Elements))
		}
		return container.Elements[index]
	case *Map:
		val, ok := container.Entries[mapKey(idx)]
		if !ok {
			return &Null{}
		}
		return val
	case *String:
		i, ok := idx.(*Integer)
		if !ok {
			return newError(e.Line, "string index must be int")
		}
		runes := []rune(container.Value)
		index := normalizeIndex(i.Value, len(runes))
		if index < 0 || index >= len(runes) {
			return newError(e.Line, "string index out of range: %d", i.Value)
		}
		return &String{Value: string(runes[index])}
	default:
		return newError(e.Line, "cannot index %s", left.Type())
	}
}

func (in *Interpreter) evalDotExpression(e *parser.DotExpression, env *Environment) Object {
	left := in.evalExpression(e.Left, env)
	if isError(left) {
		return left
	}
	switch obj := left.(type) {
	case *Instance:
		if val, ok := obj.Fields[e.Right]; ok {
			return val
		}
		return newError(e.Line, "%s has no field %q", obj.Def.Name, e.Right)
	case *Map:
		key := &String{Value: e.Right}
		if val, ok := obj.Entries[mapKey(key)]; ok {
			return val
		}
		return &Null{}
	case *String:
		return in.stringMethod(obj, e.Right, e.Line)
	case *List:
		return in.listMethod(obj, e.Right, e.Line)
	default:
		return newError(e.Line, "%s has no field %q", left.Type(), e.Right)
	}
}

func (in *Interpreter) evalStructLiteral(e *parser.StructLiteral, env *Environment) Object {
	defObj, ok := env.Get(e.Name)
	if !ok {
		return newError(e.Line, "undefined struct: %q", e.Name)
	}
	def, ok := defObj.(*StructDef)
	if !ok {
		return newError(e.Line, "%q is not a struct", e.Name)
	}
	inst := &Instance{Def: def, Fields: make(map[string]Object)}
	for _, key := range e.Keys {
		val := in.evalExpression(e.Fields[key], env)
		if isError(val) {
			return val
		}
		inst.Fields[key] = val
	}
	// Fill missing fields with null
	for _, f := range def.Fields {
		if _, ok := inst.Fields[f.Name]; !ok {
			inst.Fields[f.Name] = &Null{}
		}
	}
	return inst
}

func (in *Interpreter) evalInfixExpression(e *parser.InfixExpression, env *Environment) Object {
	// Short-circuit for && and ||
	if e.Op == "&&" || e.Op == "and" {
		left := in.evalExpression(e.Left, env)
		if isError(left) {
			return left
		}
		if !Truthy(left) {
			return &Boolean{Value: false}
		}
		right := in.evalExpression(e.Right, env)
		if isError(right) {
			return right
		}
		return &Boolean{Value: Truthy(right)}
	}
	if e.Op == "||" || e.Op == "or" {
		left := in.evalExpression(e.Left, env)
		if isError(left) {
			return left
		}
		if Truthy(left) {
			return &Boolean{Value: true}
		}
		right := in.evalExpression(e.Right, env)
		if isError(right) {
			return right
		}
		return &Boolean{Value: Truthy(right)}
	}

	left := in.evalExpression(e.Left, env)
	if isError(left) {
		return left
	}
	right := in.evalExpression(e.Right, env)
	if isError(right) {
		return right
	}
	return evalInfix(e.Op, left, right, e.Line)
}

func evalInfix(op string, left, right Object, line int) Object {
	switch {
	case left.Type() == INTEGER_OBJ && right.Type() == INTEGER_OBJ:
		return evalIntInfix(op, left.(*Integer), right.(*Integer), line)
	case left.Type() == FLOAT_OBJ || right.Type() == FLOAT_OBJ:
		return evalFloatInfix(op, toFloatObj(left), toFloatObj(right), line)
	case left.Type() == STRING_OBJ && right.Type() == STRING_OBJ:
		return evalStringInfix(op, left.(*String), right.(*String), line)
	case op == "==" :
		return &Boolean{Value: objectsEqual(left, right)}
	case op == "!=":
		return &Boolean{Value: !objectsEqual(left, right)}
	default:
		return newError(line, "operator %q not supported for %s and %s", op, left.Type(), right.Type())
	}
}

func evalIntInfix(op string, l, r *Integer, line int) Object {
	switch op {
	case "+":
		return &Integer{Value: l.Value + r.Value}
	case "-":
		return &Integer{Value: l.Value - r.Value}
	case "*":
		return &Integer{Value: l.Value * r.Value}
	case "/":
		if r.Value == 0 {
			return newError(line, "division by zero")
		}
		return &Integer{Value: l.Value / r.Value}
	case "%":
		if r.Value == 0 {
			return newError(line, "modulo by zero")
		}
		return &Integer{Value: l.Value % r.Value}
	case "==":
		return &Boolean{Value: l.Value == r.Value}
	case "!=":
		return &Boolean{Value: l.Value != r.Value}
	case "<":
		return &Boolean{Value: l.Value < r.Value}
	case ">":
		return &Boolean{Value: l.Value > r.Value}
	case "<=":
		return &Boolean{Value: l.Value <= r.Value}
	case ">=":
		return &Boolean{Value: l.Value >= r.Value}
	default:
		return newError(line, "unknown operator: int %s int", op)
	}
}

func evalFloatInfix(op string, l, r *Float, line int) Object {
	switch op {
	case "+":
		return &Float{Value: l.Value + r.Value}
	case "-":
		return &Float{Value: l.Value - r.Value}
	case "*":
		return &Float{Value: l.Value * r.Value}
	case "/":
		if r.Value == 0 {
			return newError(line, "division by zero")
		}
		return &Float{Value: l.Value / r.Value}
	case "==":
		return &Boolean{Value: l.Value == r.Value}
	case "!=":
		return &Boolean{Value: l.Value != r.Value}
	case "<":
		return &Boolean{Value: l.Value < r.Value}
	case ">":
		return &Boolean{Value: l.Value > r.Value}
	case "<=":
		return &Boolean{Value: l.Value <= r.Value}
	case ">=":
		return &Boolean{Value: l.Value >= r.Value}
	default:
		return newError(line, "unknown operator: float %s float", op)
	}
}

func evalStringInfix(op string, l, r *String, line int) Object {
	switch op {
	case "+":
		return &String{Value: l.Value + r.Value}
	case "==":
		return &Boolean{Value: l.Value == r.Value}
	case "!=":
		return &Boolean{Value: l.Value != r.Value}
	case "<":
		return &Boolean{Value: l.Value < r.Value}
	case ">":
		return &Boolean{Value: l.Value > r.Value}
	case "<=":
		return &Boolean{Value: l.Value <= r.Value}
	case ">=":
		return &Boolean{Value: l.Value >= r.Value}
	case "*":
		// "abc" * 3 not supported in infix, use repeat()
		return newError(line, "use repeat(str, n) for string repetition")
	default:
		return newError(line, "unknown operator: str %s str", op)
	}
}

func (in *Interpreter) evalPrefixExpression(e *parser.PrefixExpression, env *Environment) Object {
	right := in.evalExpression(e.Right, env)
	if isError(right) {
		return right
	}
	switch e.Op {
	case "-":
		switch v := right.(type) {
		case *Integer:
			return &Integer{Value: -v.Value}
		case *Float:
			return &Float{Value: -v.Value}
		default:
			return newError(e.Line, "operator - not supported for %s", right.Type())
		}
	case "!", "not":
		return &Boolean{Value: !Truthy(right)}
	default:
		return newError(e.Line, "unknown prefix operator: %s", e.Op)
	}
}

func (in *Interpreter) evalRangeExpression(e *parser.RangeExpression, env *Environment) Object {
	start := in.evalExpression(e.Start, env)
	if isError(start) {
		return start
	}
	end := in.evalExpression(e.End, env)
	if isError(end) {
		return end
	}
	s, ok1 := start.(*Integer)
	en, ok2 := end.(*Integer)
	if !ok1 || !ok2 {
		return newError(e.Line, "range bounds must be integers")
	}
	var elems []Object
	for i := s.Value; i < en.Value; i++ {
		elems = append(elems, &Integer{Value: i})
	}
	return &List{Elements: elems}
}

func (in *Interpreter) evalSendExpression(e *parser.SendExpression, env *Environment) Object {
	ch := in.evalExpression(e.Chan, env)
	if isError(ch) {
		return ch
	}
	val := in.evalExpression(e.Value, env)
	if isError(val) {
		return val
	}
	chanObj, ok := ch.(*Channel)
	if !ok {
		return newError(e.Line, "send: %s is not a channel", ch.Type())
	}
	chanObj.Ch <- val
	return &Null{}
}

func (in *Interpreter) evalReceiveExpression(e *parser.ReceiveExpression, env *Environment) Object {
	ch := in.evalExpression(e.Chan, env)
	if isError(ch) {
		return ch
	}
	chanObj, ok := ch.(*Channel)
	if !ok {
		return newError(e.Line, "receive: %s is not a channel", ch.Type())
	}
	val := <-chanObj.Ch
	return val
}

// ── Method dispatch ───────────────────────────────────────────────────────────

func (in *Interpreter) stringMethod(s *String, method string, line int) Object {
	switch method {
	case "len":
		return &Integer{Value: int64(len([]rune(s.Value)))}
	case "upper":
		return &String{Value: strings.ToUpper(s.Value)}
	case "lower":
		return &String{Value: strings.ToLower(s.Value)}
	case "trim":
		return &String{Value: strings.TrimSpace(s.Value)}
	case "split":
		return &Builtin{Name: "split", Fn: func(args ...Object) Object {
			sep := " "
			if len(args) > 0 {
				if sv, ok := args[0].(*String); ok {
					sep = sv.Value
				}
			}
			parts := strings.Split(s.Value, sep)
			elems := make([]Object, len(parts))
			for i, p := range parts {
				elems[i] = &String{Value: p}
			}
			return &List{Elements: elems}
		}}
	case "contains":
		return &Builtin{Name: "contains", Fn: func(args ...Object) Object {
			if len(args) != 1 {
				return newError(line, "contains() takes 1 argument")
			}
			sub, ok := args[0].(*String)
			if !ok {
				return newError(line, "contains(): argument must be str")
			}
			return &Boolean{Value: strings.Contains(s.Value, sub.Value)}
		}}
	case "replace":
		return &Builtin{Name: "replace", Fn: func(args ...Object) Object {
			if len(args) != 2 {
				return newError(line, "replace() takes 2 arguments")
			}
			old, ok1 := args[0].(*String)
			new_, ok2 := args[1].(*String)
			if !ok1 || !ok2 {
				return newError(line, "replace(): arguments must be str")
			}
			return &String{Value: strings.ReplaceAll(s.Value, old.Value, new_.Value)}
		}}
	case "startswith":
		return &Builtin{Name: "startswith", Fn: func(args ...Object) Object {
			if len(args) != 1 {
				return newError(line, "startswith() takes 1 argument")
			}
			prefix, ok := args[0].(*String)
			if !ok {
				return newError(line, "startswith(): argument must be str")
			}
			return &Boolean{Value: strings.HasPrefix(s.Value, prefix.Value)}
		}}
	case "endswith":
		return &Builtin{Name: "endswith", Fn: func(args ...Object) Object {
			if len(args) != 1 {
				return newError(line, "endswith() takes 1 argument")
			}
			suffix, ok := args[0].(*String)
			if !ok {
				return newError(line, "endswith(): argument must be str")
			}
			return &Boolean{Value: strings.HasSuffix(s.Value, suffix.Value)}
		}}
	default:
		return newError(line, "str has no method %q", method)
	}
}

func (in *Interpreter) listMethod(l *List, method string, line int) Object {
	switch method {
	case "len":
		return &Integer{Value: int64(len(l.Elements))}
	case "append":
		return &Builtin{Name: "append", Fn: func(args ...Object) Object {
			l.Elements = append(l.Elements, args...)
			return l
		}}
	case "pop":
		return &Builtin{Name: "pop", Fn: func(args ...Object) Object {
			return builtinPop(append([]Object{l}, args...)...)
		}}
	case "sort":
		sorted := make([]Object, len(l.Elements))
		copy(sorted, l.Elements)
		return &Builtin{Name: "sort", Fn: func(args ...Object) Object {
			return builtinSort(l)
		}}
	case "reverse":
		return &Builtin{Name: "reverse", Fn: func(args ...Object) Object {
			return builtinReverse(l)
		}}
	case "contains":
		return &Builtin{Name: "contains", Fn: func(args ...Object) Object {
			if len(args) != 1 {
				return newError(line, "contains() takes 1 argument")
			}
			for _, e := range l.Elements {
				if objectsEqual(e, args[0]) {
					return &Boolean{Value: true}
				}
			}
			return &Boolean{Value: false}
		}}
	case "join":
		return &Builtin{Name: "join", Fn: func(args ...Object) Object {
			sep := ""
			if len(args) > 0 {
				if sv, ok := args[0].(*String); ok {
					sep = sv.Value
				}
			}
			parts := make([]string, len(l.Elements))
			for i, e := range l.Elements {
				parts[i] = e.Inspect()
			}
			return &String{Value: strings.Join(parts, sep)}
		}}
	default:
		return newError(line, "list has no method %q", method)
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func normalizeIndex(idx int64, length int) int {
	if idx < 0 {
		return length + int(idx)
	}
	return int(idx)
}

func toFloatObj(o Object) *Float {
	switch v := o.(type) {
	case *Float:
		return v
	case *Integer:
		return &Float{Value: float64(v.Value)}
	}
	return &Float{Value: 0}
}

func objectsEqual(a, b Object) bool {
	if a.Type() != b.Type() {
		// Cross-type numeric comparison
		fa, aIsNum := toNumeric(a)
		fb, bIsNum := toNumeric(b)
		if aIsNum && bIsNum {
			return fa == fb
		}
		return false
	}
	switch av := a.(type) {
	case *Integer:
		return av.Value == b.(*Integer).Value
	case *Float:
		return av.Value == b.(*Float).Value
	case *String:
		return av.Value == b.(*String).Value
	case *Boolean:
		return av.Value == b.(*Boolean).Value
	case *Null:
		return true
	default:
		return a == b // reference equality for complex types
	}
}

func toNumeric(o Object) (float64, bool) {
	switch v := o.(type) {
	case *Integer:
		return float64(v.Value), true
	case *Float:
		return v.Value, true
	}
	return 0, false
}

// RangeObj is used internally by for..in range
type RangeObj struct {
	Start int64
	End   int64
}

func (o *RangeObj) Type() ObjectType { return "range" }
func (o *RangeObj) Inspect() string  { return fmt.Sprintf("%d..%d", o.Start, o.End) }
