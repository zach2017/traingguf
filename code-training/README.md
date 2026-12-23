# Code training

Trains a small model that writes simple console programs in Go. You give it a request in plain words. It gives you a complete program: a base `main` with the matching function added.

```
$ bash run.sh write "ask for a name and say hello"

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	greetByName()
}

// greetByName asks for a name and says hello to that person.
func greetByName() {
	name := ask("What is your name? ")
	fmt.Printf("Hello, %s!\n", name)
}
...
```

The model learns from `examples/functions.go`, which holds 12 example functions. Each one either prints to the console or asks the user for input.

**What it is, and is not.** The model does not invent code. It picks the example function whose labels best match your request, and builds the program around it. Every program it can hand out is compiled and run during training, so what you get works. To teach it something new, add a function. [TUTORIAL.md](TUTORIAL.md) explains how full-size models learn to write code they have never seen.

## Quick start

Open a terminal in this folder (`code-training`).

| Step | Mac / Linux | Windows |
|---|---|---|
| 1. Check Go, build, test | `bash setup.sh` | `setup.bat` |
| 2. Train | `bash train.sh` | `train.bat` |
| 3. Write and run a program | `bash run.sh "ask for a name and say hello"` | `run.bat "ask for a name and say hello"` |
| 4. Load it into Ollama (optional) | `bash ollama-setup.sh` | `ollama-setup.bat` |

In PowerShell, put `.\` in front, as in `.\setup.bat`.

You need Go 1.21 or later. If it is missing, setup runs the main setup in the folder above, which can install it. Ollama is only needed for step 4.

## What training does

```
$ bash train.sh
12 example functions, 53 labels, 118 different words
checking 12 programs: compiling...
checking 12 programs: running each with its input...
every program compiles and passes its input/output check
training accuracy: 53 of 53 labels pick their own function
wrote code-model.gguf
...
score: 37 of 40 requests get the expected function (92%)
```

1. Reads the functions and their labels from `examples/functions.go`.
2. Builds the program for every function, compiles it, and runs it with the function's `input:` lines. Training stops if any program fails to compile, crashes, or does not print its `output:` lines.
3. Learns which words point to which function.
4. Writes `code-model.gguf`.
5. Scores the model on `requests.txt`, a list of requests it was not trained on.

On a 2-core machine with no graphics card it took about 10 seconds the first time and about 1 second after that.

## Using it

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh "count to ten"                         # write the program, save it, run it
bash run.sh write "count to ten" > count.go        # only write the program
bash run.sh                                        # chat: describe a program, see it, run it
```

`run.sh` saves the program as `generated/main.go` before running it. It also shows which function matched and how sure the match is:

```
"count to ten" -> countToTen, 99% match (next closest: countWords, 0%)
```

### Several functions in one program

Give one request per function. `main` calls them in that order.

```
bash run.sh "ask for a name and say hello" "add two numbers" "what time is it"
```

### When it does not know

If none of the words in a request appear in the labels, it says so and writes nothing. If only some words are known, it still picks the closest function, so read the match line. A low percentage means it is guessing.

## The training file

`examples/functions.go` is ordinary Go, so your editor can check and format it. A function becomes an example when its comment has `label:` lines.

```go
// addTwoNumbers asks for two whole numbers and prints their sum.
//
// label: ask for two numbers and print their sum
// label: add two numbers typed by the user
// label: read two numbers and show the total
// input: 3
// input: 4
// output: 3 + 4 = 7
func addTwoNumbers() {
	first := askNumber("First number: ")
	second := askNumber("Second number: ")
	fmt.Printf("%d + %d = %d\n", first, second, first+second)
}
```

| Line | Meaning |
|---|---|
| `// label:` | A request that should produce this function. Give each function four to six. |
| `// input:` | One line that training types into the program. Use one `input:` line per typed line. |
| `// output:` | Text the program must then print. Several `output:` lines must appear in that order. |
| The rest of the comment | Stays above the function in the programs. |

Rules for an example function:

- Write it as `func name()`, with nothing in the brackets and no result. `main` calls it that way.
- It asks the user for what it needs, using the base helpers.
- One label can only belong to one function.

Your editor may mark the functions as unused. That is expected: the trainer copies them into programs.

### The base main and helpers

Every program starts from the same base: `package main`, the imports the chosen functions need, and a `main` that calls them.

Declarations in `functions.go` that have no labels are the base helpers. A helper is added to a program only when a chosen function uses it. The sample has three:

| Helper | What it does |
|---|---|
| `keyboard` | One shared reader for typed input, so several functions can take turns reading |
| `ask(question)` | Prints a question and returns the typed line |
| `askNumber(question)` | Asks until the user types a whole number |

### Adding a function

1. Edit `examples/functions.go` in your editor, or open `snippets.html` in a browser, add the function there, and export the file into the `examples` folder.
2. Run `bash train.sh`. It tells you if the function does not compile or fails its check.
3. Try it: `bash run.sh "your request"`.

