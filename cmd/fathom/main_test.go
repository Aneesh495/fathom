package main

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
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
