package driver

import (
	"strings"
	"testing"
)

// toString is declared on Any and on the primitive types, so the bytecode
// machine lowered it to a virtual call and rejected primitive receivers.
func TestPrimitiveToStringRunsOnBothEngines(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"def main(): String = 42.toString", "42"},
		{"def main(): String = (-7).toString", "-7"},
		{"def main(): String = true.toString", "true"},
		{"def main(): String = 2.5.toString", "2.5"},
		{"def main(): String = \"abc\".toString", "abc"},
		{"def main(): String = 42.toString + \"x\"", "42x"},
	} {
		info, diags, err := Load([]Source{{Name: "tostring.scala", Text: tt.src}})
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
		if strings.TrimSpace(got.Value) != tt.want {
			t.Fatalf("run %q = %q, want %q", tt.src, got.Value, tt.want)
		}
		if ref.Value != got.Value || ref.Output != got.Output {
			t.Fatalf("%q: eval %q %q, run %q %q", tt.src, ref.Value, ref.Output, got.Value, got.Output)
		}
	}
}
