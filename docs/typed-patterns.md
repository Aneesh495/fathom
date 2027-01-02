# Runtime typed patterns
A typed binder in a case clause is not merely a static type assertion. For reifiable nominal types, both engines check the actual primitive tag or object class and its nominal ancestry before binding or evaluating the case. The compiler computes the accepted primitive tags and class IDs from the closed program's class table; the VM evaluates a dedicated bounded type-test instruction. An absent nominal witness fails the pattern normally. Null has its own tag, and a null value does not establish membership in an arbitrary nominal class.

Type arguments, function signatures and path-dependent refinements are erased. A typed pattern requiring such a refinement is rejected unless the scrutinee's static type already entails it; the machine does not fabricate a witness. The case arrow terminates the annotation (a function type would need parentheses). Tests use independent expected outputs in both engines, not merely agreement.


## Finite Boolean coverage

For a Boolean scrutinee, an unguarded literal covers one of two values; a wildcard or unconstrained binding covers both. Alternation is set union, and a binding around a subpattern keeps exactly its subpattern coverage. The checker accumulates the two-bit coverage mask across unguarded clauses. Guarded patterns contribute nothing because their guard may reject a matching value. Native tests distinguish `true | false` and bound literal pairs from a duplicate alternative or guarded incomplete match, and the evaluator and VM check independent expected results. This is not a general product-type exhaustiveness solver.

## Sealed constructor payloads

A constructor tag alone does not establish coverage: `Item(0)` leaves other integer payloads uncovered. The checker builds a bounded product of Boolean fields (including tuple components) after substituting constructor field types from the scrutinee. Each assignment is covered only by an unguarded clause whose payload patterns match that assignment; alternatives are unioned, tuple fields are intersected. Other domains remain abstract and only proven irrefutable fields cover them. At most eight Boolean dimensions (256 assignments) are enumerated; larger products require an independently universal clause rather than an unbounded search. Tests distinguish duplicate and guarded incomplete cases from full Boolean coverage and verify concrete evaluator and VM outcomes. This remains a conservative bounded analysis, not a general nested sealed-type or Scala exhaustiveness solver.

The shape traversal itself has a 128-node budget and bounded nesting depth; a shape beyond that budget is treated as opaque. All 16 subsets of a two-Boolean constructor product are tested in both orders (32 source programs), together with nested tuple payloads and generic substitution.

## Nullable tuple destructuring

A reference tuple can contain null or itself be null. At runtime, a tuple pattern must discriminate the object before reading its fields; failure of that test branches to the next case, rather than raising a field-access error in the VM. This applies recursively to nested tuple patterns and constructor payloads. The regression suite compares the reference evaluator and compiled execution with independent numeric results for null and non-null values. This corrects runtime fallthrough, rather than changing the existing static sealed-match coverage convention.

## Binding scope under alternatives

A case variable must be assigned on every path that enters the case body or
guard. Alternatives are Scala-style tests, not independent local declarations:
a name introduced inside an alternative would otherwise have a symbol that
exists only on one matching path. The checker rejects branch-local binders
(including nested tuple, constructor, and typed patterns) before evaluation or
bytecode compilation. A binder around the entire alternative, such as
`x @ (true | false)`, is available on either path, as is a binder in a sibling
tuple field. Alternatives without binders still contribute their union to
coverage. Both engines are checked against independent concrete results for
the permitted forms; invalid forms must fail during checking.
