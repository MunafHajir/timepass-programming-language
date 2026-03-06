package interpreter

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// builtins maps names to built-in function objects
var builtins = map[string]*Builtin{
	// I/O
	"print":   {Name: "print", Fn: builtinPrint},
	"println": {Name: "println", Fn: builtinPrintln},
	"input":   {Name: "input", Fn: builtinInput},

	// Type conversion
	"int":   {Name: "int", Fn: builtinInt},
	"float": {Name: "float", Fn: builtinFloat},
	"str":   {Name: "str", Fn: builtinStr},
	"bool":  {Name: "bool", Fn: builtinBool},

	// Type introspection
	"type": {Name: "type", Fn: builtinType},

	// Collections
	"len":    {Name: "len", Fn: builtinLen},
	"range":  {Name: "range", Fn: builtinRange},
	"append": {Name: "append", Fn: builtinAppend},
	"pop":    {Name: "pop", Fn: builtinPop},
	"keys":   {Name: "keys", Fn: builtinKeys},
	"values": {Name: "values", Fn: builtinValues},
	"has":    {Name: "has", Fn: builtinHas},
	"delete": {Name: "delete", Fn: builtinDelete},
	"sort":   {Name: "sort", Fn: builtinSort},
	"reverse":{Name: "reverse", Fn: builtinReverse},
	"slice":  {Name: "slice", Fn: builtinSlice},

	// String
	"split":     {Name: "split", Fn: builtinSplit},
	"join":      {Name: "join", Fn: builtinJoin},
	"upper":     {Name: "upper", Fn: builtinUpper},
	"lower":     {Name: "lower", Fn: builtinLower},
	"trim":      {Name: "trim", Fn: builtinTrim},
	"contains":  {Name: "contains", Fn: builtinContains},
	"startswith":{Name: "startswith", Fn: builtinStartsWith},
	"endswith":  {Name: "endswith", Fn: builtinEndsWith},
	"replace":   {Name: "replace", Fn: builtinReplace},

	// Math
	"abs":   {Name: "abs", Fn: builtinAbs},
	"max":   {Name: "max", Fn: builtinMax},
	"min":   {Name: "min", Fn: builtinMin},
	"sqrt":  {Name: "sqrt", Fn: builtinSqrt},
	"pow":   {Name: "pow", Fn: builtinPow},
	"floor": {Name: "floor", Fn: builtinFloor},
	"ceil":  {Name: "ceil", Fn: builtinCeil},
	"round": {Name: "round", Fn: builtinRound},
	"rand":  {Name: "rand", Fn: builtinRand},

	// System
	"exit":   {Name: "exit", Fn: builtinExit},
	"panic":  {Name: "panic", Fn: builtinPanic},
	"assert": {Name: "assert", Fn: builtinAssert},
	"format": {Name: "format", Fn: builtinFormat},

	// Time
	"now":   {Name: "now", Fn: builtinNow},
	"sleep": {Name: "sleep", Fn: builtinSleep},
}

// ── I/O ──────────────────────────────────────────────────────────────────────

func builtinPrint(args ...Object) Object {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.Inspect()
	}
	fmt.Print(strings.Join(parts, " "))
	return &Null{}
}

func builtinPrintln(args ...Object) Object {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = a.Inspect()
	}
	fmt.Println(strings.Join(parts, " "))
	return &Null{}
}

func builtinInput(args ...Object) Object {
	if len(args) > 0 {
		fmt.Print(args[0].Inspect())
	}
	var line string
	fmt.Scanln(&line)
	return &String{Value: line}
}

// ── Type Conversion ───────────────────────────────────────────────────────────

func builtinInt(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "int() takes exactly 1 argument, got %d", len(args))
	}
	switch v := args[0].(type) {
	case *Integer:
		return v
	case *Float:
		return &Integer{Value: int64(v.Value)}
	case *String:
		n, err := strconv.ParseInt(strings.TrimSpace(v.Value), 10, 64)
		if err != nil {
			return newError(0, "int(): cannot convert %q to int", v.Value)
		}
		return &Integer{Value: n}
	case *Boolean:
		if v.Value {
			return &Integer{Value: 1}
		}
		return &Integer{Value: 0}
	default:
		return newError(0, "int(): cannot convert %s to int", args[0].Type())
	}
}

