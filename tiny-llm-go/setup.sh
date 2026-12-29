#!/usr/bin/env bash
# Sets up the Python environment, verifies the Go example functions,
# and downloads the arnir0/Tiny-LLM base model locally.
set -euo pipefail
cd "$(dirname "$0")"

PYTHON_BIN=""
for cand in python3.12 python3.11 python3.10 python3; do
  if command -v "$cand" >/dev/null 2>&1; then
    PYTHON_BIN="$cand"
    break
  fi
done
[[ -n "$PYTHON_BIN" ]] || { echo "Python 3.10+ is required."; exit 1; }
command -v go >/dev/null 2>&1 || { echo "Go 1.21+ is required."; exit 1; }

if [[ ! -d .venv ]]; then
  echo "Creating virtual environment with $PYTHON_BIN ..."
  "$PYTHON_BIN" -m venv .venv
fi

echo "Installing Python dependencies..."
.venv/bin/pip install -q -r requirements.txt

echo "Testing Go example functions..."
(cd examples && go test -v ./...)

if [[ ! -f models/base/model.safetensors ]]; then
  echo "Downloading base model arnir0/Tiny-LLM..."
  .venv/bin/python download_base.py
else
  echo "Base model already present at models/base/"
fi

echo "Setup complete. Next: bash train.sh"
