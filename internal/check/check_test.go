package check

import (
	"strings"
	"testing"

	"github.com/Aneesh495/fathom/internal/ast"
	"github.com/Aneesh495/fathom/internal/parser"
	"github.com/Aneesh495/fathom/internal/span"
	"github.com/Aneesh495/fathom/internal/types"
)

func checkSrc(t *testing.T, src string) *Info {
	t.Helper()
	file, diags := parser.Parse(span.NewFile("t.scala", src))
	if diags.HasErrors() {
		t.Fatalf("parse:\n%s", diags.Render())
	}
	info := Check([]*ast.File{file})
	return info
}

func mustCheck(t *testing.T, src string) *Info {
	t.Helper()
	info := checkSrc(t, src)
	if info.Diags.HasErrors() {
		t.Fatalf("check:\n%s\nsource:\n%s", info.Diags.Render(), src)
	}
	return info
}

func findDef(info *Info, name string) *types.Symbol {
	for n, s := range info.Syms {
		if s != nil && s.Name == name && s.Kind == types.SymMethod {
			if _, ok := n.(*ast.DefDecl); ok {
				return s
			}
		}
	}
	return nil
}

func TestArithmetic(t *testing.T) {
	info := mustCheck(t, "def main(): Int = 1 + 2 * 3\n")
	m := findDef(info, "main")
	if m == nil || info.Ctx.Format(m.Result) != "Int" {
		t.Fatalf("main result %v", m)
	}
}

func TestFactAndMismatch(t *testing.T) {
	mustCheck(t, "def fact(n: Int): Int = if n == 0 then 1 else n * fact(n - 1)\n")
	info := checkSrc(t, "val x: Int = \"hi\"\n")
	if !info.Diags.ByMessage("type mismatch") {
		t.Fatalf("expected mismatch, got:\n%s", info.Diags.Render())
	}
}

func TestClassAndGeneric(t *testing.T) {
	src := "" +
		"class Box[T](val value: T) {\n" +
		"  def map[U](f: T => U): Box[U] = Box(f(value))\n" +
		"}\n" +
		"def id[A](x: A): A = x\n" +
		"def use(): Int = id(1)\n" +
		"def box(): Box[Int] = Box(1)\n"
	info := mustCheck(t, src)
	if findDef(info, "id") == nil || findDef(info, "use") == nil {
		t.Fatal("missing defs")
	}
	box := findDef(info, "box")
	if box == nil || info.Ctx.Format(box.Result) != "Box[Int]" {
		t.Fatalf("box %s", info.Ctx.Format(box.Result))
	}
}

func TestTuplesAndNull(t *testing.T) {
	mustCheck(t, "def pair(): Tuple2[Int, String] = (1, \"a\")\n")
	info := checkSrc(t, "val x: Int = null\n")
	if !info.Diags.HasErrors() {
		t.Fatal("null should not inhabit Int")
	}
	mustCheck(t, "val s: String = null\n")
}

func TestLambdaAndBlock(t *testing.T) {
	mustCheck(t, "def apply(f: Int => Int): Int = f(1)\nval g: Int => Int = (x: Int) => x + 1\n")
	mustCheck(t, "def blk(): Int = { val x = 1\n val y = x + 2\n y }\n")
}

func TestSealedMatch(t *testing.T) {
	src := "" +
		"enum Color {\n" +
		"  case Red\n" +
		"  case Blue\n" +
		"  def name(c: Color): String = c match {\n" +
		"    case Red => \"red\"\n" +
		"    case Blue => \"blue\"\n" +
		"  }\n" +
		"}\n"
	mustCheck(t, src)
	bad := "" +
		"enum Color {\n" +
		"  case Red\n" +
		"  case Blue\n" +
		"  def name(c: Color): String = c match {\n" +
		"    case Red => \"red\"\n" +
		"  }\n" +
		"}\n"
	info := checkSrc(t, bad)
	if !info.Diags.ByMessage("exhaustive") {
		t.Fatalf("exhaust:\n%s", info.Diags.Render())
	}
}

func TestConsInstantiation(t *testing.T) {
	mustCheck(t, `
enum List[+A] {
  case Nil
  case Cons(head: A, tail: List[A])
  def map[B](f: A => B): List[B] = this match {
    case Nil => Nil
    case Cons(h, t) => Cons(f(h), t.map(f))
  }
}
def main(): List[Int] = Cons(1, Nil).map((x: Int) => x)
`)
}

