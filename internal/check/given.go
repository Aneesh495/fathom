package check

import (
	"github.com/Aneesh495/fathom/internal/span"
	"github.com/Aneesh495/fathom/internal/types"
)

// resolveGiven searches lexical givens and the companions of the target type.
// A candidate is more specific when its instantiated type is a subtype of the
// other candidate's type. Two successful incomparable candidates are an error.
// The open set stops a given from requiring itself.
func (ck *Checker) resolveGiven(want *types.Type, sp span.Span) (*types.Symbol, bool) {
	want = types.Repr(want)
	if want == nil || want.IsError() {
		return nil, false
	}
	record := ck.beginGivenTrace(want, sp)
	if record != nil {
		defer ck.endGivenTrace(record)
	}
	if ck.givenOpen == nil {
		ck.givenOpen = map[*types.Type]bool{}
	}
	if ck.givenOpen[want] {
		if record != nil {
			record.Outcome = "recursive"
		}
		return nil, false
	}
	ck.givenOpen[want] = true
	defer delete(ck.givenOpen, want)

	cands := ck.gatherGivens(want)
	type success struct {
		sym    *types.Symbol
		t      *types.Type
		trace  int
		commit func()
	}
	var ok []success
	for _, cand := range cands {
		var got *types.Type
		var good bool
		commit := ck.Ctx.ProbeConstraints(func() {
			got, good = ck.tryGiven(cand, want)
		})
		traceIndex := -1
		if record != nil {
			traceIndex = len(record.Candidates)
			entry := GivenCandidate{Name: cand.Name, Status: "rejected"}
			if good {
				entry.Type = ck.Ctx.Format(got)
				entry.Status = "dominated"
			}
			record.Candidates = append(record.Candidates, entry)
		}
		if good {
			ok = append(ok, success{sym: cand, t: got, trace: traceIndex, commit: commit})
		}
	}
	if len(ok) == 0 {
		return nil, false
	}
	frontier := maximalGivenIndices(len(ok), func(i, j int) bool {
		return ck.Ctx.Subtype(ok[i].t, ok[j].t)
	})
	if record != nil {
		for _, i := range frontier {
			record.Candidates[ok[i].trace].Status = "maximal"
		}
	}
	if len(frontier) == 0 {
		if record != nil {
			record.Outcome = "ambiguous"
		}
		ck.errorf(sp, "ambiguous given instances for %s", ck.Ctx.Format(want))
		return nil, false
	}
	best := frontier[0]
	for _, other := range frontier[1:] {
		// Equivalent maximal instances keep lexical/companion precedence.
		if !ck.Ctx.Subtype(ok[best].t, ok[other].t) ||
			!ck.Ctx.Subtype(ok[other].t, ok[best].t) {
			if record != nil {
				record.Outcome = "ambiguous"
			}
			ck.errorf(sp, "ambiguous given instances for %s", ck.Ctx.Format(want))
			return nil, false
		}
	}
	if record != nil {
		record.Outcome = "selected"
		record.Chosen = ok[best].sym.Name
		record.Candidates[ok[best].trace].Status = "selected"
	}
	ok[best].commit()
	return ok[best].sym, true
}

// maximalGivenIndices returns every undominated candidate in discovery order.
// A strict subtype dominates its supertype. Comparing every unordered pair
// avoids losing an earlier incomparable maximum when the current best is
// replaced by a later, more specific candidate.
func maximalGivenIndices(size int, subtype func(int, int) bool) []int {
	dominated := make([]bool, size)
	for i := 0; i < size; i++ {
		for j := i + 1; j < size; j++ {
			a := subtype(i, j)
			b := subtype(j, i)
			if a && !b {
				dominated[j] = true
			}
			if b && !a {
				dominated[i] = true
			}
		}
	}
	var result []int
	for i, isDominated := range dominated {
		if !isDominated {
			result = append(result, i)
		}
	}
	return result
}

func (ck *Checker) gatherGivens(want *types.Type) []*types.Symbol {
	seen := map[*types.Symbol]bool{}
	var out []*types.Symbol
	add := func(s *types.Symbol) {
		if s == nil || seen[s] || !s.Has(types.FlagGiven) && s.Kind != types.SymTerm {
			return
		}
		if !s.Has(types.FlagGiven) {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for sc := ck.scope; sc != nil; sc = sc.Parent {
		for _, name := range sc.Names() {
			for _, s := range sc.Local(name) {
				add(s)
			}
		}
	}
	for _, s := range ck.given {
		add(s)
	}
	for _, comp := range companionsOf(want) {
		if comp == nil || comp.Scope == nil {
			continue
		}
		for _, name := range comp.Scope.Names() {
			for _, s := range comp.Scope.Local(name) {
				add(s)
			}
		}
		for _, m := range comp.Members {
			add(m)
		}
	}
	return out
}

func companionsOf(t *types.Type) []*types.Symbol {
	t = types.Repr(t)
	if t == nil {
		return nil
	}
	var out []*types.Symbol
	switch t.Kind {
	case types.TyNamed:
		if t.Sym != nil && t.Sym.Companion != nil {
			out = append(out, t.Sym.Companion)
		}
		for _, a := range t.Args {
			out = append(out, companionsOf(a)...)
		}
	case types.TyFun:
		for _, p := range t.Params {
			out = append(out, companionsOf(p)...)
		}
		out = append(out, companionsOf(t.Res)...)
	case types.TyUnion, types.TyInter:
		out = append(out, companionsOf(t.L)...)
		out = append(out, companionsOf(t.R)...)
	}
	return out
}

func (ck *Checker) tryGiven(sym *types.Symbol, want *types.Type) (*types.Type, bool) {
	if sym.Result == nil && sym.Type == nil {
		return nil, false
	}
	subst := map[*types.Type]*types.Type{}
	for _, tp := range sym.TParams {
		if tp.Skolem == nil {
			continue
		}
		subst[tp.Skolem] = ck.Ctx.Fresh(tp.Name, ck.level)
	}
	got := sym.Result
	if got == nil {
		got = sym.Type
	}
	got = substSymType(ck.Ctx, got, subst)
	if !ck.Ctx.Constrain(got, want) && !ck.Ctx.Subtype(types.Repr(got), want) {
		return nil, false
	}
	for _, list := range sym.Lists {
		if !list.Using {
			continue
		}
		for _, p := range list.Params {
			need := substSymType(ck.Ctx, p.Type, subst)
			need = ck.Ctx.Instantiate(need, false)
			if _, ok := ck.resolveGiven(need, sym.Span); !ok {
				return nil, false
			}
		}
	}
	got = ck.Ctx.Instantiate(got, true)
	if got.IsError() {
		return nil, false
	}
	return got, ck.Ctx.Subtype(got, want) || ck.Ctx.Constrain(got, want)
}
