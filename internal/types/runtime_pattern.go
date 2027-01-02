package types

// RuntimePatternSupported reports whether the type has a runtime identity
// representable after erasure. Refining type arguments, path-dependent types
// and function signatures have no runtime witness in the current machine.
func RuntimePatternSupported(t *Type) bool {
	t = Repr(t)
	if t == nil {
		return false
	}
	switch t.Kind {
	case TyTop, TyBot:
		return true
	case TyNamed:
		return t.Sym != nil && t.Sym.IsClassLike() && len(t.Args) == 0
	default:
		return false
	}
}

// RuntimePatternMatches compares erased nominal identity and ancestry. Null
// has its own tag; it does not witness an arbitrary nominal reference type.
// Closures are reference values, but their signatures are erased.
func (c *Context) RuntimePatternMatches(t *Type, actual *Symbol, closure bool) bool {
	t = Repr(t)
	if !RuntimePatternSupported(t) {
		return false
	}
	if t.Kind == TyTop || t.Sym == c.Any {
		return true
	}
	if t.Kind == TyBot || t.Sym == c.Nothing {
		return false
	}
	if closure {
		return t.Sym == c.AnyRef
	}
	if actual == nil {
		return false
	}
	if actual == c.Null {
		return t.Sym == c.Null || t.Sym == c.AnyRef
	}
	if actual == t.Sym {
		return true
	}
	for _, ancestor := range c.Linearize(actual) {
		if ancestor == t.Sym {
			return true
		}
	}
	return false
}
