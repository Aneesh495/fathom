package eval

import (
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/Aneesh495/fathom/internal/ast"
	"github.com/Aneesh495/fathom/internal/check"
	"github.com/Aneesh495/fathom/internal/parser"
	"github.com/Aneesh495/fathom/internal/span"
	"github.com/Aneesh495/fathom/internal/types"
)

func runSrc(t *testing.T, src string) (Value, string) {
	t.Helper()
	file, diags := parser.Parse(span.NewFile("t.scala", src))
	if diags.HasErrors() {
		t.Fatalf("parse:\n%s", diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatalf("check:\n%s", info.Diags.Render())
	}
	v, out, err := Run(info)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return v, out
}

func TestFact(t *testing.T) {
	v, _ := runSrc(t, `
def fact(n: Int): Int = if n == 0 then 1 else n * fact(n - 1)
def main(): Int = fact(6)
`)
	if v.Tag != VInt || v.I != 720 {
		t.Fatalf("got %s", v)
	}
}

func TestClassAndPrint(t *testing.T) {
	v, out := runSrc(t, `
class Box[T](val value: T) {
  def map[U](f: T => U): Box[U] = Box(f(value))
}
def main(): Int = {
  val b = Box(3)
  println(b.map((x: Int) => x + 10).value)
  b.value
}
`)
	if v.I != 3 {
		t.Fatalf("value %s", v)
	}
	if strings.TrimSpace(out) != "13" {
		t.Fatalf("out %q", out)
	}
}

func TestEnumMatch(t *testing.T) {
	v, _ := runSrc(t, `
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
	if v.S != "blue" {
		t.Fatalf("got %s", v)
	}
}

func TestGivenMax(t *testing.T) {
	v, _ := runSrc(t, `
trait Ord[A] { def compare(x: A, y: A): Int }
given intOrd: Ord[Int] with {
  def compare(x: Int, y: Int): Int = if x < y then -1 else if x > y then 1 else 0
}
def max(x: Int, y: Int)(using ord: Ord[Int]): Int =
  if ord.compare(x, y) < 0 then y else x
def main(): Int = max(3, 9)
`)
	if v.I != 9 {
		t.Fatalf("got %s", v)
	}
}

func TestListMap(t *testing.T) {
	v, _ := runSrc(t, `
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
	if v.I != 11 {
		t.Fatalf("got %s", v)
	}
}

func TestDivZero(t *testing.T) {
	file, diags := parser.Parse(span.NewFile("t.scala", "def main(): Int = 1 / 0\n"))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatal(info.Diags.Render())
	}
	_, _, err := Run(info)
	if err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Fatalf("err %v", err)
	}
}

