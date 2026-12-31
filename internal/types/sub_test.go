package types

import "testing"

func univ() *Context {
	c := NewContext()
	c.InitUniverse()
	return c
}

func TestLinearization(t *testing.T) {
	c := univ()
	a := c.NewSymbol("A", SymClass)
	b := c.NewSymbol("B", SymTrait)
	cc := c.NewSymbol("C", SymTrait)
	d := c.NewSymbol("D", SymClass)
	a.Parents = []*Type{c.AnyRef.Type}
	a.Type = c.Named(a, nil)
	b.Parents = []*Type{a.Type}
	b.Type = c.Named(b, nil)
	cc.Parents = []*Type{a.Type}
	cc.Type = c.Named(cc, nil)
	d.Parents = []*Type{c.Named(b, nil), c.Named(cc, nil)}
	d.Type = c.Named(d, nil)
	got := names(c.Linearize(d))
	want := []string{"D", "C", "B", "A", "AnyRef", "Any"}
	if stringsJoin(got) != stringsJoin(want) {
		t.Fatalf("lin %v", got)
	}
	intLin := names(c.Linearize(c.Int))
	if stringsJoin(intLin) != "Int,AnyVal,Any" {
		t.Fatalf("int %v", intLin)
	}
}

func TestSubtypeLattice(t *testing.T) {
	c := univ()
	intT := c.IntType()
	str := c.StringType()
	boolT := c.BooleanType()
	top := c.Top
	bot := c.Bot
	fun := c.Fun([]*Type{intT}, intT)
	wide := c.Fun([]*Type{top}, bot)
	union := c.Union(intT, str)
	inter := c.Inter(intT, str)

	if !c.Subtype(intT, top) || !c.Subtype(bot, intT) || !c.Subtype(intT, intT) {
		t.Fatal("basic bounds")
	}
	if c.Subtype(intT, str) || c.Subtype(str, intT) {
		t.Fatal("int and string are unrelated")
	}
	if !c.Subtype(intT, union) || !c.Subtype(str, union) || c.Subtype(boolT, union) {
		t.Fatal("union arms")
	}
	if !c.Subtype(union, top) || c.Subtype(union, intT) {
		t.Fatal("union bound")
	}
	if !c.Subtype(inter, intT) || !c.Subtype(inter, str) || c.Subtype(intT, inter) {
		t.Fatal("intersection")
	}
	// Functions are contravariant in the argument and covariant in the result.
	// Any => Nothing  <:  Int => Int, because Int <: Any and Nothing <: Int.
	if !c.Subtype(wide, fun) {
		t.Fatal("function variance")
	}
	if c.Subtype(fun, wide) {
		t.Fatal("function variance is not symmetric")
	}
	if !c.Subtype(c.LiteralInt(1), intT) || c.Subtype(c.LiteralInt(1), str) {
		t.Fatal("literal int")
	}
	if !c.Subtype(c.LiteralInt(1), c.LiteralInt(1)) || c.Subtype(c.LiteralInt(1), c.LiteralInt(2)) {
		t.Fatal("literal identity")
	}
	if !c.Subtype(c.NullType(), str) || c.Subtype(c.NullType(), intT) {
		t.Fatal("null")
	}
	if !c.Subtype(c.StringType(), c.AnyRef.Type) || c.Subtype(intT, c.AnyRef.Type) {
		t.Fatal("anyref")
	}

	// Transitivity on a finite ground set.
	set := []*Type{bot, intT, str, boolT, top, fun, wide, union, inter, c.LiteralInt(1), c.NullType(), c.AnyRef.Type, c.AnyVal.Type}
	for _, a := range set {
		for _, b := range set {
			for _, d := range set {
				if c.Subtype(a, b) && c.Subtype(b, d) && !c.Subtype(a, d) {
					t.Fatalf("transitivity %s <: %s <: %s", c.Format(a), c.Format(b), c.Format(d))
				}
			}
		}
	}
}

