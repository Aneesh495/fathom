// Package positive studies finite positive Boolean formulas over abstract atoms.
// It is independent of Fathom's compiler and runtime.
package positive

import "sort"

// Kind denotes a constant, atom, conjunction, or disjunction.
type Kind uint8

const (
	False Kind = iota
	True
	Atom
	And
	Or
)

// Node refers only to earlier nodes for binary operators. The last node is
// the formula's root. Atoms are numbered from zero.
type Node struct {
	Kind        Kind
	Atom        int
	Left, Right int
}

type Formula struct {
	Atoms int
	Nodes []Node
}

type Status string

const (
	Complete Status = "complete"
	Unknown  Status = "unknown"
	Invalid  Status = "invalid"
)

type Result struct {
	Status Status
	Terms  []uint64
	Work   int
}

// Valid checks the finite mathematical expression representation.
func (f Formula) Valid() bool {
	if f.Atoms < 0 || f.Atoms > 64 || len(f.Nodes) == 0 || len(f.Nodes) > 256 {
		return false
	}
	for i, n := range f.Nodes {
		switch n.Kind {
		case False, True:
		case Atom:
			if n.Atom < 0 || n.Atom >= f.Atoms {
				return false
			}
		case And, Or:
			if n.Left < 0 || n.Left >= i || n.Right < 0 || n.Right >= i {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Eval interprets the original formula directly, independently of normalization.
func (f Formula) Eval(assignment uint64) (bool, bool) {
	if !f.Valid() || (f.Atoms < 64 && assignment>>f.Atoms != 0) {
		return false, false
	}
	values := make([]bool, len(f.Nodes))
	for i, n := range f.Nodes {
		switch n.Kind {
		case False:
		case True:
			values[i] = true
		case Atom:
			values[i] = assignment&(uint64(1)<<n.Atom) != 0
		case And:
			values[i] = values[n.Left] && values[n.Right]
		case Or:
			values[i] = values[n.Left] || values[n.Right]
		}
	}
	return values[len(values)-1], true
}

// Normalize returns the minimal satisfying assignments, in numeric order.
// Each mask denotes a conjunction of its atoms; an empty antichain is false,
// and the singleton zero mask is true. Budget exhaustion is explicitly
// unknown and never returns partial terms.
func (f Formula) Normalize(budget int) Result {
	if !f.Valid() || budget < 0 {
		return Result{Status: Invalid}
	}
	work := 0
	spend := func() bool {
		if work >= budget {
			return false
		}
		work++
		return true
	}
	unknown := func() Result { return Result{Status: Unknown, Work: work} }
	// Only the final node defines the formula. Validate every node above,
	// but do not spend normalization work on unreachable subexpressions.
	reachable := make([]bool, len(f.Nodes))
	reachable[len(f.Nodes)-1] = true
	for i := len(f.Nodes) - 1; i >= 0; i-- {
		if reachable[i] {
			n := f.Nodes[i]
			if n.Kind == And || n.Kind == Or {
				reachable[n.Left], reachable[n.Right] = true, true
			}
		}
	}
	forms := make([][]uint64, len(f.Nodes))
	for i, n := range f.Nodes {
		if !reachable[i] {
			continue
		}
		if !spend() {
			return unknown()
		}
		switch n.Kind {
		case False:
		case True:
			forms[i] = []uint64{0}
		case Atom:
			forms[i] = []uint64{uint64(1) << n.Atom}
		case And, Or:
			terms := make([]uint64, 0)
			insert := func(candidate uint64) bool {
				if !spend() {
					return false
				}
				for _, existing := range terms {
					if !spend() {
						return false
					}
					if existing&candidate == existing {
						return true
					}
				}
				kept := terms[:0]
				for _, existing := range terms {
					if !spend() {
						return false
					}
					if candidate&existing != candidate {
						kept = append(kept, existing)
					}
				}
				if len(kept) >= 2048 {
					return false
				}
				terms = append(kept, candidate)
				return true
			}
			if n.Kind == Or {
				for _, side := range [][]uint64{forms[n.Left], forms[n.Right]} {
					for _, x := range side {
						if !insert(x) {
							return unknown()
						}
					}
				}
			} else {
				for _, x := range forms[n.Left] {
					for _, y := range forms[n.Right] {
						if !insert(x | y) {
							return unknown()
						}
					}
				}
			}
			sort.Slice(terms, func(i, j int) bool { return terms[i] < terms[j] })
			forms[i] = terms
		}
	}
	return Result{Status: Complete, Terms: forms[len(forms)-1], Work: work}
}

// Contains evaluates a completed antichain on an abstract assignment.
func (r Result) Contains(assignment uint64) (bool, bool) {
	if r.Status != Complete {
		return false, false
	}
	for _, mask := range r.Terms {
		if assignment&mask == mask {
			return true, true
		}
	}
	return false, true
}
