#!/usr/bin/env python3
"""Generate Go input/math/output functions and complete `package main` Go programs
using the fine-tuned arnir0/Tiny-LLM model (HuggingFace PyTorch or exported GGUF).
"""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path
from typing import Optional

ROOT = Path(__file__).resolve().parent
PROMPT_PREFIX = "### Prompt: "
RESPONSE_PREFIX = "\n### Code:\n"


def build_prompt_from_args(args: argparse.Namespace) -> str:
    if args.function:
        cat, target = args.function
        return f"{cat} function: {target}"
    if args.math:
        vars_list = [v.strip() for v in (args.vars or "x,y").split(",") if v.strip()]
        vars_csv = ", ".join(vars_list)
        return f"program vars {vars_csv} math {args.math.strip()}"
    if args.prompt:
        return " ".join(args.prompt).strip()
    return ""


def generate_hf(
    prompt: str,
    model_dir: Path,
    max_new_tokens: int = 320,
    temperature: float = 0.0,
) -> str:
    import torch
    from transformers import AutoModelForCausalLM, AutoTokenizer

    tokenizer = AutoTokenizer.from_pretrained(str(model_dir))
    model = AutoModelForCausalLM.from_pretrained(str(model_dir), dtype=torch.float32)
    model.eval()

    full_prompt = f"{PROMPT_PREFIX}{prompt}{RESPONSE_PREFIX}"
    inputs = tokenizer(full_prompt, return_tensors="pt")
    prompt_len = inputs["input_ids"].shape[1]

    gen_kwargs = {
        "max_new_tokens": max_new_tokens,
        "eos_token_id": tokenizer.eos_token_id,
        "pad_token_id": tokenizer.eos_token_id,
    }
    if temperature and temperature > 0:
        gen_kwargs.update({"do_sample": True, "temperature": temperature, "top_p": 0.95})
    else:
        gen_kwargs["do_sample"] = False

    with torch.no_grad():
        out_ids = model.generate(**inputs, **gen_kwargs)

    generated = tokenizer.decode(out_ids[0][prompt_len:], skip_special_tokens=True)
    return generated


def generate_gguf(
    prompt: str,
    gguf_path: Path,
    max_new_tokens: int = 320,
    temperature: float = 0.0,
) -> str:
    binary = shutil.which("llama-completion") or shutil.which("llama-cli")
    if not binary:
        raise RuntimeError("Neither llama-completion nor llama-cli was found on PATH.")
    if not gguf_path.exists():
        raise FileNotFoundError(f"GGUF file not found: {gguf_path}")

    full_prompt = f"{PROMPT_PREFIX}{prompt}{RESPONSE_PREFIX}"
    cmd = [
        binary,
        "-m", str(gguf_path),
        "-p", full_prompt,
        "-n", str(max_new_tokens),
        "--temp", str(temperature),
        "--no-display-prompt",
    ]
    # llama-cli may default to conversation mode unless -no-cnv / -st is passed
    if Path(binary).name == "llama-cli":
        cmd.append("-no-cnv")

    proc = subprocess.run(cmd, text=True, capture_output=True, timeout=60)
    if proc.returncode != 0 and ("ggml_metal_init" in proc.stderr or "metal" in proc.stderr.lower()):
        cpu_cmd = cmd + ["-ngl", "0", "--device", "none"]
        proc = subprocess.run(cpu_cmd, text=True, capture_output=True, timeout=60)
    if proc.returncode != 0:
        raise RuntimeError(f"{binary} failed:\n{proc.stderr}")
    out = proc.stdout
    # Strip llama.cpp trailing end-of-text marker if present
    out = out.replace("[end of text]", "").rstrip("\n") + "\n"
    return out


