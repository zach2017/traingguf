#!/usr/bin/env python3
"""End-to-end evaluation of the fine-tuned arnir0/Tiny-LLM model:
1. Generates standalone input/math/output Go functions and checks compilation + exact match.
2. Generates complete `package main` Go programs (on held-out unseen variable combinations!),
   verifies requested variable names appear in main(), compiles with `go build`, runs with
   stdin values, and checks exact expected math output.
3. Optionally checks PyTorch vs exported GGUF (`llama-completion`) output parity.
"""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import tempfile
from pathlib import Path

import torch
from transformers import AutoModelForCausalLM, AutoTokenizer

from generate import (
    PROMPT_PREFIX,
    RESPONSE_PREFIX,
    check_standalone_go_function,
    generate_gguf,
)

ROOT = Path(__file__).resolve().parent


def generate_with_loaded(model, tokenizer, prompt: str, max_new_tokens: int = 320) -> str:
    full_prompt = f"{PROMPT_PREFIX}{prompt}{RESPONSE_PREFIX}"
    inputs = tokenizer(full_prompt, return_tensors="pt")
    plen = inputs["input_ids"].shape[1]
    with torch.no_grad():
        out_ids = model.generate(
            **inputs,
            max_new_tokens=max_new_tokens,
            do_sample=False,
            eos_token_id=tokenizer.eos_token_id,
            pad_token_id=tokenizer.eos_token_id,
        )
    return tokenizer.decode(out_ids[0][plen:], skip_special_tokens=True)


def extract_main_body(code: str) -> str:
    m = re.search(r"func main\(\)\s*\{(.*?)\n\}", code, flags=re.S)
    return m.group(1) if m else ""


