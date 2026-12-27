package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failedOutput struct{ err error }

func (w failedOutput) Write([]byte) (int, error) { return 0, w.err }

func TestCLIPropagatesOutputFailure(t *testing.T) {
	errSink := errors.New("output sink is full")
	source := filepath.Join("..", "..", "examples", "greet.scala")
	for _, command := range []string{"check", "run", "eval", "dis", "givens", "--help"} {
		t.Run(command, func(t *testing.T) {
			args := []string{command}
			if command != "--help" {
				args = append(args, source)
			}
			var stdout bytes.Buffer
			if err := run(args, &stdout, io.Discard); err != nil || stdout.Len() == 0 {
				t.Fatalf("normal output is required for test: stdout=%q, err=%v", stdout.String(), err)
			}
			if err := run(args, failedOutput{errSink}, io.Discard); !errors.Is(err, errSink) {
				t.Fatalf("expected full output sink error, got %v", err)
			}
		})
	}
}

func TestDisassembleDoesNotExecuteMain(t *testing.T) {
	source := filepath.Join(t.TempDir(), "division.scala")
	if err := os.WriteFile(source, []byte("def main(): Int = 1 / 0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := run([]string{"dis", source}, &stdout, io.Discard); err != nil {
		t.Fatalf("disassembly tried to execute main: %v", err)
	}
	if !strings.Contains(stdout.String(), "main") {
		t.Fatalf("expected bytecode for main, got %q", stdout.String())
	}
	if err := run([]string{"run", source}, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "division by zero") {
		t.Fatalf("execution should still report division by zero: %v", err)
	}
}

func TestDoubleRemainderAgreesAcrossEngines(t *testing.T) {
	for _, tt := range []struct{ expr, want, err string }{
		{"5.5 % 2.0", "1.5\n", ""},
		{"-5.5 % 2.0", "-1.5\n", ""},
		{"5.5 % -2.0", "1.5\n", ""},
		{"5.5 % 0.0", "", "division by zero"},
	} {
		t.Run(tt.expr, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "remainder.scala")
			if err := os.WriteFile(source, []byte("def main(): Double = "+tt.expr+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "eval"} {
				t.Run(mode, func(t *testing.T) {
					var stdout bytes.Buffer
					err := run([]string{mode, source}, &stdout, io.Discard)
					if tt.err == "" && err != nil || tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)) {
						t.Errorf("err = %v, want %q", err, tt.err)
					}
					if stdout.String() != tt.want {
						t.Errorf("stdout = %q, want %q", stdout.String(), tt.want)
					}
				})
			}
		})
	}
}

func TestFloatingPointOrderingWithNaN(t *testing.T) {
	// Overflow finite Double operands to +Inf, then subtract equal infinities.
	// This produces a NaN using only syntax and operations already supported.
	const nan = "((1.0e200 * 1.0e200) - (1.0e200 * 1.0e200))"
	cases := []struct{ expr, want string }{
		{nan + " <= 3.0", "false\n"},
		{"3.0 >= " + nan, "false\n"},
		{nan + " <= " + nan, "false\n"},
		{nan + " >= " + nan, "false\n"},
		{nan + " < 3.0", "false\n"},
		{"3.0 > " + nan, "false\n"},
		{"3.0 <= 3.0", "true\n"},
		{"3.0 >= 2.0", "true\n"},
		{"2 <= 2", "true\n"},
	}
	for _, tc := range cases {
		t.Run(tc.expr, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "comparison.scala")
			if err := os.WriteFile(source, []byte("def main(): Boolean = "+tc.expr+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "eval"} {
				var stdout bytes.Buffer
				if err := run([]string{mode, source}, &stdout, io.Discard); err != nil {
					t.Fatalf("%s: %v", mode, err)
				}
				if stdout.String() != tc.want {
					t.Errorf("%s output = %q, want %q", mode, stdout.String(), tc.want)
				}
			}
		})
	}
}

