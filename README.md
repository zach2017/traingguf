# txt2gguf

Trains a small text classifier from labeled sentences and saves it as a GGUF file.

**This GGUF file does not run in Ollama.** Ollama only loads the language model types it supports. Use this program to make predictions with the file.

## Quick start

Unzip the folder, open a terminal in it, then run:

| Step | Mac / Linux | Windows |
|---|---|---|
| 1. Check Go and build | `bash setup.sh` | `setup.bat` |
| 2. Test | `bash test.sh` | `test.bat` |
| 3. Train and try it | `bash run.sh` | `run.bat` |

In PowerShell, put `.\` in front, as in `.\setup.bat`.

Step 3 trains on `training.txt`, writes `model.gguf`, then lets you type sentences to label. Press Enter on an empty line to quit.

## Requirements

Go 1.21 or later. There are no other packages to install.

If Go is missing or too old, setup asks before it downloads anything:

- **Mac / Linux:** downloads Go from Google's official server, verifies its checksum, and puts it in `.tools` inside this folder. It needs `curl` and `tar`, and no admin rights. Delete `.tools` to remove it.
- **Windows:** installs Go for the whole computer with `winget`. Windows may ask for admin approval. Without `winget`, install Go from https://go.dev/dl/ and run setup again.

To skip the question, use `bash setup.sh --yes` or `setup.bat /y`.

## Training file format

One example per line: the label, a Tab, then the sentence.

```
# lines starting with # are ignored
positive	I love this product, it works great
negative	This broke after two days
question	How do I reset my password?
```

- Use a real Tab, not spaces.
- Use at least two labels, spelled the same way every time. `Positive` and `positive` count as different.
- Aim for a similar number of sentences per label, ideally 50 or more each.
- Save the file as UTF-8 plain text.

The included `training.txt` is only a 15-line sample. Replace it with your own data.

## Commands

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh train                              # training.txt -> model.gguf
bash run.sh train mydata.txt mymodel.gguf      # your own file names
bash run.sh predict "It broke, I want a refund"
bash run.sh predict "It broke" mymodel.gguf
```

Relative file names are looked up in this folder. Training again overwrites the GGUF file.

"Training accuracy" is measured on the same sentences the model learned from, so it looks better than real results. To judge it fairly, try sentences that are not in the training file.

## Troubleshooting

| Message | Fix |
|---|---|
| `Go not found` | Run setup first. |
| `expected label<TAB>sentence` | That line has no Tab. Some editors insert spaces when you press Tab. |
| `need at least 2 different labels` | Add sentences with a second label. |
| `none of those words appeared in the training file` | Add training sentences that use similar words. |
| `was not made by txt2gguf` | `predict` only reads GGUF files this program made. |

## Files

| File | Purpose |
|---|---|
| `main.go` | The program |
| `main_test.go` | Automated tests |
| `go.mod` | Go project file |
| `training.txt` | Sample data |
| `setup`, `run`, `test` | `.sh` for Mac / Linux, `.bat` for Windows |
