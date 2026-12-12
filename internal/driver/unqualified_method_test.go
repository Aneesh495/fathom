package driver

import (
	"strings"
	"testing"
)

// An unqualified call of a sibling method had no receiver: fathom run failed
// with "method get used as a value" or "virtual call get without a receiver",
// and fathom eval printed 0 for a method used in arithmetic.
func TestUnqualifiedSiblingMethodCalls(t *testing.T) {
	for _, tt := range []struct {
		src, want string
	}{
		{src: "class Box(val n: Int) { def get: Int = n; def twice: Int = get * 2 }\ndef main(): Unit = { val b = new Box(3); println(b.twice) }", want: "6"},
		{src: "class Box(val n: Int) { def get(): Int = n; def twice(): Int = get() * 2 }\ndef main(): Unit = { val b = new Box(3); println(b.twice) }", want: "6"},
		{src: "class Counter(val start: Int) { def value: Int = start; def next(): Int = value + 1; def sum(k: Int): Int = value + k; def total: Int = sum(2) + next() }\ndef main(): Unit = { val c = new Counter(5); println(c.total) }", want: "13"},
	} {
		info, diags, err := Load([]Source{{Name: "sibling.scala", Text: tt.src}})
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
