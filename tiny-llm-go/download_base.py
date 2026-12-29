#!/usr/bin/env python3
"""Download the arnir0/Tiny-LLM base model locally for offline fine-tuning."""

from pathlib import Path
from huggingface_hub import snapshot_download

MODEL_ID = "arnir0/Tiny-LLM"
DEST_DIR = Path(__file__).resolve().parent / "models" / "base"


def main() -> None:
    DEST_DIR.mkdir(parents=True, exist_ok=True)
    print(f"Downloading {MODEL_ID} -> {DEST_DIR} ...")
    snapshot_download(
        repo_id=MODEL_ID,
        local_dir=str(DEST_DIR),
    )
    print("Downloaded files:")
    for p in sorted(DEST_DIR.rglob("*")):
        if p.is_file():
            size_kb = p.stat().st_size / 1024
            print(f"  {p.relative_to(DEST_DIR)} ({size_kb:.1f} KB)")


if __name__ == "__main__":
    main()
