package driver

import (
	"strings"
	"testing"
)

// String.length is declared on String, so the bytecode machine used to lower it
// to a virtual call and reject the primitive receiver.
func TestStringLengthRunsOnBothEngines(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"def main(): Int = \"abc\".length", "3"},
		{"def main(): Int = \"héllo\".length", "5"},
		{"def main(): Int = \"\".length", "0"},
		{"def main(): Unit = println(\"abcd\".length)", "4"},
	} {
		info, diags, err := Load([]Source{{Name: "length.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, err := Compile(info)
		if err != nil {
			t.Fatalf("run %q: %v", tt.src, err)
		}
		ref, err := Eval(info)
		if err != nil {
			t.Fatalf("eval %q: %v", tt.src, err)
		}
		actual := strings.TrimSpace(got.Output)
		if actual == "" {
			actual = strings.TrimSpace(got.Value)
		}
		if actual != tt.want {
			t.Fatalf("run %q = %q %q, want %q", tt.src, got.Value, got.Output, tt.want)
		}
		if ref.Value != got.Value || ref.Output != got.Output {
			t.Fatalf("%q: eval %q %q, run %q %q", tt.src, ref.Value, ref.Output, got.Value, got.Output)
		}
	}
}
