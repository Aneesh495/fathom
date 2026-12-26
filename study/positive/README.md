# Finite positive Boolean formula study

This native Go mathematical study is separate from the Scala compiler and
runtime. Its atoms are abstract independent predicates, not Scala types or
programs. Union is OR and intersection is AND; constants are bottom and top
of the finite Boolean algebra. The last node is the expression root.

The minimal true valuations form an antichain under subset inclusion.
Disjunction unions two antichains; conjunction forms all bitwise unions,
and both operations remove redundant supersets. Consequently a valuation
satisfies the formula exactly when it contains a minimal mask. The empty
set represents false, and the singleton zero mask represents true.

Run `go test -v ./study/positive` for an independent direct truth-table
oracle over 5,000 small formulas, 40,000 valuations, and the exact work
boundary. Budget exhaustion or the 2,048-term cap yields unknown with no
partial answer; invalid expression structure is distinct from unknown.
The independent checks are finite, not a claim about full Scala semantics.

`Include` compares two formulas in the same atom universe. Every minimal
left mask must contain at least one minimal right mask. Otherwise the
first uncovered mask is itself a reproducible counterexample. The shared
work budget includes both normalizations and all comparison steps. The
independent direct valuation tests check 3,025 ordered inclusion goals.
