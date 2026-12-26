package positive

import (
	"bytes"
	"encoding/binary"
	"errors"
)

const maxEnvelopeBytes = 40000

// Envelope binds the proof to both original abstract formula DAGs.
// Serialization is deterministic; decoding is not a correctness claim.
type Envelope struct {
	Left, Right Formula
	Certificate Certificate
}

func orderedMasks(masks []uint64, atoms int) bool {
	if len(masks) > 2048 {
		return false
	}
	for i, mask := range masks {
		if atoms < 64 && mask>>atoms != 0 {
			return false
		}
		if i > 0 && masks[i-1] >= mask {
			return false
		}
	}
	return true
}

// Encode serializes the bounded, canonical FBC1 format. Irrelevant fields
// of formula nodes are intentionally omitted; the functional meaning and
// relevant graph edges are preserved exactly.
func Encode(e Envelope) ([]byte, error) {
	c := e.Certificate
	if !e.Left.Valid() || !e.Right.Valid() || e.Left.Atoms != e.Right.Atoms ||
		c.Atoms != e.Left.Atoms || !orderedMasks(c.LeftTerms, c.Atoms) ||
		!orderedMasks(c.RightTerms, c.Atoms) ||
		(c.Atoms < 64 && c.Counterexample>>c.Atoms != 0) ||
		(c.Included && c.Counterexample != 0) {
		return nil, errors.New("invalid finite formula envelope")
	}
	out := append([]byte("FBC1"), byte(c.Atoms))
	for _, f := range []Formula{e.Left, e.Right} {
		out = binary.LittleEndian.AppendUint16(out, uint16(len(f.Nodes)))
		for _, n := range f.Nodes {
			out = append(out, byte(n.Kind))
			switch n.Kind {
			case Atom:
				out = append(out, byte(n.Atom))
			case And, Or:
				out = binary.LittleEndian.AppendUint16(out, uint16(n.Left))
				out = binary.LittleEndian.AppendUint16(out, uint16(n.Right))
			}
		}
	}
	for _, terms := range [][]uint64{c.LeftTerms, c.RightTerms} {
		out = binary.LittleEndian.AppendUint16(out, uint16(len(terms)))
		for _, term := range terms {
			out = binary.LittleEndian.AppendUint64(out, term)
		}
	}
	if c.Included {
		out = append(out, 1)
	} else {
		out = append(out, 0)
	}
	out = binary.LittleEndian.AppendUint64(out, c.Counterexample)
	if len(out) > maxEnvelopeBytes {
		return nil, errors.New("finite formula envelope too large")
	}
	return out, nil
}

type envelopeReader struct {
	data []byte
	bad  bool
}

func (r *envelopeReader) take(n int) []byte {
	if n > len(r.data) || r.bad {
		r.bad = true
		return nil
	}
	b := r.data[:n]
	r.data = r.data[n:]
	return b
}

func (r *envelopeReader) u8() byte {
	if b := r.take(1); b != nil {
		return b[0]
	}
	return 0
}

func (r *envelopeReader) u16() uint16 {
	if b := r.take(2); b != nil {
		return binary.LittleEndian.Uint16(b)
	}
	return 0
}

func (r *envelopeReader) u64() uint64 {
	if b := r.take(8); b != nil {
		return binary.LittleEndian.Uint64(b)
	}
	return 0
}

// Decode accepts only complete canonical structurally bounded envelopes.
// Independently replay Verify before treating the decoded claim as true.
func Decode(data []byte) (Envelope, error) {
	fail := func() (Envelope, error) { return Envelope{}, errors.New("invalid FBC1 envelope") }
	if len(data) > maxEnvelopeBytes || len(data) < 5 || string(data[:4]) != "FBC1" {
		return fail()
	}
	r := envelopeReader{data: data[4:]}
	atoms := int(r.u8())
	if atoms > 64 {
		return fail()
	}
	form := func() Formula {
		n := int(r.u16())
		if n < 1 || n > 256 {
			r.bad = true
			return Formula{}
		}
		f := Formula{Atoms: atoms, Nodes: make([]Node, n)}
		for i := range f.Nodes {
			kind := Kind(r.u8())
			n := Node{Kind: kind}
			switch kind {
			case False, True:
			case Atom:
				n.Atom = int(r.u8())
			case And, Or:
				n.Left, n.Right = int(r.u16()), int(r.u16())
			default:
				r.bad = true
			}
			f.Nodes[i] = n
		}
		return f
	}
	terms := func() []uint64 {
		n := int(r.u16())
		if n > 2048 {
			r.bad = true
			return nil
		}
		out := make([]uint64, n)
		for i := range out {
			out[i] = r.u64()
		}
		return out
	}
	e := Envelope{Left: form(), Right: form()}
	e.Certificate = Certificate{Atoms: atoms, LeftTerms: terms(), RightTerms: terms()}
	flag := r.u8()
	e.Certificate.Included = flag == 1
	e.Certificate.Counterexample = r.u64()
	if flag > 1 || r.bad || len(r.data) != 0 {
		return fail()
	}
	encoded, err := Encode(e)
	if err != nil || !bytes.Equal(data, encoded) {
		return fail()
	}
	return e, nil
}

// Replay verifies the exact mathematical claim in an externally supplied
// envelope by independent bounded truth-table reconstruction.
func Replay(data []byte, limit int) Verification {
	e, err := Decode(data)
	if err != nil {
		return Verification{Status: Invalid}
	}
	return Verify(e.Left, e.Right, e.Certificate, limit)
}
