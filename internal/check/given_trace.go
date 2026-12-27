package check

import (
	"github.com/Aneesh495/fathom/internal/span"
	"github.com/Aneesh495/fathom/internal/types"
)

// GivenCandidate describes a single candidate during an opted-in search.
type GivenCandidate struct {
	Name, Type, Status string
}

// GivenResolution records a search's actual outcome. Nested searches are
// emitted first, with a larger depth. Rejected is not a proof of impossibility.
type GivenResolution struct {
	Target, Location, Outcome, Chosen string
	Depth                             int
	Candidates                        []GivenCandidate
}

func (ck *Checker) beginGivenTrace(want *types.Type, sp span.Span) *GivenResolution {
	if !ck.trace {
		return nil
	}
	record := &GivenResolution{
		Target: ck.Ctx.Format(want), Location: sp.Position().String(),
		Outcome: "missing", Depth: ck.depth, Candidates: []GivenCandidate{},
	}
	ck.depth++
	return record
}

func (ck *Checker) endGivenTrace(record *GivenResolution) {
	ck.depth--
	ck.traces = append(ck.traces, *record)
}
