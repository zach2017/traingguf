# Tiny-LLM Go: Teaching a Mini AI to Write Go Programs

Welcome! This folder teaches a tiny real AI language model ([`arnir0/Tiny-LLM`](https://huggingface.co/arnir0/Tiny-LLM)) how to write working **Go (Golang)** programs from scratch.

You can ask it for:
1. **Simple input functions** (asking the user to type numbers or words)
2. **Simple math functions** (doing calculations on those numbers)
3. **Simple output functions** (printing neat answers on the screen)
4. **Complete Go programs with `func main()`** that let you pick your own variable names (like `price` and `cost`, `width` and `height`, or `s1`, `s2`, `s3`), read them from the user, run math functions on them, and print the answer.

Everything in this guide is explained in plain middle-school terms using **school** and **grocery store** examples — including how AI works under the hood, every line of code, every function, every key concept, and how to train the model on **your own data**.

---

## Table of Contents

1. [The Big Picture: A Grocery Store Checkout Lane](#1-the-big-picture-a-grocery-store-checkout-lane)
2. [Background: How We Got Here & What `arnir0/Tiny-LLM` Is](#2-background-how-we-got-here--what-arnir0tiny-llm-is)
3. [Quick Start: Try It in 3 Steps](#3-quick-start-try-it-in-3-steps)
4. [How the Whole System Works (5-Step Pipeline)](#4-how-the-whole-system-works-5-step-pipeline)
5. [Line-by-Line Walkthrough: Generated Go Programs (Grocery Store & School Examples)](#5-line-by-line-walkthrough-generated-go-programs-grocery-store--school-examples)
6. [Line-by-Line Walkthrough: How the Training & Export Scripts Work](#6-line-by-line-walkthrough-how-the-training--export-scripts-work)
7. [All 46 Example Go Functions Explained](#7-all-46-example-go-functions-explained)
8. [All Python Scripts & Key Functions Explained](#8-all-python-scripts--key-functions-explained)
9. [Key AI & Coding Concepts (Middle School Glossary)](#9-key-ai--coding-concepts-middle-school-glossary)
10. [How to Train a Model on Your Own Data](#10-how-to-train-a-model-on-your-own-data)
11. [Running in `llama.cpp` and Ollama](#11-running-in-llamacpp-and-ollama)
12. [Real Scoreboard: Before vs. After Fine-Tuning](#12-real-scoreboard-before-vs-after-fine-tuning)

---

## 1. The Big Picture: A Grocery Store Checkout Lane

Think about what happens when you buy snacks at a **grocery store checkout lane**:

1. **Input (The Scanner):** The cashier scans your items or asks you for numbers — like the item's `price` (\$25) and your coupon `percent` (20%).
2. **Math (The Cash Register Brain):** The register does the math using those numbers — subtracting the discount, multiplying price × quantity, or adding up the whole cart.
3. **Output (The Receipt Printer):** The printer prints a clean, easy-to-read receipt like `25 - 18 = 7` or `Percent: 10.00`.
4. **`func main()` (The Lane Manager):** Someone has to tell the scanner, the cash register, and the receipt printer what order to work in: *"First scan the variables, then do the math on those variables, then print the receipt!"*

Every complete Go program our AI writes follows that exact 4-part checkout lane pattern:

```text
  [ User types numbers ]
           │
           ▼
   1. Input Function     (Scanner: reads your variables, like price and cost)
           │
           ▼
   2. Math Function      (Cash Register: computes the math using those variables)
           │
           ▼
   3. Output Function    (Receipt Printer: prints the answer neatly)
           ▲
           │
   4. func main()        (Lane Manager: connects steps 1 → 2 → 3 in order)
```

Or think of **school math homework**:
- **Input** = reading the three quiz scores `s1`, `s2`, `s3` off your paper (`85`, `90`, `95`).
- **Math** = computing their average (`(85 + 90 + 95) / 3 = 90.00`).
- **Output** = writing `Average: 90.00` neatly in the answer box.
- **`func main()`** = the homework instructions tying all three steps together!

---

## 2. Background: How We Got Here & What `arnir0/Tiny-LLM` Is

### How the three folders in this repo compare

This repository builds up from the simplest possible "AI" to a real neural network:

| Folder | School Analogy | How It Makes Answers |
|---|---|---|
| Root (`txt2gguf`) | **A classroom vote tally sheet.** Every word votes for a label (`positive`, `negative`, `question`). | Picks 1 label from a list. Cannot write sentences or code. |
| `code-training/` | **A binder of pre-written worksheets.** Words vote on which worksheet to hand you, and blank lines get numbers filled in. | Picks pre-written Go templates. Fast and exact, but it never writes code token by token. |
| **`tiny-llm-go/` (this folder)** | **A real student who studied Go coding.** It reads your prompt and writes the Go program itself, one small word-piece (token) at a time. | Uses a real Transformer neural network (`arnir0/Tiny-LLM`) fine-tuned on Go examples, then compiles and runs what it wrote! |

### What is `arnir0/Tiny-LLM`?

Think of a giant AI model (like a 70-billion-parameter model) as a **giant mega-superstore** with 100 aisles, 80 floors, and thousands of workers. It knows almost everything, but it needs huge, expensive computers to run or train.

**`arnir0/Tiny-LLM`** is like a **tiny neighborhood corner store**:
- **~13 million parameters (12,988,992 tiny adjustable numbers/dials):** Tiny compared to giant AIs, so it fits in just **25.5 MB** (smaller than a short phone video!) and trains right on a regular laptop CPU.
- **1 Transformer layer:** Just one single "thinking floor" (giant models have 32 to 100+ floors!).
- **2 attention heads (2 "eyes"):** Two spotlight beams that look back at your prompt to figure out what math operation and variable names you asked for.
- **32,000 vocabulary pieces (tokens):** Like 32,000 barcode stickers for common words, punctuation, and symbols (`func`, `int`, `fmt`, `Println`, `:=`, `\n`).
- **1,024-token context window:** Its desk can hold up to 1,024 pieces of text at one time (about 1–2 pages of code).

### Pretraining vs. Fine-Tuning (Library vs. Study Guide)

Before we touched it, `arnir0/Tiny-LLM` was **pretrained** on billions of general internet web pages — like a student who wandered through a library skimming random books and magazines. It knows what English letters and punctuation look like, **but it has no idea how to write Go programs on command!**

Watch what happens when you ask the **raw, un-tuned `arnir0/Tiny-LLM`** for a Go program that adds `x` and `y` (`bash run.sh --compare-base --vars "x,y" --math add`):

```text
=== Base arnir0/Tiny-LLM (before fine-tuning) ===
#: 100000000000000000000000000000000000000000000000000000000000000000000...
```

Total gibberish! It just gets stuck repeating `0`s.

**Fine-tuning** is like handing that student a focused **Go Coding Study Packet** (made from our 46 verified Go functions in `examples/gofunctions.go`) and practicing for 18 study rounds (**epochs**). After fine-tuning, the exact same 25.5 MB model writes a complete, compiling Go program that reads `x` and `y`, adds them, and prints `12 + 30 = 42`!

---

## 3. Quick Start: Try It in 3 Steps

Open a terminal inside `tiny-llm-go/`:

```bash
# Step 1: Install Python tools, test the 46 Go example functions, download arnir0/Tiny-LLM
bash setup.sh

# Step 2: Build study flashcards, fine-tune the model, export GGUF, and grade the pop quiz
bash train.sh

# Step 3: Ask the trained AI to write, compile, and run Go programs!
bash run.sh --vars "price,cost" --math subtract --run --stdin "25 18"
bash run.sh --vars "percent,amount" --math percentOf --run --stdin "20 50"
bash run.sh --vars "s1,s2,s3" --math averageThree --run --stdin "85 90 95"
bash run.sh --vars "width,height" --math area_and_perimeter --run --stdin "6 4"
```

You can also ask for **standalone functions** (just one input, math, or output function by itself):

```bash
bash run.sh --function input readFloat --build
bash run.sh --function math factorial --build
bash run.sh --function output printBinaryOp --build
```

Or ask in **plain English**, or start **interactive chat mode**:

```bash
bash run.sh "write a go program to input m, x and b, compute linear, and output the result" --run --stdin "3 4 5"
bash run.sh --compare-base --vars "x,y" --math add --run --stdin "12 30"
bash run.sh    # interactive prompt loop!
```

---

## 4. How the Whole System Works (5-Step Pipeline)

Here is the whole assembly line from start to finish — just like preparing for a big math test at school:

```text
1. TEXTBOOK (examples/gofunctions.go + examples/gofunctions_test.go)
   46 real, tested Go functions (8 input, 29 math, 9 output).
   `go test` checks every function first so there are ZERO typos in the textbook.
                        │
                        ▼
2. FLASHCARD MAKER (build_dataset.py)
   Reads examples/gofunctions.go, wires functions into 38 kinds of `package main`
   programs with different variable names, compiles & runs every template with
   `go run`, and splits the flashcards into:
     • data/train.jsonl      (1,966 study flashcards)
     • data/val.jsonl        (122 practice quiz questions — unseen variable combos!)
     • data/eval_suite.jsonl (64 final exam questions with real stdin/stdout tests)
                        │
                        ▼
3. STUDY SESSIONS (train.py)
   Loads arnir0/Tiny-LLM (models/base/).
   Runs 18 study rounds (epochs) over data/train.jsonl:
     Guess next token → Check answer key → Measure mistake (loss) → Nudge dials.
   Grades itself on data/val.jsonl after each round and saves the best version
   to models/finetuned/.
                        │
                        ▼
4. LUNCHBOX PACKER (export_gguf.py)
   Packs the 12 trained weight matrices + 32,000-piece vocabulary into one
   portable file: tiny-llm-go.gguf (25.47 MB) so llama.cpp & Ollama can run it.
                        │
                        ▼
5. FINAL EXAM & LIVE RUNNER (evaluate.py, generate.py, run.sh)
   • evaluate.py gives the AI the 64-question final exam, compiles every Go
     program with `go build`, runs it with sample numbers, and checks the answer.
   • generate.py / run.sh lets YOU generate, compile, and run Go programs anytime!
```

---

## 5. Line-by-Line Walkthrough: Generated Go Programs (Grocery Store & School Examples)

Let's look at **actual programs generated by our fine-tuned `arnir0/Tiny-LLM`** and read every single line!

### Example A (Grocery Store): Finding How Much Change or Profit Is Left (`price` and `cost`)

Imagine you are at a grocery store. You hand the cashier `price` = **\$25**, and the groceries `cost` = **\$18**. How much change do you get back?

Command:
```bash
bash run.sh --vars "price,cost" --math subtract --run --stdin "25 18"
```

Generated Go code (every line explained!):

```go
 1 | package main
 2 |
 3 | import "fmt"
 4 |
 5 | func main() {
 6 | 	price := readInt("Enter price: ")
 7 | 	cost := readInt("Enter cost: ")
 8 | 	result := subtract(price, cost)
 9 | 	printBinaryOp("-", price, cost, result)
10 | }
11 |
12 | func readInt(prompt string) int {
13 | 	var v int
14 | 	fmt.Print(prompt)
15 | 	fmt.Scan(&v)
16 | 	return v
17 | }
18 |
19 | func subtract(a, b int) int {
20 | 	return a - b
21 | }
22 |
23 | func printBinaryOp(op string, a, b, result int) {
24 | 	fmt.Printf("%d %s %d = %d\n", a, op, b, result)
25 | }
```

**Line-by-line breakdown:**
- **Line 1 (`package main`)**: Tells Go, *"This is a runnable program, not just a library."* (Like putting a cover page on your school report.)
- **Line 3 (`import "fmt"`)**: Brings in Go's `"fmt"` (**f**or**m**a**t**) toolbox so we can print words on the screen and scan typed numbers. (Like opening your pencil case before doing homework.)
- **Line 5 (`func main() {`)**: Starts the **Lane Manager** — Go ALWAYS begins running a program inside `main()`.
- **Line 6 (`price := readInt("Enter price: ")`)**: Calls our **input function** `readInt` to ask the user `"Enter price: "` and stores whatever whole number they type into a labeled jar called `price`. The `:=` symbol means *"make a brand-new variable and put this value inside it."*
- **Line 7 (`cost := readInt("Enter cost: ")`)**: Calls `readInt` again to ask `"Enter cost: "` and stores the second number in a jar called `cost`.
- **Line 8 (`result := subtract(price, cost)`)**: Hands our two input variables (`price` and `cost`) to our **math function** `subtract`, which calculates `price - cost` and saves the answer in `result`.
- **Line 9 (`printBinaryOp("-", price, cost, result)`)**: Hands the symbol `"-"`, both input variables, and `result` to our **output function** `printBinaryOp` so it prints the full math equation (`25 - 18 = 7`).
- **Line 10 (`}`)**: Closes `func main()`.
- **Line 12 (`func readInt(prompt string) int {`)**: Defines our **input function**. It accepts a text question (`prompt string`) and promises to hand back a whole number (`int`).
- **Line 13 (`var v int`)**: Creates an empty integer box named `v` (starts at `0`).
- **Line 14 (`fmt.Print(prompt)`)**: Prints the question on screen without moving to a new line.
- **Line 15 (`fmt.Scan(&v)`)**: Waits for the user to type a number and puts it directly into `v` (the `&` means *"the address of box `v` so `Scan` knows where to drop the number"*).
- **Line 16 (`return v`)**: Hands the scanned number back to `main()`.
- **Line 19–21 (`func subtract(a, b int) int { return a - b }`)**: Defines our **math function**. Takes any two whole numbers `a` and `b`, subtracts `b` from `a`, and returns the answer.
- **Line 23–25 (`func printBinaryOp(...)`)**: Defines our **output function**. `fmt.Printf` fills in `%d` with whole numbers and `%s` with text, then `\n` moves to the next line. So `("%d %s %d = %d\n", 25, "-", 18, 7)` prints **`25 - 18 = 7`**.

When compiled and run with `25 18`:
```text
Enter price: Enter cost: 25 - 18 = 7
```

---

### Example B (Grocery Store): 20% Off Coupon Calculator (`percent` and `amount`)

Suppose your grocery cart costs **\$50.00** and you have a **20%** coupon. Notice this uses **decimal numbers (`float64`)** instead of whole numbers (`int`)!

Command:
```bash
bash run.sh --vars "percent,amount" --math percentOf --run --stdin "20 50"
```

Generated Go code:
```go
package main

import "fmt"

func main() {
	percent := readFloat("Enter percent: ")     // Input #1: reads decimal 20
	amount := readFloat("Enter amount: ")       // Input #2: reads decimal 50
	result := percentOf(percent, amount)        // Math: 20 * 50 / 100 = 10.0
	printFloat("Percent", result)               // Output: prints "Percent: 10.00"
}

func readFloat(prompt string) float64 {
	var v float64
	fmt.Print(prompt)
	fmt.Scan(&v)
	return v
}

func percentOf(percent, amount float64) float64 {
	return percent * amount / 100
}

func printFloat(label string, value float64) {
	fmt.Printf("%s: %.2f\n", label, value)      // %.2f rounds nicely to 2 decimal places (cents!)
}
```

Output when run with `20 50`:
```text
Enter percent: Enter amount: Percent: 10.00
```

---

### Example C (School): Finding Your Average Across 3 Quizzes (`s1`, `s2`, `s3`)

Suppose you scored **85**, **90**, and **95** on three science quizzes:

Command:
```bash
bash run.sh --vars "s1,s2,s3" --math averageThree --run --stdin "85 90 95"
```

Generated Go code:
```go
package main

import "fmt"

func main() {
	s1 := readInt("Enter s1: ")                 // Input quiz 1 score
	s2 := readInt("Enter s2: ")                 // Input quiz 2 score
	s3 := readInt("Enter s3: ")                 // Input quiz 3 score
	result := averageThree(s1, s2, s3)          // Math: float64(85+90+95) / 3 = 90.0
	printFloat("Average", result)               // Output: "Average: 90.00"
}

func readInt(prompt string) int {
	var v int
	fmt.Print(prompt)
	fmt.Scan(&v)
	return v
}

func averageThree(a, b, c int) float64 {
	return float64(a+b+c) / 3                   // float64(...) keeps decimals instead of chopping them off!
}

func printFloat(label string, value float64) {
	fmt.Printf("%s: %.2f\n", label, value)
}
```

Output when run with `85 90 95`:
```text
Enter s1: Enter s2: Enter s3: Average: 90.00
```

---

## 6. Line-by-Line Walkthrough: How the Training & Export Scripts Work

Now let's peek behind the curtain at the actual code that builds the flashcards, trains the brain, packs the GGUF file, and generates code.

### A. Inside `examples/gofunctions.go` (The Textbook)

Every function in `examples/gofunctions.go` starts with 3 comment tags so Python knows how to use it:

```go
// category: math                             ← Which drawer it belongs to: input, math, or output
// desc: compute percent of an amount         ← Plain-English description used to make prompts
// imports:                                   ← Extra Go packages it needs (like "fmt" or "math")
func percentOf(percent, amount float64) float64 {
	return percent * amount / 100
}
```

And `examples/gofunctions_test.go` checks all 46 functions (including simulating typed keyboard input using `os.Pipe()`!) whenever you run `go test ./...`.

---

### B. Inside `build_dataset.py` (The Flashcard Maker)

Here is what `build_dataset.py` does step by step:

1. **`parse_gofunctions(EXAMPLES_FILE)`**
   - Walks through `examples/gofunctions.go` line by line.
   - Whenever it sees `// category:`, it reads `category`, `desc`, and `imports`, then counts opening `{` and closing `}` braces to grab the exact Go function body.
   - Think of a librarian scanning recipe cards out of a cookbook!

2. **`assemble_program(funcs_map, func_names, main_body)`**
   - Collects every needed `import` (removing duplicates and sorting them cleanly).
   - Writes `package main`, then the `import` block, then **`func main()` FIRST**, then the input, math, and output functions below it.
   - **Why `func main()` comes FIRST (huge school-test insight!):**
     Imagine a worksheet where the word problem says *"Use variables `price` and `cost`"* at the top of page 1. If the answer blank is right underneath on page 1 (~8 tokens away), a 1-layer student remembers `price` and `cost` easily! Earlier we put `func main()` at the bottom (~100 tokens away, like flipping 3 pages ahead), and the tiny 1-layer model kept forgetting the variable names (only **2%** accuracy!). Putting `func main()` at the top jumped variable accuracy from **2% → 94%**!

3. **`verify_all_program_templates(funcs_map)`**
   - Before writing a single flashcard, it builds a temporary folder, writes a real `main.go` for every one of the 38 program recipes, runs `go run main.go` with sample numbers, and checks the printed answer.
   - Like a teacher solving every math problem on the answer key BEFORE handing it to the class!

4. **`make_function_examples` & `make_program_examples`**
   - Formats every flashcard identically so the model learns one clean pattern:
     ```text
     ### Prompt: program vars price, cost math subtract
     ### Code:
     package main
     ...
     ```
   - **No cheating on the pop quiz!** For each of the 38 math recipes, `build_dataset.py` picks one variable pair (`val_var_idx`) and puts it **ONLY** in `data/val.jsonl` and `data/eval_suite.jsonl` — NEVER in `data/train.jsonl`. For example, during study time the AI sees `x, y` with `multiply` and `price, cost` with `add`, so when the test asks for `price, cost` with `subtract`, it proves the AI truly learned how to combine variable names + math operations instead of just memorizing!

---

### C. Inside `train.py` (The Study Sessions)

Let's walk through the 4 key parts of `train.py` line by line:

#### 1. Masking the Prompt & Weighting the Hard Parts (`load_tokenized_dataset`)
```python
prompt_ids = tokenizer.encode(prompt_text, add_special_tokens=True)           # Turn prompt into token IDs (starts with <s>)
full_ids   = tokenizer.encode(full_text, add_special_tokens=True) + [eos_id]  # Full prompt + Go code + STOP sticker (</s>)
labels     = [-100] * prompt_len + full_ids[prompt_len:]                      # -100 = "don't grade me on repeating the question!"
```
- **Prompt Masking (`-100`):** At school, your teacher grades your *answer*, not whether you copied the question word-for-word. Setting `labels[:prompt_len] = -100` tells PyTorch to only grade the AI on writing the Go code and stopping at `</s>`.
- **Focus Weights (`main_weight=3.5`, `eos_weight=5.0`):** In a 180-token Go program, ~160 tokens are easy boilerplate (`func readInt...`) and only ~20 tokens are the tricky variable names in `func main()` plus the `</s>` stop sticker at the end. Giving `func main()` **3.5× weight** and the stop sticker **5.0× weight** is like a teacher making the tricky algebra steps worth 3.5 points instead of giving 90% of the grade just for writing the header!

#### 2. Fast Valid-Token `lm_head` Projection (`forward_valid_weighted_loss`)
```python
hidden = model.model(input_ids=input_ids, attention_mask=attention_mask, use_cache=False).last_hidden_state[:, :-1, :]
shift_labels = labels[:, 1:]                        # Line up position t to predict token t+1 ("next-token prediction")
mask = shift_labels != -100                         # Keep ONLY graded answer tokens (skip prompt & padding!)
logits = model.lm_head(hidden[mask])                # Score all 32,000 possible next tokens ONLY where we grade
per_tok = F.cross_entropy(logits, shift_labels[mask], reduction="none")  # Measure mistake size per token
return (per_tok * shift_weights[mask]).sum() / shift_weights[mask].sum() # Weighted average mistake (loss)
```
- **Grocery Store Speedup Analogy:** Imagine checking prices on 32,000 items in the store. Instead of checking all 32,000 prices for empty bags (padding) and the shopping list header (prompt), we ONLY run the 32,000-way scanner (`lm_head`) on the actual items in the cart (`hidden[mask]`). That gave the exact same math while running **~11× faster** on CPU!

#### 3. The Training Loop (Guess → Grade → Nudge Dials)
```python
loss = forward_valid_weighted_loss(model, input_ids, attention_mask, labels, weights)
(loss / args.grad_accum).backward()                 # Backpropagation: figure out which of the 13M dials caused the mistake
# Every 2 mini-batches (effective batch size 8 × 2 = 16):
torch.nn.utils.clip_grad_norm_(model.parameters(), 1.0)  # Safety rail so one weird flashcard never spins dials too far
optimizer.step()                                    # AdamW nudges all 12,988,992 dials slightly in the better direction
optimizer.zero_grad(set_to_none=True)               # Wipe the chalkboard clean for the next batch
```
- **Cosine Learning Rate (`get_lr`):** Starts with a quick warm-up, studies boldly at `lr = 0.005` early on (big dial turns while learning Go basics), then smoothly slows down to `0.0001` at the end (tiny careful turns to polish accuracy to 99.87%!).

#### 4. Saving the Best Checkpoint
After every epoch, `train.py` grades the model on the unseen `data/val.jsonl` pop quiz (`evaluate_metrics`) and saves `models/finetuned/` **only when the score beats the previous best**.

---

### D. Inside `export_gguf.py` (Packing the Model into One GGUF File)

PyTorch saves models across several files (`model.safetensors`, `config.json`, `tokenizer.model`). **`llama.cpp`** and **Ollama** prefer one neat self-contained `.gguf` file — like packing a whole kitchen recipe box into one snap-shut lunchbox.

Two subtle things `export_gguf.py` handles line by line:
1. **Header & Tokenizer Metadata:** Writes the exact blueprint (`n_layers=1`, `n_embd=192`, `n_heads=2`, `n_kv_heads=1`, `n_ctx=1024`, `rms_eps=1e-5`) plus all 32,000 SentencePiece tokens, scores, and token types (`NORMAL`, `CONTROL`, `BYTE`, `UNKNOWN`).
2. **RoPE Weight Re-Ordering (`permute_rope_weight`):**
   ```python
   w.reshape(n_heads, 2, head_dim // 2, in_dim).transpose(0, 2, 1, 3).reshape(out_dim, in_dim)
   ```
   Hugging Face and `llama.cpp` store rotary position pairs (`cos`/`sin` coordinates inside `q_proj` and `k_proj`) in two slightly different seat orders (like seating pairs `[A1, A2, B1, B2]` vs `[A1, B1, A2, B2]`). Permuting `attn_q` and `attn_k` makes `tiny-llm-go.gguf` match PyTorch **100% character-for-character**!

---

### E. Inside `generate.py` (Asking the AI to Code & Running It)

1. **`build_prompt_from_args`**: Turns friendly CLI flags like `--vars "price,cost" --math subtract` into `"program vars price, cost math subtract"` (or uses your plain-English prompt directly).
2. **`generate_hf` / `generate_gguf`**: Wraps your prompt as `### Prompt: ...\n### Code:\n` and generates tokens with **`temperature = 0` (greedy decoding)** — always picking the single highest-scoring next token until the model emits `</s>`.
3. **`verify_and_optionally_run`**:
   - Saves the generated Go code to `generated/main.go`.
   - Runs `go build` to prove the code actually compiles with zero errors.
   - If you passed `--run`, executes the compiled program right away so you can type values for your variables (or pass `--stdin "25 18"`) and see the math answer!

---

## 7. All 46 Example Go Functions Explained

All 46 functions live in `examples/gofunctions.go` and are unit-tested in `examples/gofunctions_test.go`.

### Input Functions (8 functions — "The Grocery Scanner")

| Function | Inputs → Output | What It Does (School / Grocery Example) |
|---|---|---|
| `readInt(prompt)` | `string` → `int` | Asks a question and reads 1 whole number (e.g., how many apples you bought). |
| `readFloat(prompt)` | `string` → `float64` | Asks a question and reads 1 decimal number (e.g., a \$4.99 price or 87.5 test score). |
| `readString(prompt)` | `string` → `string` | Asks a question and reads 1 word (e.g., a student's first name). |
| `readLine(prompt)` | `string` → `string` | Reads a whole typed line including spaces (e.g., `"Fresh Green Apples"`). |
| `readTwoInts(p1, p2)` | 2 prompts → `(int, int)` | Reads 2 whole numbers in a row (e.g., room `width` and `height`). |
| `readTwoFloats(p1, p2)` | 2 prompts → `(float64, float64)` | Reads 2 decimal numbers in a row (e.g., `percent` and `amount`). |
| `readThreeInts(p1, p2, p3)` | 3 prompts → `(int, int, int)` | Reads 3 whole numbers in a row (e.g., 3 homework scores). |
| `readIntSlice(n)` | `int` → `[]int` | Reads a whole shopping list of `n` integers into a Go slice. |

### Math Functions (29 functions — "The Cash Register & Homework Calculator")

| Function | Formula / Behavior | School or Grocery Store Example |
|---|---|---|
| `add(a, b)` | `a + b` | Total of 2 grocery items (\$6 + \$7 = \$13). |
| `subtract(a, b)` | `a - b` | Change due at checkout (\$25 paid − \$18 cost = \$7). |
| `multiply(a, b)` | `a * b` | 6 packs of juice × \$7 each = \$42. |
| `divide(a, b)` | `a / b` (returns `0` if `b == 0`) | Splitting 20 cookies evenly among 4 friends = 5 each (never crashes on ÷0!). |
| `modulo(a, b)` | `a % b` (returns `0` if `b == 0`) | Leftover cookies: 17 cookies ÷ 5 friends leaves **2** left over. |
| `addFloat(a, b)` | `a + b` (decimals) | Adding \$1.50 milk + \$2.25 bread = \$3.75. |
| `subtractFloat(a, b)` | `a - b` (decimals) | \$5.50 budget − \$2.00 snack = \$3.50 left. |
| `multiplyFloat(a, b)` | `a * b` (decimals) | 2.5 pounds of grapes × \$4.00/lb = \$10.00. |
| `divideFloat(a, b)` | `a / b` (decimals, safe ÷0) | Splitting a \$9.00 pizza between 2 friends = \$4.50 each. |
| `square(n)` | `n * n` | Area of a square floor tile with side `7` = `49`. |
| `cube(n)` | `n * n * n` | Volume of a cube shipping box with side `3` = `27`. |
| `power(base, exp)` | `base` multiplied `exp` times | Doubling bacteria in science lab: `2^10 = 1024`. |
| `absInt(n)` | Distance from zero | Temperature drop of `-9` degrees has size `9`. |
| `maxInt(a, b)` | Bigger of `a` and `b` | Higher of two game/quiz scores (`max(4, 9) = 9`). |
| `minInt(a, b)` | Smaller of `a` and `b` | Cheaper of two cereal brands (`min(4, 9) = 4`). |
| `averageTwo(a, b)` | `(a + b) / 2` | Midpoint of two test scores (`4.0` and `9.0` → `6.50`). |
| `averageThree(a, b, c)` | `float64(a+b+c) / 3` | Average of 3 school quizzes (`85, 90, 95` → `90.00`). |
| `rectArea(w, h)` | `w * h` | Square feet of a classroom poster (`6 × 4 = 24`). |
| `rectPerimeter(w, h)` | `2 * (w + h)` | Border trim needed around a bulletin board (`2×(6+4) = 20`). |
| `triangleArea(b, h)` | `0.5 * b * h` | Geometry homework triangle area (`0.5 × 10 × 5 = 25.00`). |
| `circleArea(r)` | `math.Pi * r * r` | Area of a round pizza with radius `2` (`12.57`). |
| `percentOf(p, amt)` | `p * amt / 100` | 20% off coupon on a \$50 grocery bill (\$10.00). |
| `factorial(n)` | `1 * 2 * ... * n` | Number of ways to line up 5 students (`5! = 120`). |
| `sumRange(s, e)` | `s + (s+1) + ... + e` | Saving \$1 on day 1, \$2 on day 2, …, \$10 on day 10 (\$55). |
| `sumOfSquares(a, b)` | `a*a + b*b` | First step of Pythagorean theorem (`3² + 4² = 25`). |
| `linear(m, x, b)` | `m*x + b` | Algebra line formula (or \$3/item × `4` items + \$5 delivery fee = \$17). |
| `celsiusToFahrenheit(c)` | `c*9/5 + 32` | Science class boiling water: `100°C` → `212.00°F`. |
| `hypotenuse(a, b)` | `math.Sqrt(a*a + b*b)` | Diagonal length across a `3 × 4` school courtyard (`5.00`). |
| `sumSlice(nums)` | Adds every number in a list | Adding up every item in a grocery cart (`[4, 5, 6]` → `15`). |

### Output Functions (9 functions — "The Receipt Printer")

| Function | Example Output | What It Prints |
|---|---|---|
| `printInt(label, value)` | `Area: 24` | A label plus a whole number. |
| `printFloat(label, value)` | `Average: 90.00` | A label plus a decimal rounded to 2 places (perfect for grades & dollars!). |
| `printString(label, value)` | `Output: Gopher` | A label plus text. |
| `printBinaryOp(op, a, b, res)` | `25 - 18 = 7` | Full whole-number equation showing both inputs and the answer. |
| `printFloatOp(op, a, b, res)` | `2.50 * 4.00 = 10.00` | Full decimal equation with 2 decimal places. |
| `printUnaryOp(name, n, res)` | `square(7) = 49` | A one-number math call and its answer. |
| `printPair(l1, v1, l2, v2)` | `Area: 24` / `Perimeter: 20` | Two labeled answers on separate lines (like Quotient & Remainder!). |
| `printEquation(expr, value)` | `x + y = 12` | An expression string and its whole-number value. |
| `printFloatEquation(expr, val)` | `area = 12.50` | An expression string and its decimal value. |

### Supported Complete Program Recipes (`--math`)

| Type | `--math` Options |
|---|---|
| 2 whole-number vars | `add`, `subtract`, `multiply`, `divide`, `modulo`, `power`, `maxInt`, `minInt`, `rectArea`, `rectPerimeter`, `sumRange`, `sumOfSquares` |
| 2 vars, **2 math answers** | `add_and_multiply`, `add_and_subtract`, `divide_and_modulo`, `area_and_perimeter`, `max_and_min` |
| 1 whole-number var | `square`, `cube`, `absInt`, `factorial`, `square_and_cube` |
| 3 whole-number vars | `averageThree`, `linear` |
| 2 decimal vars | `addFloat`, `subtractFloat`, `multiplyFloat`, `divideFloat`, `averageTwo`, `triangleArea`, `percentOf`, `hypotenuse` |
| 1 decimal var | `circleArea`, `celsiusToFahrenheit` |
| List of numbers | `sumSlice` |
| Simple Input + Output only | `echoInt`, `echoFloat`, `echoString` |

---

## 8. All Python Scripts & Key Functions Explained

| File | Key Functions | What It Does |
|---|---|---|
| `download_base.py` | `main()` | Downloads the untouched `arnir0/Tiny-LLM` base model from Hugging Face into `models/base/`. |
| `build_dataset.py` | `parse_gofunctions()`, `assemble_program()`, `build_program_code()`, `verify_all_program_templates()`, `make_function_examples()`, `make_program_examples()`, `make_eval_suite()` | Parses `examples/gofunctions.go`, checks every template with `go run`, and generates `data/train.jsonl`, `data/val.jsonl`, and `data/eval_suite.jsonl`. |
| `train.py` | `load_tokenized_dataset()`, `make_length_grouped_batches()`, `collate_batch()`, `forward_valid_weighted_loss()`, `evaluate_metrics()` | Runs full fine-tuning on all 12.99M parameters with prompt masking, `func main()` focus weighting, cosine LR schedule, and saves the best model to `models/finetuned/`. |
| `export_gguf.py` | `permute_rope_weight()`, `export_llama_to_gguf()` | Converts `models/finetuned/` + SentencePiece tokenizer into a single F16 or F32 `tiny-llm-go.gguf` file. |
| `generate.py` | `build_prompt_from_args()`, `generate_hf()`, `generate_gguf()`, `check_standalone_go_function()`, `verify_and_optionally_run()`, `interactive_loop()` | Generates Go code using either PyTorch (`--backend hf`) or `llama.cpp` (`--backend gguf`), compile-checks it, and runs it with your inputs. |
| `evaluate.py` | `generate_with_loaded()`, `extract_main_body()`, `main()` | Grades the AI on all 64 final-exam cases (compiles, verifies requested variable names in `main()`, runs with test inputs, checks stdout, and verifies GGUF parity). |

---

## 9. Key AI & Coding Concepts (Middle School Glossary)

| Concept | Plain Middle-School Explanation (School & Grocery Examples) |
|---|---|
| **Base Model** | A student who already finished general reading (`arnir0/Tiny-LLM` read internet text), before taking any special Go coding class. |
| **Fine-Tuning** | Giving that student a focused study packet (`data/train.jsonl`) so they become an expert at one specific skill (writing Go programs). |
| **Parameters (Weights)** | The 12,988,992 tiny number dials inside the model. Every dial turns slightly during study time to store what the model learns. |
| **Tokens & Tokenizer** | Breaking text into bite-sized word pieces (like grocery barcode stickers). `arnir0/Tiny-LLM` has 32,000 stickers. For example, `package main\n` is only 3–4 tokens! |
| **Embeddings** | Turning each token's ID number into a list of 192 clues (coordinates) describing what that token means and how it behaves. |
| **Transformer Layer & Attention Heads** | The model's "thinking desk" and its "spotlight eyes." Our model has 1 layer and 2 attention heads that look back at your prompt (`vars price, cost math subtract`) while writing `func main()`. |
| **Prompt & Completion** | The **Prompt** is the test question (`### Prompt: program vars x, y math add\n### Code:\n`). The **Completion** is the Go code the AI writes in reply. |
| **Prompt Masking (`-100`)** | Telling the grader: *"Only grade the AI's Go code answer — don't waste points grading it on the prompt text it was given."* |
| **Loss (Cross-Entropy)** | Your "wrongness score." High loss (`8.02`) means wildly guessing; near-zero loss (`0.0165`) means nailing almost every single token! |
| **Weighted Loss** | Making the hardest lines (`func main()` variable bindings and the stop token `</s>`) count 3.5×–5× more on the grade so the model doesn't coast on easy boilerplate. |
| **EOS Stop Token (`</s>`)** | Raising your pencil and saying *"I'm done!"* Without a strong EOS signal, a model asking for 1 standalone function keeps rambling and writes a whole extra `main()`! |
| **Batch Size & Gradient Accumulation** | How many flashcards the AI checks before turning its dials. We study 8 flashcards at a time (`batch_size=8`) and combine 2 mini-groups (`grad_accum=2`) = 16 flashcards per dial adjustment, keeping RAM usage tiny! |
| **Epoch** | One complete trip through the entire deck of 1,966 study flashcards. We trained for **18 epochs**. |
| **Learning Rate & Cosine Schedule** | How far the dials turn on each mistake. Too big = wild zigzagging; too small = painfully slow. Cosine schedule starts bold (`0.005`) and gently eases down (`0.0001`) to lock in precision. |
| **Train / Val / Eval Splits** | **Train** = study flashcards. **Val** = practice quiz with *unseen* variable combos to pick the best epoch. **Eval** = final exam where we actually compile and run the Go code! |
| **Overfitting** | Memorizing exact flashcards without understanding the pattern — like memorizing *"6 + 7 = 13"* and getting stuck when asked *"12 + 30"*. Testing on unseen variable combinations proves our model truly generalized (90% runtime pass rate!). |
| **Greedy Decoding (`temperature=0`)** | Always picking the #1 highest-probability next token with zero dice rolling. Great for code because you want exact, dependable Go syntax every time. |
| **GGUF & F16** | A single portable model file (`tiny-llm-go.gguf`) readable by `llama.cpp` and Ollama. **F16** stores each dial with 16 bits instead of 32 bits — cutting file size in half (~25.5 MB) with zero loss of accuracy! |
| **Compiler (`go build`) & Unit Tests (`go test`)** | Go's built-in strict teacher that checks your spelling, variable types, and math before letting the program run. |

---

## 10. How to Train a Model on Your Own Data

There are **two super easy ways** to train `arnir0/Tiny-LLM` on your own data!

### Path A: Add Your Own Go Function to This Project (Grocery Store Example!)

Suppose you want to teach the AI a brand-new grocery store function: **`salePrice(price, discount float64) float64`** (calculates the final price after taking off a percentage discount, like a \$40 jacket at 25% off → \$30.00).

**Step 1 — Add the Go function to `examples/gofunctions.go`** (under the Math Functions section):

```go
// category: math
// desc: calculate the final grocery sale price after a percent discount
// imports:
func salePrice(price, discount float64) float64 {
	return price - (price * discount / 100)
}
```

**Step 2 — Add a quick unit test in `examples/gofunctions_test.go`** (inside `TestMathFunctions`):

```go
	if got := salePrice(40, 25); math.Abs(got-30.0) > 1e-9 {
		t.Errorf("salePrice(40, 25) = %v, want 30.0", got)
	}
```

Verify your new function works:
```bash
cd examples && go test -v ./...
```

**Step 3 — (Optional) Wire it into complete `main()` programs in `build_dataset.py`**

Add one `ProgramSpec` entry to `PROGRAM_SPECS` in `build_dataset.py`:

```python
    ProgramSpec(
        op_key="salePrice",
        aliases=["salePrice", "sale price", "discounted price"],
        arity=2, var_type="float",
        input_func="readFloat", math_funcs=["salePrice"], output_func="printFloat",
        kind="binary_float_label", label1="Sale Price",
        test_stdin="40 25\n", test_expect="Sale Price: 30.00",
    ),
```

**Step 4 — Retrain, export GGUF, and test!**

```bash
bash train.sh
```

**Step 5 — Try your brand-new model!**

```bash
bash run.sh --vars "price,discount" --math salePrice --run --stdin "40 25"
# Output: Enter price: Enter discount: Sale Price: 30.00
```

---

### Path B: Train `arnir0/Tiny-LLM` on Completely Custom Data of Your Own (JSONL)

You can train `arnir0/Tiny-LLM` on **any** small structured coding or text-to-code task using your own JSONL files!

**Step 1 — Create `my_train.jsonl` and `my_val.jsonl`**

Each line is one JSON object with `"prompt"` (the question) and `"code"` (the exact answer you want the model to learn):

```json
{"prompt": "grocery total: apples and oranges", "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar apples, oranges int\n\tfmt.Scan(&apples, &oranges)\n\tfmt.Println(\"Total:\", apples+oranges)\n}\n"}
{"prompt": "school grade: check passing score", "code": "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tvar score int\n\tfmt.Scan(&score)\n\tif score >= 60 {\n\t\tfmt.Println(\"Pass\")\n\t} else {\n\t\tfmt.Println(\"Try again\")\n\t}\n}\n"}
```

**Good study-deck tips for a tiny 1-layer model (`arnir0/Tiny-LLM`):**
- **Aim for 500–3,000 clean examples** (for each pattern, give 10–20 variations of variable names or wording).
- **Keep answers short and consistent** (under ~300 tokens, with the parts that depend on the prompt near the top!).
- **Keep `my_val.jsonl` 100% separate** — never copy validation lines into `my_train.jsonl`, or your pop-quiz score will lie!
- **Check every answer first** — bad training examples teach bad habits.

**Step 2 — Run `train.py` on your files:**

```bash
.venv/bin/python train.py \
  --train-file my_train.jsonl \
  --val-file my_val.jsonl \
  --output-dir models/my-custom-model \
  --epochs 18 \
  --batch-size 8 \
  --grad-accum 2 \
  --lr 5e-3
```

**Step 3 — Export your custom model to GGUF and run it:**

```bash
.venv/bin/python export_gguf.py \
  --model-dir models/my-custom-model \
  --out my-custom-model.gguf \
  --name My-Custom-Tiny-LLM

.venv/bin/python generate.py \
  --model-dir models/my-custom-model \
  "grocery total: apples and oranges"
```

---

## 11. Running in `llama.cpp` and Ollama

Because `export_gguf.py` packs your fine-tuned model into a standard `llama.cpp` GGUF file (`tiny-llm-go.gguf`), you don't even need Python to run it!

### Run with `llama.cpp`

```bash
# Through run.sh (also compiles and runs the generated Go code!):
bash run.sh --backend gguf --vars "width,height" --math area_and_perimeter --run --stdin "6 4"

# Or call llama-completion directly:
llama-completion -m tiny-llm-go.gguf \
  -p $'### Prompt: program vars price, cost math subtract\n### Code:\n' \
  -n 320 --temp 0 --no-display-prompt
```

### Run with Ollama

```bash
bash ollama-setup.sh
ollama run tiny-llm-go "program vars price, cost math subtract"
ollama run tiny-llm-go "program vars s1, s2, s3 math averageThree"
ollama run tiny-llm-go "math function: percentOf"
```

*(Ollama reads `Modelfile`, which automatically wraps your prompt in `### Prompt: ...\n### Code:\n` and stops cleanly at `</s>`!)*

---

## 12. Real Scoreboard: Before vs. After Fine-Tuning

Here are the actual measured results from fine-tuning `arnir0/Tiny-LLM` (12,988,992 parameters, 1 layer, 2 attention heads, 18 epochs, AdamW `lr=5e-3`, cosine decay):

| Test | Before Fine-Tuning (`arnir0/Tiny-LLM`) | After Fine-Tuning (`Tiny-LLM-Go`) |
|---|---|---|
| Pop-quiz wrongness (`val_loss`, lower is better) | `8.0240` | **`0.0165`** |
| Pop-quiz token accuracy (`val_tok_acc`) | `11.14%` | **`99.87%`** |
| `func main()` variable-binding accuracy (`val_main_acc`) | `10.39%` | **`99.70%`** |
| Standalone input/math/output functions (14 exam cases) | — | **14 / 14 (100.0%) compile & exact match** |
| Complete Go programs on **unseen variable combos** (50 exam cases) | — | **45 / 50 (90.0%) compile & pass runtime math I/O** |
| Requested unseen variable names bound in `func main()` | — | **47 / 50 (94.0%)** |
| `llama.cpp` GGUF (`tiny-llm-go.gguf`) exact match vs. PyTorch | — | **3 / 3 (100%)** |

---

## Project Map

```text
tiny-llm-go/
├── examples/
│   ├── go.mod                 # Go module for the verified example library
│   ├── gofunctions.go         # 46 verified Go functions (8 input, 29 math, 9 output)
│   └── gofunctions_test.go    # Unit tests proving all 46 Go functions work
├── data/                      # Generated by build_dataset.py (train / val / eval JSONL)
├── models/
│   ├── base/                  # Downloaded arnir0/Tiny-LLM base model
│   └── finetuned/             # Fine-tuned checkpoint + training_metrics.json + eval_results.json
├── generated/                 # Latest Go program generated by run.sh / generate.py
├── download_base.py           # Downloads arnir0/Tiny-LLM
├── build_dataset.py           # Parses gofunctions.go, checks templates, builds datasets
├── train.py                   # Fine-tunes arnir0/Tiny-LLM on Go code
├── export_gguf.py             # Exports fine-tuned model to tiny-llm-go.gguf (25.47 MB)
├── generate.py                # CLI & interactive Go code generator + compiler/runner
├── evaluate.py                # 64-case end-to-end compile, run, and GGUF parity grader
├── tiny-llm-go.gguf           # Portable GGUF model for llama.cpp and Ollama
├── Modelfile                  # Ollama recipe for tiny-llm-go.gguf
├── setup.sh / train.sh / run.sh / ollama-setup.sh
└── README.md                  # This guide
```
