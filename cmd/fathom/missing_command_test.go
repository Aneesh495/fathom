package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMissingCommandPrintsUsageAndFails(t *testing.T) {
	var stderr bytes.Buffer
	err := run(nil, ioDiscard{}, &stderr)
	if err == nil {
		t.Fatal("missing command returned success")
	}
	if !strings.Contains(stderr.String(), "Usage:") {
		t.Fatalf("expected usage on stderr, got %q", stderr.String())
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