func TestCaseEqualityBoundedStack(t *testing.T) {
	mode := os.Getenv("FATHOM_EVAL_EQUAL_CHILD")
	if mode == "" {
		for _, kind := range []string{"deep", "cycle"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCaseEqualityBoundedStack$")
			cmd.Env = append(os.Environ(), "FATHOM_EVAL_EQUAL_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s evaluator equality failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	class := &types.Symbol{Name: "Link", Kind: types.SymClass, Flags: types.FlagCase}
	node := func(n int64, next Value) Value {
		return Value{Tag: VObj, Obj: &Object{Class: class, Fields: []Value{integer(n), next}}}
	}
	if mode == "deep" {
		a, b := Value{Tag: VNull}, Value{Tag: VNull}
		different := node(-1, Value{Tag: VNull})
		for i := int64(0); i < 30000; i++ {
			a, b, different = node(i, a), node(i, b), node(i, different)
		}
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if !equal(a, b) || equal(a, different) {
			t.Fatal("deep structural equality mismatch")
		}
	} else {
		a, b := node(1, Value{}), node(1, Value{})
		a.Obj.Fields[1], b.Obj.Fields[1] = a, b
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if !equal(a, b) {
			t.Fatal("equal cycles differ")
		}
		b.Obj.Fields[0] = integer(2)
		if equal(a, b) {
			t.Fatal("different cycle labels were ignored")
		}
	}
}

func TestCaseRenderingBoundedStack(t *testing.T) {
	mode := os.Getenv("FATHOM_EVAL_SHOW_CHILD")
	if mode == "" {
		for _, kind := range []string{"deep", "cycle"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestCaseRenderingBoundedStack$")
			cmd.Env = append(os.Environ(), "FATHOM_EVAL_SHOW_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s evaluator rendering failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	class := &types.Symbol{Name: "Link", Kind: types.SymClass, Flags: types.FlagCase}
	node := func(a, b Value) Value {
		return Value{Tag: VObj, Obj: &Object{Class: class, Fields: []Value{a, b}}}
	}
	if mode == "deep" {
		v := Value{Tag: VNull}
		for i := 0; i < 30000; i++ {
			v = node(integer(1), v)
		}
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		got := v.String()
		if len(got) != 270004 || strings.Count(got, "Link(") != 30000 || !strings.Contains(got, "null)") {
			t.Fatal("deep rendering changed structure")
		}
	} else {
		v := node(integer(1), Value{})
		v.Obj.Fields[1] = v
		debug.SetTraceback("none")
		debug.SetMaxStack(256 << 10)
		if v.String() != "Link(1, <cycle>)" {
			t.Fatal("cycle rendering does not terminate with the cycle marker")
		}
		child := node(integer(2), Value{Tag: VNull})
		if node(child, child).String() != "Link(Link(2, null), Link(2, null))" {
			t.Fatal("a shared acyclic child must render at each occurrence")
		}
	}
}

func TestEvaluatorCallResourceBoundary(t *testing.T) {
	mode := os.Getenv("FATHOM_EVAL_CALL_CHILD")
	if mode == "" {
		for _, kind := range []string{"tail", "nontail", "closure", "bounded"} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestEvaluatorCallResourceBoundary$")
			cmd.Env = append(os.Environ(), "FATHOM_EVAL_CALL_CHILD="+kind, "GOTRACEBACK=none")
			if out, err := cmd.CombinedOutput(); err != nil {
				if len(out) > 2048 {
					out = out[:2048]
				}
				t.Errorf("%s evaluator call failed: %v\n%s", kind, err, out)
			}
		}
		return
	}
	sources := map[string]string{
		"tail": `
def go(n: Int, acc: Int): Int = if n == 0 then acc else go(n - 1, acc + 1)
def main(): Int = go(30000, 0)
`,
		"nontail": `
def go(n: Int): Int = if n == 0 then 0 else 1 + go(n - 1)
def main(): Int = go(5000)
`,
		"closure": `
def go(n: Int): Int = if n == 0 then 0 else {
  val f = (k: Int) => go(k) + 1
  f(n - 1)
}
def main(): Int = go(5000)
`,
		"bounded": `
def go(n: Int): Int = if n == 0 then 0 else 1 + go(n - 1)
def main(): Int = go(32)
`,
	}
	file, diags := parser.Parse(span.NewFile("calls.scala", sources[mode]))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info := check.Check([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatal(info.Diags.Render())
	}
	debug.SetTraceback("none")
	debug.SetMaxStack(2 << 20)
	got, _, err := Run(info)
	if mode == "nontail" || mode == "closure" {
		if err == nil {
			t.Fatal("expected explicit evaluator resource error")
		}
		if !strings.Contains(err.Error(), "reference evaluator call depth exceeded") ||
			!strings.Contains(err.Error(), "main") {
			t.Fatalf("missing resource-bound trace: %v", err)
		}
		if mode == "closure" && !strings.Contains(err.Error(), "<lambda>") {
			t.Fatal("lambda invocation missing from language trace")
		}
		return
	}
	want := "30000"
	if mode == "bounded" {
		want = "32"
	}
	if err != nil || got.String() != want {
		t.Fatalf("got %s, err %v; want %s", got.String(), err, want)
	}
}