func TestGiven(t *testing.T) {
	src := "" +
		"trait Ord[A] { def compare(x: A, y: A): Int }\n" +
		"given intOrd: Ord[Int] with {\n" +
		"  def compare(x: Int, y: Int): Int = if x < y then -1 else if x > y then 1 else 0\n" +
		"}\n" +
		"def max(x: Int, y: Int)(using ord: Ord[Int]): Int = if ord.compare(x, y) < 0 then y else x\n" +
		"def use(): Int = max(1, 2)\n"
	info := mustCheck(t, src)
	if findDef(info, "use") == nil {
		t.Fatal("use")
	}
	if !strings.Contains(info.Ctx.Format(findDef(info, "use").Result), "Int") {
		t.Fatal(info.Ctx.Format(findDef(info, "use").Result))
	}
}

func TestNumericLiteralRange(t *testing.T) {
	for _, tc := range []struct{ src, message string }{
		{"val x = 9223372036854775808\n", "invalid integer literal"},
		{"val x = 0x8000_0000_0000_0000\n", "invalid integer literal"},
		{"val x = 1.0e400\n", "invalid floating-point literal"},
		{"def f(x: Int): Int = x match { case 9223372036854775808 => 1; case _ => 0 }\n", "invalid integer literal"},
	} {
		info := checkSrc(t, tc.src)
		if !info.Diags.ByMessage(tc.message) {
			t.Errorf("%q: expected %s, got %s", tc.src, tc.message, info.Diags.Render())
		}
	}
	mustCheck(t, "val i = 9_223_372_036_854_775_807\nval h = 0x7FFF_FFFF_FFFF_FFFF\nval d = 1.0e308\nval n = -42\n")
}

func TestGivenSpecificityDoesNotLoseIncomparableCandidate(t *testing.T) {
	const typesSrc = "trait Base {}\ntrait Left extends Base {}\ntrait Right extends Base {}\ntrait Narrow extends Left {}\n"
	const a = "given a: Left with {}\n"
	const b = "given b: Right with {}\n"
	const c = "given c: Narrow with {}\n"
	const call = "def choose(n: Int)(using value: Base): Int = n\ndef use(): Int = choose(42)\n"
	orders := [][]string{{a, b, c}, {a, c, b}, {b, a, c}, {b, c, a}, {c, a, b}, {c, b, a}}
	for _, decls := range orders {
		source := typesSrc + strings.Join(decls, "") + call
		info := checkSrc(t, source)
		if !info.Diags.ByMessage("ambiguous given instances") {
			t.Errorf("expected ambiguous maxima for %q; got %s", decls, info.Diags.Render())
		}
	}
	good := typesSrc + "trait Both extends Left with Right {}\n" + a + b + "given c: Both with {}\n" + call
	mustCheck(t, good)
}

func TestGivenFrontierMatchesFinitePartialOrders(t *testing.T) {
	// Each six-bit mask builds a DAG on four labels. Transitive closure
	// supplies the relation; a separate direct oracle checks all permutations.
	cases := 0
	for mask := 0; mask < 64; mask++ {
		var relation [4][4]bool
		bit := 0
		for i := 0; i < 4; i++ {
			relation[i][i] = true
			for j := i + 1; j < 4; j++ {
				relation[i][j] = mask&(1<<bit) != 0
				bit++
			}
		}
		for k := 0; k < 4; k++ {
			for i := 0; i < 4; i++ {
				for j := 0; j < 4; j++ {
					relation[i][j] = relation[i][j] || relation[i][k] && relation[k][j]
				}
			}
		}
		for a := 0; a < 4; a++ {
			for b := 0; b < 4; b++ {
				if b == a {
					continue
				}
				for c := 0; c < 4; c++ {
					if c == a || c == b {
						continue
					}
					d := 6 - a - b - c
					order := []int{a, b, c, d}
					got := maximalGivenIndices(4, func(i, j int) bool {
						return relation[order[i]][order[j]]
					})
					var want []int
					for i, label := range order {
						hasPredecessor := false
						for j := 0; j < label; j++ {
							hasPredecessor = hasPredecessor || relation[j][label]
						}
						if !hasPredecessor {
							want = append(want, i)
						}
					}
					if len(got) != len(want) {
						t.Fatalf("mask %d order %v: got %v want %v", mask, order, got, want)
					}
					for i := range want {
						if got[i] != want[i] {
							t.Fatalf("mask %d order %v: got %v want %v", mask, order, got, want)
						}
					}
					cases++
				}
			}
		}
	}
	if cases != 1536 {
		t.Fatalf("expected 1536 controls, got %d", cases)
	}
	// Equivalence is not strict dominance and preserves discovery order.
	got := maximalGivenIndices(3, func(i, j int) bool { return true })
	if len(got) != 3 || got[0] != 0 || got[1] != 1 || got[2] != 2 {
		t.Fatalf("equivalent candidates lost: %v", got)
	}
}

