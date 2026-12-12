package driver

import (
	"strings"
	"testing"
)

// fathom eval invoked a nullary method as soon as it was selected, so calling
// it with parentheses, as in b.get(), failed with "call of non-function".
func TestNullaryMethodCallWithParentheses(t *testing.T) {
	for _, tt := range []struct {
		src, want string
	}{
		{src: "class Box(val n: Int) { def get(): Int = n }\ndef main(): Unit = { val b = new Box(3); println(b.get()) }", want: "3"},
		{src: "class Box(val n: Int) { def get(): Int = n }\ndef main(): Unit = { val b = new Box(3); println(b.get()); println(b.get) }", want: "3\n3"},
		{src: "class Box(val n: Int) { def get: Int = n; def twice: Int = this.get * 2; def thrice(): Int = this.get() * 3 }\ndef main(): Unit = { val b = new Box(3); println(b.twice); println(b.thrice()) }", want: "6\n9"},
		{src: "class Box(val n: Int) { def plus(k: Int): Int = n + k }\ndef main(): Unit = { val b = new Box(3); println(b.plus(4)) }", want: "7"},
	} {
		info, diags, err := Load([]Source{{Name: "nullary.scala", Text: tt.src}})
		if err != nil {
			t.Fatalf("load %q: %v\n%s", tt.src, err, diags.Render())
		}
		got, runErr := Compile(info)
		ref, evalErr := Eval(info)
		if runErr != nil || evalErr != nil {
			t.Fatalf("%q: run err %v, eval err %v", tt.src, runErr, evalErr)
		}
		if strings.TrimSpace(ref.Output) != tt.want {
			t.Fatalf("eval %q output %q, want %q", tt.src, ref.Output, tt.want)
		}
		if strings.TrimSpace(got.Output) != strings.TrimSpace(ref.Output) {
			t.Fatalf("%q: run output %q, eval output %q", tt.src, got.Output, ref.Output)
		}
	}
}
