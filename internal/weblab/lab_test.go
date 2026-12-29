package weblab

import (
	"strings"
	"testing"
)

func TestNativeParityAndBytecode(t *testing.T) {
	source := "def fact(n: Int): Int = if n == 0 then 1 else n * fact(n - 1)\ndef main(): Int = fact(6)"
	got := Analyze(source, true)
	if got.Status != "agree" || got.Agree == nil || !*got.Agree || got.Reference.Value != "720" || got.Machine.Value != "720" {
		t.Fatalf("wrong native parity: %#v", got)
	}
	if !strings.Contains(got.Bytecode, "fact") {
		t.Fatalf("missing native output: %s", got.Bytecode)
	}
	checked := Analyze("def main(): Int = 42", false)
	if checked.Status != "checked" || checked.Reference != nil || checked.Machine != nil {
		t.Fatalf("check should not execute: %#v", checked)
	}
}

func TestNativeDiagnosticAndSourceBound(t *testing.T) {
	got := Analyze("def main(): Int = \"wrong\"", true)
	if got.Status != "error" || got.Diagnostics == "" || got.Reference != nil {
		t.Fatalf("missing diagnostic: %#v", got)
	}
	bounded := Analyze(strings.Repeat("x", MaxSourceBytes+1), true)
	if bounded.Status != "error" || bounded.Error == "" {
		t.Fatalf("missing source bound: %#v", bounded)
	}
}
