package driver

import (
	"strings"
	"testing"
)

// charAt was compiled to a nop, so the bytecode machine returned the index
// argument, and the reference walker reported "unimplemented primitive".
func TestStringCharAtRunsOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, want string
		fails     bool
	}{
		{src: "def main(): Boolean = \"abc\".charAt(1) == 'b'", want: "true"},
		{src: "def main(): Boolean = \"héllo\".charAt(1) == 'é'", want: "true"},
		{src: "def main(): Boolean = \"abc\".charAt(0) == 'a'", want: "true"},
		{src: "def main(): Char = \"abc\".charAt(3)", fails: true},
		{src: "def main(): Char = \"abc\".charAt(-1)", fails: true},
	} {
		info, diags, err := Load([]Source{{Name: "charat.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, runErr := Compile(info)
		ref, evalErr := Eval(info)
		if tt.fails {
			if runErr == nil || evalErr == nil {
				t.Fatalf("%q: run err %v, eval err %v; want both to fail", tt.src, runErr, evalErr)
			}
			if !strings.Contains(runErr.Error(), "out of bounds") || !strings.Contains(evalErr.Error(), "out of bounds") {
				t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
			}
			continue
		}
		if runErr != nil || evalErr != nil {
			t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
		}
		if strings.TrimSpace(got.Value) != tt.want {
			t.Fatalf("run %q = %q, want %q", tt.src, got.Value, tt.want)
		}
		if ref.Value != got.Value {
			t.Fatalf("%q: eval %q, run %q", tt.src, ref.Value, got.Value)
		}
	}
}
