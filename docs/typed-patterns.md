# Runtime typed patterns
A typed binder in a case clause is not merely a static type assertion. For reifiable nominal types, both engines check the actual primitive tag or object class and its nominal ancestry before binding or evaluating the case. The compiler computes the accepted primitive tags and class IDs from the closed program's class table; the VM evaluates a dedicated bounded type-test instruction. An absent nominal witness fails the pattern normally. Null has its own tag, and a null value does not establish membership in an arbitrary nominal class.

Type arguments, function signatures and path-dependent refinements are erased. A typed pattern requiring such a refinement is rejected unless the scrutinee's static type already entails it; the machine does not fabricate a witness. The case arrow terminates the annotation (a function type would need parentheses). Tests use independent expected outputs in both engines, not merely agreement.


## Finite Boolean coverage

For a Boolean scrutinee, an unguarded literal covers one of two values; a wildcard or unconstrained binding covers both. Alternation is set union, and a binding around a subpattern keeps exactly its subpattern coverage. The checker accumulates the two-bit coverage mask across unguarded clauses. Guarded patterns contribute nothing because their guard may reject a matching value. Native tests distinguish `true | false` and bound literal pairs from a duplicate alternative or guarded incomplete match, and the evaluator and VM check independent expected results. This is not a general product-type exhaustiveness solver.
