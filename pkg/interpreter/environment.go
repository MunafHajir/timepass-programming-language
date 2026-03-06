package interpreter

// Environment stores variable bindings and supports lexical scoping
type Environment struct {
	store  map[string]Object
	outer  *Environment
	mutable map[string]bool // true = var (mutable), false = let (immutable)
}

// NewEnvironment creates a fresh top-level environment
func NewEnvironment() *Environment {
	return &Environment{
		store:   make(map[string]Object),
		mutable: make(map[string]bool),
	}
}

// NewEnclosedEnvironment creates a child scope inside outer
func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

// Get looks up a variable in this scope or any outer scope
func (e *Environment) Get(name string) (Object, bool) {
	val, ok := e.store[name]
	if !ok && e.outer != nil {
		return e.outer.Get(name)
	}
	return val, ok
}

// SetLet defines an immutable binding (let)
func (e *Environment) SetLet(name string, val Object) {
	e.store[name] = val
	e.mutable[name] = false
}

// SetVar defines a mutable binding (var)
func (e *Environment) SetVar(name string, val Object) {
	e.store[name] = val
	e.mutable[name] = true
}

// Assign updates an existing variable, walking up to find the scope it lives in
func (e *Environment) Assign(name string, val Object) bool {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return true
	}
	if e.outer != nil {
		return e.outer.Assign(name, val)
	}
	return false
}

// IsMutable reports whether a variable is declared with var
func (e *Environment) IsMutable(name string) bool {
	if m, ok := e.mutable[name]; ok {
		return m
	}
	if e.outer != nil {
		return e.outer.IsMutable(name)
	}
	return false
}

// IsDefined reports whether name is defined in this exact scope
func (e *Environment) IsDefined(name string) bool {
	_, ok := e.store[name]
	return ok
}