## The snippets page

Open `snippets.html` by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling.

- **Edit:** import `functions.go`, change labels, checks and code, add functions, export the file.
- **Try a request:** trains inside the page and shows the program you would get, including programs with several functions.
- **Check the labels:** lists labels that pick the wrong function.
- **How to label a function:** the labeling guide, with examples.

The page picks the same function as the Go program. It cannot compile Go, so only training proves that a new function works.

## Labeling in short

The model counts words. Each word in a label votes for that label's function.

- Write labels the way people ask: "ask for a name and say hello".
- Say it several ways. "number" and "numbers" are different words to the model.
- Put the word that sets the function apart, such as "sum" or "even", in most of its labels.
- Keep labels short, and give the functions a similar number of labels.
- Keep `requests.txt` separate. When a test request fails, add a label that says it differently. Do not copy the test request.

The full guide is at the bottom of `snippets.html`.

## Measuring it

`requests.txt` holds requests that are not labels, each with the function it should get:

```
countWords	how many words are in a sentence
```

`bash train.sh` prints the score after training. With the sample data, 37 of 40 requests get the expected function. The three misses show the limits:

| Request | What happened | Why |
|---|---|---|
| calculator that adds | Did not know | None of those words are in any label |
| flip a string around | Picked `printTriangle`, 55% match | Only "a" was known |
| parrot program that repeats me | Picked `showDateAndTime`, 30% match | "repeats" is not "repeat", so only "program" and "me" were known |

The labels and the test requests have the same author, so treat 92% as a rough guide. Your own requests are the real test.

## Use it in Ollama

```
bash ollama-setup.sh
ollama run code-writer "ask for a name and say hello"
```

The script trains, loads `code-model.gguf` into Ollama as `code-writer`, and checks that Ollama's answers are identical to this program's. To save a program to a file:

```
ollama run code-writer "count to ten" > count.go
go run count.go
```

By hand, after training: `ollama create code-writer -f Modelfile`. Run `ollama create` again after every retrain, because Ollama keeps its own copy of the file.

In Ollama, one message gives a program with one function. For several functions in one program, use `run.sh`.

## Use it in llama.cpp

```
llama cli -m code-model.gguf
```

Then type a request. For one answer and exit:

```
llama cli -m code-model.gguf -p "ask for a name and say hello" -st
```

To install llama.cpp and run it as a server, see [TUTORIAL.md](../TUTORIAL.md#step-4-load-it-in-llamacpp) in the folder above. The steps are the same for this model. With `llama serve -m code-model.gguf`, the model's name in requests is `code-model`.

## In a team

- Review a change to `examples/functions.go` the way you review any code. It is ordinary Go.
- Let `bash train.sh` be the gate. It fails when a function does not compile or does not pass its check, and it prints the score on `requests.txt`.
- Keep `requests.txt` out of the labels, and agree on the score a change must keep.
- Rebuild `code-model.gguf` from the examples instead of passing the file around. It needs only Go and a CPU, so it can run in your normal build pipeline.

## Troubleshooting

| Message | Fix |
|---|---|
| `Go not found` | Run setup first. |
| `No model yet` | Run `bash train.sh`. |
| `a program does not compile` | The message names the function and the error. `go vet ./examples` shows the line in `functions.go`. |
| `failed its check` | The program ran but did not print an `output:` line. The message shows what it printed. |
| `was still running after 10s` | A loop never ends, or the function waits for more than the `input:` lines give it. |
| `share the label` | Two functions have the same label. Change one. |
| `must be written as func name()` | Remove the parameters and the result, and ask the user for the values instead. |
| `I don't know how to write ... yet` | No word in the request is in any label. Add a function, or a label that uses those words. |
| `the Ollama model is out of date or was changed` | Run `ollama create code-writer -f Modelfile` again. |

## Files

| File | Purpose |
|---|---|
| `examples/functions.go` | The training data: example functions with labels, and the base helpers |
| `requests.txt` | Requests the model is not trained on, for scoring |
| `main.go` | The commands: train, write, run, chat, score |
| `matcher.go` | Picks the function for a request |
| `code.go` | Reads the examples and writes programs |
| `check.go` | Compiles and runs every program during training |
| `gguf.go` | Stores the model as a GGUF file that Ollama and llama.cpp can load |
| `ollama.go` | Compares Ollama's answers with this program's |
| `main_test.go` | Automated tests |
| `code-model.gguf` | The model trained from the sample functions |
| `Modelfile` | Loads `code-model.gguf` into Ollama |
| `snippets.html` | Browser page for editing functions and labels, with the labeling guide |
| `TUTORIAL.md` | How full-size models learn to write code, and how this folder compares |
| `setup`, `train`, `run`, `ollama-setup` | `.sh` for Mac / Linux, `.bat` for Windows |
