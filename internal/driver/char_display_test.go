package driver

import (
	"strings"
	"testing"
)

// The bytecode machine stored Char values as plain integers, so fathom run
// printed 'x' as 120 while fathom eval printed 'x'.
func TestCharPrintsLikeEval(t *testing.T) {
	for _, tt := range []struct {
		src, want string
	}{
		{src: "def main(): Unit = println('x')", want: "'x'"},
		{src: "def main(): Unit = println(\"abc\".charAt(1))", want: "'b'"},
		{src: "def main(): Unit = println('x'.toString)", want: "'x'"},
		{src: "def main(): Unit = println(\"c=\" + 'z')", want: "c='z'"},
		{src: "def main(): Unit = { val a: Any = 'k'; println(a); print('p') }", want: "'k'\n'p'"},
		{src: "def main(): Unit = println('\\n')", want: "'\\n'"},
		{src: "def main(): Boolean = \"abc\".charAt(1) == 'b'", want: "true"},
	} {
		info, diags, err := Load([]Source{{Name: "char.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, runErr := Compile(info)
		ref, evalErr := Eval(info)
		if runErr != nil || evalErr != nil {
			t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
		}
		out := got.Output
		if strings.TrimSpace(got.Value) != "()" && strings.TrimSpace(got.Value) != "" && tt.want == "true" {
			out = got.Value
		}
		if strings.TrimSpace(out) != tt.want {
			t.Fatalf("run %q output %q value %q, want %q", tt.src, got.Output, got.Value, tt.want)
		}
		if tt.want == "true" {
			if ref.Value != got.Value {
				t.Fatalf("%q: eval %q, run %q", tt.src, ref.Value, got.Value)
			}
			continue
		}
		if strings.TrimSpace(ref.Output) != strings.TrimSpace(got.Output) {
			t.Fatalf("%q: eval output %q, run output %q", tt.src, ref.Output, got.Output)
		}
	}
}
