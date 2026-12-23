#!/usr/bin/env bash
# Runs the automated tests, then a full train + predict on the sample data.
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/.tools/go/bin:$PATH:/usr/local/go/bin"
command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first."; exit 1; }
trap 'rm -f test-model.gguf' EXIT

go vet .
go test -count=1 -v .
go build -o txt2gguf .
./txt2gguf train training.txt test-model.gguf
./txt2gguf predict test-model.gguf "The service was fast"
echo; echo "ALL TESTS PASSED"
