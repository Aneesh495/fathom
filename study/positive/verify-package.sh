#!/usr/bin/env bash
# Verify exact source archive and native Go acceptance outside the checkout.
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$root/build" "$tmp/extracted" "$tmp/run"
archive="$root/build/positive-study-source.tar.gz"
python3 "$root/study/positive/package.py" "$archive"
python3 - "$archive" <<'PY'
import hashlib, json, sys, tarfile
with tarfile.open(sys.argv[1], "r:gz") as t:
    manifest = json.load(t.extractfile("study/positive/source-manifest.json"))
    assert len(manifest["files"]) == 19
    assert sorted(t.getnames()) == sorted(
        [row["path"] for row in manifest["files"]] +
        ["study/positive/source-manifest.json"])
    for row in manifest["files"]:
        value = t.extractfile(row["path"]).read()
        assert len(value) == row["bytes"]
        assert hashlib.sha256(value).hexdigest() == row["sha256"]
PY
tar -xzf "$archive" -C "$tmp/extracted"
(
    cd "$tmp/extracted"
    export GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off
    go test -count=1 -v ./study/positive ./cmd/positive-study
    go build -trimpath -o "$tmp/run/positive-study" ./cmd/positive-study
    python3 study/positive/package.py "$tmp/repacked.tar.gz"
)
cmp "$archive" "$tmp/repacked.tar.gz"
(
    cd "$tmp/run"
    ./positive-study INCLUDE 10000 < "$tmp/extracted/study/positive/fixtures/inclusion.json" > include.json
    ./positive-study PROVE 10000 < "$tmp/extracted/study/positive/fixtures/inclusion.json" > proof.hex
    ./positive-study PROVE 10000 < "$tmp/extracted/study/positive/fixtures/inclusion.json" > repeat.hex
    cmp proof.hex repeat.hex
    ./positive-study REPLAY 8 < proof.hex > verified.json
    ./positive-study COUNT 10000 < "$tmp/extracted/study/positive/fixtures/count.json" > count.json
    ./positive-study PROFILE 10000 < "$tmp/extracted/study/positive/fixtures/count.json" > profile.json
    python3 - <<'PY'
import json
assert json.load(open("include.json"))["included"] is True
assert json.load(open("verified.json")) == {"status":"complete","cases":8,"valid":True}
assert json.load(open("count.json"))["count"] == "18446744073709551616"
profile = json.load(open("profile.json"))
assert profile["count"] == profile["universe"] == "18446744073709551616"
assert profile["terms"] == 1 and profile["work"] > profile["normalize_work"]
PY
    set +e
    ./positive-study PROVE 0 < "$tmp/extracted/study/positive/fixtures/inclusion.json" > incomplete.hex
    proof_status=$?
    ./positive-study REPLAY 7 < proof.hex > incomplete.json
    replay_status=$?
    printf '46424331' | ./positive-study REPLAY 8 > invalid.json
    invalid_status=$?
    set -e
    test "$proof_status" = 3 && test ! -s incomplete.hex
    test "$replay_status" = 3 && test "$invalid_status" = 2
    echo "verified installed native positive study: exact replay, count, deterministic proof, unknown and invalid"
)
echo "verified exact 19-input source package and identical relocated repack"