def verify_and_optionally_run(
    code: str,
    save_path: Path,
    run_program: bool = False,
    stdin_data: Optional[str] = None,
) -> bool:
    """Save generated Go code, compile-check it, and optionally run it."""
    is_full_program = "package main" in code and "func main(" in code
    save_path.parent.mkdir(parents=True, exist_ok=True)
    save_path.write_text(code, encoding="utf-8")
    print(f"\n--- saved to {save_path} ---", file=sys.stderr)

    if not is_full_program:
        # Validate standalone function by wrapping in a temp Go file with needed imports
        ok, err = check_standalone_go_function(code)
        if ok:
            print("--- syntax check passed (`go vet` / `go build` on standalone function) ---", file=sys.stderr)
        else:
            print(f"--- syntax check FAILED ---\n{err}", file=sys.stderr)
        return ok

    # Ensure go.mod exists in save_path.parent
    go_mod = save_path.parent / "go.mod"
    if not go_mod.exists():
        go_mod.write_text("module generated\n\ngo 1.21\n", encoding="utf-8")

    bin_path = save_path.parent / "app_bin"
    build = subprocess.run(
        ["go", "build", "-o", str(bin_path), str(save_path)],
        text=True,
        capture_output=True,
        cwd=save_path.parent,
        timeout=30,
    )
    if build.returncode != 0:
        print(f"--- compile FAILED ---\n{build.stderr}", file=sys.stderr)
        return False

    print("--- compile passed (`go build`) ---", file=sys.stderr)

    if run_program:
        print("--- running generated Go program ---", file=sys.stderr)
        if stdin_data is not None:
            proc = subprocess.run(
                [str(bin_path)],
                input=stdin_data,
                text=True,
                capture_output=True,
                timeout=20,
            )
            sys.stdout.write(proc.stdout)
            if proc.stderr:
                sys.stderr.write(proc.stderr)
        else:
            subprocess.run([str(bin_path)], check=False)

    if bin_path.exists():
        bin_path.unlink(missing_ok=True)
    return True


def check_standalone_go_function(code: str) -> tuple[bool, str]:
    """Compile-check a standalone Go function snippet by inferring standard imports."""
    imports = []
    if "bufio." in code:
        imports.append("bufio")
    if "fmt." in code:
        imports.append("fmt")
    if "math." in code:
        imports.append("math")
    if "os." in code:
        imports.append("os")
    if "strings." in code:
        imports.append("strings")

    imp_block = ""
    if len(imports) == 1:
        imp_block = f'import "{imports[0]}"\n\n'
    elif len(imports) > 1:
        inner = "\n".join(f'\t"{x}"' for x in sorted(imports))
        imp_block = f"import (\n{inner}\n)\n\n"

    wrapped = f"package check\n\n{imp_block}{code}\n"
    with tempfile.TemporaryDirectory(prefix="tinyllm_fn_check_") as tmp:
        tp = Path(tmp)
        (tp / "go.mod").write_text("module check\n\ngo 1.21\n", encoding="utf-8")
        (tp / "fn.go").write_text(wrapped, encoding="utf-8")
        res = subprocess.run(
            ["go", "build", "."],
            text=True,
            capture_output=True,
            cwd=tp,
            timeout=20,
        )
        return res.returncode == 0, res.stderr


