package vm

import (
	"os"
	"os/exec"
	"runtime/debug"
	"testing"

	"github.com/Aneesh495/fathom/internal/compile"
)

func TestGCKeepsRoots(t *testing.T) {
	m := &Machine{
		prog:   testProg(),
		nextGC: 1,
		heap:   []*object{nil},
	}
	root := m.alloc(1, false, 0, nil)
	m.frames = []*frame{{
		locals: []val{{tag: tObj, ref: root}},
	}}
	// The rooted object points at a child. Everything else is garbage.
	child := m.alloc(1, false, 0, nil)
	m.heap[root].fields[0] = val{tag: tObj, ref: child}
	for i := 0; i < 40; i++ {
		m.alloc(1, false, 0, nil)
	}
	if m.LiveObjects() < 10 {
		t.Fatalf("expected garbage, live %d", m.LiveObjects())
	}
	m.gc()
	if got := m.LiveObjects(); got != 2 {
		t.Fatalf("live %d, want the root and its child", got)
	}
	if m.obj(root) == nil || m.obj(child) == nil {
		t.Fatal("collection dropped a root")
	}
	// A second collection is idempotent.
	m.gc()
	if m.LiveObjects() != 2 {
		t.Fatalf("second gc live %d", m.LiveObjects())
	}
}

func testProg() *compile.Program {
	return &compile.Program{Classes: []*compile.Class{{}, {ID: 1, Name: "Cell", NFields: 1}}}
}

func TestGCFreeSlotsSurviveRepeatedSweep(t *testing.T) {
	m := &Machine{prog: testProg(), heap: []*object{nil}}
	root := m.alloc(1, false, 0, nil)
	m.globals = []val{{tag: tObj, ref: root}}
	for i := 0; i < 256; i++ {
		m.alloc(1, false, 0, nil)
	}
	wantLen := len(m.heap)
	m.gc()
	m.gc() // The already empty slots must remain available for reuse.
	seen := make(map[int]bool)
	for i := 0; i < 256; i++ {
		ref := m.alloc(1, false, 0, nil)
		if ref == root || ref <= 0 || ref >= wantLen || seen[ref] {
			t.Fatalf("lost or duplicated free slot: %d, original heap len %d", ref, wantLen)
		}
		seen[ref] = true
	}
	if len(m.heap) != wantLen {
		t.Fatalf("heap grew to %d despite %d reusable slots", len(m.heap), len(seen))
	}
}

func TestGCDeepGraphWithoutHostRecursion(t *testing.T) {
	if os.Getenv("FATHOM_GC_STACK_CHILD") == "1" {
		const depth = 50000
		m := &Machine{prog: testProg(), heap: []*object{nil}}
		root := m.alloc(1, false, 0, nil)
		m.globals = []val{{tag: tObj, ref: root}}
		prev := root
		for i := 1; i < depth; i++ {
			next := m.alloc(1, i%3 == 0, 0, nil)
			m.heap[prev].fields[0] = val{tag: tObj, ref: next}
			if i%3 == 0 {
				m.heap[next].caps = []val{{tag: tObj, ref: root}}
			}
			prev = next
		}
		m.heap[prev].fields[0] = val{tag: tClos, ref: root}
		for i := 0; i < 123; i++ {
			m.alloc(1, false, 0, nil)
		}
		// Keep the process isolated: legacy recursive marking can terminate
		// from host stack exhaustion rather than returning an ordinary error.
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		m.gc()
		if m.LiveObjects() != depth {
			t.Fatalf("live %d, want %d reachable objects", m.LiveObjects(), depth)
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestGCDeepGraphWithoutHostRecursion$")
	cmd.Env = append(os.Environ(), "FATHOM_GC_STACK_CHILD=1", "GOTRACEBACK=none")
	if out, err := cmd.CombinedOutput(); err != nil {
		if len(out) > 2048 {
			out = out[:2048]
		}
		t.Fatalf("deep graph collection failed in bounded-stack child: %v\n%s", err, out)
	}
}
