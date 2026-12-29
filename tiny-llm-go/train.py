#!/usr/bin/env python3
"""Fine-tune arnir0/Tiny-LLM on verified Go input, math, output functions and
complete `package main` Go programs.

Uses valid-token-only `lm_head` projection (avoiding huge padded/masked
32,000-vocab logit tensors) and higher loss weight on `func main()` variable-
binding tokens and EOS stopping tokens, while producing 100% standard
HuggingFace LlamaForCausalLM weights compatible with PyTorch, llama.cpp GGUF,
and Ollama.
"""

from __future__ import annotations

import argparse
import json
import math
import random
import time
from pathlib import Path
from typing import Dict, List, Tuple

import torch
import torch.nn.functional as F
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
    main_weight: float = 3.5,
    eos_weight: float = 5.0,
) -> List[Tuple[List[int], List[int], List[float], List[bool]]]:
    """Load JSONL examples and return (input_ids, labels, weights, is_focus_mask)."""
    eos_id = tokenizer.eos_token_id
    examples: List[Tuple[List[int], List[int], List[float], List[bool]]] = []

    with jsonl_path.open("r", encoding="utf-8") as f:
        for line in f:
            rec = json.loads(line)
            prompt_text = f"{PROMPT_PREFIX}{rec['prompt']}{RESPONSE_PREFIX}"
            code_text = rec["code"]
            full_text = prompt_text + code_text

            prompt_ids = tokenizer.encode(prompt_text, add_special_tokens=True)
            full_ids = tokenizer.encode(full_text, add_special_tokens=True) + [eos_id]

            if len(full_ids) > max_length:
                full_ids = full_ids[:max_length]
            prompt_len = min(len(prompt_ids), len(full_ids))

            focus_end = len(full_ids)
            main_start = code_text.find("func main() {")
            if main_start != -1:
                idx_main_end = code_text.find("\n}\n", main_start)
                if idx_main_end != -1:
                    prefix_through_main = prompt_text + code_text[: idx_main_end + 3]
                    focus_end = min(
                        len(tokenizer.encode(prefix_through_main, add_special_tokens=True)),
                        len(full_ids),
                    )

            labels = [-100] * prompt_len + full_ids[prompt_len:]
            weights = [0.0] * len(full_ids)
            is_focus = [False] * len(full_ids)

            for pos in range(prompt_len, len(full_ids)):
                if pos == len(full_ids) - 1:
                    weights[pos] = eos_weight
                    is_focus[pos] = True
                elif pos < focus_end:
                    weights[pos] = main_weight
                    is_focus[pos] = True
                else:
                    weights[pos] = 1.0

            examples.append((full_ids, labels, weights, is_focus))
    return examples


def make_length_grouped_batches(
    examples: List[Tuple[List[int], List[int], List[float], List[bool]]],
    batch_size: int,
    rng: random.Random,
    shuffle: bool = True,
) -> List[List[Tuple[List[int], List[int], List[float], List[bool]]]]:
    indexed = list(examples)
    if shuffle:
        indexed.sort(key=lambda item: len(item[0]) + rng.randint(-12, 12))
    else:
        indexed.sort(key=lambda item: len(item[0]))
    batches = [indexed[i : i + batch_size] for i in range(0, len(indexed), batch_size)]
    if shuffle:
        rng.shuffle(batches)
    return batches


def collate_batch(
    batch: List[Tuple[List[int], List[int], List[float], List[bool]]],
    pad_id: int,
    device: torch.device,
) -> Tuple[torch.Tensor, torch.Tensor, torch.Tensor, torch.Tensor, torch.Tensor]:
    max_len = max(len(item[0]) for item in batch)
    bsz = len(batch)
    input_ids = torch.full((bsz, max_len), pad_id, dtype=torch.long)
    attention_mask = torch.zeros((bsz, max_len), dtype=torch.long)
    labels = torch.full((bsz, max_len), -100, dtype=torch.long)
    weights = torch.zeros((bsz, max_len), dtype=torch.float32)
    focus_mask = torch.zeros((bsz, max_len), dtype=torch.bool)

    for i, (ids, lbls, wts, fmask) in enumerate(batch):
        n = len(ids)
        input_ids[i, :n] = torch.tensor(ids, dtype=torch.long)
        attention_mask[i, :n] = 1
        labels[i, :n] = torch.tensor(lbls, dtype=torch.long)
        weights[i, :n] = torch.tensor(wts, dtype=torch.float32)
        focus_mask[i, :n] = torch.tensor(fmask, dtype=torch.bool)

    return (
        input_ids.to(device),
        attention_mask.to(device),
        labels.to(device),
        weights.to(device),
        focus_mask.to(device),
    )


