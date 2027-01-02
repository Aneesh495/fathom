package vm

import (
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/Aneesh495/fathom/internal/ast"
	"github.com/Aneesh495/fathom/internal/check"
	"github.com/Aneesh495/fathom/internal/compile"
	"github.com/Aneesh495/fathom/internal/eval"
	"github.com/Aneesh495/fathom/internal/parser"
	"github.com/Aneesh495/fathom/internal/span"
	"github.com/Aneesh495/fathom/internal/types"
)

func agree(t *testing.T, src string) {
	t.Helper()
	file, diags := parser.Parse(span.NewFile("t.scala", src))
	if diags.HasErrors() {
		t.Fatalf("parse:\n%s", diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatalf("check:\n%s", info.Diags.Render())
	}
	ev, out, err := eval.Run(info)
	if err != nil {
		t.Fatalf("eval: %v", err)
	}
	prog, err := compile.Compile(info)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	got, err := Run(prog)
	if err != nil {
		main := prog.Funcs[prog.Main]
		t.Fatalf("vm: %v\n%s", err, compile.Disasm(main))
	}
	if got.Value != ev.String() || got.Output != out {
		t.Fatalf("eval %q out %q\nvm  %q out %q\n%s", ev.String(), out, got.Value, got.Output, compile.Disasm(prog.Funcs[prog.Main]))
	}
}

func TestVMAgrees(t *testing.T) {
	agree(t, `
def fact(n: Int): Int = if n == 0 then 1 else n * fact(n - 1)
def main(): Int = fact(6)
`)
	agree(t, `
class Box[T](val value: T) {
  def map[U](f: T => U): Box[U] = Box(f(value))
}
def main(): Int = {
  val b = Box(3)
  println(b.map((x: Int) => x + 10).value)
  b.value
}
`)
	agree(t, `
enum Color {
  case Red
  case Blue
}
def name(c: Color): String = c match {
  case Red => "red"
  case Blue => "blue"
}
def main(): String = name(Blue)
`)
	agree(t, `
trait Ord[A] { def compare(x: A, y: A): Int }
given intOrd: Ord[Int] with {
  def compare(x: Int, y: Int): Int = if x < y then -1 else if x > y then 1 else 0
}
def max(x: Int, y: Int)(using ord: Ord[Int]): Int =
  if ord.compare(x, y) < 0 then y else x
def main(): Int = max(3, 9)
`)
	agree(t, `
enum List[+A] {
  case Nil
  case Cons(head: A, tail: List[A])
  def map[B](f: A => B): List[B] = this match {
    case Nil => Nil
    case Cons(h, t) => Cons(f(h), t.map(f))
  }
}
def main(): Int = Cons(1, Cons(2, Nil)).map((x: Int) => x + 10) match {
  case Cons(h, _) => h
  case Nil => 0
}
`)
}

func TestCaseEqualityBoundedStack(t *testing.T) {
	mode := os.Getenv("FATHOM_VM_EQUAL_CHILD")
	if mode == "" {
		for _, kind := range []string{"deep", "cycle"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCaseEqualityBoundedStack$")
			cmd.Env = append(os.Environ(), "FATHOM_VM_EQUAL_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s VM equality failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	sym := &types.Symbol{Name: "Link", Kind: types.SymClass, Flags: types.FlagCase}
	m := &Machine{prog: &compile.Program{Classes: []*compile.Class{{}, {ID: 1, Name: "Link", Sym: sym, NFields: 2}}}, heap: []*object{nil}}
	node := func(n int64, next val) val {
		ref := m.alloc(1, false, 0, nil)
		m.heap[ref].fields[0] = val{tag: tInt, i: n}
		m.heap[ref].fields[1] = next
		return val{tag: tObj, ref: ref}
	}
	if mode == "deep" {
		a, b := val{tag: tNull}, val{tag: tNull}
		different := node(-1, val{tag: tNull})
		for i := int64(0); i < 30000; i++ {
			a, b, different = node(i, a), node(i, b), node(i, different)
		}
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if !m.equal(a, b) || m.equal(a, different) {
			t.Fatal("deep structural equality mismatch")
		}
	} else {
		a, b := node(1, val{}), node(1, val{})
		m.heap[a.ref].fields[1], m.heap[b.ref].fields[1] = a, b
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if !m.equal(a, b) {
			t.Fatal("equal cycles differ")
		}
		m.heap[b.ref].fields[0] = val{tag: tInt, i: 2}
		if m.equal(a, b) {
			t.Fatal("different cycle labels were ignored")
		}
	}
}

func TestVMAgreesStructuralCaseEquality(t *testing.T) {
	agree(t, `
enum Chain {
  case End
  case Link(value: Int, next: Chain)
}
def main(): Boolean = {
  var a: Chain = End
  var b: Chain = End
  var i = 0
  while i < 512 do {
    a = Link(i, a)
    b = Link(i, b)
    i = i + 1
  }
  a == b
}
`)
}

func TestCaseRenderingBoundedStack(t *testing.T) {
	mode := os.Getenv("FATHOM_VM_SHOW_CHILD")
	if mode == "" {
		for _, kind := range []string{"deep", "cycle"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCaseRenderingBoundedStack$")
			cmd.Env = append(os.Environ(), "FATHOM_VM_SHOW_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s VM rendering failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	sym := &types.Symbol{Name: "Link", Kind: types.SymClass, Flags: types.FlagCase}
	m := &Machine{prog: &compile.Program{Classes: []*compile.Class{{}, {ID: 1, Name: "Link", Sym: sym, NFields: 2}}}, heap: []*object{nil}}
	node := func(a, b val) val {
		ref := m.alloc(1, false, 0, nil)
		m.heap[ref].fields[0], m.heap[ref].fields[1] = a, b
		return val{tag: tObj, ref: ref}
	}
	if mode == "deep" {
		v := val{tag: tNull}
		for i := 0; i < 30000; i++ {
			v = node(val{tag: tInt, i: 1}, v)
		}
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		got := m.show(v)
		if len(got) != 270004 || strings.Count(got, "Link(") != 30000 || !strings.Contains(got, "null)") {
			t.Fatal("deep rendering changed structure")
		}
	} else {
		v := node(val{tag: tInt, i: 1}, val{})
		m.heap[v.ref].fields[1] = v
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if m.show(v) != "Link(1, <cycle>)" {
			t.Fatal("cycle rendering does not terminate with the cycle marker")
		}
		child := node(val{tag: tInt, i: 2}, val{tag: tNull})
		if m.show(node(child, child)) != "Link(Link(2, null), Link(2, null))" {
			t.Fatal("a shared acyclic child must render at each occurrence")
		}
	}
}

func TestVMCallsDoNotConsumeHostStack(t *testing.T) {
	mode := os.Getenv("FATHOM_VM_CALL_CHILD")
	if mode == "" {
		for _, kind := range []string{"direct", "virtual", "closure", "limit"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestVMCallsDoNotConsumeHostStack$")
			cmd.Env = append(os.Environ(), "FATHOM_VM_CALL_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s VM call failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	sources := map[string]string{
		"direct": `
def go(n: Int): Int = if n == 0 then 0 else 1 + go(n - 1)
def main(): Int = go(30000)
`,
		"limit": `
def go(n: Int): Int = if n == 0 then 0 else 1 + go(n - 1)
def main(): Int = go(100002)
`,
		"virtual": `
class Counter(val base: Int) {
  def go(n: Int): Int = if n == 0 then base else 1 + this.go(n - 1)
}
def main(): Int = Counter(0).go(30000)
`,
		"closure": `
def go(n: Int): Int = if n == 0 then 0 else {
  val f = (k: Int) => go(k) + (if n > 0 then 1 else 0)
  f(n - 1)
}
def main(): Int = go(10000)
`,
	}
	file, diags := parser.Parse(span.NewFile("calls.scala", sources[mode]))
	if diags.HasErrors() {
		t.Fatalf("parse: %s", diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatalf("check: %s", info.Diags.Render())
	}
	prog, err := compile.Compile(info)
	if err != nil {
		t.Fatal(err)
	}
	debug.SetTraceback("none")
	debug.SetMaxStack(256 << 10)
	got, err := Run(prog)
	if mode == "limit" {
		if err == nil || !strings.Contains(err.Error(), "runtime error: stack overflow") || !strings.Contains(err.Error(), "\n  at main") {
			t.Fatal("VM depth bound or language trace lost")
		}
		return
	}
	want := "30000"
	if mode == "closure" {
		want = "10000"
	}
	if err != nil || got.Value != want {
		t.Fatalf("got %q, err %v; want %s", got.Value, err, want)
	}
}

func TestTypedPatternChecksRuntimeValue(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"primitive", `
def classify(x: Any): Int = x match {
  case (n: Int) => 1
  case (s: String) => 2
  case _ => 3
}
def main(): Int = classify("abc") * 10 + classify(7)
`, "21"},
		{"nominal", `
class Parent()
class Child() extends Parent()
class Other()
def classify(x: Any): Int = x match {
  case (c: Child) => 1
  case (p: Parent) => 2
  case _ => 3
}
def main(): Int = classify(Other()) * 100 + classify(Parent()) * 10 + classify(Child())
`, "321"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, diags := parser.Parse(span.NewFile("typed.scala", tc.src))
			if diags.HasErrors() {
				t.Fatalf("parse: %s", diags.Render())
			}
			info := check.Check([]*ast.File{file})
			if info.Diags.HasErrors() {
				t.Fatalf("check: %s", info.Diags.Render())
			}
			value, _, err := eval.Run(info)
			if err != nil || value.String() != tc.want {
				t.Errorf("reference got %s, %v; want %s", value.String(), err, tc.want)
			}
			prog, err := compile.Compile(info)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(prog)
			if err != nil || got.Value != tc.want {
				t.Errorf("VM got %s, %v; want %s", got.Value, err, tc.want)
			}
		})
	}
}

func TestTypedPatternClauseArrowAndUnreifiedType(t *testing.T) {
	src := `
def classify(x: Any): Int = x match {
  case n: Int => n
  case b: Boolean => 2
  case _ => 3
}
def main(): Int = classify(true) * 10 + classify(7)
`
	file, diags := parser.Parse(span.NewFile("typed.scala", src))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatal(info.Diags.Render())
	}
	value, _, err := eval.Run(info)
	if err != nil || value.String() != "27" {
		t.Fatalf("reference: %s %v", value.String(), err)
	}
	prog, err := compile.Compile(info)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Run(prog)
	if err != nil || got.Value != "27" {
		t.Fatalf("VM: %s %v", got.Value, err)
	}
	file, diags = parser.Parse(span.NewFile("erased.scala", `
class Box[A](val value: A)
def classify(x: Any): Int = x match {
  case b: Box[Int] => 1
  case _ => 0
}
def main(): Int = classify(Box("not an Int"))
`))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info = check.Check([]*ast.File{file})
	if !info.Diags.HasErrors() || !strings.Contains(info.Diags.Render(), "no runtime type witness") {
		t.Fatalf("unreified pattern accepted: %s", info.Diags.Render())
	}
}

func TestBooleanPatternCoverageMatchesBothEngines(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"alternatives", `
def f(b: Boolean): Int = b match {
  case true | false => 7
}
def main(): Int = f(true) * 10 + f(false)
`, "77"},
		{"bindings", `
def f(b: Boolean): Int = b match {
  case x @ true => if x then 1 else 9
  case y @ false => if y then 9 else 2
}
def main(): Int = f(true) * 10 + f(false)
`, "12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, diags := parser.Parse(span.NewFile("bool.scala", tc.src))
			if diags.HasErrors() {
				t.Fatal(diags.Render())
			}
			info := check.Check([]*ast.File{file})
			if info.Diags.HasErrors() {
				t.Fatal(info.Diags.Render())
			}
			value, _, err := eval.Run(info)
			if err != nil || value.String() != tc.want {
				t.Errorf("reference: %s %v want %s", value.String(), err, tc.want)
			}
			prog, err := compile.Compile(info)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(prog)
			if err != nil || got.Value != tc.want {
				t.Errorf("VM: %s %v want %s", got.Value, err, tc.want)
			}
		})
	}
}

func TestSealedPayloadCoverageMatchesBothEngines(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"boolean product", `
enum Choice { case Empty; case Item(a: Boolean, b: Boolean) }
def f(x: Choice): Int = x match {
  case Empty => 1
  case Item(true, _) => 2
  case Item(false, true) => 3
  case Item(false, false) => 4
}
def main(): Int = f(Item(true,true))*1000 + f(Item(true,false))*100 + f(Item(false,true))*10 + f(Item(false,false))
`, "2234"},
		{"integer fallback", `
enum Choice { case Empty; case Item(n: Int) }
def f(x: Choice): Int = x match {
  case Empty => 1
  case Item(0) => 2
  case Item(_) => 3
}
def main(): Int = f(Item(0))*10 + f(Item(9))
`, "23"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, diags := parser.Parse(span.NewFile("sealed.scala", tc.src))
			if diags.HasErrors() {
				t.Fatal(diags.Render())
			}
			info := check.Check([]*ast.File{file})
			if info.Diags.HasErrors() {
				t.Fatal(info.Diags.Render())
			}
			value, _, err := eval.Run(info)
			if err != nil || value.String() != tc.want {
				t.Errorf("reference: %s %v want %s", value.String(), err, tc.want)
			}
			prog, err := compile.Compile(info)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(prog)
			if err != nil || got.Value != tc.want {
				t.Errorf("VM: %s %v want %s", got.Value, err, tc.want)
			}
		})
	}
}

