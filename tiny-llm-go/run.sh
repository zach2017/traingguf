#!/usr/bin/env bash
# Generate, compile-check, and run Go functions/programs using fine-tuned arnir0/Tiny-LLM.
#
# Examples:
#   bash run.sh                                              # interactive mode
#   bash run.sh --vars "x,y" --math add --run                # generate, build & run interactively
#   bash run.sh --vars "x,y" --math multiply --run --stdin "6 7"
#   bash run.sh --vars "width,height" --math area_and_perimeter --build
#   bash run.sh --function input readInt
#   bash run.sh --function math rectArea
#   bash run.sh --function output printBinaryOp
#   bash run.sh "write a go program to input p and q, compute power, and output the result"
#   bash run.sh --backend gguf --vars "a,b" --math add
set -euo pipefail
cd "$(dirname "$0")"

[[ -x .venv/bin/python ]] || { echo "Run 'bash setup.sh' first." >&2; exit 1; }
[[ -d models/finetuned ]] || { echo "No fine-tuned model yet. Run 'bash train.sh' first." >&2; exit 1; }

exec .venv/bin/python generate.py "$@"
