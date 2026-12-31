# Universal union subtyping and selection bounds

The left rule for union is universal: (A|B <: T) requires both
(A <: T) and (B <: T). The right rule for union is existential:
(S <: C|D) requires a supported derivation to one arm. Evaluating the
right choice before splitting a left union incorrectly forces every arm
to satisfy the same alternative. Split the universal left union and
right intersection before existential choices. This is a bounded
structural judgment; it does not claim complete distributivity or all
Scala 3 type-system laws.

The upper bound of a left type selection is a sufficient derivation
when it is itself a subtype of the target. Its failure is not proof
that the lower bound of a selected target cannot establish the original
judgment. Try the directionally sound lower-bound proof independently,
under the existing coinductive assumption stack and shared finite fuel.
Fuel exhaustion still fails closed; no new assumption proves a missing
bound.

`go test ./internal/types` includes 49 independent inclusion controls
over raw differently ordered unions, a function-variance counterexample,
and directional abstract-selection lower bounds. These test the actual
checker judgment, not merely normalized pointer identity.
