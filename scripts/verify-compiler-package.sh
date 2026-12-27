#!/usr/bin/env bash
# Native full compiler source archive and relocated acceptance.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$root/build" "$tmp/extracted" "$tmp/run"
archive="$root/build/fathom-compiler-source.tar.gz"
python3 "$root/scripts/package-compiler.py" "$archive"
python3 "$root/scripts/package-compiler.py" "$tmp/repeat.tar.gz"
cmp "$archive" "$tmp/repeat.tar.gz"
python3 - "$root" "$archive" <<'PY'
import hashlib, json, subprocess, sys, tarfile
from pathlib import Path
root = Path(sys.argv[1])
expected = {}
# Check against actual tracked source, not solely a self-declared manifest.
for row in subprocess.check_output(["git", "-C", str(root), "ls-files", "-s", "-z"]).split(b"\0"):
    if not row:
        continue
    meta, name = row.decode().split("\t", 1)
    mode, blob, stage = meta.split()
    assert stage == "0"
    if not name.startswith(".github/"):
        expected[name] = (mode, blob)
with tarfile.open(sys.argv[2], "r:gz") as tar:
    receipt = json.load(tar.extractfile("compiler-source-manifest.json"))
    assert receipt["format"] == 1
    rows = receipt["files"]
    assert len(rows) == len(expected)
    assert sorted(r["path"] for r in rows) == sorted(expected)
    assert sorted(tar.getnames()) == sorted(list(expected) + ["compiler-source-manifest.json"])
    for row in rows:
        member = tar.getmember(row["path"])
        assert member.isfile() and member.mtime == member.uid == member.gid == 0
        data = tar.extractfile(member).read()
        mode, blob = expected[row["path"]]
        assert member.mode == int(mode[-3:], 8) == int(row["mode"], 8)
        assert row["bytes"] == len(data)
        assert row["sha256"] == hashlib.sha256(data).hexdigest()
        assert blob == hashlib.sha1(("blob " + str(len(data)) + "\0").encode() + data).hexdigest()
    assert tar.getmember("scripts/verify.sh").mode == 0o755
print("verified exact tracked compiler source bytes and modes:", len(expected))
PY
tar -xzf "$archive" -C "$tmp/extracted"
(
    cd "$tmp/extracted"
    export GOFLAGS=-mod=readonly GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
    make verify
    go build -trimpath -o "$tmp/run/fathom" ./cmd/fathom
    python3 scripts/package-compiler.py "$tmp/repacked.tar.gz"
)
cmp "$archive" "$tmp/repacked.tar.gz"
(
    cd "$tmp/run"
    source="$tmp/extracted/examples/contextual.scala"
    test "$(./fathom eval "$source")" = 33
    test "$(./fathom run "$source")" = 33
    test "$(./fathom run "$tmp/extracted/examples/fact.scala")" = 720
    ./fathom givens "$source" > givens.json
    ./fathom givens "$source" > repeat.json
    cmp givens.json repeat.json
    python3 -c 'import json; rows=json.load(open("givens.json")); assert [r["Chosen"] for r in rows if r["Outcome"]=="selected"]==["intLabel","stringLabel"]'
)
echo "verified relocated full native compiler: contextual eval/run/givens, factorial, and byte-identical repack"
