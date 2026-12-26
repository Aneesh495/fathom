package positive

import "testing"

func simpleFormulas() []Formula {
	leaves := []Node{{Kind: False}, {Kind: True}, {Kind: Atom, Atom: 0}, {Kind: Atom, Atom: 1}, {Kind: Atom, Atom: 2}}
	var forms []Formula
	for _, x := range leaves {
		forms = append(forms, Formula{Atoms: 3, Nodes: []Node{x}})
		for _, y := range leaves {
			for _, kind := range []Kind{And, Or} {
				forms = append(forms, Formula{Atoms: 3, Nodes: []Node{x, y, {Kind: kind, Left: 0, Right: 1}}})
			}
		}
	}
	return forms
}

func TestInclusionDirectValuationsAndMinimalCounterexamples(t *testing.T) {
	forms := simpleFormulas()
	cases := 0
	for _, a := range forms {
		for _, b := range forms {
			included := true
			var first uint64
			for mask := uint64(0); mask < 8; mask++ {
				l, _ := a.Eval(mask)
				r, _ := b.Eval(mask)
				if l && !r {
					if included {
						first = mask
					}
					included = false
				}
			}
			got := Include(a, b, 10000)
			if got.Status != Complete || got.Included != included || got.Counterexample != first {
				t.Fatalf("decision disagrees with direct truth table: got %v, want %v/%d", got, included, first)
			}
			if !included {
				left, leftOK := a.Eval(got.Counterexample)
				right, rightOK := b.Eval(got.Counterexample)
				if !leftOK || !rightOK || !left || right {
					t.Fatal("invalid counterexample")
				}
			}
			boundary := Include(a, b, got.Work-1)
			if boundary.Status != Unknown || boundary.Included || boundary.Counterexample != 0 {
				t.Fatal("budget returned a partial inclusion claim")
			}
			cases++
		}
	}
	if cases != 3025 {
		t.Fatalf("checked %d inclusion goals", cases)
	}
	t.Logf("checked %d inclusion goals and %d direct valuations", cases, cases*8)
}

func TestInclusionDistributivityAndUniverse(t *testing.T) {
	// a AND (b OR c) = (a AND b) OR (a AND c).
	a := Formula{Atoms: 3, Nodes: []Node{
		{Kind: Atom, Atom: 0}, {Kind: Atom, Atom: 1}, {Kind: Atom, Atom: 2},
		{Kind: Or, Left: 1, Right: 2}, {Kind: And, Left: 0, Right: 3},
	}}
	b := Formula{Atoms: 3, Nodes: []Node{
		{Kind: Atom, Atom: 0}, {Kind: Atom, Atom: 1}, {Kind: Atom, Atom: 2},
		{Kind: And, Left: 0, Right: 1}, {Kind: And, Left: 0, Right: 2},
		{Kind: Or, Left: 3, Right: 4},
	}}
	if ab, ba := Include(a, b, 1000), Include(b, a, 1000); ab.Status != Complete || ba.Status != Complete || !ab.Included || !ba.Included {
		t.Fatal(ab, ba)
	}
	b.Atoms = 4
	if got := Include(a, b, 1000); got.Status != Invalid {
		t.Fatal(got)
	}
}
