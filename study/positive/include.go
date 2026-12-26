package positive

// Decision states inclusion of the satisfying valuations of two formulas.
// Invalid and unknown decisions contain no inclusion claim or witness.
type Decision struct {
	Status         Status
	Included       bool
	Counterexample uint64
	Work           int
}

// Include decides left => right on a shared abstract atom universe.
// For each minimal true left valuation, monotonicity makes it sufficient to
// find a minimal right valuation contained in it. Otherwise that left mask
// itself is a concrete counterexample. The numeric first counterexample is
// deterministic. Normalization and comparison share the explicit budget.
func Include(left, right Formula, budget int) Decision {
	if !left.Valid() || !right.Valid() || left.Atoms != right.Atoms || budget < 0 {
		return Decision{Status: Invalid}
	}
	a := left.Normalize(budget)
	if a.Status != Complete {
		return Decision{Status: a.Status, Work: a.Work}
	}
	b := right.Normalize(budget - a.Work)
	work := a.Work + b.Work
	if b.Status != Complete {
		return Decision{Status: b.Status, Work: work}
	}
	return compareTerms(a.Terms, b.Terms, budget, work)
}

func compareTerms(a, b []uint64, budget, work int) Decision {
	for _, x := range a {
		if work >= budget {
			return Decision{Status: Unknown, Work: work}
		}
		work++
		covered := false
		for _, y := range b {
			if work >= budget {
				return Decision{Status: Unknown, Work: work}
			}
			work++
			if x&y == y {
				covered = true
				break
			}
		}
		if !covered {
			return Decision{Status: Complete, Counterexample: x, Work: work}
		}
	}
	return Decision{Status: Complete, Included: true, Work: work}
}