func builtinFloat(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "float() takes exactly 1 argument, got %d", len(args))
	}
	switch v := args[0].(type) {
	case *Float:
		return v
	case *Integer:
		return &Float{Value: float64(v.Value)}
	case *String:
		f, err := strconv.ParseFloat(strings.TrimSpace(v.Value), 64)
		if err != nil {
			return newError(0, "float(): cannot convert %q to float", v.Value)
		}
		return &Float{Value: f}
	default:
		return newError(0, "float(): cannot convert %s to float", args[0].Type())
	}
}

func builtinStr(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "str() takes exactly 1 argument, got %d", len(args))
	}
	return &String{Value: args[0].Inspect()}
}

func builtinBool(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "bool() takes exactly 1 argument, got %d", len(args))
	}
	return &Boolean{Value: Truthy(args[0])}
}

func builtinType(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "type() takes exactly 1 argument, got %d", len(args))
	}
	return &String{Value: string(args[0].Type())}
}

// ── Collections ───────────────────────────────────────────────────────────────

func builtinLen(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "len() takes exactly 1 argument, got %d", len(args))
	}
	switch v := args[0].(type) {
	case *String:
		return &Integer{Value: int64(len([]rune(v.Value)))}
	case *List:
		return &Integer{Value: int64(len(v.Elements))}
	case *Map:
		return &Integer{Value: int64(len(v.Keys))}
	default:
		return newError(0, "len(): unsupported type %s", args[0].Type())
	}
}

func builtinRange(args ...Object) Object {
	switch len(args) {
	case 1:
		end, ok := args[0].(*Integer)
		if !ok {
			return newError(0, "range(): argument must be int")
		}
		elems := make([]Object, end.Value)
		for i := int64(0); i < end.Value; i++ {
			elems[i] = &Integer{Value: i}
		}
		return &List{Elements: elems}
	case 2:
		start, ok1 := args[0].(*Integer)
		end, ok2 := args[1].(*Integer)
		if !ok1 || !ok2 {
			return newError(0, "range(): arguments must be int")
		}
		var elems []Object
		for i := start.Value; i < end.Value; i++ {
			elems = append(elems, &Integer{Value: i})
		}
		return &List{Elements: elems}
	case 3:
		start, ok1 := args[0].(*Integer)
		end, ok2 := args[1].(*Integer)
		step, ok3 := args[2].(*Integer)
		if !ok1 || !ok2 || !ok3 {
			return newError(0, "range(): arguments must be int")
		}
		if step.Value == 0 {
			return newError(0, "range(): step cannot be 0")
		}
		var elems []Object
		for i := start.Value; (step.Value > 0 && i < end.Value) || (step.Value < 0 && i > end.Value); i += step.Value {
			elems = append(elems, &Integer{Value: i})
		}
		return &List{Elements: elems}
	default:
		return newError(0, "range() takes 1-3 arguments, got %d", len(args))
	}
}

func builtinAppend(args ...Object) Object {
	if len(args) < 2 {
		return newError(0, "append() requires at least 2 arguments")
	}
	list, ok := args[0].(*List)
	if !ok {
		return newError(0, "append(): first argument must be list")
	}
	newElems := make([]Object, len(list.Elements))
	copy(newElems, list.Elements)
	newElems = append(newElems, args[1:]...)
	list.Elements = newElems
	return list
}

func builtinPop(args ...Object) Object {
	if len(args) < 1 {
		return newError(0, "pop() requires at least 1 argument")
	}
	list, ok := args[0].(*List)
	if !ok {
		return newError(0, "pop(): first argument must be list")
	}
	if len(list.Elements) == 0 {
		return newError(0, "pop(): list is empty")
	}
	idx := len(list.Elements) - 1
	if len(args) == 2 {
		i, ok := args[1].(*Integer)
		if !ok {
			return newError(0, "pop(): index must be int")
		}
		idx = int(i.Value)
		if idx < 0 || idx >= len(list.Elements) {
			return newError(0, "pop(): index out of range")
		}
	}
	elem := list.Elements[idx]
	list.Elements = append(list.Elements[:idx], list.Elements[idx+1:]...)
	return elem
}

func builtinKeys(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "keys() takes 1 argument")
	}
	m, ok := args[0].(*Map)
	if !ok {
		return newError(0, "keys(): argument must be map")
	}
	elems := make([]Object, len(m.Keys))
	copy(elems, m.Keys)
	return &List{Elements: elems}
}

