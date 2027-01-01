# Explicit bytecode activation stack

A Fathom bytecode call now pushes an activation containing its current program counter, operand stack and local slots into the machine's own frame slice. Direct calls, virtual dispatch and captured closures use this same operation. A return removes the activation and pushes its value into the suspended caller; the bottom frame returns to the host. The interpreter dispatch loop does not recurse through Go for bytecode calls.

Every suspended caller remains a collector root. Arguments are copied into callee local slots before any next bytecode allocation; closure captures are copied into the new activation. Removed frame pointers are cleared. The previous logical bound of 100001 active frames remains, and error messages retain the language call trace before unwinding the slice. Time is linear in executed bytecode instructions excluding explicit native operations and garbage collection, with activation memory proportional to the live call stack.

A subprocess under a 256 KiB Go stack exercises 30,000 direct and virtual non-tail calls and 10,000 captured-closure calls, plus the logical depth bound. The previous implementation fatally exhausted the host stack on each of the three successful programs. This change concerns compiled bytecode execution; the tree-walking evaluator has a separate recursive implementation.
