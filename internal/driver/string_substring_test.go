package driver

import (
	"testing"
)

// substring was compiled to a nop, so the bytecode machine returned the end
// index, and the reference walker reported "unimplemented primitive".
func TestStringSubstringRunsOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, want string
		fails     bool
	}{
		{src: "def main(): String = \"abcdef\".substring(1, 3)", want: "bc"},
		{src: "def main(): String = \"abcdef\".substring(0, 6)", want: "abcdef"},
		{src: "def main(): String = \"abcdef\".substring(2, 2)", want: ""},
		{src: "def main(): String = \"héllo\".substring(1, 3)", want: "él"},
		{src: "def main(): String = \"abcdef\".substring(4, 2)", fails: true},
		{src: "def main(): String = \"abcdef\".substring(-1, 2)", fails: true},
		{src: "def main(): String = \"abcdef\".substring(0, 7)", fails: true},
	} {
		info, diags, err := Load([]Source{{Name: "substring.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, runErr := Compile(info)
		ref, evalErr := Eval(info)
		if tt.fails {
			if runErr == nil || evalErr == nil {
				t.Fatalf("%q: run err %v, eval err %v; want both to fail", tt.src, runErr, evalErr)
			}
			continue
		}
		if runErr != nil || evalErr != nil {
			t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
		}
		if got.Value != tt.want {
			t.Fatalf("run %q = %q, want %q", tt.src, got.Value, tt.want)
		}
		if ref.Value != got.Value {
			t.Fatalf("%q: eval %q, run %q", tt.src, ref.Value, got.Value)
		}
	}
}