func builtinValues(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "values() takes 1 argument")
	}
	m, ok := args[0].(*Map)
	if !ok {
		return newError(0, "values(): argument must be map")
	}
	elems := make([]Object, 0, len(m.Keys))
	for _, k := range m.Keys {
		elems = append(elems, m.Entries[mapKey(k)])
	}
	return &List{Elements: elems}
}

func builtinHas(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "has() takes 2 arguments")
	}
	m, ok := args[0].(*Map)
	if !ok {
		return newError(0, "has(): first argument must be map")
	}
	_, exists := m.Entries[mapKey(args[1])]
	return &Boolean{Value: exists}
}

func builtinDelete(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "delete() takes 2 arguments")
	}
	m, ok := args[0].(*Map)
	if !ok {
		return newError(0, "delete(): first argument must be map")
	}
	key := mapKey(args[1])
	if _, exists := m.Entries[key]; exists {
		delete(m.Entries, key)
		for i, k := range m.Keys {
			if mapKey(k) == key {
				m.Keys = append(m.Keys[:i], m.Keys[i+1:]...)
				break
			}
		}
	}
	return &Null{}
}

func builtinSort(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "sort() takes 1 argument")
	}
	list, ok := args[0].(*List)
	if !ok {
		return newError(0, "sort(): argument must be list")
	}
	sorted := make([]Object, len(list.Elements))
	copy(sorted, list.Elements)
	sort.Slice(sorted, func(i, j int) bool {
		return objectLess(sorted[i], sorted[j])
	})
	return &List{Elements: sorted}
}

func objectLess(a, b Object) bool {
	switch av := a.(type) {
	case *Integer:
		if bv, ok := b.(*Integer); ok {
			return av.Value < bv.Value
		}
		if bv, ok := b.(*Float); ok {
			return float64(av.Value) < bv.Value
		}
	case *Float:
		if bv, ok := b.(*Float); ok {
			return av.Value < bv.Value
		}
		if bv, ok := b.(*Integer); ok {
			return av.Value < float64(bv.Value)
		}
	case *String:
		if bv, ok := b.(*String); ok {
			return av.Value < bv.Value
		}
	}
	return a.Inspect() < b.Inspect()
}

func builtinReverse(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "reverse() takes 1 argument")
	}
	switch v := args[0].(type) {
	case *List:
		rev := make([]Object, len(v.Elements))
		for i, e := range v.Elements {
			rev[len(v.Elements)-1-i] = e
		}
		return &List{Elements: rev}
	case *String:
		runes := []rune(v.Value)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		return &String{Value: string(runes)}
	default:
		return newError(0, "reverse(): unsupported type %s", args[0].Type())
	}
}

func builtinSlice(args ...Object) Object {
	if len(args) < 2 || len(args) > 3 {
		return newError(0, "slice() takes 2-3 arguments: slice(list, start [, end])")
	}
	list, ok := args[0].(*List)
	if !ok {
		return newError(0, "slice(): first argument must be list")
	}
	start, ok := args[1].(*Integer)
	if !ok {
		return newError(0, "slice(): start must be int")
	}
	end := int64(len(list.Elements))
	if len(args) == 3 {
		e, ok := args[2].(*Integer)
		if !ok {
			return newError(0, "slice(): end must be int")
		}
		end = e.Value
	}
	if start.Value < 0 {
		start.Value = int64(len(list.Elements)) + start.Value
	}
	if end < 0 {
		end = int64(len(list.Elements)) + end
	}
	if start.Value > int64(len(list.Elements)) || end > int64(len(list.Elements)) {
		return newError(0, "slice(): index out of range")
	}
	return &List{Elements: list.Elements[start.Value:end]}
}

// ── String ────────────────────────────────────────────────────────────────────

func builtinSplit(args ...Object) Object {
	if len(args) < 1 || len(args) > 2 {
		return newError(0, "split() takes 1-2 arguments")
	}
	s, ok := args[0].(*String)
	if !ok {
		return newError(0, "split(): first argument must be str")
	}
	sep := " "
	if len(args) == 2 {
		sv, ok := args[1].(*String)
		if !ok {
			return newError(0, "split(): separator must be str")
		}
		sep = sv.Value
	}
	parts := strings.Split(s.Value, sep)
	elems := make([]Object, len(parts))
	for i, p := range parts {
		elems[i] = &String{Value: p}
	}
	return &List{Elements: elems}
}

