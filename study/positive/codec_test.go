package positive

import (
	"bytes"
	"testing"
)

func TestCanonicalEnvelopeRoundTripAndIndependentReplay(t *testing.T) {
	forms := simpleFormulas()
	for _, a := range forms {
		for _, b := range forms {
			p := Prove(a, b, 10000)
			if p.Certificate == nil {
				t.Fatal("missing proof")
			}
			data, err := Encode(Envelope{a, b, *p.Certificate})
			if err != nil {
				t.Fatal(err)
			}
			e, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			again, err := Encode(e)
			if err != nil || !bytes.Equal(again, data) {
				t.Fatal("noncanonical round trip")
			}
			if v := Replay(data, 8); v.Status != Complete || !v.Valid {
				t.Fatal("independent replay failed", v)
			}
			if v := Replay(data, 7); v.Status != Unknown || v.Valid {
				t.Fatal("replay below finite limit accepted")
			}
		}
	}
	t.Logf("round-tripped and independently replayed %d finite envelopes", len(forms)*len(forms))
}

func TestEnvelopeRejectsIncompleteStructureAndFalseClaims(t *testing.T) {
	a := Formula{Atoms: 2, Nodes: []Node{{Kind: Atom, Atom: 0}}}
	b := Formula{Atoms: 2, Nodes: []Node{{Kind: Atom, Atom: 1}}}
	p := Prove(a, b, 1000)
	data, err := Encode(Envelope{a, b, *p.Certificate})
	if err != nil {
		t.Fatal(err)
	}
	for i := range data {
		if _, err := Decode(data[:i]); err == nil {
			t.Fatalf("truncated envelope accepted at %d", i)
		}
	}
	if _, err := Decode(append(bytes.Clone(data), 0)); err == nil {
		t.Fatal("trailing byte accepted")
	}
	invalid := bytes.Clone(data)
	invalid[0] = 'X'
	if _, err := Decode(invalid); err == nil {
		t.Fatal("wrong format accepted")
	}
	e, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	e.Certificate.Counterexample = 2
	forged, err := Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	if v := Replay(forged, 4); v.Status != Complete || v.Valid {
		t.Fatal("structurally valid false claim accepted")
	}
	e.Certificate.Counterexample = 1
	e.Left = b
	changed, err := Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	if v := Replay(changed, 4); v.Status != Complete || v.Valid {
		t.Fatal("modified formula accepted")
	}
	e.Certificate.LeftTerms = []uint64{1, 1}
	if _, err := Encode(e); err == nil {
		t.Fatal("noncanonical duplicate masks encoded")
	}
}
