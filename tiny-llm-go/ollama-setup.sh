#!/usr/bin/env bash
# Loads the fine-tuned tiny-llm-go.gguf into Ollama as "tiny-llm-go".
set -euo pipefail
cd "$(dirname "$0")"
NAME="tiny-llm-go"

command -v ollama >/dev/null 2>&1 || { echo "Ollama not found. Install from https://ollama.com/download"; exit 1; }
ollama list >/dev/null 2>&1 || { echo "Ollama isn't running. Open the Ollama app, or run: ollama serve"; exit 1; }
[[ -f tiny-llm-go.gguf ]] || { echo "tiny-llm-go.gguf not found. Run 'bash train.sh' first."; exit 1; }

ollama create "$NAME" -f Modelfile
echo
echo "Created Ollama model '$NAME'."
echo "Try:"
echo "  ollama run $NAME \"program vars x, y math add\""
echo "  ollama run $NAME \"math function: rectArea\""
