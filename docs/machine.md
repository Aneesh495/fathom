# Machine

The bytecode is a stack machine with named locals. Instructions and their immediate widths live in one table. The assembler, the decoder, the verifier, and the disassembler all read that table, so a new opcode cannot be encoded one way and decoded another.

## Calls

A direct call pops its arguments into the callee's locals, in order. A virtual call does the same, then looks up the method name along the receiver's linearization and enters the first body it finds. Extension methods are direct calls: the receiver is an extra leading argument, which may be an unboxed integer.

A closure records a function index and the captured values. `callclos` pops the arguments and the closure, then enters the function with the arguments in the parameter slots and the captures in the slots after them.

`return` yields the top of the callee's stack to the caller. `main` is an ordinary function. Its result is the program result.

### Reference evaluator call boundary

The tree-walking reference evaluator follows direct self-tail calls through parenthesized/ascribed expressions and conditional branches without a new host activation. Arguments are evaluated in the old environment and bound in a fresh local frame, preserving captured values. Virtual calls, contextual using parameters, closures, blocks and other tail-position forms are not generalized by this optimization.

Non-tail method and lambda activations share an explicit 128-frame reference evaluator budget. Exceeding it returns a Fathom runtime resource error with the existing language call trace instead of exhausting the Go runtime stack. The compiled bytecode VM uses its independent explicit activation stack for much deeper non-tail execution. This is an intentional reference-engine resource boundary, not a language-wide recursion limit.

Native subprocess tests run under a 2 MiB host stack: 30,000 direct tail steps complete; deep non-tail and closure recursion report the controlled diagnostic; a small recursive program still evaluates normally. This does not bound total evaluation steps, which can also be unbounded in loops.

## Objects

`new` allocates a reference with the class's field count. Fields are laid out parent-first, then the class's own `val` and `var` members, excluding `this`. A constructor is `new`, then a `putfield` for each argument. Case objects and given instances are globals, allocated once when the machine starts.

Pattern matching compiles to `classeq` and field loads. A failure jumps to the next case. If every case fails, `trap` raises a match error.

## Collector

References are indexes into a heap slice. Index 0 is empty. The collector clears mark bits, marks every global and every slot of every live frame, and adds unmarked indexes to a free list. The next allocation reuses a free index before it grows the slice.

Collection runs before an allocation once the allocation counter passes a threshold. The object about to be allocated is not a root yet, so the collection happens first and the new reference is pushed afterward. A test builds a rooted cell, allocates garbage, collects, and checks that only the root and its child remain.

## Agreement

`examples/` is executed by the walker and by the machine. The test compares both the returned value and the text written by `println`. A jump that does not land on an instruction boundary is rejected before execution. `fathom dis` prints the functions if you want to see the encoding.


## Structural equality on case-class graphs

The interpreter and bytecode runtime compare primitive values as before and
ordinary instances by identity. Distinct case-class instances of the same
class compare corresponding fields. The comparison is now an explicit stack
of value pairs, with an identity-pair set for already expanded objects.

For a cyclic pair of case graphs, visiting a pair a second time does not
prove the whole comparison equal: it only avoids re-expanding that pair.
Every other reachable corresponding primitive, class, and field count must
still match. This is structural equality of the graph unfoldings (a bounded
finite bisimulation check), not equality of graph sharing patterns. Runtime
cost is proportional to the compared pairs and their outgoing field pairs,
which may exceed either individual graph size; host recursion is not used.

The native tests create separate 30,000-node case-class chains, a mismatching
tail, and cyclic objects in both execution engines, running subprocesses
with a bounded host stack. Both old engines terminated on the deep and
cyclic controls. The same language-level program is also compiled and
executed by both backends. String rendering and method-call stack semantics
are separate and are not claimed to be made iterative here.


## Displaying recursive case values

Case values are rendered by an explicit depth-first sequence of actions:
emit a class prefix, visit fields in declaration order, emit delimiters, and
leave the object. The active-path set detects an ancestor back edge and emits
`<cycle>` instead of recurring forever. It is not the equality algorithm's
global set of compared pairs. A shared but non-ancestor object is rendered in
each occurrence exactly as before; primitive and ordinary-instance display
also retain their previous formats.

The running time is proportional to the emitted unfolding (so a heavily
shared acyclic graph can still have large output), and the worklist and active
path replace host recursion. Native child processes check a 30,000-node
chain with exactly 270,004 characters, a self-cycle marker, and repeated
rendering of a shared acyclic child, in both interpreter and VM. The old
engines exhausted the host stack on both deep and cyclic display. This does
not alter case-value equality or method-call semantics.
