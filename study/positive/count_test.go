package positive

import (
	"math/big"
	"testing"
)

func TestExactSatisfyingCountsAgainstDirectValuations(t *testing.T) {
	forms := simpleFormulas()
	for _, a := range forms {
		for _, b := range forms {
			nodes := append([]Node{}, a.Nodes...)
			offset := len(nodes)
			for _, n := range b.Nodes {
				if n.Kind == And || n.Kind == Or {
					n.Left += offset
					n.Right += offset
				}
				nodes = append(nodes, n)
			}
			nodes = append(nodes, Node{Kind: Or, Left: offset - 1, Right: len(nodes) - 1})
			f := Formula{Atoms: 3, Nodes: nodes}
			var want int64
			for v := uint64(0); v < 8; v++ {
				if ok, _ := f.Eval(v); ok {
					want++
				}
			}
			got := f.Count(10000)
			if got.Status != Complete || got.Value.Cmp(big.NewInt(want)) != 0 {
				t.Fatalf("count %v; want %d", got, want)
			}
			if cut := f.Count(got.Work - 1); cut.Status != Unknown || cut.Value != nil {
				t.Fatal("partial count escaped")
			}
		}
	}
	t.Logf("checked %d counts and %d valuations", len(forms)*len(forms), len(forms)*len(forms)*8)
}

func TestCountsBeyondMachineWordAndProductFamily(t *testing.T) {
	full := Formula{Atoms: 64, Nodes: []Node{{Kind: True}}}
	if got := full.Count(1000); got.Status != Complete || got.Value.String() != "18446744073709551616" {
		t.Fatal(got)
	}
	for groups := 1; groups <= 7; groups++ {
		f := Formula{Atoms: groups * 2}
		root := -1
		for g := 0; g < groups; g++ {
			i := len(f.Nodes)
			f.Nodes = append(f.Nodes, Node{Kind: Atom, Atom: 2 * g}, Node{Kind: Atom, Atom: 2*g + 1}, Node{Kind: Or, Left: i, Right: i + 1})
			if root < 0 {
				root = i + 2
			} else {
				f.Nodes = append(f.Nodes, Node{Kind: And, Left: root, Right: i + 2})
				root = i + 3
			}
		}
		want := new(big.Int).Exp(big.NewInt(3), big.NewInt(int64(groups)), nil)
		if got := f.Count(1000000); got.Status != Complete || got.Value.Cmp(want) != 0 {
			t.Fatalf("%d groups: got %v want %v", groups, got, want)
		}
	}
}
