#!/usr/bin/env bash
# Builds an Ollama model from training.txt, then scores it on test.txt.
# ./ollama-setup.sh              train model.gguf and load that into Ollama
# ./ollama-setup.sh llama3.2     instead, add your labels and examples to a base
#                                model from ollama.com (llama3.2 is about 2 GB)
# ./ollama-setup.sh --keep       use the Modelfile as it is, with your own edits
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/.tools/go/bin:$PATH:/usr/local/go/bin"
NAME=sentence-labeler

command -v go >/dev/null || { echo "Go not found. Run ./setup.sh first."; exit 1; }
command -v ollama >/dev/null || { echo "Ollama not found. Install it from https://ollama.com/download"; exit 1; }
ollama list >/dev/null 2>&1 || { echo "Ollama isn't running. Open the Ollama app, or run: ollama serve"; exit 1; }

go build -o txt2gguf .
BASE=${1:-model.gguf}
if [[ $BASE != --keep ]]; then
  if [[ $BASE == model.gguf ]]; then ./txt2gguf train training.txt model.gguf; fi
  ./txt2gguf modelfile training.txt Modelfile "$BASE"
fi
ollama create "$NAME" -f Modelfile
if [[ -f test.txt ]]; then ./txt2gguf score "$NAME" test.txt; fi
echo; echo "Ready. Try: ollama run $NAME \"It broke and I want a refund\""
