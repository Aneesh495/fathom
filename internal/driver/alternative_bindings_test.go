package driver

import (
	"strings"
	"testing"
)

func TestAlternativeBranchesCannotIntroduceCaseBindings(t *testing.T) {
	for _, src := range []string{
		"def main(): Boolean = true match { case (x @ true) | (x @ false) => x }",
		"def main(): Boolean = false match { case (x @ true) | (y @ false) => x; case _ => false }",
		"def main(): Int = (1, true) match { case (x, true) | (_, false) => x; case _ => 0 }",
		"def main(): Int = (1, true) match { case ((x, true) | (_, false)) if x == 1 => x; case _ => 0 }",
		"def main(): Int = true match { case (x @ true) | false => 1 }",
	} {
		_, diags, err := Load([]Source{{Name: "alternative.scala", Text: src}})
		if err == nil || !strings.Contains(diags.Render(), "binding in pattern alternative") {
			t.Errorf("expected binding diagnostic: %s; got %v\n%s", src, err, diags.Render())
		}
	}
}

func TestBindingsOutsideAlternativeRemainAvailableOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, value string
	}{
		{"def main(): Boolean = true match { case x @ (true | false) => x; case _ => false }", "true"},
		{"def main(): Boolean = false match { case x @ (true | false) => x; case _ => true }", "false"},
		{"def main(): Int = (7, false) match { case (x, true | false) => x; case _ => 0 }", "7"},
		{"def main(): Int = true match { case true | false => 9 }", "9"},
		{"def main(): Int = (7, true) match { case (x, true | false) if x == 7 => x; case _ => 0 }", "7"},
	} {
		info, diags, err := Load([]Source{{Name: "alternative.scala", Text: tt.src}})
		if err != nil {
			t.Errorf("load %s: %v\n%s", tt.src, err, diags.Render())
			continue
		}
		compiled, vmErr := Compile(info)
		reference, evalErr := Eval(info)
		if vmErr != nil || evalErr != nil {
			t.Errorf("%s: VM %v, eval %v", tt.src, vmErr, evalErr)
			continue
		}
		if compiled.Value != tt.value || reference.Value != tt.value {
			t.Errorf("%s: VM %q, eval %q, want %q", tt.src, compiled.Value, reference.Value, tt.value)
		}
	}
}

func TestDuplicatePatternBindingsRejected(t *testing.T) {
	for _, src := range []string{
		"def main(): Int = (1, 2) match { case (x, x) => x }",
		"def main(): Int = (1, (2, 3)) match { case (x, (_, x)) => x }",
		"def main(): Int = (1, 2) match { case (x, x: Int) => x; case _ => 0 }",
		"def main(): Int = (1, 2) match { case x @ (x, _) => 1 }",
		"enum Choice { case Item(a: Int, b: Int) }\ndef f(c: Choice): Int = c match { case Item(x, x) => x }",
	} {
		_, diags, err := Load([]Source{{Name: "duplicate.scala", Text: src}})
		if err == nil || !strings.Contains(diags.Render(), "duplicate pattern binding: x") {
			t.Errorf("expected duplicate binding diagnostic: %s; got %v\n%s", src, err, diags.Render())
		}
	}
}

func TestCaseBindingsHaveIndependentScopes(t *testing.T) {
	for _, tt := range []struct {
		src, value string
	}{
		{"def main(): Int = { val x = 99; (1, 2) match { case (x, y) => x + y } }", "3"},
		{"def main(): Int = (1, 2) match { case (x, y) if false => 0; case (x, y) => y }", "2"},
		{"def main(): Int = (1, (2, 3)) match { case (x, (_, y)) => x + y }", "4"},
		{"def main(): Int = (1, 2) match { case (_, _) => 7 }", "7"},
	} {
		info, diags, err := Load([]Source{{Name: "independent.scala", Text: tt.src}})
		if err != nil {
			t.Errorf("load %s: %v\n%s", tt.src, err, diags.Render())
			continue
		}
		compiled, vmErr := Compile(info)
		reference, evalErr := Eval(info)
		if vmErr != nil || evalErr != nil {
			t.Errorf("%s: VM %v, eval %v", tt.src, vmErr, evalErr)
			continue
		}
		if compiled.Value != tt.value || reference.Value != tt.value {
			t.Errorf("%s: VM %q, eval %q, want %q", tt.src, compiled.Value, reference.Value, tt.value)
		}
	}
}

func TestCaseGuardDoesNotConsumeCaseArrow(t *testing.T) {
	for _, tt := range []struct {
		src, value string
	}{
		{"def main(): Int = true match { case x if x => 1; case _ => 0 }", "1"},
		{"def main(): Int = false match { case x if x => 1; case _ => 0 }", "0"},
		{"def main(): Int = (1, 2) match { case (x, y) if x == y => 0; case (x, y) => y }", "2"},
		{"def main(): Int = (2, 2) match { case (x, y) if (x == y) => x; case _ => 0 }", "2"},
		{"def main(): Int = true match { case x if !x => 0; case _ => 1 }", "1"},
		{"def main(): Int = true match { case x if (x: Boolean) => 1; case _ => 0 }", "1"},
		{"def accept(f: Int => Boolean): Boolean = f(2)\ndef main(): Int = 1 match { case x if accept((y: Int) => y == 2) => x; case _ => 0 }", "1"},
		{"def main(): Int = true match { case x if (x match { case y if y => true; case _ => false }) => 1; case _ => 0 }", "1"},
		{"def main(): Int = { val f: Int => Int = x => x + 1; f(2) }", "3"},
	} {
		info, diags, err := Load([]Source{{Name: "case-guard.scala", Text: tt.src}})
		if err != nil {
			t.Errorf("load %s: %v\n%s", tt.src, err, diags.Render())
			continue
		}
		compiled, vmErr := Compile(info)
		reference, evalErr := Eval(info)
		if vmErr != nil || evalErr != nil {
			t.Errorf("%s: VM %v, eval %v", tt.src, vmErr, evalErr)
			continue
		}
		if compiled.Value != tt.value || reference.Value != tt.value {
			t.Errorf("%s: VM %q, eval %q, want %q", tt.src, compiled.Value, reference.Value, tt.value)
		}
	}
}

func TestContextualLambdaArgumentsOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, value string
	}{
		{"def accept(f: Int => Boolean): Boolean = f(2)\ndef main(): Int = 1 match { case x if accept(y => y == 2) => x; case _ => 0 }", "1"},
		{"def accept(f: Int => Int): Int = f(2)\ndef main(): Int = accept((y => y + 1))", "3"},
		{"def accept(f: Int => Int): Int = f(2)\ndef main(): Int = accept((y: Any) => 4)", "4"},
		{"def map[A, B](x: A, f: A => B): B = f(x)\ndef main(): Int = map(2, y => y + 3)", "5"},
	} {
		info, diags, err := Load([]Source{{Name: "contextual.scala", Text: tt.src}})
		if err != nil {
			t.Errorf("load %s: %v\n%s", tt.src, err, diags.Render())
			continue
		}
		compiled, vmErr := Compile(info)
		reference, evalErr := Eval(info)
		if vmErr != nil || evalErr != nil {
			t.Errorf("%s: VM %v, eval %v", tt.src, vmErr, evalErr)
			continue
		}
		if compiled.Value != tt.value || reference.Value != tt.value {
			t.Errorf("%s: VM %q, eval %q, want %q", tt.src, compiled.Value, reference.Value, tt.value)
		}
	}
}
