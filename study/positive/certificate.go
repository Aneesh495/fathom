package positive

import "slices"

// Certificate describes an exact finite mathematical inclusion claim. It
// contains both canonical antichains and the first counterexample, if any.
type Certificate struct {
	Atoms          int
	LeftTerms      []uint64
	RightTerms     []uint64
	Included       bool
	Counterexample uint64
}

type Proof struct {
	Status      Status
	Certificate *Certificate
	Work        int
}

// Prove produces a certificate only when both forms and the decision fit
// the shared explicit work budget. It never returns partial certificates.
func Prove(left, right Formula, budget int) Proof {
	if !left.Valid() || !right.Valid() || left.Atoms != right.Atoms || budget < 0 {
		return Proof{Status: Invalid}
	}
	a := left.Normalize(budget)
	if a.Status != Complete {
		return Proof{Status: a.Status, Work: a.Work}
	}
	b := right.Normalize(budget - a.Work)
	work := a.Work + b.Work
	if b.Status != Complete {
		return Proof{Status: b.Status, Work: work}
	}
	d := compareTerms(a.Terms, b.Terms, budget, work)
	if d.Status != Complete {
		return Proof{Status: d.Status, Work: d.Work}
	}
	return Proof{Status: Complete, Work: d.Work, Certificate: &Certificate{
		Atoms: left.Atoms, LeftTerms: a.Terms, RightTerms: b.Terms,
		Included: d.Included, Counterexample: d.Counterexample,
	}}
}

type Verification struct {
	Status Status
	Valid  bool
	Cases  int
}

// Verify independently enumerates every assignment, without using
// Normalize, Include, or the claimed antichains as evaluation authorities.
// The limit counts valuations, not wall-clock time. A universe above 12
// atoms or insufficient limit is unknown, never a verified certificate.
func Verify(left, right Formula, c Certificate, limit int) Verification {
	if !left.Valid() || !right.Valid() || left.Atoms != right.Atoms || c.Atoms != left.Atoms || limit < 0 {
		return Verification{Status: Invalid}
	}
	if left.Atoms > 12 {
		return Verification{Status: Unknown}
	}
	count := 1 << left.Atoms
	if count > limit {
		return Verification{Status: Unknown}
	}
	lv, rv := make([]bool, count), make([]bool, count)
	included := true
	var first uint64
	for i := 0; i < count; i++ {
		lv[i], _ = left.Eval(uint64(i))
		rv[i], _ = right.Eval(uint64(i))
		if lv[i] && !rv[i] && included {
			included = false
			first = uint64(i)
		}
	}
	minimal := func(values []bool) []uint64 {
		var terms []uint64
		for mask, ok := range values {
			if !ok {
				continue
			}
			isMinimal := true
			for bit := 0; bit < left.Atoms; bit++ {
				b := 1 << bit
				if mask&b != 0 && values[mask&^b] {
					isMinimal = false
					break
				}
			}
			if isMinimal {
				terms = append(terms, uint64(mask))
			}
		}
		return terms
	}
	valid := slices.Equal(c.LeftTerms, minimal(lv)) && slices.Equal(c.RightTerms, minimal(rv)) &&
		c.Included == included && c.Counterexample == first
	return Verification{Status: Complete, Valid: valid, Cases: count}
}
