#!/usr/bin/env bash
# Runs the full pipeline:
# 1. Tests examples/gofunctions.go
# 2. Builds & compile-verifies the fine-tuning dataset
# 3. Fine-tunes arnir0/Tiny-LLM
# 4. Exports tiny-llm-go.gguf for llama.cpp and Ollama
# 5. Evaluates compiled + executed Go programs on held-out prompts
set -euo pipefail
cd "$(dirname "$0")"

[[ -x .venv/bin/python ]] || { echo "Run 'bash setup.sh' first."; exit 1; }

echo "=== 1/5 Testing Go example functions ==="
(cd examples && go test -count=1 ./...)

echo
echo "=== 2/5 Building & verifying training dataset ==="
.venv/bin/python build_dataset.py

echo
echo "=== 3/5 Fine-tuning arnir0/Tiny-LLM ==="
.venv/bin/python train.py "$@"

echo
echo "=== 4/5 Exporting fine-tuned model to GGUF ==="
.venv/bin/python export_gguf.py --outtype f16

echo
echo "=== 5/5 Running end-to-end Go compilation & execution evaluation ==="
.venv/bin/python evaluate.py --check-gguf

echo
echo "Done! Try:"
echo '  bash run.sh --vars "x,y" --math add --run'
echo '  bash run.sh --vars "width,height" --math area_and_perimeter --build'
echo '  bash run.sh "write a go program to input a and b, compute multiply, and output the result"'
echo '  bash run.sh --function math factorial'