func TestNullableTuplePatternFallsThrough(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"pair", `
def f(x: (Int, Int)): Int = x match {
 case (a, b) => a+b
 case _ => 9
}
def main(): Int = f(null)*10 + f((2,3))
`, "95"},
		{"triple", `
def f(x: (Int, Int, Int)): Int = x match {
 case (a,b,c) => a+b+c
 case _ => 9
}
def main(): Int = f(null)*10 + f((1,2,3))
`, "96"},
		{"quadruple", `
def f(x: (Int, Int, Int, Int)): Int = x match {
 case (a,b,c,d) => a+b+c+d
 case _ => 9
}
def main(): Int = f(null)*100 + f((1,2,3,4))
`, "910"},
		{"nested", `
def f(x: (Int, (Int, Int))): Int = x match {
 case (a, (b,c)) => a+b+c
 case _ => 9
}
def main(): Int = f((1,null))*10 + f((1,(2,3)))
`, "96"},
		{"constructor payload", `
enum Choice { case Item(value: (Int, Int)) }
def f(x: Choice): Int = x match {
 case Item((a,b)) => a+b
 case Item(_) => 9
}
def main(): Int = f(Item(null))*10 + f(Item((2,3)))
`, "95"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, diags := parser.Parse(span.NewFile("nullable.scala", tc.src))
			if diags.HasErrors() {
				t.Fatal(diags.Render())
			}
			info := check.Check([]*ast.File{file})
			if info.Diags.HasErrors() {
				t.Fatal(info.Diags.Render())
			}
			value, _, err := eval.Run(info)
			if err != nil || value.String() != tc.want {
				t.Errorf("reference: %s %v want %s", value.String(), err, tc.want)
			}
			prog, err := compile.Compile(info)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Run(prog)
			if err != nil || got.Value != tc.want {
				t.Errorf("VM: %s %v want %s", got.Value, err, tc.want)
			}
		})
	}
}
