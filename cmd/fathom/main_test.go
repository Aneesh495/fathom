package main

import (
	"bytes"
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
	for _, command := range []string{"check", "run", "eval", "dis", "--help"} {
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
