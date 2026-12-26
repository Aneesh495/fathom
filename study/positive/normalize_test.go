package positive

import (
	"slices"
	"testing"
)

func directMinimal(f Formula) []uint64 {
	var result []uint64
	for mask := uint64(0); mask < uint64(1)<<f.Atoms; mask++ {
		satisfied, _ := f.Eval(mask)
		if !satisfied {
			continue
		}
		minimal := true
		for bit := 0; bit < f.Atoms; bit++ {
			b := uint64(1) << bit
			if mask&b == 0 {
				continue
			}
			if smaller, _ := f.Eval(mask &^ b); smaller {
				minimal = false
			}
		}
		if minimal {
			result = append(result, mask)
		}
	}
	return result
}

func TestCanonicalAntichainsAgainstIndependentTruthTables(t *testing.T) {
	leaves := []Node{{Kind: False}, {Kind: True}, {Kind: Atom, Atom: 0}, {Kind: Atom, Atom: 1}, {Kind: Atom, Atom: 2}}
	cases := 0
	for a := range leaves {
		for b := range leaves {
			for c := range leaves {
				for d := range leaves {
					for _, op1 := range []Kind{And, Or} {
						for _, op2 := range []Kind{And, Or} {
							for _, op3 := range []Kind{And, Or} {
								f := Formula{Atoms: 3, Nodes: []Node{
									leaves[a], leaves[b], leaves[c], leaves[d],
									{Kind: op1, Left: 0, Right: 1},
									{Kind: op2, Left: 2, Right: 3},
									{Kind: op3, Left: 4, Right: 5},
								}}
								got := f.Normalize(10000)
								if got.Status != Complete || !slices.Equal(got.Terms, directMinimal(f)) {
									t.Fatalf("formula %v: got %v want %v", f, got, directMinimal(f))
								}
								for mask := uint64(0); mask < 8; mask++ {
									want, _ := f.Eval(mask)
									have, ok := got.Contains(mask)
									if !ok || have != want {
										t.Fatal("valuation disagreement")
									}
								}
								if bounded := f.Normalize(got.Work - 1); bounded.Status != Unknown || len(bounded.Terms) != 0 {
									t.Fatal("partial result escaped budget")
								}
								cases++
							}
						}
					}
				}
			}
		}
	}
	if cases != 5000 {
		t.Fatalf("enumerated %d formulas", cases)
	}
	t.Logf("compared %d formulas, %d valuations", cases, cases*8)
}

func TestConstantsAndInvalidRepresentations(t *testing.T) {
	zero := Formula{Nodes: []Node{{Kind: False}}}
	one := Formula{Nodes: []Node{{Kind: True}}}
	if got := zero.Normalize(1); got.Status != Complete || len(got.Terms) != 0 {
		t.Fatal(got)
	}
	if got := one.Normalize(1); got.Status != Complete || !slices.Equal(got.Terms, []uint64{0}) {
		t.Fatal(got)
	}
	high := Formula{Atoms: 64, Nodes: []Node{{Kind: Atom, Atom: 63}}}
	if got := high.Normalize(1); got.Status != Complete || !slices.Equal(got.Terms, []uint64{uint64(1) << 63}) {
		t.Fatal(got)
	}
	for _, f := range []Formula{
		{},
		{Atoms: 65, Nodes: []Node{{Kind: True}}},
		{Atoms: 1, Nodes: []Node{{Kind: Atom, Atom: 1}}},
		{Atoms: 1, Nodes: []Node{{Kind: And, Left: 0, Right: 0}}},
		{Nodes: []Node{{Kind: Kind(99)}}},
	} {
		if got := f.Normalize(100); got.Status != Invalid || len(got.Terms) != 0 {
			t.Fatal(got)
		}
	}
	if _, ok := zero.Eval(1); ok {
		t.Fatal("assignment outside declared universe")
	}
}
