#!/bin/sh
set -eu
rm -rf web/playground/site
mkdir -p web/playground/site/examples
cp web/playground/index.html web/playground/app.js web/playground/worker.js web/playground/style.css web/playground/site/
cp examples/fact.scala examples/contextual.scala examples/list.scala web/playground/site/examples/
GOOS=js GOARCH=wasm go build -trimpath -o web/playground/site/fathom.wasm ./cmd/fathom-web
goroot=$(go env GOROOT)
cp "$goroot/lib/wasm/wasm_exec.js" web/playground/site/
cp "$goroot/LICENSE" web/playground/site/go-runtime-license.txt
python3 - <<'PY'
import json, os
from pathlib import Path
Path('web/playground/site/source.json').write_text(json.dumps({"revision":os.environ["GITHUB_SHA"]})+"\n")
Path('web/playground/site/.nojekyll').touch()
PY
