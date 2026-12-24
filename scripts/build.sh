#!/usr/bin/env bash
# Builds build/function.zip: the Lambda binary, named bootstrap, for provided.al2023 on
# arm64 (D19). lambda.norpc drops the legacy RPC mode the custom runtime does not use.
set -euo pipefail
cd "$(dirname "$0")/.."

rm -rf build
mkdir -p build
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -trimpath -ldflags="-s -w" \
    -o build/bootstrap ./cmd/lambda
if command -v zip >/dev/null 2>&1; then
    (cd build && zip -q -X function.zip bootstrap)
else
    python=""
    for candidate in python3 python; do
        if "$candidate" -c 'import zipfile' >/dev/null 2>&1; then
            python=$candidate
            break
        fi
    done
    [[ -n $python ]] || {
        echo "error: needs zip or python to package the binary" >&2
        exit 1
    }
    "$python" - <<'PY'
import zipfile
with zipfile.ZipFile("build/function.zip", "w", zipfile.ZIP_DEFLATED) as archive:
    info = zipfile.ZipInfo("bootstrap")
    info.external_attr = 0o755 << 16  # executable inside the zip
    info.compress_type = zipfile.ZIP_DEFLATED
    with open("build/bootstrap", "rb") as binary:
        archive.writestr(info, binary.read())
PY
fi
echo "build/function.zip ($(wc -c <build/function.zip) bytes)"