def forward_valid_weighted_loss(
    model,
    input_ids: torch.Tensor,
    attention_mask: torch.Tensor,
    labels: torch.Tensor,
    weights: torch.Tensor,
) -> torch.Tensor:
    """Compute exact weighted cross-entropy by running `lm_head` only on unmasked target tokens."""
    hidden = model.model(
        input_ids=input_ids,
        attention_mask=attention_mask,
        use_cache=False,
    ).last_hidden_state[:, :-1, :]

    shift_labels = labels[:, 1:]
    shift_weights = weights[:, 1:]
    mask = shift_labels != -100

    valid_hidden = hidden[mask]
    valid_labels = shift_labels[mask]
    valid_weights = shift_weights[mask]

    logits = model.lm_head(valid_hidden)
    per_tok = F.cross_entropy(logits, valid_labels, reduction="none")
    return (per_tok * valid_weights).sum() / valid_weights.sum().clamp_min(1.0)


@torch.no_grad()
def evaluate_metrics(
    model,
    val_examples: List[Tuple[List[int], List[int], List[float], List[bool]]],
    batch_size: int,
    pad_id: int,
    device: torch.device,
) -> Tuple[float, float, float]:
    model.eval()
    rng = random.Random(0)
    batches = make_length_grouped_batches(val_examples, batch_size, rng, shuffle=False)
    total_loss = 0.0
    total_tokens = 0
    correct_tokens = 0
    focus_tokens = 0
    focus_correct = 0

    for batch in batches:
        input_ids, attention_mask, labels, _, focus_mask = collate_batch(batch, pad_id, device)
        hidden = model.model(
            input_ids=input_ids,
            attention_mask=attention_mask,
            use_cache=False,
        ).last_hidden_state[:, :-1, :]
        shift_labels = labels[:, 1:]
        shift_focus = focus_mask[:, 1:]
        mask = shift_labels != -100
        n_tok = int(mask.sum().item())
        if n_tok == 0:
            continue

        valid_logits = model.lm_head(hidden[mask])
        valid_labels = shift_labels[mask]
        valid_focus = shift_focus[mask]

        per_tok = F.cross_entropy(valid_logits, valid_labels, reduction="none")
        total_loss += float(per_tok.sum().item())
        preds = valid_logits.argmax(dim=-1)
        correct_tokens += int((preds == valid_labels).sum().item())
        total_tokens += n_tok

        nf = int(valid_focus.sum().item())
        if nf > 0:
            focus_correct += int(((preds == valid_labels) & valid_focus).sum().item())
            focus_tokens += nf

    model.train()
    return (
        total_loss / max(total_tokens, 1),
        correct_tokens / max(total_tokens, 1),
        focus_correct / max(focus_tokens, 1),
    )