func TestVariance(t *testing.T) {
	c := univ()
	list := c.NewSymbol("List", SymTrait)
	list.Flags = FlagAbstract
	a := c.NewSymbol("A", SymTypeParam)
	a.Variance = Covariant
	a.Skolem = c.Skolem("A", c.Bot, c.Top)
	list.AddMember(a)
	list.Parents = []*Type{c.AnyRef.Type}
	listInt := c.Named(list, []*Type{c.IntType()})
	listAny := c.Named(list, []*Type{c.Top})
	listStr := c.Named(list, []*Type{c.StringType()})
	if !c.Subtype(listInt, listAny) {
		t.Fatal("covariant List[Int] <: List[Any]")
	}
	if c.Subtype(listAny, listInt) || c.Subtype(listInt, listStr) {
		t.Fatal("variance rejected a bad list conversion")
	}
}

func TestConstrainInstantiate(t *testing.T) {
	c := univ()
	a := c.Fresh("A", 1)
	if !c.Constrain(c.IntType(), a) {
		t.Fatal("constrain")
	}
	got := c.Instantiate(a, true)
	if got != c.IntType() {
		t.Fatalf("instantiate %s", c.Format(got))
	}
	free := c.Fresh("B", 1)
	if c.Instantiate(free, true) != c.Error {
		t.Fatal("unconstrained variable should not escape")
	}
}

func TestPathSelection(t *testing.T) {
	c := univ()
	cell := c.NewSymbol("Cell", SymTrait)
	cell.Flags = FlagAbstract
	cell.Parents = []*Type{c.AnyRef.Type}
	cell.Type = c.Named(cell, nil)
	c.installThis(cell)
	elem := c.NewSymbol("Elem", SymType)
	elem.Flags = FlagAbstract
	elem.Type = c.Bot
	elem.Result = c.Top
	elem.Skolem = c.Skolem("Elem", c.Bot, c.Top)
	cell.AddMember(elem)
	param := c.NewSymbol("c", SymTerm)
	param.Flags = FlagParam | FlagStable
	param.Type = cell.Type
	sel := c.Select(&Path{Head: param}, "Elem")
	if !c.Subtype(sel, c.Top) {
		t.Fatal("abstract selection <: Any")
	}
	if c.Subtype(c.IntType(), sel) || c.Subtype(sel, c.IntType()) {
		t.Fatal("abstract selection is not Int")
	}
	// A refined alias Elem = Int makes the selection equal to Int in both directions.
	box := c.NewSymbol("Box", SymClass)
	box.Parents = []*Type{c.AnyRef.Type}
	box.Type = c.Named(box, nil)
	c.installThis(box)
	alias := c.NewSymbol("Elem", SymType)
	alias.Type = c.IntType()
	alias.Result = c.IntType()
	box.AddMember(alias)
	b := c.NewSymbol("b", SymTerm)
	b.Flags = FlagStable | FlagParam
	b.Type = box.Type
	got := c.Select(&Path{Head: b}, "Elem")
	if !c.Subtype(got, c.IntType()) || !c.Subtype(c.IntType(), got) {
		t.Fatalf("alias selection is Int, sub %v super %v (%s)", c.Subtype(got, c.IntType()), c.Subtype(c.IntType(), got), c.Format(got))
	}
}

func TestFuelTerminates(t *testing.T) {
	c := univ()
	c.Fuel = 8
	// A skolem bounded by itself still answers, and a deep union tower finishes.
	v := c.Skolem("A", c.Bot, nil)
	v.Hi = v
	if c.Subtype(v, c.StringType()) {
		t.Fatal("self-bounded skolem is not String")
	}
	tpe := c.IntType()
	for i := 0; i < 40; i++ {
		tpe = c.Union(tpe, c.StringType())
	}
	if !c.Subtype(c.IntType(), tpe) {
		t.Fatal("deep union")
	}
}

func names(syms []*Symbol) []string {
	var out []string
	for _, s := range syms {
		out = append(out, s.Name)
	}
	return out
}

func stringsJoin(xs []string) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ","
		}
		s += x
	}
	return s
}