def interactive_loop(args: argparse.Namespace) -> None:
    import torch
    from transformers import AutoModelForCausalLM, AutoTokenizer

    model_dir = Path(args.model_dir)
    print(f"Loading fine-tuned Tiny-LLM from {model_dir} ...")
    tokenizer = AutoTokenizer.from_pretrained(str(model_dir))
    model = AutoModelForCausalLM.from_pretrained(str(model_dir), dtype=torch.float32)
    model.eval()

    print("\nTiny-LLM Go Generator (interactive mode)")
    print("Examples:")
    print("  program vars x, y math add")
    print("  program vars width, height math area_and_perimeter")
    print("  write a go program to input a and b, compute multiply, and output the result")
    print("  input function: readInt")
    print("  math function: factorial")
    print("  output function: printBinaryOp")
    print("Type an empty line or 'quit' to exit.\n")

    save_path = Path(args.save)

    while True:
        try:
            prompt = input("go-llm> ").strip()
        except (EOFError, KeyboardInterrupt):
            print()
            break
        if not prompt or prompt.lower() in ("quit", "exit"):
            break

        full_prompt = f"{PROMPT_PREFIX}{prompt}{RESPONSE_PREFIX}"
        inputs = tokenizer(full_prompt, return_tensors="pt")
        plen = inputs["input_ids"].shape[1]
        with torch.no_grad():
            out_ids = model.generate(
                **inputs,
                max_new_tokens=args.max_tokens,
                do_sample=False,
                eos_token_id=tokenizer.eos_token_id,
                pad_token_id=tokenizer.eos_token_id,
            )
        code = tokenizer.decode(out_ids[0][plen:], skip_special_tokens=True)
        print("\n" + code)

        ok = verify_and_optionally_run(code, save_path, run_program=False)
        if ok and "package main" in code and "func main(" in code:
            try:
                ans = input("Run this program now? [y/N]: ").strip().lower()
            except (EOFError, KeyboardInterrupt):
                print()
                break
            if ans in ("y", "yes"):
                verify_and_optionally_run(code, save_path, run_program=True)
        print()


def main() -> None:
    parser = argparse.ArgumentParser(
        description="Generate Go input/math/output functions and complete Go programs with fine-tuned arnir0/Tiny-LLM."
    )
    parser.add_argument("prompt", nargs="*", help="Natural or structured prompt")
    parser.add_argument("--vars", type=str, help="Comma-separated input variable names, e.g. 'x,y' or 'width,height'")
    parser.add_argument("--math", type=str, help="Math operation name, e.g. add, multiply, rectArea, area_and_perimeter, linear")
    parser.add_argument("--function", nargs=2, metavar=("CATEGORY", "NAME"), help="Generate standalone function: input|math|output <name>")
    parser.add_argument("--backend", choices=["hf", "gguf"], default="hf")
    parser.add_argument("--model-dir", type=str, default=str(ROOT / "models" / "finetuned"))
    parser.add_argument("--gguf", type=str, default=str(ROOT / "tiny-llm-go.gguf"))
    parser.add_argument("--max-tokens", type=int, default=320)
    parser.add_argument("--temperature", type=float, default=0.0)
    parser.add_argument("--save", type=str, default=str(ROOT / "generated" / "main.go"))
    parser.add_argument("--build", action="store_true", help="Save and compile-check the generated Go code")
    parser.add_argument("--run", action="store_true", help="Save, compile-check, and execute the generated Go program")
    parser.add_argument("--stdin", type=str, default=None, help="Input values to pipe to the running Go program (e.g. '6 7\\n')")
    parser.add_argument("--compare-base", action="store_true", help="Also print the raw base arnir0/Tiny-LLM output for comparison")
    parser.add_argument("--interactive", action="store_true", help="Start interactive prompt loop")
    args = parser.parse_args()

    prompt = build_prompt_from_args(args)
    if args.interactive or not prompt:
        interactive_loop(args)
        return

    if args.compare_base:
        base_dir = ROOT / "models" / "base"
        print("=== Base arnir0/Tiny-LLM (before fine-tuning) ===", file=sys.stderr)
        base_out = generate_hf(prompt, base_dir, max_new_tokens=120, temperature=0.0)
        print(base_out, file=sys.stderr)
        print("=== Fine-tuned Tiny-LLM-Go ===", file=sys.stderr)

    if args.backend == "gguf":
        code = generate_gguf(prompt, Path(args.gguf), args.max_tokens, args.temperature)
    else:
        code = generate_hf(prompt, Path(args.model_dir), args.max_tokens, args.temperature)

    print(code, end="" if code.endswith("\n") else "\n")

    if args.build or args.run:
        stdin_val = args.stdin
        if stdin_val is not None and not stdin_val.endswith("\n"):
            stdin_val = stdin_val + "\n"
        ok = verify_and_optionally_run(code, Path(args.save), run_program=args.run, stdin_data=stdin_val)
        if not ok:
            sys.exit(1)


if __name__ == "__main__":
    main()
