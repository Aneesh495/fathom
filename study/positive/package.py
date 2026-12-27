#!/usr/bin/env python3
"""Produce the deterministic standalone mathematical study source archive."""
import gzip
import hashlib
import io
import json
from pathlib import Path
import sys
import tarfile

ROOT = Path(__file__).resolve().parents[2]
FILES = sorted([
    "LICENSE",
    "go.mod",
    "cmd/positive-study/main.go",
    "cmd/positive-study/main_test.go",
    "study/positive/README.md",
    "study/positive/normalize.go",
    "study/positive/normalize_test.go",
    "study/positive/include.go",
    "study/positive/include_test.go",
    "study/positive/certificate.go",
    "study/positive/certificate_test.go",
    "study/positive/count.go",
    "study/positive/count_test.go",
    "study/positive/codec.go",
    "study/positive/codec_test.go",
    "study/positive/package.py",
    "study/positive/verify-package.sh",
    "study/positive/fixtures/inclusion.json",
    "study/positive/fixtures/count.json",
])

def package(destination):
    sources = {path: (ROOT / path).read_bytes() for path in FILES}
    manifest = {"format": 1, "files": [
        {"path": path, "bytes": len(value),
         "sha256": hashlib.sha256(value).hexdigest()}
        for path, value in sources.items()
    ]}
    sources["study/positive/source-manifest.json"] = (
        json.dumps(manifest, sort_keys=True, separators=(",", ":")) + "\n"
    ).encode()
    output = io.BytesIO()
    with gzip.GzipFile(filename="", fileobj=output, mode="wb", mtime=0) as zipped:
        with tarfile.open(fileobj=zipped, mode="w", format=tarfile.USTAR_FORMAT) as archive:
            for path, data in sorted(sources.items()):
                info = tarfile.TarInfo(path)
                info.size = len(data)
                info.mtime = 0
                info.mode = 0o644
                info.uid = info.gid = 0
                info.uname = info.gname = ""
                archive.addfile(info, io.BytesIO(data))
    data = output.getvalue()
    destination.parent.mkdir(parents=True, exist_ok=True)
    destination.write_bytes(data)
    print(f"positive study source bytes={len(data)} sha256={hashlib.sha256(data).hexdigest()}")

if __name__ == "__main__":
    if len(sys.argv) == 2 and sys.argv[1] in ("-h", "--help"):
        print("usage: package.py output.tar.gz")
        raise SystemExit(0)
    if len(sys.argv) != 2 or sys.argv[1].startswith("-"):
        raise SystemExit("usage: package.py output.tar.gz")
    package(Path(sys.argv[1]))