func TestLinearizationTailIndexMatchesLiteralMerge(t *testing.T) {
	c := univ()
	symbols := make([]*Symbol, 128)
	for i := range symbols {
		symbols[i] = c.NewSymbol("Node", SymTrait)
	}
	copySeqs := func(seqs [][]*Symbol) [][]*Symbol {
		return append([][]*Symbol(nil), seqs...)
	}
	literal := func(seqs [][]*Symbol) ([]*Symbol, int) {
		seqs = copySeqs(seqs)
		var out []*Symbol
		visits := 0
		for {
			var pick *Symbol
		heads:
			for _, s := range seqs {
				if len(s) == 0 {
					continue
				}
				for _, other := range seqs {
					for j := 1; j < len(other); j++ {
						visits++
						if other[j] == s[0] {
							continue heads
						}
					}
				}
				pick = s[0]
				break
			}
			if pick == nil {
				return out, visits
			}
			out = append(out, pick)
			for i, s := range seqs {
				if len(s) != 0 && s[0] == pick {
					seqs[i] = s[1:]
				}
			}
		}
	}
	equal := func(a, b []*Symbol) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	state := uint32(7)
	next := func(bound uint32) int {
		state = state*1664525 + 1013904223
		return int((state >> 8) % bound)
	}
	for trial := 0; trial < 1024; trial++ {
		seqs := make([][]*Symbol, next(9))
		for i := range seqs {
			seqs[i] = make([]*Symbol, next(12))
			for j := range seqs[i] {
				seqs[i][j] = symbols[next(19)]
			}
		}
		want, _ := literal(seqs)
		got, _, _ := mergeLinCounted(copySeqs(seqs))
		if !equal(got, want) || !equal(mergeLin(copySeqs(seqs)), want) {
			t.Fatalf("literal merge disagreement at trial %d", trial)
		}
	}
	// Explicit inconsistent order, duplicate entries and nil heads.
	for _, seqs := range [][][]*Symbol{
		{{symbols[0], symbols[1]}, {symbols[1], symbols[0]}},
		{{symbols[0], symbols[0]}},
		{{nil, symbols[0]}, {symbols[1]}},
	} {
		want, _ := literal(seqs)
		if !equal(mergeLin(copySeqs(seqs)), want) {
			t.Fatal("partial merge order changed")
		}
	}

	wide := make([][]*Symbol, 64)
	for i := range wide {
		wide[i] = append([]*Symbol{symbols[i]}, symbols[64:]...)
	}
	want, visits := literal(wide)
	got, updates, probes := mergeLinCounted(copySeqs(wide))
	if !equal(got, want) || len(got) != 128 || visits != 5767840 || updates != 8192 || probes != 2144 {
		t.Fatalf("wide merge: length=%d literal=%d updates=%d probes=%d", len(got), visits, updates, probes)
	}
	t.Logf("C3 merge: %d literal tail visits, %d indexed tail updates and %d head probes", visits, updates, probes)
}

func TestFailedConstraintPreservesInferenceBounds(t *testing.T) {
	c := univ()
	v := c.Fresh("bounded", 1)
	if !c.Constrain(v, c.IntType()) {
		t.Fatal("setup upper bound")
	}
	lo, hi := v.Lo, v.Hi
	if c.Constrain(c.StringType(), v) {
		t.Fatal("incompatible constraint accepted")
	}
	if v.Lo != lo || v.Hi != hi {
		t.Error("failed lower bound changed inference state")
	}
	if !c.Constrain(c.IntType(), v) {
		t.Error("valid retry rejected after earlier failure")
	}

	w := c.Fresh("lower", 1)
	if !c.Constrain(c.StringType(), w) {
		t.Fatal("setup lower bound")
	}
	lo, hi = w.Lo, w.Hi
	if c.Constrain(w, c.IntType()) {
		t.Fatal("incompatible upper bound accepted")
	}
	if w.Lo != lo || w.Hi != hi {
		t.Error("failed upper bound changed inference state")
	}

	x, y := c.Fresh("parameter", 1), c.Fresh("result", 1)
	found := c.Fun([]*Type{x, y}, c.StringType())
	expected := c.Fun([]*Type{c.IntType(), c.BooleanType()}, c.IntType())
	if c.Constrain(found, expected) {
		t.Fatal("incompatible function accepted")
	}
	if x.Lo != c.Bot || x.Hi != c.Top || y.Lo != c.Bot || y.Hi != c.Top {
		t.Error("late function failure retained earlier parameter bounds")
	}
	if !c.Constrain(c.Fun([]*Type{x, y}, c.StringType()),
		c.Fun([]*Type{c.StringType(), c.IntType()}, c.StringType())) ||
		x.Lo != c.StringType() || y.Lo != c.IntType() {
		t.Error("successful retry failed to commit fresh bounds")
	}
}

