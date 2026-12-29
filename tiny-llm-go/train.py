#!/usr/bin/env python3
"""Fine-tune arnir0/Tiny-LLM on verified Go input, math, output functions and
complete `package main` Go programs.
"""

from __future__ import annotations

import argparse
import json
import math
import os
import random
import time
from pathlib import Path
from typing import Dict, List, Tuple

import torch
from transformers import AutoModelForCausalLM, AutoTokenizer

ROOT = Path(__file__).resolve().parent
PROMPT_PREFIX = "### Prompt: "
RESPONSE_PREFIX = "\n### Code:\n"


def select_device(requested: str) -> torch.device:
    if requested != "auto":
        return torch.device(requested)
    if torch.cuda.is_available():
        return torch.device("cuda")
    if torch.backends.mps.is_available():
        return torch.device("mps")
    return torch.device("cpu")


def load_tokenized_dataset(
    jsonl_path: Path,
    tokenizer,
    max_length: int = 512,
) -> List[Tuple[List[int], List[int]]]:
    """Load JSONL examples and return (input_ids, labels) with prompt tokens masked (-100)."""
    eos_id = tokenizer.eos_token_id
    examples: List[Tuple[List[int], List[int]]] = []
    with jsonl_path.open("r", encoding="utf-8") as f:
        for line in f:
            rec = json.loads(line)
            prompt_text = f"{PROMPT_PREFIX}{rec['prompt']}{RESPONSE_PREFIX}"
            full_text = prompt_text + rec["code"]

            prompt_ids = tokenizer.encode(prompt_text, add_special_tokens=True)
            full_ids = tokenizer.encode(full_text, add_special_tokens=True) + [eos_id]

            if len(full_ids) > max_length:
                full_ids = full_ids[:max_length]
            prompt_len = min(len(prompt_ids), len(full_ids))

            labels = [-100] * prompt_len + full_ids[prompt_len:]
            examples.append((full_ids, labels))
    return examples


def make_length_grouped_batches(
    examples: List[Tuple[List[int], List[int]]],
    batch_size: int,
    rng: random.Random,
    shuffle: bool = True,
) -> List[List[Tuple[List[int], List[int]]]]:
    """Group similar-length examples to minimize padding overhead while keeping batches randomized."""
    indexed = list(examples)
    if shuffle:
        # Sort by length with light noise so batches stay tight yet varied across epochs
        indexed.sort(key=lambda pair: len(pair[0]) + rng.randint(-12, 12))
    else:
        indexed.sort(key=lambda pair: len(pair[0]))

    batches = [indexed[i : i + batch_size] for i in range(0, len(indexed), batch_size)]
    if shuffle:
        rng.shuffle(batches)
    return batches


def collate_batch(
    batch: List[Tuple[List[int], List[int]]],
    pad_id: int,
    device: torch.device,
) -> Tuple[torch.Tensor, torch.Tensor, torch.Tensor]:
    max_len = max(len(ids) for ids, _ in batch)
    bsz = len(batch)
    input_ids = torch.full((bsz, max_len), pad_id, dtype=torch.long)
    attention_mask = torch.zeros((bsz, max_len), dtype=torch.long)
    labels = torch.full((bsz, max_len), -100, dtype=torch.long)

    for i, (ids, lbls) in enumerate(batch):
        n = len(ids)
        input_ids[i, :n] = torch.tensor(ids, dtype=torch.long)
        attention_mask[i, :n] = 1
        labels[i, :n] = torch.tensor(lbls, dtype=torch.long)

    return input_ids.to(device), attention_mask.to(device), labels.to(device)


