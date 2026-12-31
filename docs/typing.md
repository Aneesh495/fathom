# Typing

The subtype checker is a fuel-bounded coinductive relation. A yes answer is one the rules derived. Running out of fuel is a no. That keeps the checker sound in the presence of recursive bounds: it may reject a program it does not have the budget to accept, and it does not accept a program the rules reject.

## Ground rules

* Everything is a subtype of `Any`, and `Nothing` is a subtype of everything.
* `Null` is a subtype of reference types and not of value classes.
* A class is a subtype of each of its parents, after substituting its type arguments.
* Variance decides how type arguments compare: covariant, contravariant, or invariant.
* Functions compare contravariantly on the left and covariantly on the right.
* `A <: A | B`, and `A | B <: T` only when both arms are.
* `A & B <: A`, and `T <: A & B` only when both sides are.
* A literal singleton such as `1` is a subtype of its widened class, and of itself.

These rules are tested as a finite lattice, including transitivity over the set of ground types the universe defines.

## Paths

A stable path is a parameter, a `val`, `this`, or a chain of stable fields. A selection `p.A` opens to the upper bound of `A` when it is on the left of `<:`, and to the lower bound when it is on the right. The opened bound is substituted so that `this` becomes `p`. An assumption stack cuts a bound that mentions itself. Fuel cuts a chain that does not contract.

An abstract type member therefore satisfies `p.A <: Any` and does not satisfy `p.A <: Int` unless its upper bound does. Two different prefixes do not share an abstract member: `a.Elem` and `b.Elem` are different types when `a` and `b` are different paths.

## Inference

Each individual `Constrain(found, expected)` judgment is atomic with respect to mutable lower and upper bounds. The recursive judgment records the first pre-mutation pair for each touched inference variable, even when repeated occurrences constrain that variable more than once. If any subgoal fails, restoring all recorded pairs removes earlier refinements as well as the failing refinement. Successful judgments keep accumulated bounds; rigid variables are never changed. The journal needs O(v) storage for v distinct variables touched and O(v) rollback work. This does not roll back structural interning or representation-link compression and does not make an entire speculative given search transactional.

A call with omitted type arguments creates a fresh variable for each parameter. Arguments are constrained against the substituted parameter types. A variable on the right of `<:` accumulates a lower bound. A variable on the left accumulates an upper bound. At the end, a variable becomes its lower bound if that bound is not `Nothing`, otherwise its upper bound if that bound is not `Any`. A variable with no bound becomes an error, so an unconstrained type parameter cannot leak into a typed program.

`id(1)` for `def id[A](x: A): A` therefore has type `Int`.

## Inheritance and cases

`Cons` in `enum List[+A]` has its own skolem for `A`, and it extends `List` at that skolem. Matching `Cons` against a scrutinee of type `List[T]` substitutes the case skolem with `T`, so the bound fields have type `T` rather than a different `A` that only prints the same way.

A method found on a parent is instantiated from the parent clause of the receiver. `Cons[Int].map` sees `List`'s `A` as `Int`, because `Cons[Int]` extends `List[Int]`.

## Givens

Search walks outward through lexical scopes, then the companions of the type constructors in the target. A candidate's type parameters are fresh variables, constrained so that the candidate's result matches the target. Using parameters of the candidate are resolved recursively. The set of targets already being searched rejects a given that requires itself.

If several candidates succeed, compare every pair and retain the maximal specificity frontier: a strict subtype dominates its supertype. Incomparable maximal candidates are ambiguous, regardless of declaration order. Equivalent maximal candidates retain discovery order. A later candidate cannot erase an earlier incomparable maximum. The chosen symbol is stored on the call as evidence. Both executors read that evidence, so they cannot pick different instances.

### Speculative inference bounds

A candidate search is an alternative, not an unconditional constraint on the caller. Each successful individual constraint records its variable's entry lower and upper bounds on first touch. While probing a candidate, those entries are also retained in an outer journal: a successful dependency search can install its own selected delta without escaping the caller's speculative journal. On returning from the probe, save the final bounds and restore the first-touch entries. Every candidate therefore starts from the same caller bounds. Only a selected maximal candidate installs its saved delta; failure or ambiguity leaves the caller's bounds unchanged.

With k distinct mutated variables in a probe, checkpoint, restore and selected installation take O(k) space and expected O(k) additional map work, apart from the individual judgments' own work. This is a bound journal, not a transaction over all checker diagnostics, intern-table allocations or AST evidence. It does not claim complete Scala contextual resolution. The tests use invariant Tag[A] with Int and String candidates, an unavailable dependency, reverse discovery order, ambiguity and nested successful deltas that are later rolled back by the outer probe.

## Linearization

For `C extends C1 with C2 with Cn`, the linearization is `C` followed by the merge of `L(Cn) ... L(C1)`. Merge repeatedly takes the first head that does not occur in the tail of any list. That is the C3 condition Scala uses. `class D extends B with C`, when `B` and `C` both extend `A`, linearizes as `D, C, B, A, AnyRef, Any`.

A parent cycle is cut rather than followed forever. The namer does not try to give a cycle a meaning beyond that.

The optional `fathom givens <file.scala>` diagnostic reports each actual
search as JSON without executing the program. It includes requested type,
location, depth, candidate status, and selected or ambiguous outcome.
Speculative nested searches complete before their parent, so depth indicates
the nesting. A rejected candidate is not a universal impossibility proof.
When typechecking fails, the command returns a nonzero status and the
partial trace, with ordinary diagnostics still on stderr.

## Canonical union and intersection normalization

The constructors in `internal/types/intern.go` represent a normalized n-ary type as an interned, right-nested binary tree. Union removes bottom, intersection removes top; the first absorbing bound or error in discovery order is returned unchanged. Other type kinds (including the opposite connective) are opaque leaves. A linked inference variable is resolved with `Repr` before identity comparison; unlinked variables retain their distinct pointers and ordering by variable ID.

A left-to-right traversal marks each represented pointer before descending into a matching connective. The first encounter of any subtree emits the same leaf sequence as literal expansion; later encounters cannot introduce a leaf whose first occurrence was not already emitted. Thus the distinct leaf sequence and first absorbing value are preserved. Filtering in place keeps that order, and stable sorting by kind and identity preserves the canonical interning keys. The seen set is operation-local, not cached across inference mutations.

For k distinct reachable nodes, e child/root references, and a distinct surviving arms, traversal takes O(k + e) expected time with hash lookup and O(k) visited storage (plus recursion depth). Literal occurrence expansion can repeat overlapping suffixes quadratically: all 512 suffixes of one canonical tree produce 262,144 node visits and 131,328 arm occurrences, although only 512 distinct leaves exist. Small arm lists use insertion sort; larger lists use Go's stable sorting to avoid quadratic insertion comparisons on reverse order. Interning the right-nested result still visits a−1 pairs. This is scoped to constructor normalization, not a complexity claim about full Scala subtyping or inference.

`go test -v -run '^TestNormalization' ./internal/types` compares canonical pointers with an independent literal expansion and stable key order, exercises absorbing bounds, variable links, opposite connectives and deterministic varied inputs, and checks the shared-suffix arm cardinality. Run `go test -run '^$' -bench '^BenchmarkNormalization' -benchmem ./internal/types` for ordered, reversed and shared inputs at three widths. Timings are machine-dependent; the cardinality checks are deterministic.