func TestGenericGivenSelectionUsesValueArgumentTypes(t *testing.T) {
	source := "trait Tag[A] {}\n" +
		"given intTag: Tag[Int] with {}\n" +
		"given stringTag: Tag[String] with {}\n" +
		"def choose[A](x: A)(using tag: Tag[A]): A = x\n" +
		"def useInt(): Int = choose(42)\n" +
		"def useString(): String = choose(\"hello\")\n"
	file, diags := parser.Parse(span.NewFile("generic.scala", source))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info := CheckWithGivenTrace([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatal(info.Diags.Render())
	}
	var selected []string
	for _, search := range info.Givens {
		if search.Outcome == "selected" {
			selected = append(selected, search.Chosen)
		}
	}
	if strings.Join(selected, ",") != "intTag,stringTag" {
		t.Fatalf("incorrect given evidence: %v", selected)
	}
}

func TestGivenTraceRetainsNestedAndRecursiveSearches(t *testing.T) {
	source := "trait Base {}\ntrait Leaf {}\n" +
		"given leaf: Leaf with {}\n" +
		"given lifted(using dep: Leaf): Base with {}\n" +
		"given self(using dep: Base): Base with {}\n" +
		"def choose(n: Int)(using value: Base): Int = n\n" +
		"def use(): Int = choose(42)\n"
	file, diags := parser.Parse(span.NewFile("nested.scala", source))
	if diags.HasErrors() {
		t.Fatal(diags.Render())
	}
	info := CheckWithGivenTrace([]*ast.File{file})
	if info.Diags.HasErrors() {
		t.Fatal(info.Diags.Render())
	}
	var nested, recursive, parent bool
	for _, resolution := range info.Givens {
		if resolution.Depth > 0 && resolution.Chosen == "leaf" {
			nested = true
		}
		if resolution.Depth > 0 && resolution.Outcome == "recursive" {
			recursive = true
		}
		if resolution.Depth == 0 && resolution.Chosen == "lifted" {
			parent = true
		}
	}
	if !nested || !recursive || !parent {
		t.Fatalf("missing nested evidence: %+v", info.Givens)
	}
}

func TestGivenCandidateBoundsAreIsolated(t *testing.T) {
	run := func(t *testing.T, firstFails, reverse bool) {
		ck := New(nil)
		ctx := ck.Ctx
		tag := ctx.NewSymbol("Tag", types.SymTrait)
		param := ctx.NewSymbol("A", types.SymTypeParam)
		tag.AddMember(param)
		a := ctx.Fresh("A", 0)
		want := ctx.Named(tag, []*types.Type{a})
		first := ctx.NewSymbol("intTag", types.SymMethod)
		first.Flags = types.FlagGiven
		first.Result = ctx.Named(tag, []*types.Type{ctx.IntType()})
		if firstFails {
			dep := ctx.NewSymbol("missing", types.SymTerm)
			dep.Type = ctx.BooleanType()
			first.Lists = []types.ParamList{{Using: true, Params: []*types.Symbol{dep}}}
		}
		second := ctx.NewSymbol("stringTag", types.SymMethod)
		second.Flags = types.FlagGiven
		second.Result = ctx.Named(tag, []*types.Type{ctx.StringType()})
		ck.given = []*types.Symbol{first, second}
		if reverse {
			ck.given = []*types.Symbol{second, first}
		}
		got, ok := ck.resolveGiven(want, span.Span{})
		if firstFails {
			if !ok || got != second {
				t.Errorf("expected viable stringTag; got %v, %v", got, ok)
			}
			if a.Lo != ctx.StringType() || a.Hi != ctx.StringType() {
				t.Errorf("selected bounds = %s .. %s", ctx.Format(a.Lo), ctx.Format(a.Hi))
			}
		} else {
			if ok || !ck.Diags.ByMessage("ambiguous given instances") {
				t.Error("two incompatible viable candidates should be ambiguous")
			}
			if a.Lo != ctx.Bot || a.Hi != ctx.Top {
				t.Errorf("ambiguous search leaked bounds %s .. %s", ctx.Format(a.Lo), ctx.Format(a.Hi))
			}
		}
	}
	t.Run("rejected candidate then viable candidate", func(t *testing.T) {
		run(t, true, false)
	})
	t.Run("viable candidate then rejected candidate", func(t *testing.T) {
		run(t, true, true)
	})
	t.Run("ambiguous viable candidates", func(t *testing.T) {
		run(t, false, false)
	})
}

func TestNestedConstraintProbeRollsBackInstalledChild(t *testing.T) {
	ctx := New(nil).Ctx
	a := ctx.Fresh("A", 0)
	b := ctx.Fresh("B", 0)
	outer := ctx.ProbeConstraints(func() {
		if !ctx.Constrain(ctx.IntType(), a) {
			t.Fatal("outer bound failed")
		}
		child := ctx.ProbeConstraints(func() {
			if !ctx.Constrain(a, ctx.IntType()) || !ctx.Constrain(ctx.StringType(), b) {
				t.Fatal("child bounds failed")
			}
		})
		if a.Hi != ctx.Top || b.Lo != ctx.Bot {
			t.Fatal("unselected child changed outer bounds")
		}
		child()
		if a.Hi != ctx.IntType() || b.Lo != ctx.StringType() {
			t.Fatal("child installation lost bounds")
		}
	})
	if a.Lo != ctx.Bot || a.Hi != ctx.Top || b.Lo != ctx.Bot {
		t.Fatal("outer rollback lost its entry state")
	}
	outer()
	if a.Lo != ctx.IntType() || a.Hi != ctx.IntType() || b.Lo != ctx.StringType() {
		t.Fatal("selected outer probe lost nested bounds")
	}
}

func TestGuardedPatternsDoNotEstablishExhaustiveness(t *testing.T) {
	for _, tc := range []struct {
		name, source, missing string
	}{
		{"boolean true", "def f(b: Boolean): Int = b match { case true if false => 1; case false => 2 }\n", "missing: true"},
		{"boolean false", "def f(b: Boolean): Int = b match { case true => 1; case false if false => 2 }\n", "missing: false"},
		{"sealed case", "enum Color { case Red; case Blue; def f(c: Color): Int = c match { case Red if false => 1; case Blue => 2 } }\n", "missing: Red"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := checkSrc(t, tc.source)
			if !info.Diags.ByMessage(tc.missing) {
				t.Fatalf("expected %s, got %s", tc.missing, info.Diags.Render())
			}
		})
	}
	mustCheck(t, "def f(b: Boolean): Int = b match { case true if false => 1; case false => 2; case true => 3 }\n")
	mustCheck(t, "enum Color { case Red; case Blue; def f(c: Color): Int = c match { case Red if false => 1; case Blue => 2; case _ => 3 } }\n")
}