def main() -> None:
    parser = argparse.ArgumentParser(description="Evaluate fine-tuned Tiny-LLM Go code generator.")
    parser.add_argument("--model-dir", type=str, default=str(ROOT / "models" / "finetuned"))
    parser.add_argument("--eval-file", type=str, default=str(ROOT / "data" / "eval_suite.jsonl"))
    parser.add_argument("--gguf", type=str, default=str(ROOT / "tiny-llm-go.gguf"))
    parser.add_argument("--check-gguf", action="store_true", help="Also verify GGUF parity via llama.cpp")
    args = parser.parse_args()

    model_dir = Path(args.model_dir)
    tokenizer = AutoTokenizer.from_pretrained(str(model_dir))
    model = AutoModelForCausalLM.from_pretrained(str(model_dir), dtype=torch.float32)
    model.eval()

    cases = [json.loads(ln) for ln in Path(args.eval_file).read_text(encoding="utf-8").splitlines() if ln.strip()]

    fn_total = 0
    fn_compile = 0
    fn_exact = 0

    prog_total = 0
    prog_compile = 0
    prog_vars_ok = 0
    prog_run_ok = 0

    failures = []
    details = []

    with tempfile.TemporaryDirectory(prefix="tinyllm_eval_") as tmp:
        tp = Path(tmp)
        (tp / "go.mod").write_text("module evalrun\n\ngo 1.21\n", encoding="utf-8")

        for idx, case in enumerate(cases, 1):
            code = generate_with_loaded(model, tokenizer, case["prompt"])

            if case["kind"] == "function":
                fn_total += 1
                ok_comp, err = check_standalone_go_function(code)
                exact = code.strip() == case["expected_code"].strip()
                if ok_comp:
                    fn_compile += 1
                if exact:
                    fn_exact += 1
                if not (ok_comp and exact):
                    failures.append({
                        "idx": idx,
                        "kind": "function",
                        "prompt": case["prompt"],
                        "compile": ok_comp,
                        "exact": exact,
                        "err": err[:300],
                        "got": code[:300],
                    })
                details.append({
                    "kind": "function",
                    "prompt": case["prompt"],
                    "compile": ok_comp,
                    "exact": exact,
                })
            else:
                prog_total += 1
                main_body = extract_main_body(code)
                vars_ok = bool(main_body) and all(
                    re.search(rf"\b{re.escape(v)}\s*:=", main_body) for v in case["vars"]
                )
                if vars_ok:
                    prog_vars_ok += 1

                src = tp / "main.go"
                bin_path = tp / "prog"
                src.write_text(code, encoding="utf-8")
                build = subprocess.run(
                    ["go", "build", "-o", str(bin_path), str(src)],
                    text=True,
                    capture_output=True,
                    cwd=tp,
                    timeout=20,
                )
                ok_comp = build.returncode == 0
                ok_run = False
                stdout = ""
                if ok_comp:
                    prog_compile += 1
                    run = subprocess.run(
                        [str(bin_path)],
                        input=case["stdin"],
                        text=True,
                        capture_output=True,
                        timeout=15,
                    )
                    stdout = run.stdout
                    ok_run = (run.returncode == 0) and (case["expect_stdout"] in stdout)
                    if ok_run:
                        prog_run_ok += 1
                    bin_path.unlink(missing_ok=True)

                if not (ok_comp and ok_run and vars_ok):
                    failures.append({
                        "idx": idx,
                        "kind": "program",
                        "op": case["op"],
                        "vars": case["vars"],
                        "prompt": case["prompt"],
                        "compile": ok_comp,
                        "vars_ok": vars_ok,
                        "run_ok": ok_run,
                        "expect_stdout": case["expect_stdout"],
                        "got_stdout": stdout[:200],
                        "build_err": build.stderr[:300] if not ok_comp else "",
                        "got_code": code[:400],
                    })
                details.append({
                    "kind": "program",
                    "op": case["op"],
                    "vars": case["vars"],
                    "prompt": case["prompt"],
                    "compile": ok_comp,
                    "vars_ok": vars_ok,
                    "run_ok": ok_run,
                })

    print("=== Evaluation Summary (Fine-Tuned arnir0/Tiny-LLM) ===")
    print(f"Standalone functions ({fn_total} cases):")
    print(f"  Compile pass: {fn_compile}/{fn_total} ({100*fn_compile/max(fn_total,1):.1f}%)")
    print(f"  Exact match:  {fn_exact}/{fn_total} ({100*fn_exact/max(fn_total,1):.1f}%)")
    print(f"Complete Go programs ({prog_total} unseen var-combo cases):")
    print(f"  Compile pass:       {prog_compile}/{prog_total} ({100*prog_compile/max(prog_total,1):.1f}%)")
    print(f"  Requested vars used:{prog_vars_ok}/{prog_total} ({100*prog_vars_ok/max(prog_total,1):.1f}%)")
    print(f"  Runtime I/O pass:   {prog_run_ok}/{prog_total} ({100*prog_run_ok/max(prog_total,1):.1f}%)")

    gguf_parity = None
    if args.check_gguf:
        gguf_path = Path(args.gguf)
        if gguf_path.exists() and (shutil.which("llama-completion") or shutil.which("llama-cli")):
            test_prompts = [
                "program vars x, y math add",
                "program vars width, height math area_and_perimeter",
                "math function: factorial",
            ]
            matches = 0
            for tp_prompt in test_prompts:
                hf_out = generate_with_loaded(model, tokenizer, tp_prompt).strip()
                gguf_out = generate_gguf(tp_prompt, gguf_path).strip()
                if hf_out == gguf_out:
                    matches += 1
                else:
                    print(f"\n[GGUF parity diff on {tp_prompt!r}]")
                    print("HF:\n", hf_out[:250])
                    print("GGUF:\n", gguf_out[:250])
            gguf_parity = f"{matches}/{len(test_prompts)}"
            print(f"GGUF (llama.cpp) greedy parity vs PyTorch: {gguf_parity}")
        else:
            print("Skipping GGUF parity check (missing GGUF or llama-completion/llama-cli).")

    if failures:
        print(f"\nFailures ({len(failures)}):")
        for f in failures[:10]:
            print(" ", json.dumps(f))

    report = {
        "functions": {"total": fn_total, "compile": fn_compile, "exact": fn_exact},
        "programs": {
            "total": prog_total,
            "compile": prog_compile,
            "vars_ok": prog_vars_ok,
            "run_ok": prog_run_ok,
        },
        "gguf_parity": gguf_parity,
        "failures": failures,
    }
    report_path = model_dir / "eval_results.json"
    report_path.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
    print(f"\nSaved evaluation report -> {report_path}")


if __name__ == "__main__":
    main()
