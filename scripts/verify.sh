#!/usr/bin/env bash
# Build, test, and vet Fathom. Exits nonzero if any step fails.
set -euo pipefail
cd "$(dirname "$0")/.."

echo "gofmt"
fmt_out="$(gofmt -l .)"
if [[ -n "$fmt_out" ]]; then
  echo "these files need gofmt:"
  echo "$fmt_out"
  exit 1
fi

echo "vet"
go vet ./...

echo "test"
go test ./...

echo "examples"
fact_out="$(go run ./cmd/fathom run examples/fact.scala)"
if [[ "$fact_out" != "720" ]]; then
  printf 'factorial example: expected 720, got %q\n' "$fact_out" >&2
  exit 1
fi
go run ./cmd/fathom check examples/list.scala >/dev/null

echo "ok"