func TestBooleanPatternCoverageComposes(t *testing.T) {
	mustCheck(t, "def f(b: Boolean): Int = b match { case true | false => 1 }\n")
	mustCheck(t, "def f(b: Boolean): Int = b match { case x @ true => 1; case y @ false => 2 }\n")
	for _, tc := range []struct{ source, missing string }{
		{"def f(b: Boolean): Int = b match { case true | true => 1 }\n", "missing: false"},
		{"def f(b: Boolean): Int = b match { case x @ false => 1 }\n", "missing: true"},
		{"def f(b: Boolean): Int = b match { case true | false if false => 1 }\n", "exhaustive"},
	} {
		info := checkSrc(t, tc.source)
		if !info.Diags.ByMessage(tc.missing) {
			t.Errorf("expected %s, got %s", tc.missing, info.Diags.Render())
		}
	}
}

func TestSealedPayloadCoverage(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"integer literal", "enum Choice { case Empty; case Item(n: Int) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(0) => 2 }\n"},
		{"duplicate boolean", "enum Choice { case Empty; case Item(b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(true) => 2; case Item(true) => 3 }\n"},
		{"guarded boolean", "enum Choice { case Empty; case Item(b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(true) => 2; case Item(false) if false => 3 }\n"},
		{"incomplete product", "enum Choice { case Empty; case Item(a: Boolean, b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(true, _) => 2; case Item(false, true) => 3 }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			info := checkSrc(t, tc.source)
			if !info.Diags.ByMessage("missing: Item") {
				t.Errorf("expected uncovered Item payload, got %s", info.Diags.Render())
			}
		})
	}
	mustCheck(t, "enum Choice { case Empty; case Item(n: Int) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(_) => 2 }\n")
	mustCheck(t, "enum Choice { case Empty; case Item(b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(true) => 2; case Item(false) => 3 }\n")
	mustCheck(t, "enum Choice { case Empty; case Item(a: Boolean, b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 1; case Item(true, _) => 2; case Item(false, true) => 3; case Item(false, false) => 4 }\n")
}

