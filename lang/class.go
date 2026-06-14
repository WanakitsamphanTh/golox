package lang

type ClassDecl struct {
	name    Token
	super   *Variable
	methods []*FnDecl
}

// type Class implements statement
func (c *ClassDecl) Execute() disruptive {
	current_env.Define(c.name.Lexeme, nil)

	var superClass *Class = nil
	if c.super != nil {
		super := c.super.Eval()
		switch super := super.(type) {
		case *Class:
			superClass = super
		default:
			panic("A super class must be a class")
		}
	}

	class := &Class{c.name.Lexeme, superClass, make(map[string]*Function)}

	for _, methodDecl := range c.methods {
		method := &Function{methodDecl, current_env}
		class.methods[methodDecl.name.Lexeme] = method
	}

	err := current_env.Assign(c.name.Lexeme, class)
	if err != nil {
		return err
	}

	return nil
}

type Class struct {
	name    string
	sup     *Class
	methods map[string]*Function
}

// type Class implements Callable (as constructor)
func (c *Class) call(params []any) (any, disruptive) {
	instance := &Instance{c, make(map[string]any)}
	constructor, ok := c.lookUpMethod(c.name)
	if ok {
		constructor.bind(instance).call(params)
	}
	return instance, nil
}

func (c *Class) arity() int {
	constructor, ok := c.lookUpMethod(c.name)
	if ok {
		return constructor.arity()
	}
	return 0
}

func (c *Class) lookUpMethod(name string) (*Function, bool) {
	fn, ok := c.methods[name]
	if !ok {
		if c.sup != nil {
			return c.sup.lookUpMethod(name)
		}
	}
	return fn, ok
}

type Instance struct {
	class  *Class
	fields map[string]any
}

func (obj *Instance) Get(name string) (any, bool) {
	val, ok := obj.fields[name]
	return val, ok
}

type Get struct {
	obj  Exp
	name Token
}

func (expr *Get) Eval() any {
	obj, ok := expr.obj.Eval().(*Instance)
	if !ok {
		panic("Only instances have properties")
	}

	val, ok := obj.Get(expr.name.Lexeme)
	if ok {
		return val
	}

	if expr.name.Lexeme == obj.class.name {
		panic("Cannot access constructor after object initialization")
	}

	method, ok := obj.class.lookUpMethod(expr.name.Lexeme)
	if ok {
		method = method.bind(obj)
		return method
	}

	panic("Can't find property " + expr.name.Lexeme + " in " + obj.class.name)
}

type Set struct {
	obj  Exp
	name Token
	val  Exp
}

func (expr *Set) Eval() any {
	obj, ok := expr.obj.Eval().(*Instance)
	if !ok {
		panic("Only instances have fields")
	}
	val := expr.val.Eval()
	obj.fields[expr.name.Lexeme] = val
	return val
}

type This struct {
	keyword Token
}

//This implements Exp

func (expr *This) Eval() any {
	return LookUpVariable(expr.keyword.Lexeme, expr)
}
