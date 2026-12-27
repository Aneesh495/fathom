#!/usr/bin/env python3
"""Deterministic source-only archive for the complete Fathom compiler."""
import gzip
import hashlib
import io
import json
from pathlib import Path
import stat
import sys
import tarfile

ROOT = Path(__file__).resolve().parents[1]
INPUTS = "scripts/compiler-source-files.json"
RECEIPT = "compiler-source-manifest.json"

def package(destination):
    rows = json.loads((ROOT / INPUTS).read_text(encoding="utf-8"))
    paths = [row["path"] for row in rows]
    if paths != sorted(set(paths)) or INPUTS not in paths or RECEIPT in paths:
        raise ValueError("invalid source input list")
    source = {}
    for row in rows:
        relative = Path(row["path"])
        if relative.is_absolute() or ".." in relative.parts or row["mode"] not in ("100644", "100755"):
            raise ValueError("invalid source input")
        path = ROOT / relative
        if path.is_symlink() or not path.is_file():
            raise ValueError("expected regular source input: " + str(relative))
        contents = path.read_bytes()
        mode = 0o755 if row["mode"] == "100755" else 0o644
        if stat.S_IMODE(path.stat().st_mode) != mode:
            raise ValueError("unexpected source mode: " + str(relative))
        source[row["path"]] = (contents, mode)
    receipt = {"format": 1, "files": [
        {"path": name, "mode": format(mode, "04o"), "bytes": len(data),
         "sha256": hashlib.sha256(data).hexdigest()}
        for name, (data, mode) in sorted(source.items())
    ]}
    source[RECEIPT] = ((json.dumps(receipt, sort_keys=True, separators=(",", ":")) + "\n").encode(), 0o644)
    output = io.BytesIO()
    with gzip.GzipFile(filename="", mode="wb", fileobj=output, mtime=0) as compressed:
        with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as archive:
            for name, (data, mode) in sorted(source.items()):
                entry = tarfile.TarInfo(name)
                entry.mode = mode
                entry.size = len(data)
                entry.mtime = entry.uid = entry.gid = 0
                entry.uname = entry.gname = ""
                archive.addfile(entry, io.BytesIO(data))
    data = output.getvalue()
    destination.parent.mkdir(parents=True, exist_ok=True)
    destination.write_bytes(data)
    print(f"compiler source inputs={len(rows)} bytes={len(data)} sha256={hashlib.sha256(data).hexdigest()}")

if __name__ == "__main__":
    if len(sys.argv) != 2 or sys.argv[1].startswith("-"):
        raise SystemExit("usage: package-compiler.py output.tar.gz")
    package(Path(sys.argv[1]))
