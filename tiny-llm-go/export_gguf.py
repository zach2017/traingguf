#!/usr/bin/env python3
"""Export a fine-tuned arnir0/Tiny-LLM (LlamaForCausalLM) checkpoint to GGUF
so it can run directly in llama.cpp and Ollama.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import gguf
import numpy as np
import sentencepiece as spm
import torch
from transformers import AutoModelForCausalLM

ROOT = Path(__file__).resolve().parent


def permute_rope_weight(w: np.ndarray, n_heads: int) -> np.ndarray:
    """Convert HuggingFace Llama Q/K projection layout to llama.cpp interleaved RoPE layout."""
    out_dim, in_dim = w.shape
    head_dim = out_dim // n_heads
    return (
        w.reshape(n_heads, 2, head_dim // 2, in_dim)
        .transpose(0, 2, 1, 3)
        .reshape(out_dim, in_dim)
        .copy()
    )


def export_llama_to_gguf(
    model_dir: Path,
    out_path: Path,
    outtype: str = "f16",
    model_name: str = "Tiny-LLM-Go",
) -> None:
    cfg = json.loads((model_dir / "config.json").read_text(encoding="utf-8"))
    spm_path = model_dir / "tokenizer.model"
    if not spm_path.exists():
        fallback = ROOT / "models" / "base" / "tokenizer.model"
        if fallback.exists():
            spm_path = fallback
        else:
            raise FileNotFoundError(f"tokenizer.model not found in {model_dir} or {fallback}")

    model = AutoModelForCausalLM.from_pretrained(str(model_dir), dtype=torch.float32)
    sd = model.state_dict()

    n_layers = int(cfg["num_hidden_layers"])
    n_embd = int(cfg["hidden_size"])
    n_ff = int(cfg["intermediate_size"])
    n_heads = int(cfg["num_attention_heads"])
    n_kv_heads = int(cfg.get("num_key_value_heads", n_heads))
    n_ctx = int(cfg["max_position_embeddings"])
    rms_eps = float(cfg.get("rms_norm_eps", 1e-5))
    rope_theta = float(cfg.get("rope_theta", 10000.0))
    head_dim = n_embd // n_heads

    out_path.parent.mkdir(parents=True, exist_ok=True)
    writer = gguf.GGUFWriter(str(out_path), arch="llama")

    ftype = gguf.LlamaFileType.MOSTLY_F16 if outtype == "f16" else gguf.LlamaFileType.ALL_F32
    writer.add_name(model_name)
    writer.add_file_type(ftype)
    writer.add_context_length(n_ctx)
    writer.add_embedding_length(n_embd)
    writer.add_block_count(n_layers)
    writer.add_feed_forward_length(n_ff)
    writer.add_head_count(n_heads)
    writer.add_head_count_kv(n_kv_heads)
    writer.add_rope_dimension_count(head_dim)
    writer.add_rope_freq_base(rope_theta)
    writer.add_layer_norm_rms_eps(rms_eps)

    # SentencePiece tokenizer metadata
    sp = spm.SentencePieceProcessor()
    sp.load(str(spm_path))
    vocab_size = int(cfg["vocab_size"])

    tokens = []
    scores = []
    toktypes = []
    for tid in range(vocab_size):
        if tid < sp.get_piece_size():
            piece = sp.id_to_piece(tid)
            score = float(sp.get_score(tid))
            if sp.is_unknown(tid):
                ttype = gguf.TokenType.UNKNOWN
            elif sp.is_control(tid):
                ttype = gguf.TokenType.CONTROL
            elif sp.is_unused(tid):
                ttype = gguf.TokenType.UNUSED
            elif sp.is_byte(tid):
                ttype = gguf.TokenType.BYTE
            elif sp.is_user_defined(tid):
                ttype = gguf.TokenType.USER_DEFINED
            else:
                ttype = gguf.TokenType.NORMAL
        else:
            piece = f"[PAD{tid}]"
            score = -1000.0
            ttype = gguf.TokenType.UNUSED
        tokens.append(piece)
        scores.append(score)
        toktypes.append(int(ttype))

    writer.add_tokenizer_model("llama")
    writer.add_token_list(tokens)
    writer.add_token_scores(scores)
    writer.add_token_types(toktypes)
    writer.add_bos_token_id(int(cfg.get("bos_token_id", 1)))
    writer.add_eos_token_id(int(cfg.get("eos_token_id", 2)))
    writer.add_unk_token_id(0)
    writer.add_add_bos_token(True)
    writer.add_add_eos_token(False)

    def cast_weight(arr: np.ndarray, force_f32: bool = False) -> np.ndarray:
        if force_f32 or outtype == "f32" or arr.ndim == 1:
            return arr.astype(np.float32, copy=False)
        return arr.astype(np.float16, copy=False)

    # Global tensors
    writer.add_tensor("token_embd.weight", cast_weight(sd["model.embed_tokens.weight"].numpy()))
    writer.add_tensor("output_norm.weight", cast_weight(sd["model.norm.weight"].numpy(), force_f32=True))
    writer.add_tensor("output.weight", cast_weight(sd["lm_head.weight"].numpy()))

    # Transformer layer tensors
    for i in range(n_layers):
        p = f"model.layers.{i}"
        q = permute_rope_weight(sd[f"{p}.self_attn.q_proj.weight"].numpy(), n_heads)
        k = permute_rope_weight(sd[f"{p}.self_attn.k_proj.weight"].numpy(), n_kv_heads)
        v = sd[f"{p}.self_attn.v_proj.weight"].numpy()
        o = sd[f"{p}.self_attn.o_proj.weight"].numpy()

        writer.add_tensor(f"blk.{i}.attn_norm.weight", cast_weight(sd[f"{p}.input_layernorm.weight"].numpy(), force_f32=True))
        writer.add_tensor(f"blk.{i}.attn_q.weight", cast_weight(q))
        writer.add_tensor(f"blk.{i}.attn_k.weight", cast_weight(k))
        writer.add_tensor(f"blk.{i}.attn_v.weight", cast_weight(v))
        writer.add_tensor(f"blk.{i}.attn_output.weight", cast_weight(o))
        writer.add_tensor(f"blk.{i}.ffn_norm.weight", cast_weight(sd[f"{p}.post_attention_layernorm.weight"].numpy(), force_f32=True))
        writer.add_tensor(f"blk.{i}.ffn_gate.weight", cast_weight(sd[f"{p}.mlp.gate_proj.weight"].numpy()))
        writer.add_tensor(f"blk.{i}.ffn_up.weight", cast_weight(sd[f"{p}.mlp.up_proj.weight"].numpy()))
        writer.add_tensor(f"blk.{i}.ffn_down.weight", cast_weight(sd[f"{p}.mlp.down_proj.weight"].numpy()))

    writer.write_header_to_file()
    writer.write_kv_data_to_file()
    writer.write_tensors_to_file()
    writer.close()

    size_mb = out_path.stat().st_size / (1024 * 1024)
    print(f"Exported GGUF ({outtype}): {out_path} ({size_mb:.2f} MB)")


def main() -> None:
    parser = argparse.ArgumentParser(description="Export fine-tuned arnir0/Tiny-LLM to GGUF.")
    parser.add_argument("--model-dir", type=str, default=str(ROOT / "models" / "finetuned"))
    parser.add_argument("--out", type=str, default=str(ROOT / "tiny-llm-go.gguf"))
    parser.add_argument("--outtype", choices=["f16", "f32"], default="f16")
    parser.add_argument("--name", type=str, default="Tiny-LLM-Go")
    args = parser.parse_args()

    export_llama_to_gguf(
        model_dir=Path(args.model_dir),
        out_path=Path(args.out),
        outtype=args.outtype,
        model_name=args.name,
    )


if __name__ == "__main__":
    main()