func TestScientificDoubleLiteralAgreesAcrossEngines(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"1.25e3", "1250\n"},
		{"2.5e-2", "0.025\n"},
		{"1_2.5e+1", "125\n"},
		{"1.0e400", ""},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "number.scala")
			if err := os.WriteFile(source, []byte("def main(): Double = "+tc.expr+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "eval", "check"} {
				var stdout, stderr bytes.Buffer
				err := run([]string{mode, source}, &stdout, &stderr)
				if tc.want == "" {
					if err == nil || !strings.Contains(stderr.String(), "invalid floating-point literal") {
						t.Errorf("%s error = %v stderr = %q, want out-of-range float diagnostic", mode, err, stderr.String())
					}
				} else if err != nil {
					t.Errorf("%s: %v", mode, err)
				}
				if (mode != "check" || tc.want == "") && stdout.String() != tc.want {
					t.Errorf("%s stdout = %q, want %q", mode, stdout.String(), tc.want)
				}
			}
		})
	}
}

func TestOperatorStopsAtAdjacentComment(t *testing.T) {
	for _, tc := range []struct{ name, expr, want string }{
		{"block", "8 +/* explanation */ 4", "12\n"},
		{"line", "(8 +// explanation\n4)", "12\n"},
		{"division", "8 / /* explanation */ 4", "2\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "comment.scala")
			if err := os.WriteFile(source, []byte("def main(): Int = "+tc.expr+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "eval"} {
				var stdout bytes.Buffer
				var stderr bytes.Buffer
				if err := run([]string{mode, source}, &stdout, &stderr); err != nil || stdout.String() != tc.want {
					t.Fatalf("%s: stdout=%q stderr=%q err=%v; want %q", mode, stdout.String(), stderr.String(), err, tc.want)
				}
			}
		})
	}
}

func TestIntegerLiteralSemanticsAgreeAcrossEngines(t *testing.T) {
	for _, tt := range []struct{ literal, want string }{
		{"010", "10\n"},
		{"0x2a", "42\n"},
		{"0b101", "5\n"},
		{"9_223_372_036_854_775_807", "9223372036854775807\n"},
		{"9223372036854775808", ""},
	} {
		t.Run(tt.literal, func(t *testing.T) {
			source := filepath.Join(t.TempDir(), "integer.scala")
			if err := os.WriteFile(source, []byte("def main(): Int = "+tt.literal+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"run", "eval", "check"} {
				var out, stderr bytes.Buffer
				err := run([]string{mode, source}, &out, &stderr)
				if tt.want == "" {
					if err == nil || !strings.Contains(stderr.String(), "invalid integer literal") {
						t.Errorf("%s error = %v stderr = %q, want out-of-range integer diagnostic", mode, err, stderr.String())
					}
				} else if err != nil {
					t.Errorf("%s: %v", mode, err)
				}
				if (mode != "check" || tt.want == "") && out.String() != tt.want {
					t.Errorf("%s output = %q, want %q", mode, out.String(), tt.want)
				}
			}
		})
	}
}

func TestGivenTraceReportsActualFrontierWithoutExecuting(t *testing.T) {
	const typesSrc = "trait Base {}\ntrait Left extends Base {}\ntrait Right extends Base {}\ntrait Narrow extends Left {}\n"
	const call = "def choose(n: Int)(using value: Base): Int = n\ndef main(): Int = choose(42) / 0\n"
	for _, tc := range []struct {
		name, declarations, outcome, chosen string
		wantError                           bool
	}{
		{"selected", "given a: Left with {}\ngiven c: Narrow with {}\n", "selected", "c", false},
		{"ambiguous", "given a: Left with {}\ngiven b: Right with {}\ngiven c: Narrow with {}\n", "ambiguous", "", true},
		{"missing", "", "missing", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "givens.scala")
			source := typesSrc + tc.declarations + call
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout bytes.Buffer
			err := run([]string{"givens", path}, &stdout, io.Discard)
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected command error: %v", err)
			}
			var trace []struct {
				Target, Outcome, Chosen string
				Candidates              []struct{ Name, Status string }
			}
			if err := json.Unmarshal(stdout.Bytes(), &trace); err != nil {
				t.Fatal(err)
			}
			if len(trace) != 1 || trace[0].Target != "Base" || trace[0].Outcome != tc.outcome || trace[0].Chosen != tc.chosen {
				t.Fatalf("unexpected trace: %+v", trace)
			}
			if tc.name == "ambiguous" {
				states := map[string]string{}
				for _, c := range trace[0].Candidates {
					states[c.Name] = c.Status
				}
				if states["a"] != "dominated" || states["b"] != "maximal" || states["c"] != "maximal" {
					t.Fatalf("unexpected frontier: %v", states)
				}
			}
		})
	}
}
