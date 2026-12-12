package driver

import (
	"strings"
	"testing"
)

// Assignments written as b.n = v were compiled to the value followed by pop,
// so fathom run kept the old field value while fathom eval stored the new one.
func TestSelectedFieldAssignmentRunsOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, want string
	}{
		{src: "class Box(var n: Int)\ndef main(): Unit = { val b = new Box(1); b.n = 4; println(b.n) }", want: "4"},
		{src: "class Box(var c: Char, var n: Int, var s: String)\ndef main(): Unit = { val b = new Box('z', 1, \"a\"); b.c = 'y'; b.n = 2; b.s = \"b\"; println(b.n); println(b.s); println(b.c == 'y') }", want: "2\nb\ntrue"},
		{src: "class Inner(var v: Int)\nclass Outer(val inner: Inner)\ndef main(): Unit = { val o = new Outer(new Inner(1)); o.inner.v = 9; println(o.inner.v) }", want: "9"},
	} {
		info, diags, err := Load([]Source{{Name: "assign.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, runErr := Compile(info)
		ref, evalErr := Eval(info)
		if runErr != nil || evalErr != nil {
			t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
		}
		if strings.TrimSpace(got.Output) != tt.want {
			t.Fatalf("run %q output %q, want %q", tt.src, got.Output, tt.want)
		}
		if strings.TrimSpace(ref.Output) != strings.TrimSpace(got.Output) {
			t.Fatalf("%q: eval output %q, run output %q", tt.src, ref.Output, got.Output)
		}
	}
}
