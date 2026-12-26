package positive

import (
	"slices"
	"testing"
)

func TestIndependentCertificateVerifierAndFalseClaims(t *testing.T) {
	forms := simpleFormulas()
	cases := 0
	for _, a := range forms {
		for _, b := range forms {
			p := Prove(a, b, 10000)
			if p.Status != Complete || p.Certificate == nil {
				t.Fatal("missing proof")
			}
			c := *p.Certificate
			if v := Verify(a, b, c, 8); v.Status != Complete || !v.Valid || v.Cases != 8 {
				t.Fatal("valid certificate rejected", v)
			}
			if v := Verify(a, b, c, 7); v.Status != Unknown || v.Valid || v.Cases != 0 {
				t.Fatal("certificate accepted below exhaustive limit", v)
			}
			if q := Prove(a, b, p.Work-1); q.Status != Unknown || q.Certificate != nil {
				t.Fatal("partial certificate escaped")
			}
			fake := c
			fake.Included = !c.Included
			if v := Verify(a, b, fake, 8); v.Status != Complete || v.Valid {
				t.Fatal("false decision accepted", v)
			}
			fake = c
			fake.Counterexample ^= 1
			if Verify(a, b, fake, 8).Valid {
				t.Fatal("false counterexample accepted")
			}
			fake = c
			fake.LeftTerms = append(slices.Clone(c.LeftTerms), 0)
			if Verify(a, b, fake, 8).Valid {
				t.Fatal("forged antichain accepted")
			}
			fake = c
			fake.RightTerms = append(slices.Clone(c.RightTerms), 0)
			if Verify(a, b, fake, 8).Valid {
				t.Fatal("forged right antichain accepted")
			}
			cases++
		}
	}
	if cases != 3025 {
		t.Fatal(cases)
	}
	t.Logf("verified %d certificates and rejected %d false claims", cases, cases*4)
}

func TestCertificateUniverseAndIndependentLimit(t *testing.T) {
	f := Formula{Atoms: 13, Nodes: []Node{{Kind: Atom, Atom: 0}}}
	p := Prove(f, f, 1000)
	if p.Status != Complete || p.Certificate == nil {
		t.Fatal(p)
	}
	if v := Verify(f, f, *p.Certificate, 8192); v.Status != Unknown || v.Valid {
		t.Fatal("large universe was not exhaustively checked")
	}
	c := *p.Certificate
	c.Atoms = 12
	if v := Verify(f, f, c, 8192); v.Status != Invalid || v.Valid {
		t.Fatal("wrong universe accepted")
	}
}