func builtinJoin(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "join() takes 2 arguments: join(list, sep)")
	}
	list, ok := args[0].(*List)
	if !ok {
		return newError(0, "join(): first argument must be list")
	}
	sep, ok := args[1].(*String)
	if !ok {
		return newError(0, "join(): separator must be str")
	}
	parts := make([]string, len(list.Elements))
	for i, e := range list.Elements {
		parts[i] = e.Inspect()
	}
	return &String{Value: strings.Join(parts, sep.Value)}
}

func builtinUpper(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "upper() takes 1 argument")
	}
	s, ok := args[0].(*String)
	if !ok {
		return newError(0, "upper(): argument must be str")
	}
	return &String{Value: strings.ToUpper(s.Value)}
}

func builtinLower(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "lower() takes 1 argument")
	}
	s, ok := args[0].(*String)
	if !ok {
		return newError(0, "lower(): argument must be str")
	}
	return &String{Value: strings.ToLower(s.Value)}
}

func builtinTrim(args ...Object) Object {
	if len(args) < 1 {
		return newError(0, "trim() takes 1-2 arguments")
	}
	s, ok := args[0].(*String)
	if !ok {
		return newError(0, "trim(): argument must be str")
	}
	if len(args) == 2 {
		cutset, ok := args[1].(*String)
		if !ok {
			return newError(0, "trim(): cutset must be str")
		}
		return &String{Value: strings.Trim(s.Value, cutset.Value)}
	}
	return &String{Value: strings.TrimSpace(s.Value)}
}

func builtinContains(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "contains() takes 2 arguments")
	}
	switch v := args[0].(type) {
	case *String:
		sub, ok := args[1].(*String)
		if !ok {
			return newError(0, "contains(): second argument must be str")
		}
		return &Boolean{Value: strings.Contains(v.Value, sub.Value)}
	case *List:
		for _, e := range v.Elements {
			if objectEqual(e, args[1]) {
				return &Boolean{Value: true}
			}
		}
		return &Boolean{Value: false}
	default:
		return newError(0, "contains(): unsupported type %s", args[0].Type())
	}
}

func builtinStartsWith(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "startswith() takes 2 arguments")
	}
	s, ok1 := args[0].(*String)
	prefix, ok2 := args[1].(*String)
	if !ok1 || !ok2 {
		return newError(0, "startswith(): arguments must be str")
	}
	return &Boolean{Value: strings.HasPrefix(s.Value, prefix.Value)}
}

func builtinEndsWith(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "endswith() takes 2 arguments")
	}
	s, ok1 := args[0].(*String)
	suffix, ok2 := args[1].(*String)
	if !ok1 || !ok2 {
		return newError(0, "endswith(): arguments must be str")
	}
	return &Boolean{Value: strings.HasSuffix(s.Value, suffix.Value)}
}

func builtinReplace(args ...Object) Object {
	if len(args) != 3 {
		return newError(0, "replace() takes 3 arguments: replace(s, old, new)")
	}
	s, ok1 := args[0].(*String)
	old, ok2 := args[1].(*String)
	new_, ok3 := args[2].(*String)
	if !ok1 || !ok2 || !ok3 {
		return newError(0, "replace(): arguments must be str")
	}
	return &String{Value: strings.ReplaceAll(s.Value, old.Value, new_.Value)}
}

// ── Math ──────────────────────────────────────────────────────────────────────

func builtinAbs(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "abs() takes 1 argument")
	}
	switch v := args[0].(type) {
	case *Integer:
		if v.Value < 0 {
			return &Integer{Value: -v.Value}
		}
		return v
	case *Float:
		return &Float{Value: math.Abs(v.Value)}
	default:
		return newError(0, "abs(): argument must be numeric")
	}
}

func builtinMax(args ...Object) Object {
	if len(args) == 0 {
		return newError(0, "max() requires at least 1 argument")
	}
	if len(args) == 1 {
		list, ok := args[0].(*List)
		if !ok {
			return newError(0, "max(): single argument must be list")
		}
		args = list.Elements
	}
	result := args[0]
	for _, a := range args[1:] {
		if objectLess(result, a) {
			result = a
		}
	}
	return result
}

