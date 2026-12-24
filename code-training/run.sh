#!/usr/bin/env bash
# ./run.sh                             chat: describe a program, see it, run it
# ./run.sh "request" ["request" ...]   write one program, save it as generated/main.go, run it
# ./run.sh write "request" [...]       only print the program:  ./run.sh write "say hello" > hello.go
# ./run.sh words [word ...]            list the word families the model knows, or look words up
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/../.tools/go/bin:$PATH:/usr/local/go/bin"
command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first." >&2; exit 1; }
[[ -f code-model.gguf ]] || { echo "No model yet. Run ./train.sh first." >&2; exit 1; }
go build -o codegen .

case "${1:-}" in
  "")    ./codegen chat ;;
  write|words) ./codegen "$@" ;;
  *)     ./codegen run "$@" ;;
esac
