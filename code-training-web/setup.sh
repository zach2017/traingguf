#!/usr/bin/env bash
# ============================================================================
# setup.sh - Sets up Code Training Model Studio (Git Bash / Linux / macOS)
# Checks Go 1.21+, checks/builds codegen & code-model.gguf, and builds the web server.
# ============================================================================
set -euo pipefail

cd "$(dirname "$0")"

MODEL_DIR="${CODE_MODEL_DIR:-../traingguf/code-training}"
EXE_SUFFIX=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE_SUFFIX=".exe" ;;
esac

echo "============================================================================"
echo " Code Training Model Studio - Setup"
echo "============================================================================"
echo

echo "[Step 1/5] Checking Go 1.21 or newer..."
if ! command -v go >/dev/null 2>&1; then
  echo "ERROR: Go was not found. Install Go 1.21+ from https://go.dev/dl/ and try again." >&2
  exit 1
fi
go version
echo

echo "[Step 2/5] Checking backend code-training folder: $MODEL_DIR"
if [ ! -d "$MODEL_DIR" ]; then
  echo "ERROR: Model folder not found at $MODEL_DIR" >&2
  echo "Set CODE_MODEL_DIR to your code-training directory and try again." >&2
  exit 1
fi
echo "           Found model folder!"
echo

echo "[Step 3/5] Checking codegen${EXE_SUFFIX}..."
if [ ! -f "$MODEL_DIR/codegen${EXE_SUFFIX}" ]; then
  echo "           Building codegen${EXE_SUFFIX}..."
  (cd "$MODEL_DIR" && go build -o "codegen${EXE_SUFFIX}" .)
fi
echo "           codegen${EXE_SUFFIX} is ready!"
echo

echo "[Step 4/5] Checking code-model.gguf..."
if [ ! -f "$MODEL_DIR/code-model.gguf" ]; then
  echo "           Training code-model.gguf..."
  (cd "$MODEL_DIR" && "./codegen${EXE_SUFFIX}" train)
fi
echo "           code-model.gguf is ready!"
echo

echo "[Step 5/5] Checking and building code-training-web${EXE_SUFFIX}..."
go vet .
go build -o "code-training-web${EXE_SUFFIX}" .
echo
echo "============================================================================"
echo " SETUP COMPLETE!"
echo " Next steps:"
echo "   1. Run ./verify.sh   (tests everything with school & grocery examples)"
echo "   2. Run ./run.sh      (starts the website at http://127.0.0.1:8080)"
echo "============================================================================"
