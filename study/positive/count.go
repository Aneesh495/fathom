package positive

import (
	"encoding/binary"
	"math/big"
)

// CountResult gives the exact number of satisfying assignments when complete.
// Value is nil for unknown or invalid results.
type CountResult struct {
	Status Status
	Value  *big.Int
	Work   int
}

// Count uses a bounded, memoized Shannon recurrence over antichains.
// It counts abstract assignments, not programs. All arithmetic is exact,
// including the 2^64 assignments of the full 64-atom universe.
func (f Formula) Count(budget int) CountResult {
	n := f.Normalize(budget)
	if n.Status != Complete {
		return CountResult{Status: n.Status, Work: n.Work}
	}
	work := n.Work
	spend := func() bool {
		if work >= budget {
			return false
		}
		work++
		return true
	}
	memo := map[string]*big.Int{}
	var visit func([]uint64, int) (*big.Int, bool)
	visit = func(terms []uint64, bit int) (*big.Int, bool) {
		if !spend() {
			return nil, false
		}
		if len(terms) == 0 {
			return new(big.Int), true
		}
		if terms[0] == 0 {
			return new(big.Int).Lsh(big.NewInt(1), uint(f.Atoms-bit)), true
		}
		if bit >= f.Atoms {
			return nil, false
		}
		key := make([]byte, 1, 1+8*len(terms))
		key[0] = byte(bit)
		for _, x := range terms {
			key = binary.LittleEndian.AppendUint64(key, x)
		}
		if cached, ok := memo[string(key)]; ok {
			return new(big.Int).Set(cached), true
		}
		mask := uint64(1) << bit
		low, high := make([]uint64, 0, len(terms)), make([]uint64, 0, len(terms))
		// Restrict each term and minimize the high branch explicitly.
		// Previously examined lower bits are absent from every term.
		for _, x := range terms {
			if !spend() {
				return nil, false
			}
			if x&mask == 0 {
				low = append(low, x)
			}
			candidate := x &^ mask
			covered := false
			for _, y := range high {
				if !spend() {
					return nil, false
				}
				if y&candidate == y {
					covered = true
					break
				}
			}
			if covered {
				continue
			}
			kept := high[:0]
			for _, y := range high {
				if !spend() {
					return nil, false
				}
				if candidate&y != candidate {
					kept = append(kept, y)
				}
			}
			high = append(kept, candidate)
		}
		// All preceding bits were removed, so the high branch is in
		// nondecreasing order; retained minimal masks stay sorted.
		a, ok := visit(low, bit+1)
		if !ok {
			return nil, false
		}
		b, ok := visit(high, bit+1)
		if !ok {
			return nil, false
		}
		sum := new(big.Int).Add(a, b)
		memo[string(key)] = new(big.Int).Set(sum)
		return sum, true
	}
	v, ok := visit(n.Terms, 0)
	if !ok {
		return CountResult{Status: Unknown, Work: work}
	}
	return CountResult{Status: Complete, Value: v, Work: work}
}
