#!/usr/bin/env bash
# Starts the Code Training Model Studio web server.
set -euo pipefail

cd "$(dirname "$0")"

EXE_SUFFIX=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE_SUFFIX=".exe" ;;
esac

echo "Building latest code-training-web${EXE_SUFFIX}..."
go build -o "code-training-web${EXE_SUFFIX}" .

echo
echo "Starting Code Training Model Studio..."
echo "Open your web browser to: http://127.0.0.1:8080"
echo "Press Ctrl+C to stop the server."
echo
exec "./code-training-web${EXE_SUFFIX}" "$@"
