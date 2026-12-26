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

`Prove` produces both canonical forms and a complete inclusion claim.
`Verify` independently evaluates all assignments and reconstructs minimal
masks from one-bit reductions. It checks the exact ordered forms, inclusion
verdict and first witness, without calling the normalizer or symbolic
inclusion engine. Its finite limit is explicit: up to 12 atoms (4,096
valuations), with caller-specified valuation budget. Unknown is not proof.

`Count` uses exact arbitrary-precision arithmetic and a memoized Shannon
recurrence to count satisfying valuations. It shares the work budget with
normalization and does not enumerate the entire universe. Tests compare
3,025 composed formulas against direct valuation enumeration and verify
closed-form product families (3^k) plus the 2^64 full-universe case.

The deterministic `FBC1` envelope binds both original formula DAGs and the
claimed certificate. It uses explicit bounded little-endian fields, omits
irrelevant node fields, and rejects truncated, trailing or noncanonical
encoding. `Replay` decodes then independently verifies the mathematical
claim, not merely the serialization. All 3,025 small proof envelopes
round-trip byte-identically and replay against direct finite truth tables.

## Offline command

Build `go build -o positive-study ./cmd/positive-study` from the repository.
The command consumes standard input and never runs a compiler or program.
`COUNT limit` reads a formula JSON object; `INCLUDE limit` and `PROVE limit`
read an object with `left` and `right` formulas. Formula fields are `atoms`
and `nodes`, with node `kind` 0=false, 1=true, 2=atom (with `atom`),
3=and or 4=or (with `left` and `right` indices). `PROVE` outputs one FBC1
hex envelope; `REPLAY limit` reads this hex and independently validates it.
Status 0 is complete, 1 is a structurally valid but false replay claim,
2 invalid input and 3 unknown. Unknown proofs produce no envelope.

## Reproducible source archive

`bash study/positive/verify-package.sh` builds a deterministic source archive
with an explicit 19-file manifest, extracts it outside the repository, reruns
all standalone native Go tests offline, builds a relocated executable and
checks count, proof, replay and failure statuses. It then repacks the extracted
source and compares bytes exactly. The archive includes mathematical study
sources only, not Fathom compiler/runtime sources or executables.

`PROFILE limit` accepts the same formula JSON as `COUNT` and reports the
exact finite universe, satisfying count, minimal antichain size and measured
normalization/total symbolic work. No elapsed-time or universal speedup claim.
The product-family acceptance expands up to ten independent binary choices
(1,024 minimal masks among 2^20 valuations, exactly 3^10 satisfying); a
12-group product exceeds the explicit bounds and returns unknown.
