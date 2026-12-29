package driver

import "testing"

func TestNullDistinctFromUnitOnBothEngines(t *testing.T) {
	for _, tt := range []struct {
		src, value, output string
	}{
		{src: "def main(): String = null", value: "null"},
		{src: "def main(): Unit = println(null)", value: "()", output: "null\n"},
		{src: "def main(): Boolean = { val n: Any = null; val u: Any = (); n == u }", value: "false"},
		{src: "def main(): Boolean = { val n: Any = null; val u: Any = (); n != u }", value: "true"},
		{src: "def main(): Boolean = { val s: String = null; s == null }", value: "true"},
		{src: "def main(): Unit = ()", value: "()"},
	} {
		info, diags, err := Load([]Source{{Name: "null-value.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, vmErr := Compile(info)
		ref, evalErr := Eval(info)
		if vmErr != nil || evalErr != nil {
			t.Fatalf("%q: VM %v, eval %v", tt.src, vmErr, evalErr)
		}
		if got.Value != tt.value || got.Output != tt.output ||
			ref.Value != tt.value || ref.Output != tt.output {
			t.Errorf("%q: VM (%q,%q), eval (%q,%q), want (%q,%q)",
				tt.src, got.Value, got.Output, ref.Value, ref.Output, tt.value, tt.output)
		}
	}
}
