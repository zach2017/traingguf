# txt2gguf

Trains a small sentence labeler from labeled sentences and saves it as `model.gguf`. The same file works in two places:

- this program: `bash run.sh predict "your sentence"`
- Ollama: `ollama create my-model -f Modelfile`, then `ollama run my-model "your sentence"`

Both give the same label for a sentence. See [Use it in Ollama](#use-it-in-ollama).

## Quick start

Unzip the folder, open a terminal in it, then run:

| Step | Mac / Linux | Windows |
|---|---|---|
| 1. Check Go and build | `bash setup.sh` | `setup.bat` |
| 2. Test | `bash test.sh` | `test.bat` |
| 3. Train and try it | `bash run.sh` | `run.bat` |
| 4. Load it into Ollama | `bash ollama-setup.sh` | `ollama-setup.bat` |

In PowerShell, put `.\` in front, as in `.\setup.bat`.

Step 3 trains on `training.txt`, writes `model.gguf`, then lets you type sentences to label. Press Enter on an empty line to quit.

## Requirements

Go 1.21 or later. There are no other packages to install. Ollama is only needed for step 4.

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

## Edit the training file in your browser

Open `editor.html` in a browser by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling.

1. **Import file** and pick `training.txt`, or **Load sample**.
2. Add labels and sentences, change a sentence's label, or delete sentences.
3. Under **Test a sentence**, type one to see which label it gets.
4. **Export file**, then move the downloaded file into this folder in place of the old `training.txt`.
5. Run `bash run.sh` or `bash ollama-setup.sh` again to use the new data.

The test trains the same labeler inside the page, so it shows the label that `run.sh` and Ollama will give once you retrain.

A label with no sentences is not saved in the exported file. Comment lines from the imported file are not kept.

## Commands

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh train                              # training.txt -> model.gguf
bash run.sh train mydata.txt mymodel.gguf      # your own file names
bash run.sh predict "It broke, I want a refund"
bash run.sh predict "It broke" mymodel.gguf
```

Relative file names are looked up in this folder. Training again overwrites the GGUF file.

"Training accuracy" is measured on the same sentences the model learned from, so it looks better than real results. To judge it fairly, use sentences that are not in the training file, such as those in `test.txt`.

## Use it in Ollama

1. Install Ollama from https://ollama.com/download and open it.
2. Run `bash ollama-setup.sh` (Windows: `ollama-setup.bat`).
3. Try it: `ollama run sentence-labeler "It broke and I want a refund"`

Step 2 trains `model.gguf` from `training.txt`, writes a `Modelfile` that loads it, creates the Ollama model `sentence-labeler`, and scores it on `test.txt`. Nothing is downloaded.

To do it by hand, with your own model name:

```
bash run.sh train
ollama create my-custom-model -f ./Modelfile
ollama run my-custom-model "It broke and I want a refund"
```

The `Modelfile` is short, because the labels, the words and the chat format are all inside `model.gguf`:

```
FROM ./model.gguf
PARAMETER temperature 0
PARAMETER num_predict 8
```

Tested with Ollama 0.40.25. If `ollama create` fails with an older version, update Ollama.

### What the model does

`model.gguf` is a very small language model. It knows only the words in your training file, and each word votes for or against each label. Its whole reply is the winning label.

- It answers `unknown` when it knows none of the words in the sentence.
- It labels one message at a time. It ignores system prompts and earlier messages in a chat.
- It can't chat, explain itself, or follow instructions.
- Words it has not seen count for nothing, and it does not understand meaning or word order. "Not good" is just "not" plus "good".

### Add to it and tune it

1. Add sentences or labels to `training.txt`, by hand or with `editor.html`.
2. Run `bash ollama-setup.sh` again. It retrains and reloads the model.
3. Compare the score it prints for `test.txt` with the previous one.

What helps most:

| Try | Why |
|---|---|
| More sentences per label | Every new word the model sees is one more it can use. This matters more than anything else. |
| Sentences like the ones it gets wrong | Use new wording. Don't copy the `test.txt` sentences into `training.txt`, or the score stops meaning anything. |
| The words your real sentences use | The model only matches exact words: "refund" does not cover "refunded". |
| A bigger `test.txt` | 20 or more unseen sentences per label gives a score you can trust. |

With the 15-sentence sample, the model gets 6 of the 9 `test.txt` sentences right. Expect that to improve mainly with more training sentences.

### For better accuracy: use a full language model

A model such as `llama3.2` understands meaning, so it copes with wording it has never seen. This option does not use `model.gguf`: it gives the base model your labels and example sentences to follow.

```
bash ollama-setup.sh llama3.2
```

The first run downloads the base model, about 2 GB. It then writes a `Modelfile` with your labels and the first 8 sentences per label, creates `sentence-labeler`, and scores it on `test.txt`, so you can compare the two approaches.

To tune this version, change one thing at a time and compare the score:

| Try | How |
|---|---|
| Better examples | Put your clearest sentences first in `training.txt` |
| Explain the labels | In `Modelfile`, describe each one, as in `- negative: complaints, faults, refund requests` |
| Different base model | `bash ollama-setup.sh <model name>`, or a language model's GGUF file: `bash ollama-setup.sh ./other-model.gguf` |
| More examples | Raise `examplesPerLabel` in `ollama.go`. If you have many labels or long sentences, raise `num_ctx` too |

**Running the script normally overwrites `Modelfile`.** After editing it by hand, use `bash ollama-setup.sh --keep`.

## Troubleshooting

| Message | Fix |
|---|---|
| `Go not found` | Run setup first. |
| `expected label<TAB>sentence` | That line has no Tab. Some editors insert spaces when you press Tab. |
| `need at least 2 different labels` | Add sentences with a second label. |
| `none of those words appeared in the training file` | Add training sentences that use similar words. |
| `Ollama isn't running` | Open the Ollama app, or run `ollama serve`. |
| `failed to validate GGUF with llama-quantize` | The `model.gguf` was made by the first version of this program. Run `bash run.sh train`, then `ollama create` again. |
| `was made by an older version of txt2gguf` | Same fix: train again. |
| `was not made by txt2gguf` | `predict` only reads GGUF files this program made. |
| Ollama still gives old answers | Run `ollama create` again after every retrain. Ollama keeps its own copy of the file. |

## Files

| File | Purpose |
|---|---|
| `main.go` | Reads the training file, trains the labeler, predicts |
| `gguf.go` | Writes the labeler into `model.gguf` as a language model, and reads it back |
| `ollama.go` | Writes the Modelfile and scores an Ollama model |
| `main_test.go`, `ollama_test.go` | Automated tests |
| `go.mod` | Go project file |
| `training.txt` | Sample data |
| `test.txt` | Unseen sentences for scoring |
| `model.gguf` | The model trained from the sample `training.txt` |
| `Modelfile` | Loads `model.gguf` into Ollama |
| `editor.html` | Browser page for editing and testing the training file |
| `setup`, `run`, `test`, `ollama-setup` | `.sh` for Mac / Linux, `.bat` for Windows |