@torch.no_grad()
def evaluate_loss_and_acc(
    model,
    val_examples: List[Tuple[List[int], List[int]]],
    batch_size: int,
    pad_id: int,
    device: torch.device,
) -> Tuple[float, float]:
    model.eval()
    rng = random.Random(0)
    batches = make_length_grouped_batches(val_examples, batch_size, rng, shuffle=False)
    total_loss = 0.0
    total_tokens = 0
    correct_tokens = 0

    for batch in batches:
        input_ids, attention_mask, labels = collate_batch(batch, pad_id, device)
        out = model(input_ids=input_ids, attention_mask=attention_mask, labels=labels)

        # Next-token accuracy on unmasked response tokens
        shift_logits = out.logits[:, :-1, :]
        shift_labels = labels[:, 1:]
        mask = shift_labels != -100
        n_tok = int(mask.sum().item())
        if n_tok > 0:
            total_loss += float(out.loss.item()) * n_tok
            preds = shift_logits.argmax(dim=-1)
            correct_tokens += int(((preds == shift_labels) & mask).sum().item())
            total_tokens += n_tok

    model.train()
    avg_loss = total_loss / max(total_tokens, 1)
    token_acc = correct_tokens / max(total_tokens, 1)
    return avg_loss, token_acc


def main() -> None:
    parser = argparse.ArgumentParser(description="Fine-tune arnir0/Tiny-LLM for Go code generation.")
    parser.add_argument("--base-model", type=str, default=str(ROOT / "models" / "base"))
    parser.add_argument("--train-file", type=str, default=str(ROOT / "data" / "train.jsonl"))
    parser.add_argument("--val-file", type=str, default=str(ROOT / "data" / "val.jsonl"))
    parser.add_argument("--output-dir", type=str, default=str(ROOT / "models" / "finetuned"))
    parser.add_argument("--epochs", type=int, default=14)
    parser.add_argument("--batch-size", type=int, default=24)
    parser.add_argument("--lr", type=float, default=4e-3)
    parser.add_argument("--min-lr", type=float, default=1e-4)
    parser.add_argument("--weight-decay", type=float, default=0.01)
    parser.add_argument("--warmup-ratio", type=float, default=0.06)
    parser.add_argument("--max-length", type=int, default=512)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--device", type=str, default="auto")
    parser.add_argument("--threads", type=int, default=0)
    args = parser.parse_args()

    if args.threads > 0:
        torch.set_num_threads(args.threads)

    random.seed(args.seed)
    torch.manual_seed(args.seed)
    device = select_device(args.device)

    base_path = Path(args.base_model)
    model_source = str(base_path) if base_path.exists() else "arnir0/Tiny-LLM"
    print(f"Loading base model from: {model_source} (device={device}, threads={torch.get_num_threads()})")

    tokenizer = AutoTokenizer.from_pretrained(model_source)
    if tokenizer.pad_token_id is None:
        tokenizer.pad_token = tokenizer.eos_token

    model = AutoModelForCausalLM.from_pretrained(model_source, dtype=torch.float32)
    model.to(device)
    model.train()

    n_params = sum(p.numel() for p in model.parameters())
    print(f"Model parameters: {n_params:,} (all trainable, full fine-tuning)")

    train_examples = load_tokenized_dataset(Path(args.train_file), tokenizer, args.max_length)
    val_examples = load_tokenized_dataset(Path(args.val_file), tokenizer, args.max_length)
    print(f"Loaded {len(train_examples)} train examples, {len(val_examples)} val examples")

    steps_per_epoch = math.ceil(len(train_examples) / args.batch_size)
    total_steps = steps_per_epoch * args.epochs
    warmup_steps = max(1, int(total_steps * args.warmup_ratio))

    # Do not apply weight decay to norms or biases
    decay_params = []
    no_decay_params = []
    for name, p in model.named_parameters():
        if not p.requires_grad:
            continue
        if p.ndim < 2 or "norm" in name:
            no_decay_params.append(p)
        else:
            decay_params.append(p)

    optimizer = torch.optim.AdamW(
        [
            {"params": decay_params, "weight_decay": args.weight_decay},
            {"params": no_decay_params, "weight_decay": 0.0},
        ],
        lr=args.lr,
        betas=(0.9, 0.95),
    )

    def get_lr(step: int) -> float:
        if step < warmup_steps:
            return args.lr * float(step + 1) / float(warmup_steps)
        progress = float(step - warmup_steps) / float(max(1, total_steps - warmup_steps))
        cosine = 0.5 * (1.0 + math.cos(math.pi * min(1.0, progress)))
        return args.min_lr + (args.lr - args.min_lr) * cosine

    out_dir = Path(args.output_dir)
    out_dir.mkdir(parents=True, exist_ok=True)

    init_val_loss, init_val_acc = evaluate_loss_and_acc(
        model, val_examples, args.batch_size, tokenizer.pad_token_id, device
    )
    print(f"Before fine-tuning -> val_loss={init_val_loss:.4f}, val_token_acc={init_val_acc*100:.2f}%")

    best_val_loss = float("inf")
    history: List[Dict[str, float]] = []
    global_step = 0
    rng = random.Random(args.seed)
    t_start = time.time()

    for epoch in range(1, args.epochs + 1):
        ep_t0 = time.time()
        batches = make_length_grouped_batches(train_examples, args.batch_size, rng, shuffle=True)
        ep_loss_sum = 0.0
        ep_tokens = 0

        for batch in batches:
            lr = get_lr(global_step)
            for pg in optimizer.param_groups:
                pg["lr"] = lr

            input_ids, attention_mask, labels = collate_batch(batch, tokenizer.pad_token_id, device)
            out = model(input_ids=input_ids, attention_mask=attention_mask, labels=labels)
            loss = out.loss

            loss.backward()
            torch.nn.utils.clip_grad_norm_(model.parameters(), 1.0)
            optimizer.step()
            optimizer.zero_grad(set_to_none=True)

            n_tok = int((labels[:, 1:] != -100).sum().item())
            ep_loss_sum += float(loss.item()) * n_tok
            ep_tokens += n_tok
            global_step += 1

        train_loss = ep_loss_sum / max(ep_tokens, 1)
        val_loss, val_acc = evaluate_loss_and_acc(
            model, val_examples, args.batch_size, tokenizer.pad_token_id, device
        )
        ep_dt = time.time() - ep_t0
        cur_lr = optimizer.param_groups[0]["lr"]

        marker = ""
        if val_loss < best_val_loss:
            best_val_loss = val_loss
            model.save_pretrained(out_dir)
            tokenizer.save_pretrained(out_dir)
            # Also copy SentencePiece tokenizer.model if present in base_path so GGUF export is self-contained
            spm_src = base_path / "tokenizer.model"
            spm_dst = out_dir / "tokenizer.model"
            if spm_src.exists() and not spm_dst.exists():
                spm_dst.write_bytes(spm_src.read_bytes())
            marker = " [saved best]"

        print(
            f"Epoch {epoch:2d}/{args.epochs} | "
            f"train_loss={train_loss:.4f} | val_loss={val_loss:.4f} | "
            f"val_tok_acc={val_acc*100:.2f}% | lr={cur_lr:.5f} | {ep_dt:.1f}s{marker}",
            flush=True,
        )
        history.append({
            "epoch": epoch,
            "train_loss": round(train_loss, 5),
            "val_loss": round(val_loss, 5),
            "val_token_acc": round(val_acc, 5),
            "lr": round(cur_lr, 6),
            "seconds": round(ep_dt, 2),
        })

    total_dt = time.time() - t_start
    metrics = {
        "base_model": "arnir0/Tiny-LLM",
        "device": str(device),
        "params": n_params,
        "train_examples": len(train_examples),
        "val_examples": len(val_examples),
        "epochs": args.epochs,
        "batch_size": args.batch_size,
        "lr": args.lr,
        "initial_val_loss": round(init_val_loss, 5),
        "initial_val_token_acc": round(init_val_acc, 5),
        "best_val_loss": round(best_val_loss, 5),
        "total_seconds": round(total_dt, 2),
        "history": history,
    }
    (out_dir / "training_metrics.json").write_text(json.dumps(metrics, indent=2) + "\n", encoding="utf-8")
    print(f"\nTraining complete in {total_dt:.1f}s. Best val_loss={best_val_loss:.4f}")
    print(f"Saved fine-tuned model -> {out_dir}")


if __name__ == "__main__":
    main()
