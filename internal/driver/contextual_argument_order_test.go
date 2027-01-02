package driver

import (
	"strings"
	"testing"
)

func TestGenericCallContextualLambdaUsesLaterValueConstraints(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"lambda-first", "def inspect[A](f: A => Int, value: A): Int = f(value)\ndef main(): Int = inspect(s => s.length, \"abcd\")", "4"},
		{"value-first", "def inspect[A](value: A, f: A => Int): Int = f(value)\ndef main(): Int = inspect(\"abcd\", s => s.length)", "4"},
		{"parenthesized", "def inspect[A](f: A => Int, value: A): Int = f(value)\ndef main(): Int = inspect((s => s.length), \"abc\")", "3"},
		{"annotation", "def inspect[A](f: A => Int, value: A): Int = f(value)\ndef main(): Int = inspect((s: String) => s.length, \"abcde\")", "5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, diags, err := Load([]Source{{Name: tc.name + ".scala", Text: tc.src}})
			if err != nil {
				t.Fatalf("load: %v\n%s", err, diags.Render())
			}
			got, err := Compile(info)
			if err != nil {
				t.Fatalf("compile: %v", err)
			}
			ref, err := Eval(info)
			if err != nil {
				t.Fatalf("eval: %v", err)
			}
			if strings.TrimSpace(got.Value) != tc.want || got.Value != ref.Value || got.Output != ref.Output {
				t.Fatalf("VM %q/%q evaluator %q/%q; want %q", got.Value, got.Output, ref.Value, ref.Output, tc.want)
			}
		})
	}
}