func builtinMin(args ...Object) Object {
	if len(args) == 0 {
		return newError(0, "min() requires at least 1 argument")
	}
	if len(args) == 1 {
		list, ok := args[0].(*List)
		if !ok {
			return newError(0, "min(): single argument must be list")
		}
		args = list.Elements
	}
	result := args[0]
	for _, a := range args[1:] {
		if objectLess(a, result) {
			result = a
		}
	}
	return result
}

func builtinSqrt(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "sqrt() takes 1 argument")
	}
	f := toFloat(args[0])
	if f == nil {
		return newError(0, "sqrt(): argument must be numeric")
	}
	return &Float{Value: math.Sqrt(f.Value)}
}

func builtinPow(args ...Object) Object {
	if len(args) != 2 {
		return newError(0, "pow() takes 2 arguments")
	}
	base := toFloat(args[0])
	exp := toFloat(args[1])
	if base == nil || exp == nil {
		return newError(0, "pow(): arguments must be numeric")
	}
	return &Float{Value: math.Pow(base.Value, exp.Value)}
}

func builtinFloor(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "floor() takes 1 argument")
	}
	f := toFloat(args[0])
	if f == nil {
		return newError(0, "floor(): argument must be numeric")
	}
	return &Integer{Value: int64(math.Floor(f.Value))}
}

func builtinCeil(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "ceil() takes 1 argument")
	}
	f := toFloat(args[0])
	if f == nil {
		return newError(0, "ceil(): argument must be numeric")
	}
	return &Integer{Value: int64(math.Ceil(f.Value))}
}

func builtinRound(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "round() takes 1 argument")
	}
	f := toFloat(args[0])
	if f == nil {
		return newError(0, "round(): argument must be numeric")
	}
	return &Integer{Value: int64(math.Round(f.Value))}
}

func builtinRand(args ...Object) Object {
	if len(args) == 0 {
		return &Float{Value: rand.Float64()}
	}
	if len(args) == 1 {
		n, ok := args[0].(*Integer)
		if !ok {
			return newError(0, "rand(): argument must be int")
		}
		return &Integer{Value: rand.Int63n(n.Value)}
	}
	return newError(0, "rand() takes 0-1 arguments")
}

// ── System ────────────────────────────────────────────────────────────────────

func builtinExit(args ...Object) Object {
	code := 0
	if len(args) > 0 {
		if n, ok := args[0].(*Integer); ok {
			code = int(n.Value)
		}
	}
	os.Exit(code)
	return &Null{}
}

func builtinPanic(args ...Object) Object {
	msg := "panic"
	if len(args) > 0 {
		msg = args[0].Inspect()
	}
	return newError(0, msg)
}

func builtinAssert(args ...Object) Object {
	if len(args) < 1 {
		return newError(0, "assert() requires at least 1 argument")
	}
	if !Truthy(args[0]) {
		msg := "assertion failed"
		if len(args) > 1 {
			msg = args[1].Inspect()
		}
		return newError(0, msg)
	}
	return &Null{}
}

func builtinFormat(args ...Object) Object {
	if len(args) < 1 {
		return newError(0, "format() requires at least 1 argument")
	}
	fmtStr, ok := args[0].(*String)
	if !ok {
		return newError(0, "format(): first argument must be str")
	}
	goArgs := make([]interface{}, len(args)-1)
	for i, a := range args[1:] {
		goArgs[i] = a.Inspect()
	}
	return &String{Value: fmt.Sprintf(fmtStr.Value, goArgs...)}
}

// ── Time ──────────────────────────────────────────────────────────────────────

func builtinNow(args ...Object) Object {
	return &Integer{Value: time.Now().UnixMilli()}
}

func builtinSleep(args ...Object) Object {
	if len(args) != 1 {
		return newError(0, "sleep() takes 1 argument (milliseconds)")
	}
	ms, ok := args[0].(*Integer)
	if !ok {
		return newError(0, "sleep(): argument must be int (milliseconds)")
	}
	time.Sleep(time.Duration(ms.Value) * time.Millisecond)
	return &Null{}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func toFloat(o Object) *Float {
	switch v := o.(type) {
	case *Float:
		return v
	case *Integer:
		return &Float{Value: float64(v.Value)}
	}
	return nil
}

func objectEqual(a, b Object) bool {
	if a.Type() != b.Type() {
		return false
	}
	return a.Inspect() == b.Inspect()
}