func TestFailedInvariantConstraintRestoresBothBounds(t *testing.T) {
	c := univ()
	box := c.NewSymbol("Pair", SymClass)
	for _, name := range []string{"A", "B"} {
		p := c.NewSymbol(name, SymTypeParam)
		p.Variance = Invariant
		p.Skolem = c.Skolem(name, c.Bot, c.Top)
		box.AddMember(p)
	}
	v := c.Fresh("A", 1)
	found := c.Named(box, []*Type{v, c.StringType()})
	expected := c.Named(box, []*Type{c.IntType(), c.IntType()})
	if c.Constrain(found, expected) {
		t.Fatal("incompatible invariant application accepted")
	}
	if v.Lo != c.Bot || v.Hi != c.Top {
		t.Error("failed invariant pair retained one or both bounds")
	}
	expected = c.Named(box, []*Type{c.StringType(), c.StringType()})
	if !c.Constrain(found, expected) || v.Lo != c.StringType() || v.Hi != c.StringType() {
		t.Error("valid invariant retry did not commit both bounds")
	}
}

func TestUnionSubtypingDecomposesLeftBeforeRightChoice(t *testing.T) {
	c := univ()
	atoms := []*Type{c.IntType(), c.StringType(), c.BooleanType()}
	// Deliberately construct raw, differently associated union trees. Real
	// types can be normalized, but the judgment must not rely on pointer equality.
	build := func(mask int, reverse bool) *Type {
		var out *Type
		for step := 0; step < len(atoms); step++ {
			i := step
			if reverse {
				i = len(atoms) - 1 - step
			}
			if mask&(1<<i) == 0 {
				continue
			}
			if out == nil {
				out = atoms[i]
			} else {
				out = &Type{Kind: TyUnion, L: out, R: atoms[i]}
			}
		}
		return out
	}
	for lhs := 1; lhs < 8; lhs++ {
		for rhs := 1; rhs < 8; rhs++ {
			want := lhs&^rhs == 0
			if got := c.Subtype(build(lhs, false), build(rhs, true)); got != want {
				t.Errorf("union mask %03b <: %03b = %v, want %v", lhs, rhs, got, want)
			}
		}
	}
	f1 := c.Fun([]*Type{c.IntType()}, c.IntType())
	f2 := c.Fun([]*Type{c.StringType()}, c.StringType())
	union := &Type{Kind: TyUnion, L: f1, R: f2}
	if !c.Subtype(union, c.Fun([]*Type{c.Bot}, c.Top)) {
		t.Fatal("both function union arms satisfy contravariant/covariant bound")
	}
	if c.Subtype(union, f1) {
		t.Fatal("one compatible arm is insufficient")
	}
}

func TestSelectionCanUseRightLowerBoundAfterLeftUpperFails(t *testing.T) {
	c := univ()
	selection := func(name string, lo, hi *Type) *Type {
		owner := c.NewSymbol(name, SymTrait)
		owner.Flags = FlagAbstract
		owner.Parents = []*Type{c.AnyRef.Type}
		owner.Type = c.Named(owner, nil)
		c.installThis(owner)
		member := c.NewSymbol("Elem", SymType)
		member.Flags = FlagAbstract
		member.Type, member.Result = lo, hi
		member.Skolem = c.Skolem("Elem", lo, hi)
		owner.AddMember(member)
		p := c.NewSymbol(name+"Value", SymTerm)
		p.Flags = FlagStable | FlagParam
		p.Type = owner.Type
		return c.Select(&Path{Head: p}, "Elem")
	}
	left := selection("LeftBound", c.Bot, c.Top)
	right := selection("RightBound", left, c.Top)
	if !c.Subtype(left, right) {
		t.Fatal("left selection is the explicit lower bound of right")
	}
	if c.Subtype(right, left) {
		t.Fatal("lower bound does not prove reciprocal subtyping")
	}
}