func TestSealedBooleanProductAllSubsets(t *testing.T) {
	rows := []string{
		"case Item(true, true) => 1;",
		"case Item(true, false) => 1;",
		"case Item(false, true) => 1;",
		"case Item(false, false) => 1;",
	}
	for set := 0; set < 16; set++ {
		for _, reverse := range []bool{false, true} {
			source := "enum Choice { case Empty; case Item(a: Boolean, b: Boolean) }\ndef f(x: Choice): Int = x match { case Empty => 0;"
			for i := 0; i < 4; i++ {
				j := i
				if reverse {
					j = 3 - i
				}
				if set&(1<<j) != 0 {
					source += rows[j]
				}
			}
			info := checkSrc(t, source+"}\n")
			if set == 15 {
				if info.Diags.HasErrors() {
					t.Errorf("complete set reverse=%t: %s", reverse, info.Diags.Render())
				}
			} else if !info.Diags.ByMessage("missing: Item") {
				t.Errorf("incomplete set %d reverse=%t accepted: %s", set, reverse, info.Diags.Render())
			}
		}
	}
}

func TestSealedNestedAndGenericBooleanCoverage(t *testing.T) {
	mustCheck(t, "enum Choice { case Item(pair: (Boolean, Boolean)) }\ndef f(x: Choice): Int = x match { case Item((true, _)) => 1; case Item((false, _)) => 2 }\n")
	info := checkSrc(t, "enum Choice { case Item(pair: (Boolean, Boolean)) }\ndef f(x: Choice): Int = x match { case Item((true, _)) => 1; case Item((false, true)) => 2 }\n")
	if !info.Diags.ByMessage("missing: Item") {
		t.Fatalf("missing nested pair not detected: %s", info.Diags.Render())
	}
	mustCheck(t, "enum Choice[A] { case Item(value: A) }\ndef f(x: Choice[Boolean]): Int = x match { case Item(true) => 1; case Item(false) => 2 }\n")
}

func TestExpectedLambdaArgumentTypes(t *testing.T) {
	for _, src := range []string{
		"def accept(f: Int => Boolean): Boolean = f(2)\ndef use(): Boolean = accept(y => y == 2)\n",
		"class Callback(val f: Int => Int) {}\ndef use(): Callback = Callback(y => y + 2)\n",
		"def accept(f: Int => Int): Int = f(2)\ndef use(): Int = accept((y: Any) => 4)\n",
		"def accept(f: Int => Int): Int = f(2)\ndef use(): Int = accept((y => y + 1))\n",
	} {
		info := checkSrc(t, src)
		if info.Diags.HasErrors() {
			t.Errorf("%s: %s", src, info.Diags.Render())
		}
	}
	for _, src := range []string{
		"val f: Int => Int = (x: String) => 1\n",
		"def use(): Int = { val f: (Int => Int) => Int = g => g(2); f((x: String) => 1) }\n",
		"def accept(f: Int => Int): Int = f(2)\ndef use(): Int = accept((x: String) => 1)\n",
	} {
		info := checkSrc(t, src)
		if !info.Diags.HasErrors() {
			t.Errorf("accepted incompatible lambda: %s", src)
		}
	}
}

func TestLambdaCannotInhabitNonFunctionType(t *testing.T) {
	for _, src := range []string{
		"val n: Int = (x: Int) => x\n",
		"def bad(): Int = (x: Int) => x\n",
		"def bad(): Int = { val f: Int => Int = x => x; (y: Int) => y }\n",
		"val f: Int => Int = (x: Int) => (y: Int) => y\n",
		"def apply(f: Int => Int): Int = f(2)\ndef bad(): Int = apply(x => (y: Int) => y)\n",
	} {
		info := checkSrc(t, src)
		if !info.Diags.ByMessage("type mismatch") {
			t.Errorf("expected nonfunction mismatch: %s\n%s", src, info.Diags.Render())
		}
	}
	mustCheck(t, "val f: Any = (x: Int) => x\n")
	mustCheck(t, "val f: Int => Int = x => x\n")
}

func TestLambdaParameterNamesAreUniqueWithinOneScope(t *testing.T) {
	for _, src := range []string{
		"val f = (x: Int, x: Int) => x\n",
		"val f: (Int, Int) => Int = (x, x) => x\n",
		"def use(f: (Int, Int) => Int): Int = f(1, 2)\ndef main(): Int = use((x, x) => x)\n",
	} {
		info := checkSrc(t, src)
		if !info.Diags.ByMessage("duplicate lambda parameter") {
			t.Errorf("expected duplicate lambda parameter: %s\n%s", src, info.Diags.Render())
		}
	}
	mustCheck(t, "val f: Int => Int => Int = x => x => x\n")
	mustCheck(t, "val f: (Int, Int) => Int = (x, y) => x + y\n")
}