def main() -> None:
    parser = argparse.ArgumentParser(description="Fine-tune arnir0/Tiny-LLM for Go code generation.")
    parser.add_argument("--base-model", type=str, default=str(ROOT / "models" / "base"))
    parser.add_argument("--train-file", type=str, default=str(ROOT / "data" / "train.jsonl"))
    parser.add_argument("--val-file", type=str, default=str(ROOT / "data" / "val.jsonl"))
    parser.add_argument("--output-dir", type=str, default=str(ROOT / "models" / "finetuned"))
    parser.add_argument("--epochs", type=int, default=18)
    parser.add_argument("--batch-size", type=int, default=8)
    parser.add_argument("--grad-accum", type=int, default=2)
    parser.add_argument("--lr", type=float, default=5e-3)
    parser.add_argument("--min-lr", type=float, default=1e-4)
    parser.add_argument("--weight-decay", type=float, default=0.01)
    parser.add_argument("--warmup-ratio", type=float, default=0.05)
    parser.add_argument("--main-weight", type=float, default=3.5)
    parser.add_argument("--eos-weight", type=float, default=5.0)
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
    print(
        f"Loading base model from: {model_source} "
        f"(device={device}, threads={torch.get_num_threads()}, "
        f"bs={args.batch_size}x{args.grad_accum}={args.batch_size*args.grad_accum})",
        flush=True,
    )

    tokenizer = AutoTokenizer.from_pretrained(model_source)
    if tokenizer.pad_token_id is None:
        tokenizer.pad_token = tokenizer.eos_token

    model = AutoModelForCausalLM.from_pretrained(model_source, dtype=torch.float32)
    model.to(device)
    model.train()

    n_params = sum(p.numel() for p in model.parameters())
    print(f"Model parameters: {n_params:,} (all trainable, full fine-tuning)", flush=True)

    train_examples = load_tokenized_dataset(
        Path(args.train_file), tokenizer, args.max_length, args.main_weight, args.eos_weight
    )
    val_examples = load_tokenized_dataset(
        Path(args.val_file), tokenizer, args.max_length, args.main_weight, args.eos_weight
    )
    print(f"Loaded {len(train_examples)} train examples, {len(val_examples)} val examples", flush=True)

    micro_per_epoch = math.ceil(len(train_examples) / args.batch_size)
    steps_per_epoch = math.ceil(micro_per_epoch / args.grad_accum)
    total_steps = steps_per_epoch * args.epochs
    warmup_steps = max(1, int(total_steps * args.warmup_ratio))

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

    init_val_loss, init_val_acc, init_focus_acc = evaluate_metrics(
        model, val_examples, args.batch_size, tokenizer.pad_token_id, device
    )
    print(
        f"Before fine-tuning -> val_loss={init_val_loss:.4f}, "
        f"val_tok_acc={init_val_acc*100:.2f}%, val_main_acc={init_focus_acc*100:.2f}%",
        flush=True,
    )

    best_score = -1.0
    best_val_loss = float("inf")
    history: List[Dict[str, float]] = []
    global_step = 0
    rng = random.Random(args.seed)
    t_start = time.time()

    for epoch in range(1, args.epochs + 1):
        ep_t0 = time.time()
        batches = make_length_grouped_batches(train_examples, args.batch_size, rng, shuffle=True)
        ep_loss_sum = 0.0
        ep_batches = 0
        optimizer.zero_grad(set_to_none=True)

        for b_idx, batch in enumerate(batches):
            input_ids, attention_mask, labels, weights, _ = collate_batch(
                batch, tokenizer.pad_token_id, device
            )
            loss = forward_valid_weighted_loss(model, input_ids, attention_mask, labels, weights)
            (loss / args.grad_accum).backward()

            ep_loss_sum += float(loss.item())
            ep_batches += 1

            is_step = ((b_idx + 1) % args.grad_accum == 0) or (b_idx + 1 == len(batches))
            if is_step:
                lr = get_lr(global_step)
                for pg in optimizer.param_groups:
                    pg["lr"] = lr
                torch.nn.utils.clip_grad_norm_(model.parameters(), 1.0)
                optimizer.step()
                optimizer.zero_grad(set_to_none=True)
                global_step += 1

        train_loss = ep_loss_sum / max(ep_batches, 1)
        val_loss, val_acc, focus_acc = evaluate_metrics(
            model, val_examples, args.batch_size, tokenizer.pad_token_id, device
        )
        ep_dt = time.time() - ep_t0
        cur_lr = optimizer.param_groups[0]["lr"]

        score = focus_acc * 0.7 + val_acc * 0.3 - 0.05 * val_loss
        marker = ""
        if score > best_score:
            best_score = score
            best_val_loss = val_loss
            model.save_pretrained(out_dir)
            tokenizer.save_pretrained(out_dir)
            spm_src = ROOT / "models" / "base" / "tokenizer.model"
            spm_dst = out_dir / "tokenizer.model"
            if spm_src.exists() and not spm_dst.exists():
                spm_dst.write_bytes(spm_src.read_bytes())
            marker = " [saved best]"

        print(
            f"Epoch {epoch:2d}/{args.epochs} | "
            f"train_loss={train_loss:.4f} | val_loss={val_loss:.4f} | "
            f"val_tok_acc={val_acc*100:.2f}% | val_main_acc={focus_acc*100:.2f}% | "
            f"lr={cur_lr:.5f} | {ep_dt:.1f}s{marker}",
            flush=True,
        )
        history.append({
            "epoch": epoch,
            "train_loss": round(train_loss, 5),
            "val_loss": round(val_loss, 5),
            "val_token_acc": round(val_acc, 5),
            "val_main_acc": round(focus_acc, 5),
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
        "grad_accum": args.grad_accum,
        "lr": args.lr,
        "initial_val_loss": round(init_val_loss, 5),
        "initial_val_token_acc": round(init_val_acc, 5),
        "initial_val_main_acc": round(init_focus_acc, 5),
        "best_val_loss": round(best_val_loss, 5),
        "total_seconds": round(total_dt, 2),
        "history": history,
    }
    (out_dir / "training_metrics.json").write_text(json.dumps(metrics, indent=2) + "\n", encoding="utf-8")
    print(f"\nTraining complete in {total_dt:.1f}s. Best val_loss={best_val_loss:.4f}")
    print(f"Saved fine-tuned model -> {out_dir}")


if __name__ == "__main__":
    main()
