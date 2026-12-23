# How `code-training` Trains a Model, Builds a GGUF File, and Runs in `llama.cpp` & Ollama

> **A complete, line-by-line, prompt-to-output guide in plain middle-school terms — using school and grocery store analogies, real code from every file, every algorithm, and real verified math.**

---

## Table of Contents

1. [The Big Picture: The School Cafeteria & Grocery Store Analogy](#1-the-big-picture-the-school-cafeteria--grocery-store-analogy)
2. [Master Analogy Cheat Sheet](#2-master-analogy-cheat-sheet)
3. [Part 1: Reading the Recipe Binder (`examples/functions.go` & `code.go`)](#3-part-1-reading-the-recipe-binder-examplesfunctionsgo--codego)
4. [Part 2: The Cafeteria Taste-Test Inspection (`check.go`)](#4-part-2-the-cafeteria-taste-test-inspection-checkgo)
5. [Part 3: Tokenizing, Math, and Flashcard Training (`main.go` & `matcher.go`)](#5-part-3-tokenizing-math-and-flashcard-training-maingo--matchergo)
6. [Part 4: Disguising a Word-Voter as a Real Llama Transformer (`gguf.go` Part A)](#6-part-4-disguising-a-word-voter-as-a-real-llama-transformer-ggufgo-part-a)
7. [Part 5: Packing & Unpacking the Exact GGUF Binary Crate (`gguf.go` Part B)](#7-part-5-packing--unpacking-the-exact-gguf-binary-crate-ggufgo-part-b)
8. [Part 6: Step-by-Step From Prompt to Output in `llama.cpp` (Real Numbers!)](#8-part-6-step-by-step-from-prompt-to-output-in-llamacpp-real-numbers)
9. [Part 7: How Ollama Runs & Checks `code-model.gguf` (`Modelfile`, `ollama-setup.sh`, `ollama.go`)](#9-part-7-how-ollama-runs--checks-code-modelgguf-modelfile-ollama-setupsh-ollamago)
10. [Part 8: Running, Chatting, Chaining Functions, and Scoring (`main.go` & `requests.txt`)](#10-part-8-running-chatting-chaining-functions-and-scoring-maingo--requeststxt)
11. [Part 9: Complete Catalog of Every Algorithm & Formula Used](#11-part-9-complete-catalog-of-every-algorithm--formula-used)
12. [Part 10: Try It Yourself (Mini Lab)](#12-part-10-try-it-yourself-mini-lab)

---

## 1. The Big Picture: The School Cafeteria & Grocery Store Analogy

Imagine your middle school runs a **Cafeteria + Mini Grocery Store** that serves **12 rock-solid lunch recipes** (like "Say Hello", "Count to 10", "Greet By Name", or "Add Two Numbers").

A student walks up to the counter and says:

> **"ask for a name and say hello"**

You want a machine that:
1. Reads what the student asked for.
2. Figures out which of the **12 recipes** matches best (`greetByName`).
3. Hands back the **complete, guaranteed-to-work Go program** — including any shared kitchen tools (helper functions) and grocery ingredients (`import` packages) that recipe needs.
4. Packages that trained brain inside a **standard AI shipping crate** called **`code-model.gguf`** (only **80,512 bytes** — smaller than a single phone selfie!), so that:
   - Our own Go program (`codegen`) can run it,
   - **`llama.cpp`** (a famous C++ AI engine built for giant Llama models) can run it, AND
   - **`Ollama`** (the friendly neighborhood storefront app built on top of `llama.cpp`) can run it — **and all three produce the exact same Go program!**

### The Full Journey at a Glance

```text
+-----------------------------------------------------------------------------+
|                         PHASE 1: TRAINING (train.sh)                        |
+-----------------------------------------------------------------------------+
|                                                                             |
|  [examples/functions.go]   12 recipe functions + 3 shared helpers           |
|            |               53 sticky-note "label:" requests                 |
|            v                                                                |
|  1. PARSE (code.go)        Go's built-in parser reads the AST, peels off    |
|            |               label/input/output notes, traces helper chains   |
|            v                                                                |
|  2. VERIFY (check.go)      Builds all 12 programs in a temp kitchen, runs   |
|            |               go vet + go build, types input:, checks output:  |
|            v                                                                |
|  3. TRAIN (matcher.go)     Chops labels into 118 words; practices 200       |
|            |               shuffled rounds of 53 flashcards using SGD math  |
|            v                                                                |
|  4. PACK GGUF (gguf.go)    Disguises the 12x118 vote table as a real        |
|            |               1-layer Llama Transformer + 137-token menu ->    |
|            v               writes code-model.gguf (80,512 bytes)            |
+-----------------------------------------------------------------------------+
                                      |
          +---------------------------+---------------------------+
          |                           |                           |
          v                           v                           v
+-------------------+       +-------------------+       +-------------------+
|  PATH A: codegen  |       | PATH B: llama.cpp |       |  PATH C: Ollama   |
|  (Go program)     |       | (C++ AI engine)   |       | (Storefront API)  |
+-------------------+       +-------------------+       +-------------------+
| Reads weights +   |       | Reads GGUF header |       | Modelfile imports |
| codegen.* parts.  |       | + 12 tensors.     |       | code-model.gguf.  |
| Can chain SEVERAL |       | Runs 1-layer      |       | Applies Jinja     |
| functions into    |       | Llama forward     |       | chat_template,    |
| one main.go!      |       | pass -> outputs   |       | calls llama.cpp,  |
|                   |       | 1 whole program   |       | returns identical |
|                   |       | token -> [EOS]!   |       | program over HTTP |
+-------------------+       +-------------------+       +-------------------+
```

---

## 2. Master Analogy Cheat Sheet

Whenever you see a scary computer-science or math term in this tutorial, come back to this table:

| Real Code / AI Concept | School & Grocery Store Analogy | Where It Lives |
|---|---|---|
| `examples/functions.go` | **The School Recipe Binder** (12 dishes + 3 shared kitchen tools) | `examples/functions.go` |
| `// label:` comments | **Sticky notes on each recipe** ("ways kids ask for this dish") | `examples/functions.go`, `code.go` |
| `// input:` & `// output:` | **Cafeteria Health Inspection** (cook it, taste it, verify it!) | `check.go` |
| Go AST & Dependency Walk | **Reading the recipe & packing every required utensil + ingredient** | `code.go` |
| Tokenizer (`words()` / BERT) | **Grocery Checkout Conveyor Belt & Barcode Scanner** | `matcher.go`, `llama.cpp` |
| Vocabulary (`118` words) | **Store Aisle SKU Catalog** (each known word gets ID `0..117`) | `main.go`, `matcher.go` |
| `[UNK]` token (ID `1`) | **"Unknown Item" Sticker** slapped on unrecognized words | `gguf.go`, `llama.cpp` |
| Weights (`12 × 118` grid) | **Vote-Point Clipboard** (how much each word votes for each dish) | `matcher.go` |
| Scaling by `1 / √k` | **Fair Shopping-Cart Equalizer** (long lists don't drown short ones) | `matcher.go` |
| Softmax (`probs()`) | **Pizza-Slice Percentage Converter** (turns scores into 100% pie) | `matcher.go` |
| LCG + Fisher-Yates Shuffle | **Repeatable Flashcard Deck Shuffler** (same seed = same shuffle) | `matcher.go` |
| SGD + Cross-Entropy Gradient | **Flashcard Practice Corrections** (boost right bin, lower wrong bins) | `matcher.go` |
| L2 Regularization (`1e-4`) | **"No Point-Hoarding" Tax** (shaves 0.01% off huge weights each step) | `matcher.go` |
| Embedding Vector (`dim = 32`) | **A 32-Slot Bento Lunchbox** carried by every token | `gguf.go` |
| `fill` Slot (Slot `25`) | **Ballast Sandbag** so every lunchbox weighs `RMS = 1.0` on the scale | `gguf.go` |
| `flag` Slot (Slot `24`) | **Red "Checkout Divider Bar"** that says *"Meal served! Stop now!"* | `gguf.go` |
| RMSNorm (`attn_norm`, `output_norm`) | **Auto-Rescaling Produce Scale** (forces bag weight to `1.0`) | `llama.cpp` |
| Attention (`Q=0, K=0, V=I`) | **Fair Group-Project Averager** (gives every word an equal `1/T` voice) | `gguf.go`, `llama.cpp` |
| `attn_output` (`toScore`) | **Conveyor Diverter Arm** (moves averages from slots `0..11` to `12..23`) | `gguf.go`, `llama.cpp` |
| Residual Connection (`x + out`) | **Stacking the Result Tray on top of your Lunchbox** | `llama.cpp` |
| FFN (`gate=0, up=0, down=0`) | **Closed Side-Aisle** (adds `0`, leaves lunchbox untouched) | `gguf.go`, `llama.cpp` |
| Output Head (`output.weight`) | **Cash Register Price-Check Scanner** (picks the winning mega-button) | `gguf.go`, `llama.cpp` |
| Program Mega-Tokens (`124..135`) | **Pre-Packaged Lunch Combos** (1 single button = 1 entire Go program!) | `gguf.go` |
| `[EOS]` Token (ID `4`) | **The Checkout "Order Complete!" Bell** | `gguf.go`, `llama.cpp` |
| GGUF File (`code-model.gguf`) | **Standardized Grocery Shipping Crate** with manifest + foam spacers | `gguf.go` |
| `Modelfile` | **Storefront Operating Manual** (`temperature 0`, `num_predict 8`) | `Modelfile` |
| `chat_template` | **Wiping the Checkout Belt Clean Between Customers** | `gguf.go`, `ollama` |
| Ollama (`ollama.go`) | **Neighborhood Delivery Service & HTTP Counter** wrapping `llama.cpp` | `ollama.go`, `ollama-setup.sh` |

---

## 3. Part 1: Reading the Recipe Binder (`examples/functions.go` & `code.go`)

Training starts when you run `bash train.sh` (or `train.bat` on Windows). Look at `train.sh` lines 9–12:

```bash
go build -o codegen .
./codegen train
echo
./codegen score
```

1. `go build -o codegen .` compiles all the `.go` files in this folder into one executable named `codegen`.
2. `./codegen train` jumps straight into `main.go:56` -> `runTrain("examples/functions.go", "code-model.gguf")`.
3. `./codegen score` tests the freshly built model on 40 unseen requests from `requests.txt`.

### Inside the Recipe Binder: `examples/functions.go`

Open `examples/functions.go`. It is ordinary, valid Go code containing **15 top-level declarations**:

- **Declarations `0, 1, 2` — The 3 Shared Kitchen Tools (No `label:` lines):**
  - Decl `0` (`line 25`): `var keyboard = bufio.NewReader(os.Stdin)` — a shared mixing bowl that reads typed lines from the keyboard.
  - Decl `1` (`line 29`): `func ask(question string) string` — prints a prompt and returns the user's line (uses `keyboard`).
  - Decl `2` (`line 40`): `func askNumber(question string) int` — loops until the user types a valid whole number (uses `ask`, which uses `keyboard`).
- **Declarations `3..14` — The 12 Labeled Recipe Functions (Have `label:` lines):**

Look at `greetByName` (`examples/functions.go`, lines 105–118):

```go
// greetByName asks for a name and says hello to that person.
//
// label: ask for a name and say hello
// label: greet the user by name
// label: read the user's name and print a greeting
// label: what is your name
// label: ask who the person is and welcome them
// input: Ada
// output: Hello, Ada!
func greetByName() {
	name := ask("What is your name? ")
	fmt.Printf("Hello, %s!\n", name)
}
```

- The first line (`// greetByName asks...`) is a regular recipe description that stays in generated programs.
- Every `// label:` line is a **sticky note** telling the trainer: *"If a student says this, pick `greetByName`!"*
- `// input: Ada` tells the health inspector to type `Ada` when testing this recipe.
- `// output: Hello, Ada!` tells the health inspector the program MUST print `Hello, Ada!`.

Across all 12 labeled functions, there are **53 `label:` lines total** (`5 + 5 + 4 + 5 + 5 + 5 + 4 + 4 + 4 + 4 + 4 + 4 = 53`).

### Line-by-Line Walkthrough of `code.go`

`code.go` is the librarian that reads `examples/functions.go`, checks the rules, figures out which helpers and imports each function needs, and later stitches chosen functions into complete Go programs.

#### Data Structures (`code.go`, lines 21–36)

```go
type example struct {
	name    string   // e.g. "greetByName"
	labels  []string // sticky notes: ["ask for a name and say hello", ...]
	input   []string // test keyboard lines: ["Ada"]
	output  []string // expected screen lines: ["Hello, Ada!"]
	decl    int      // index in code.decls (7 for greetByName)
	needs   []int    // helper declaration indices ([0, 1] for greetByName)
	imports []string // required imports: [`"bufio"`, `"fmt"`, `"os"`, `"strings"`]
}

type code struct {
	decls    []string  // clean source text of all 15 declarations
	examples []example // the 12 labeled recipes
}
```

#### Step 1A: Tidy & Parse the Go Code (`code.go`, lines 38–69)

```go
src, err := format.Source(bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n")))
```
- **Line 49**: Converts Windows line endings (`\r\n`) to Unix (`\n`) and runs Go's official formatter (`go/format`) first. Analogy: *recopying every recipe in neat school handwriting before cutting it into cards.*
- **Lines 53–58**: `parser.ParseFile(fset, name, src, parser.ParseComments)` uses Go's real compiler front-end (`go/parser`) to turn raw text into an **Abstract Syntax Tree (AST)** — a structured blueprint of every import, variable, comment, and function.
- **Lines 62–69**: Builds a map `imports` from the package name used in code to its import line (e.g., `"fmt"` -> `"\"fmt\""`).

#### Step 1B: Inspect Every Declaration & Enforce the Rules (`code.go`, lines 71–149)

The loop `for _, d := range file.Decls` walks through every top-level declaration in `examples/functions.go`:

1. **Lines 79–97**:
   - Rejects methods (`d.Recv != nil`) — only plain functions allowed.
   - Rejects `main` or `init` — because `code.go` generates `func main()` automatically!
   - Skips `import` blocks (`d.Tok == token.IMPORT`).
   - Records `owner[d] = at` (or `owner[spec] = at`) so later, whenever any function mentions `ask` or `keyboard`, we know immediately which declaration number `at` owns it!
2. **Lines 101–116**:
   - Slices the exact formatted source code for declaration `d` out of `src`.
   - Calls **`splitDoc()`** (`lines 219–242`) on the doc comment:
     - Splits each comment line on `:` (`strings.Cut`).
     - Pulls out `label:`, `input:`, and `output:` into separate lists.
     - Strips stray blank `//` comment lines at the top, bottom, or repeated in a row.
     - Keeps the normal description comment attached to `body` and appends `body` to `c.decls`.
3. **Lines 117–146**:
   - If a declaration has NO `label:` lines, it's a **shared helper** (`keyboard`, `ask`, `askNumber`) — though it rejects helpers that accidentally have `input:` or `output:` lines without a label (`line 118`).
   - If a declaration DOES have `label:` lines:
     - Must be a function (`fn != nil`), not a `var` or `const` (`line 124`).
     - Must have zero parameters, zero return values, and zero generics (`func name()`, `line 127`) because the generated `main()` calls it as `name()`.
     - Checks every label (`lines 131–143`):
       - Rejects empty labels (`len(words(label)) == 0`).
       - Normalizes the label key via `strings.Join(words(label), " ")` and checks `seenLabel[key]`. If two different functions try to claim the same label (even with different capitalization!), training stops with an error (`line 140`). Analogy: *two different lunch recipes can't have the exact same order name, or the cafeteria worker wouldn't know which meal to serve!*
4. **Line 147**: Must have at least 2 labeled functions (you can't build a classifier with only 1 choice).

#### Step 1C: Graph Dependency Search — Finding Every Needed Utensil (`code.go`, lines 151–197)

How does `addTwoNumbers` know it needs `keyboard`, `ask`, `askNumber`, AND `"bufio"`, `"fmt"`, `"os"`, `"strconv"`, `"strings"` — even though `addTwoNumbers` only mentions `askNumber` and `fmt`?

**Algorithm: AST Reference Scanning + Stack-Based Depth-First Search (DFS)**

```go
// Step 1 (lines 153-172): Scan every declaration's AST for direct references
for i, node := range nodes {
    uses[i], pkgs[i] = map[int]bool{}, map[string]bool{}
    ast.Inspect(node, func(n ast.Node) bool {
        switch n := n.(type) {
        case *ast.SelectorExpr:
            // e.g. fmt.Printf -> "fmt" is an imported package!
            if id, ok := n.X.(*ast.Ident); ok && id.Obj == nil && imports[id.Name] != "" {
                pkgs[i][imports[id.Name]] = true
            }
        case *ast.Ident:
            // e.g. askNumber -> points to declaration #2!
            if n.Obj != nil {
                if j, ok := owner[n.Obj.Decl]; ok && j != i {
                    uses[i][j] = true
                }
            }
        }
        return true
    })
}

// Step 2 (lines 175-196): Follow chains transitively using a todo stack (DFS)
for e := range c.examples {
    ex := &c.examples[e]
    seen, lines := map[int]bool{ex.decl: true}, map[string]bool{}
    for todo := []int{ex.decl}; len(todo) > 0; {
        i := todo[len(todo)-1]
        todo = todo[:len(todo)-1]           // pop top item off stack
        for line := range pkgs[i] {         // collect its imports
            lines[line] = true
        }
        for j := range uses[i] {            // push any unseen helper it calls
            if !seen[j] {
                seen[j] = true
                todo = append(todo, j)
            }
        }
    }
    delete(seen, ex.decl)
    ...
```

**School Grocery Analogy:** Suppose Recipe #8 (`addTwoNumbers`) says *"Use the kitchen scale (`askNumber`)."* You check the kitchen scale's card (`#2`) — it says *"Needs the measuring cup (`ask`, `#1`) and `strconv`."* You check the measuring cup's card (`#1`) — it says *"Needs the mixing bowl (`keyboard`, `#0`), `os`, and `strings`."* The mixing bowl (`#0`) says *"Needs `bufio` and `os`."* The `todo` stack keeps popping cards until every indirect utensil and ingredient is in the shopping bag!

Here is the **exact parsed table** produced from `examples/functions.go`:

| Class ID | Token ID in GGUF | Function Name | Decl # | Needs Helpers (`codegen.parts`) | Required Imports |
|---:|---:|---|---:|---|---|
| 0 | 124 | `sayHello` | 3 | *(none)* -> `"3"` | `"fmt"` |
| 1 | 125 | `countToTen` | 4 | *(none)* -> `"4"` | `"fmt"` |
| 2 | 126 | `printTriangle` | 5 | *(none)* -> `"5"` | `"fmt"`, `"strings"` |
| 3 | 127 | `showDateAndTime` | 6 | *(none)* -> `"6"` | `"fmt"`, `"time"` |
| 4 | 128 | `greetByName` | 7 | `0, 1` -> `"7 0 1"` | `"bufio"`, `"fmt"`, `"os"`, `"strings"` |
| 5 | 129 | `addTwoNumbers` | 8 | `0, 1, 2` -> `"8 0 1 2"` | `"bufio"`, `"fmt"`, `"os"`, `"strconv"`, `"strings"` |
| 6 | 130 | `printTimesTable` | 9 | `0, 1, 2` -> `"9 0 1 2"` | `"bufio"`, `"fmt"`, `"os"`, `"strconv"`, `"strings"` |
| 7 | 131 | `checkEvenOrOdd` | 10 | `0, 1, 2` -> `"10 0 1 2"` | `"bufio"`, `"fmt"`, `"os"`, `"strconv"`, `"strings"` |
| 8 | 132 | `reverseText` | 11 | `0, 1` -> `"11 0 1"` | `"bufio"`, `"fmt"`, `"os"`, `"strings"` |
| 9 | 133 | `countWords` | 12 | `0, 1` -> `"12 0 1"` | `"bufio"`, `"fmt"`, `"os"`, `"strings"` |
| 10 | 134 | `convertCelsius` | 13 | `0, 1` -> `"13 0 1"` | `"bufio"`, `"fmt"`, `"os"`, `"strconv"`, `"strings"` |
| 11 | 135 | `echoUntilQuit` | 14 | `0, 1` -> `"14 0 1"` | `"bufio"`, `"fmt"`, `"os"`, `"strings"` |

#### Step 1D: Assembling a Complete Go Program (`code.go`, lines 258–299)

`c.program(steps []int)` takes a list of class indices (like `[]int{4}` for just `greetByName`, or `[]int{4, 5, 3}` for three functions in a row!) and builds a complete `package main` file:
1. Deduplicates function definitions (`isStep`) while preserving every call inside `func main()` (so if you ask for `greetByName` twice, `main()` calls it twice, but `func greetByName()` is only defined once!).
2. Collects every needed helper (`others[d] = !isStep[d]`) and every needed import, sorting imports alphabetically with `sortedImports()` (`lines 245–253`) just like `gofmt`.
3. Writes `package main`, the `import` block, `func main() { ... }`, the chosen example functions, and finally the helpers they depend on.

---

## 4. Part 2: The Cafeteria Taste-Test Inspection (`check.go`)

Before the model even begins learning word weights, `main.go:81` calls `c.verify(os.Stdout)`.

**Middle-School Analogy:** Never put a new lunch on the cafeteria menu until the cook actually makes all 12 meals in a test kitchen, tastes each one, and makes sure none of them catch fire or spin in the microwave forever!

### Line-by-Line Walkthrough of `check.go`

- **Lines 25–32**: Makes sure the `go` command is installed, then creates a temporary throwaway folder (`os.MkdirTemp("", "code-check-")`) and schedules `defer os.RemoveAll(dir)` to clean up afterward.
- **Lines 35–53**: Inside that temporary folder, creates a tiny `go.mod` (`module check`) and **12 separate runnable programs**:
  - `p01_sayHello/main.go`
  - `p02_countToTen/main.go`
  - ...
  - `p12_echoUntilQuit/main.go`
  Each file is generated by `c.program([]int{i})` — the EXACT code the model will hand to users!
- **Lines 55–64**: Runs two real Go compiler checks across all 12 programs at once:
  1. `go vet ./...` — catches subtle bugs like wrong `Printf` verbs (e.g., passing text to `%d`).
  2. `go build -o bin ./...` — compiles all 12 programs into real executable binaries inside `dir/bin/`.
  If anything fails, `readable()` (`lines 113–116`) uses regular expressions to turn ugly temp paths like `./p01_sayHello/main.go:11:14:` into friendly messages like `sayHello (line 11 of its program):`.
- **Lines 66–104**: Runs **every single compiled program**:
  - Joins `ex.input` lines with `\n` and feeds them into `cmd.Stdin` (pretending a student typed `Ada` or `3\n4\n` on the keyboard).
  - Sets a **10-second timer** (`checkTimeout = 10 * time.Second`, `context.WithTimeout`). If a program gets stuck in an infinite loop or waits for extra input, it gets killed and reported (`line 84`).
  - Checks every `ex.output` string **in order** (`lines 92–102`): searches for `output[0]`, slices `rest = rest[at+len(want):]`, then searches the remaining text for `output[1]`, and so on!
  - Only if ALL 12 programs pass `go vet`, compile cleanly, exit without error, finish within 10 seconds, and print every expected output line in order does `verify()` return `nil` and allow training to start!

---

## 5. Part 3: Tokenizing, Math, and Flashcard Training (`main.go` & `matcher.go`)

Once the 12 recipes pass health inspection, `main.go:79` has already called `prepare(c)` (`lines 106–127`), and `main.go:86` calls `m.train(data)`.

### Step 3A: Building the Store's SKU Catalog (`prepare`, `main.go` lines 106–127)

```go
func prepare(c *code) (*matcher, []sample) {
	seen := map[string]bool{}
	var vocab []string
	for _, ex := range c.examples {
		for _, label := range ex.labels {
			for _, w := range words(label) {
				if !seen[w] {
					seen[w] = true
					vocab = append(vocab, w)
				}
			}
		}
	}
	m := newMatcher(len(c.examples), vocab)
	var data []sample
	for i, ex := range c.examples {
		for _, label := range ex.labels {
			data = append(data, sample{i, m.lookup(words(label))})
		}
	}
	return m, data
}
```

- Walks every `label:` line across all 12 functions, chops each label into words using `words(label)`, and puts every unique word into `vocab` in order of first appearance.
- For our 12 functions and 53 labels, this creates a vocabulary of **118 unique words**:
  - `vocab[0] = "say"`, `vocab[1] = "hello"`, `vocab[5] = "a"`, ..., `vocab[50] = "ask"`, `vocab[51] = "for"`, `vocab[52] = "name"`, ..., `vocab[117]`.
- `newMatcher(12, vocab)` (`matcher.go:32–43`) creates:
  - `m.index`: a fast lookup dictionary (`"name" -> 52`).
  - `m.weights`: a flat slice of `12 × 118 = 1,416` numbers (`float32`), ALL starting at **`0.0`**. Think of it as a blank **12-row by 118-column Vote-Point Clipboard** (row `c`, column `w` lives at `m.weights[c*118 + w]`).
- Builds `data`: **53 flashcards (`sample`)**, where each flashcard holds:
  - `class`: the right answer (`0..11`).
  - `feats`: the list of word SKU numbers on the card (e.g., `"say hello"` -> `feats = [0, 1]`).

### Step 3B: The Grocery Barcode Scanner (`words` & `lookup`, `matcher.go` lines 48–90)

```go
func words(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			flush()
		case r == 0 || r == unicode.ReplacementChar || unicode.Is(unicode.C, r):
			// dropped
		case unicode.IsPunct(r) || (r < 0x7F && unicode.IsSymbol(r)) || isCJK(r):
			flush()
			out = append(out, string(r))
		default:
			cur = append(cur, unicode.ToLower(r))
		}
	}
	flush()
	return out
}
```

**Why is `words()` written with these exact 4 rules?**
Because **`llama.cpp`'s built-in BERT tokenizer (`tokenizer.ggml.model = "bert"`) follows these exact same rules!** Matching them character-for-character guarantees Go and `llama.cpp` chop any user prompt into the exact same words:

1. **Spaces (`IsSpace`)**: End the current word and flush it onto the conveyor belt.
2. **Invisible smudges (`0`, `U+FFFD`, control chars `unicode.C`)**: Throw them in the trash.
3. **Punctuation (`?`, `,`, `'`), ASCII symbols (`+`, `$`), or Chinese/Japanese/Korean characters (`isCJK`, lines 74–80)**: Flush the current word, and put this mark on its own tiny barcode tray! (So `"user's"` becomes `["user", "'", "s"]`!)
4. **Everything else (letters & digits)**: Lowercase it (`unicode.ToLower`) and keep adding to the current word.

Then **`lookup(toks)`** (`lines 82–90`) checks each word in `m.index`:
- If it's in our 118-word catalog, append its ID (`0..117`).
- If a word appears twice (like `"hello hello"`), it gets appended twice — so it votes twice!
- If it's NOT in the catalog (like `"please"` or `"xyzzy"`), `lookup` skips it.

### Step 3C: How the Matcher Votes & Computes Probabilities (`probs`, `matcher.go` lines 94–115)

```go
func (m *matcher) probs(feats []int) []float64 {
	x := 1 / math.Sqrt(float64(max(len(feats), 1)))
	p := make([]float64, m.classes)
	hi := math.Inf(-1)
	for c := range p {
		sum := 0.0
		for _, f := range feats {
			sum += float64(m.weights[c*len(m.vocab)+f]) * x
		}
		p[c] = sum
		hi = math.Max(hi, sum)
	}
	total := 0.0
	for c := range p {
		p[c] = math.Exp(p[c] - hi)
		total += p[c]
	}
	for c := range p {
		p[c] /= total
	}
	return p
}
```

Let's break down the **3 middle-school math steps** inside `probs()`:

#### Math Step 1: The Fair Shopping-Cart Equalizer (`x = 1 / √k`)
Suppose a prompt has `k` known words (`k = len(feats)`). Every word carries weight `x = 1 / √k`.
- If `k = 1` word: `x = 1 / √1 = 1.000`
- If `k = 4` words: `x = 1 / √4 = 0.500`
- If `k = 7` words: `x = 1 / √7 ≈ 0.378`

**Why divide by `√k`?**
In geometry, if you have a vector with `k` ones (`[1, 1, ..., 1]`), its length is `√(1² + 1² + ... + 1²) = √k`. Dividing by `√k` makes every flashcard vector have **exact length `1.0`** (called **L2 normalization**).
*Grocery Store Analogy:* Whether a kid hands you a 2-word note or a 9-word essay, scaling each word by `1 / √k` makes every request speak at the same fair volume during training so long labels don't bully short labels!

#### Math Step 2: Weighted Vote Tally (Raw Score `z_c`)
For each of the 12 functions `c = 0..11`, add up the clipboard points for all words in `feats`, multiplied by `x`:

```text
z_c = ( w[c, word_1] + w[c, word_2] + ... + w[c, word_k] ) × (1 / √k)
```

Along the way, remember the biggest score `hi = max(z_0, z_1, ..., z_11)`.

#### Math Step 3: Numerically Stable Softmax ("The Pizza-Slice Converter")
Scores `z_c` can be negative (like `-2.58`) or big positive (like `+6.50`). We want clean **probabilities** (slices of a 100% pizza that are all positive and add up to `1.0`):

```text
Step A (shift so biggest score is 0):   shifted_c = z_c - hi
Step B (make positive with e^x):        slice_c   = e^(shifted_c)     (where e ≈ 2.71828)
Step C (divide by total pizza):         p_c       = slice_c / (slice_0 + slice_1 + ... + slice_11)
```

**Why subtract `hi` first (`z_c - hi`)?**
Mathematically, subtracting the same number `hi` from every exponent cancels out completely (`e^(z_c - hi) / ∑ e^(z_j - hi) = (e^z_c / e^hi) / (∑ e^z_j / e^hi) = e^z_c / ∑ e^z_j`).
*Middle-School Calculator Trick:* If `z_c` were `1,000`, your calculator would explode with `Overflow / Infinity` on `e^1000`! Subtracting `hi` guarantees the biggest exponent is always `0` (`e^0 = 1.0`) and all others are negative (between `0` and `1`), so the math NEVER overflows!

#### Real Worked Example After Training: `"ask for a name and say hello"`
Here are the **actual trained raw weights** from `code-model.gguf` for the 7 words in `"ask for a name and say hello"` (`k = 7`, `x = 1/√7 = 0.377964`):

| Word | Vocab ID | Weight for `sayHello` (0) | Weight for `greetByName` (4) | Weight for `addTwoNumbers` (5) |
|---|---:|---:|---:|---:|
| `ask` | 50 | `-1.6365` | `+2.6985` | `+0.5806` |
| `for` | 51 | `-1.7716` | `+0.3260` | `+0.6870` |
| `a` | 5 | `+2.3918` | `-0.2140` | `-2.5513` |
| `name` | 52 | `-1.4415` | **`+9.0150`** | `-0.7083` |
| `and` | 39 | `-2.4878` | `+3.1242` | `+1.3382` |
| `say` | 0 | `+2.4516` | `+1.0991` | `-0.6004` |
| `hello` | 1 | **`+7.0498`** | `+1.1498` | `-0.6713` |
| **Raw Sum** | — | **`+4.5558`** | **`+17.1987`** | **`-1.9254`** |
| **Score (`× 1/√7`)** | — | **`+1.7219`** | **`+6.5005` (`hi`)** | **`-0.7277`** |
| **`e^(Score - 6.5005)`** | — | `0.008408` | `1.000000` | `0.000726` |
| **Final Share (`p_c`)** | — | **`0.83%`** (shown as `1%`) | **`98.28%`** (shown as `98%`) | **`0.07%`** |

Look how smart those learned weights are! Even though `"hello"` screams `+7.05` for `sayHello`, the word `"name"` screams `+9.02` for `greetByName` AND votes `-1.44` against `sayHello`, while `"ask"` (`+2.70` vs `-1.64`) and `"and"` (`+3.12` vs `-2.49`) seal the landslide: **`greetByName` wins 98% to 1%!**

### Step 3D: Flashcard Study Practice (`train`, `matcher.go` lines 119–149)

How did `m.weights` go from ALL ZEROS to smart numbers like `+9.0150` and `-1.4415`?
Let's read **every single line** of `train()`:

```go
const (
	epochs    = 200  // practice the full 53-card deck 200 times (10,600 card drills!)
	learnRate = 0.5  // step size: how much to tweak weights after each flashcard
	l2        = 1e-4 // 0.0001 weight-decay tax so weights don't grow forever
)

func (m *matcher) train(data []sample) {
	seed := uint32(1)
	random := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed) / (1 << 32)
	}
	order := make([]int, len(data))
	for i := range order {
		order[i] = i
	}
	for e := 0; e < epochs; e++ {
		for i := len(order) - 1; i > 0; i-- {
			j := int(random() * float64(i+1))
			order[i], order[j] = order[j], order[i]
		}
		for _, i := range order {
			ex := data[i]
			x := 1 / math.Sqrt(float64(len(ex.feats)))
			for c, p := range m.probs(ex.feats) {
				grad := p
				if c == ex.class {
					grad--
				}
				for _, f := range ex.feats {
					w := &m.weights[c*len(m.vocab)+f]
					*w = float32(float64(*w) - learnRate*(grad*x+l2*float64(*w)))
				}
			}
		}
	}
}
```

There are **3 classic algorithms** packed into these 30 lines:

#### 1. Fixed-Seed Random Number Generator: Linear Congruential Generator (LCG, lines 120–124)
```text
next_seed = (seed × 1,664,525 + 1,013,904,223) mod 2^32
random_fraction = next_seed / 4,294,967,296    (a decimal from 0.0 up to 0.999999999...)
```
- Because `seed` is an unsigned 32-bit integer (`uint32`), Go automatically wraps overflow modulo `2^32`.
- Starting from `seed = 1` every time makes training **100% reproducible**: run `train.sh` on Mac, Windows, Linux, or inside the browser (`snippets.html`), and you get the **exact same weights down to the last bit!**

#### 2. Fair Deck Shuffling: Fisher-Yates Shuffle (lines 130–133)
- Why shuffle before every epoch? If you study all 5 `sayHello` cards, then all 5 `countToTen` cards, then all 4 `echoUntilQuit` cards in the exact same order every time, the model keeps swinging wildly toward whichever recipe came last!
- Fisher-Yates walks backward from card `52` down to `1`, picks a random slot `j` from `0..i`, and swaps `order[i]` with `order[j]`. Every possible shuffle of the 53 cards is equally likely.

#### 3. Stochastic Gradient Descent (SGD) with Cross-Entropy Loss & L2 Weight Decay (lines 134–147)
For each flashcard `ex` (`class = c*`, words = `ex.feats`):
1. Make a guess right now: `p = m.probs(ex.feats)` (12 probabilities that add up to `1.0`).
2. Compare the guess `p[c]` against the answer key (`1.0` for the right recipe `c == ex.class`, and `0.0` for all 11 wrong recipes):

```text
error (gradient) = guess - truth
  • If c IS the right recipe:     grad = p[c] - 1    (ALWAYS NEGATIVE, e.g. 0.083 - 1 = -0.917)
  • If c is a WRONG recipe:       grad = p[c] - 0    (ALWAYS POSITIVE, e.g. +0.083)
```

3. Update the weight for every word `f` on that flashcard, for all 12 recipes `c`:

```text
w_new = w_old - learnRate × ( grad × x  +  l2 × w_old )
```

Look at the signs — they work like a **middle-school coach**:
- **For the RIGHT recipe**: `grad` is negative -> subtracting a negative number **ADDS points**! The worse your guess was (say `p = 0.08`, so `grad = -0.92`), the BIGGER the boost! Once your guess is already `p = 0.99` (`grad = -0.01`), it only gives a tiny nudge!
- **For the 11 WRONG recipes**: `grad` is positive -> subtracting a positive number **SUBTRACTS points**! If the model wrongly gave a recipe `40%` confidence (`grad = +0.40`), it gets punished hard; if it already gave `0.1%`, barely touched!
- **The L2 Weight-Decay Tax (`+ l2 × w_old`)**: Multiplies `w_old` by `0.0001` (and then `learnRate = 0.5`), gently pulling every weight `0.005%` closer to zero each time that word is touched. Analogy: *a tiny classroom tax on giant piles of points so weights stay well-behaved and don't overfit!*

#### Real Number Trace: Epoch 1, Very First Flashcard!
When `train()` starts on `examples/functions.go`:
- Every single one of the `1,416` weights starts at **`0.000000`**.
- The fixed-seed Fisher-Yates shuffle puts flashcard #5 first:
  - **Card:** `"count from 1 to 10"` -> Right answer: **`countToTen` (class `1`)**.
  - **Words (`k = 5`):** `["count", "from", "1", "to", "10"]`.
  - **Equalizer:** `x = 1 / √5 = 0.447214`.
- **Initial guess (`probs`):** Since all weights are `0`, all 12 scores are `0`, so `e^0 = 1` for all 12 recipes -> **every recipe gets an equal `1/12 = 0.083333` (8.33%)!**
- **Weight update for each of the 5 words (`count`, `from`, `1`, `to`, `10`):**
  - For **`countToTen` (the right recipe)**:
    ```text
    grad  = 0.083333 - 1 = -0.916667
    w_new = 0 - 0.5 × (-0.916667 × 0.447214 + 0.0001 × 0)
          = +0.204973
    ```
  - For **each of the 11 wrong recipes**:
    ```text
    grad  = +0.083333
    w_new = 0 - 0.5 × (+0.083333 × 0.447214 + 0.0001 × 0)
          = -0.018634
    ```
- **WAIT — CHECK THE SUM OF THOSE 12 UPDATES!**
  ```text
  (+0.204973) + 11 × (-0.018634) = +0.204973 - 0.204974 ≈ 0.000000 !!
  ```

> **HIDDEN MATH SUPERPOWER (Zero-Sum Conservation):**
> At EVERY single card in ALL 200 epochs, the 12 probabilities add up to `1.0`, so the 12 gradients ALWAYS add up to `1.0 - 1.0 = 0.0`!
> Because all weights start at `0.0` and L2 decay shrinks all 12 classes by the same fraction, **the 12 class weights of EVERY SINGLE WORD ALWAYS ADD UP TO `0.0`**!
> (Verified in `code-model.gguf`: across all 118 words, the largest rounding drift from zero is `0.000009`!)
> **Why does this matter later in `llama.cpp`?** Because if 12 numbers add up to `0` and aren't all zero, **at least one class MUST be strictly positive!** That's how `llama.cpp` knows the difference between *"I saw at least one known word"* (max class score `> 0`) and *"I recognized ZERO words"* (all 12 class scores `= 0`)!

After 200 epochs (`200 × 53 = 10,600` flashcard drills — which takes only a few milliseconds!), `main.go:88–96` checks every single label:
```text
training accuracy: 53 of 53 labels pick their own function
```
**100% (53/53)!**

---

## 6. Part 4: Disguising a Word-Voter as a Real Llama Transformer (`gguf.go` Part A)

Now comes the **coolest engineering trick in the entire project**.

We have a tiny, super-fast 12×118 word-vote table in Go.
We want **`llama.cpp`** and **`Ollama`** — programs designed to run multi-billion-parameter **Llama Transformer** neural networks — to load our model file and give the **EXACT same answer**!

How do you make a real Llama Transformer run our word-vote classifier?
**You don't modify `llama.cpp` at all!** Instead, `gguf.go:encode()` builds a **100% legal, standard 1-layer Llama Transformer** whose weights are carefully engineered so that standard Transformer matrix math computes our exact word-vote average and outputs the entire winning Go program as **one single token**, followed immediately by **`[EOS]` (stop)**!

Let's walk through **`gguf.go` lines 28–178** line by line!

### Step 4A: Constants (`gguf.go`, lines 28–64)

```go
const (
	alignment = 32  // every tensor block starts on a multiple of 32 bytes

	// GGUF metadata type tags (official GGUF v3 specification)
	typeUint32  = 4
	typeInt32   = 5
	typeFloat32 = 6
	typeBool    = 7
	typeString  = 8
	typeArray   = 9

	// Token types understood by llama.cpp's tokenizer
	tokenNormal  = 1
	tokenUnknown = 2
	tokenControl = 3

	// Special token IDs (0..5)
	tokPad, tokUnk, tokBos, tokSep, tokEos, tokMask = 0, 1, 2, 3, 4, 5
	numSpecial                                      = 6

	wordMark = "\u2581" // "▁" (Lower One Eighth Block) — BERT/SentencePiece word start marker

	unknownText = "// I don't know how to write that yet.\n// Add an example function with labels to examples/functions.go, then train again.\n"

	chatTemplate = `{% for message in messages %}{% if loop.last %}{{ message['content'] }}{% endif %}{% endfor %}`

	// Output head amplifiers ("megaphones" at the cash register)
	gain        = 1e5       //   100,000
	programBase = 2 * gain  //   200,000  (lifts all programs above words & [EOS])
	afterAnswer = 10 * gain // 1,000,000  (slams programs down right after answering!)
	unknownBy   = 10        //        10  (tie-breaker lead for unknownText when scores = 0)
)
```

### Step 4B: Designing the 32-Slot Bento Lunchbox (`gguf.go`, lines 66–71)

```go
func encode(m *matcher, c *code) []byte {
	nc, nv := m.classes, len(m.vocab) // nc = 12 functions, nv = 118 words

	// Embedding layout: word weights, then scores, then two helpers.
	dim := (2*nc + 2 + 7) / 8 * 8     // (2*12 + 2 + 7)/8 * 8 = 33/8 * 8 = 4 * 8 = 32
	score, flag, fill := nc, 2*nc, 2*nc+1 // score = 12, flag = 24, fill = 25
```

Every token in a Transformer carries a list of numbers called an **embedding vector** of length `dim`.
Why `(2*nc + 2 + 7) / 8 * 8`?
- We need `nc` (`12`) slots for word weights + `nc` (`12`) slots for averaged scores + `2` helper slots (`flag` and `fill`) = `26` slots minimum.
- Integer math `(26 + 7) / 8 * 8 = 33 / 8 * 8 = 4 * 8 = 32` rounds up to the next multiple of `8` (many hardware SIMD routines and RoPE implementations in `llama.cpp` prefer even/multiple-of-8 dimensions).

Think of every token's 32-number vector as a **32-Slot School Bento Lunchbox**:

```text
Slot:   [ 0  1  2  3  4  5  6  7  8  9 10 11 | 12 13 14 15 16 17 18 19 20 21 22 23 |  24  |  25  | 26..31 ]
        |<--------- 12 Word Weights -------->|<------- 12 Averaged Scores -------->| flag | fill | unused |
        |   (scaled weights for classes 0..11)|   (filled by Attention -> toScore)  | STOP |sandbg| (zeros)|
```

### Step 4C: Building the 137-Item Master Token Menu (`gguf.go`, lines 73–85)

```go
	tokens := []string{"[PAD]", "[UNK]", "[BOS]", "[SEP]", "[EOS]", "[MASK]"}
	types := []int32{tokenControl, tokenUnknown, tokenControl, tokenControl, tokenControl, tokenControl}
	for _, w := range m.vocab {
		tokens = append(tokens, wordMark+w)
	}
	for i := range c.examples {
		tokens = append(tokens, c.program([]int{i}))
	}
	tokens = append(tokens, unknownText)
	for len(types) < len(tokens) {
		types = append(types, tokenNormal)
	}
```

Look at all **137 tokens** in `code-model.gguf`:

| Token IDs | Count | Type Code | What They Are |
|---|---:|---:|---|
| `0..5` | 6 | `3` (except `1`=`2`) | Special control tokens: `[PAD]`, `[UNK]`, `[BOS]`, `[SEP]`, `[EOS]`, `[MASK]` |
| `6..123` | 118 | `1` (Normal) | Our 118 vocabulary words, each prefixed with `▁` (e.g., `6`=`▁say`, `7`=`▁hello`, `58`=`▁name`) |
| `124..135` | 12 | `1` (Normal) | **The 12 ENTIRE Go programs**, each stored as ONE giant token string! (`128` = complete `greetByName` Go program!) |
| `136` | 1 | `1` (Normal) | The `"// I don't know how to write that yet..."` fallback message as 1 token |

**Grocery Store Analogy:** Normal AI models build a sandwich one crumb at a time (hundreds of tiny tokens). Our model puts **12 pre-packaged boxed lunches** (`tokens[124..135]`) right onto the cash-register menu! Press **one button** (`128`), and the ENTIRE compiled-and-verified `greetByName` Go program pops out in a single step!

### Step 4D: The Ballast Sandbag Trick (`longest`, `half`, `scale`, `fill` — `gguf.go`, lines 87–132)

Here is a subtle problem any Llama Transformer creates:
**Llama runs `RMSNorm` (Root-Mean-Square Normalization) on EVERY token before Attention!**

`RMSNorm` works like a **strict grocery produce scale** that forces every bag of numbers to have average squared value `1.0`:

```text
RMS(v) = √( (v_0² + v_1² + ... + v_31²) / 32  +  0.00001 )
RMSNorm(v) = v / RMS(v)
```

**THE DANGER:** Suppose the word `"name"` has big weights (`RMS = 1.67`) and the word `"for"` has smaller weights (`RMS = 0.62`). If we put them raw into Llama, `RMSNorm` would **shrink `"name"` and blow up `"for"` by nearly 3×**, completely ruining our trained word votes!

**THE GENIUS FIX (lines 88–132):** Make EVERY SINGLE TOKEN'S lunchbox have the **EXACT SAME total squared weight `∑ e_i² = dim = 32.0`** by adding a harmless **sandbag** into Slot `25` (`fill`)!

Let's read the exact code:

```go
	// Step 1 (lines 88-100): Shrink weights so NO word uses more than half of dim (16.0)
	longest := 0.0
	for w := 0; w < nv; w++ {
		sq := 0.0
		for cl := 0; cl < nc; cl++ {
			sq += sqr(m.weights[cl*nv+w])
		}
		longest = math.Max(longest, math.Sqrt(sq))
	}
	half := math.Sqrt(float64(dim) / 2)   // √(32 / 2) = √16 = 4.000000 EXACTLY!
	scale := float32(1)
	if longest > 0 {
		scale = float32(half / longest)   // 4.0 / 9.474240 = 0.42219746
	}
```

Check those real numbers from `code-model.gguf`:
- The word with the biggest weight vector across all 118 words is **`"name"`** (vocab index `52`, token `58`) with Euclidean length `longest = 9.474240`.
- `half = √(32 / 2) = √16 = 4.0` (exact whole number!).
- `scale = 4.0 / 9.474240 = 0.42219746`.
- Multiplying EVERY word's 12 weights by `scale` shrinks `"name"`'s length from `9.474240` down to **`4.0`** (so its squared sum `used = 4.0² = 16.0`, which is half of `32.0`), and EVERY other word uses `used ≤ 16.0`!

Now watch how **`embd`** (`token_embd.weight`) and **`head`** (`output.weight`) get filled for all 137 tokens (`lines 104–132`):

```go
	embd := make([]float32, len(tokens)*dim)
	head := make([]float32, len(tokens)*dim)
	firstProgram := numSpecial + nv // 6 + 118 = 124
	for t := range tokens {
		e, h := embd[t*dim:(t+1)*dim], head[t*dim:(t+1)*dim]
		used := 0.0
		switch {
		case t == tokEos:                  // Token 4 ([EOS])
			h[flag] = gain                 // Cash register: +100,000 × flag!
		case t >= firstProgram:            // Tokens 124..136 (12 programs + unknownText)
			e[flag] = float32(half)        // Lunchbox carries flag = 4.0!
			used = sqr(e[flag])            // used = 4.0² = 16.0
			h[fill] = programBase          // Cash register: +200,000 × fill
			h[flag] = -afterAnswer         // Cash register: -1,000,000 × flag (instant off-switch!)
			if cl := t - firstProgram; cl < nc {
				h[score+cl] = gain         // Real program cl: +100,000 × its averaged score!
			} else {
				h[fill] += float32(unknownBy / half) // unknownText: +2.5 extra × fill!
			}
		case t >= numSpecial:              // Tokens 6..123 (the 118 vocabulary words)
			for cl := 0; cl < nc; cl++ {
				e[cl] = scale * m.weights[cl*nv+t-numSpecial]
				used += sqr(e[cl])
			}
		}
		e[fill] = float32(math.Sqrt(float64(dim) - used)) // Sandbag ballast!
	}
```

**Verify the Sandbag Math (`e[fill] = √(32 - used)`) on every type of token:**

| Token Type | What's in `embd` (`e`) | `used` | `e[fill]` (Slot 25) | Total `∑ e_i²` | `RMS(e)` |
|---|---|---:|---:|---:|---:|
| `[PAD]`, `[UNK]`, `[BOS]`, `[SEP]`, `[EOS]`, `[MASK]` (`0..5`) | All zeros in `0..24` | `0.0` | `√32 = 5.6569` | **`32.0`** | **`1.0000`** |
| Word `"name"` (`58`) | Scaled weights in `0..11` (`e[4] = +3.8061`) | `16.0` | `√(32-16) = 4.0000` | **`32.0`** | **`1.0000`** |
| Word `"hello"` (`7`) | Scaled weights in `0..11` (`e[0] = +2.9764`) | `10.33` | `√(32-10.33) = 4.6551` | **`32.0`** | **`1.0000`** |
| Program `124..136` | `e[flag=24] = 4.0` | `16.0` | `√(32-16) = 4.0000` | **`32.0`** | **`1.0000`** |

**EVERY SINGLE TOKEN IN THE UNIVERSE NOW HAS `RMS(e) = 1.0000`!**
When `llama.cpp`'s produce scale (`blk.0.attn_norm`) weighs any token, it divides by `√(32/32 + 0.00001) = 1.000005` — **practically dividing by 1!** Not a single word weight gets distorted!

### Step 4E: Building All 12 Llama Tensors (`gguf.go`, lines 134–165)

A standard 1-layer Llama model expects **12 named tensors** (grids of numbers). Look how cleanly `gguf.go` wires each one:

```go
	ones := make([]float32, dim)        // [1, 1, ..., 1]
	identity := make([]float32, dim*dim)// 1s on main diagonal, 0s everywhere else
	toScore := make([]float32, dim*dim) // 1s at row (12+cl), col cl
	for i := range ones {
		ones[i] = 1
		identity[i*dim+i] = 1
	}
	for cl := 0; cl < nc; cl++ {
		toScore[(score+cl)*dim+cl] = 1
	}
	zeros := make([]float32, dim*dim)   // all 0s
```

Here is the complete blueprint of all **12 tensors** inside `code-model.gguf`:

| # | Tensor Name | Dimensions | Contents | What It Does in `llama.cpp` (Grocery Store Role) |
|---:|---|---|---|---|
| 0 | `token_embd.weight` | `[32, 137]` | `embd` | **Lunchbox Shelf**: looks up each token's 32-slot lunchbox |
| 1 | `blk.0.attn_norm.weight` | `[32]` | `ones` | **Produce Scale #1**: RMSNorm × `1` (leaves our `RMS=1` lunchboxes untouched!) |
| 2 | `blk.0.attn_q.weight` | `[32, 32]` | `zeros` | **Query = 0**: nobody asks for favorites! |
| 3 | `blk.0.attn_k.weight` | `[32, 32]` | `zeros` | **Key = 0**: every word looks equally important (`Q·K = 0`, softmax = `1/T`)! |
| 4 | `blk.0.attn_v.weight` | `[32, 32]` | `identity` | **Value = Pass-Through**: sends every lunchbox straight into the averager unchanged! |
| 5 | `blk.0.attn_output.weight` | `[32, 32]` | `toScore` | **Conveyor Diverter Arm**: moves averaged weights from slots `0..11` into Result Tray `12..23`! |
| 6 | `blk.0.ffn_norm.weight` | `[32]` | `ones` | **Produce Scale #2** (before the closed side-aisle) |
| 7 | `blk.0.ffn_gate.weight` | `[32, 32]` | `zeros` | **Closed Side-Aisle Gate** (`0`) |
| 8 | `blk.0.ffn_up.weight` | `[32, 32]` | `zeros` | **Closed Side-Aisle Up** (`0`) |
| 9 | `blk.0.ffn_down.weight` | `[32, 32]` | `zeros` | **Closed Side-Aisle Down** (`0` -> FFN adds `0` to residual!) |
| 10 | `output_norm.weight` | `[32]` | `ones` | **Produce Scale #3**: scales final lunchbox by one shared constant `1 / rms(h2)` |
| 11 | `output.weight` | `[32, 137]` | `head` | **Cash Register Scanner**: computes score ("logit") for all 137 buttons! |

---

## 7. Part 5: Packing & Unpacking the Exact GGUF Binary Crate (`gguf.go` Part B)

**GGUF** stands for **GGML Universal File Format** (version 3). It is the standard single-file crate format used by `llama.cpp`, `Ollama`, LM Studio, and dozens of other local AI runners.

Everything goes into **one binary file** (`code-model.gguf`, exactly **80,512 bytes**) arranged into 5 clean sections:

```text
Byte Offset        Size           Section
-----------------  -------------  --------------------------------------------------
0     ..    23         24 bytes   1. GGUF HEADER ("GGUF", version 3, 12 tensors, 31 KVs)
24    .. 15674     15,651 bytes   2. METADATA MANIFEST (31 Key-Value pairs)
15675 .. 16363        689 bytes   3. TENSOR SHELF MAP (12 Tensor Info headers)
16364 .. 16383         20 bytes   4. FOAM ALIGNMENT PADDING (20 zero bytes -> 16,384)
16384 .. 80511     64,128 bytes   5. RAW FLOAT32 TENSOR TRAYS (16,032 float32 numbers)
-----------------  -------------  --------------------------------------------------
TOTAL:             80,512 bytes   (16,384 + 64,128 = 80,512 bytes exactly!)
```

### Section 1: The 24-Byte Crate Header (`gguf.go`, lines 180–186)

```go
	w := &writer{}
	w.WriteString("GGUF")
	w.num(uint32(3))
	w.num(uint64(len(tensors)))
	countAt := w.Len()
	w.num(uint64(0)) // metadata count placeholder — patched on line 219 once all KVs are written!
```

Here are the **ACTUAL FIRST 64 BYTES** of `code-model.gguf` on disk, decoded byte-by-byte:

```text
Offset   Hex Bytes                                         Meaning
-------  ------------------------------------------------  ------------------------------------
0x0000:  47 47 55 46                                       ASCII "GGUF" (Magic Signature)
0x0004:  03 00 00 00                                       uint32 = 3 (GGUF Version 3, Little-Endian)
0x0008:  0c 00 00 00 00 00 00 00                           uint64 = 12 (0x0c = 12 Tensors)
0x0010:  1f 00 00 00 00 00 00 00                           uint64 = 31 (0x1f = 31 Metadata KVs)
0x0018:  14 00 00 00 00 00 00 00                           uint64 = 20 (Key #0 string length)
0x0020:  67 65 6e 65 72 61 6c 2e 61 72 63 68 69 74 65 63   "general.architec"
0x0030:  74 75 72 65                                       "ture" (end of key string)
0x0034:  08 00 00 00                                       uint32 = 8 (typeString)
0x0038:  05 00 00 00 00 00 00 00                           uint64 = 5 (Value string length)
0x0040:  6c 6c 61 6d 61                                    "llama"
```

**What is Little-Endian (`binary.LittleEndian`, `gguf.go:243`)?**
When storing multi-byte integers like `3` (`0x00000003`), the smallest byte (`03`) is written first (`03 00 00 00`), just like writing "3 ones, 0 tens, 0 hundreds". Modern Intel, AMD, and Apple Silicon CPUs read little-endian natively without swapping a single byte!

### Section 2: All 31 Metadata Key-Value Pairs (`gguf.go`, lines 188–219)

Each KV pair is written by `w.kv(key, value)` (`lines 257–289`):
`[uint64 key_len][key_utf8_bytes][uint32 type_code][value_bytes]`.
For arrays (`typeArray = 9`), it writes `[uint32 elem_type][uint64 count][elements...]`.
On line `219`, `binary.LittleEndian.PutUint64(w.Bytes()[countAt:], uint64(w.kvs))` goes back and fills in `31` into bytes `16..23`!

Here are **all 31 KV entries** in `code-model.gguf` and who reads them:

| # | Key | Type | Exact Value in `code-model.gguf` | Who Uses It |
|---:|---|---|---|---|
| 0 | `general.architecture` | string | `"llama"` | `llama.cpp` (selects Llama Transformer graph) |
| 1 | `general.name` | string | `"txt2gguf code writer"` | `llama.cpp` / `ollama` (display name) |
| 2 | `codegen.functions` | `[]string` (12) | `["sayHello", "countToTen", ...]` | `codegen` (function names) |
| 3 | `codegen.parts` | `[]string` (12) | `["3", "4", "5", "6", "7 0 1", ...]` | `codegen` (decl # + helper #s) |
| 4 | `codegen.imports` | `[]string` (12) | `["\"fmt\"", ..., "\"bufio\"\n\"fmt\"..."]` | `codegen` (per-function imports) |
| 5 | `codegen.declarations` | `[]string` (15) | All 15 formatted Go declarations | `codegen` (rebuilds multi-function programs) |
| 6 | `codegen.word_count` | `uint32` | `118` | `codegen` (how many tokens are words) |
| 7 | `codegen.scale` | `float32` | `0.42219746` | `codegen` (undoes scaling when reading back) |
| 8 | `general.file_type` | `uint32` | `0` (all `F32`) | `llama.cpp` (unquantized 32-bit floats) |
| 9 | `general.alignment` | `uint32` | `32` | `llama.cpp` (32-byte pallet spacers) |
| 10 | `llama.context_length` | `uint32` | `4096` | `llama.cpp` (max prompt + output tokens) |
| 11 | `llama.embedding_length` | `uint32` | `32` | `llama.cpp` (`dim = 32` lunchbox slots) |
| 12 | `llama.feed_forward_length` | `uint32` | `32` | `llama.cpp` (FFN hidden width) |
| 13 | `llama.block_count` | `uint32` | `1` | `llama.cpp` (1 Transformer layer: `blk.0`) |
| 14 | `llama.attention.head_count` | `uint32` | `1` | `llama.cpp` (1 attention head) |
| 15 | `llama.attention.head_count_kv` | `uint32` | `1` | `llama.cpp` (1 key/value head) |
| 16 | `llama.attention.layer_norm_rms_epsilon` | `float32` | `1e-5` (`0.00001`) | `llama.cpp` (prevents divide-by-zero in RMSNorm) |
| 17 | `llama.rope.dimension_count` | `uint32` | `32` | `llama.cpp` (RoPE rotation size) |
| 18 | `llama.vocab_size` | `uint32` | `137` | `llama.cpp` (total token menu size) |
| 19 | `tokenizer.ggml.model` | string | `"bert"` | `llama.cpp` (selects BERT WordPiece splitter) |
| 20 | `tokenizer.ggml.tokens` | `[]string` (137) | `["[PAD]", ..., "▁say", ..., <12 programs>, unknownText]` | `llama.cpp` & `codegen` |
| 21 | `tokenizer.ggml.token_type` | `[]int32` (137) | `[3, 2, 3, 3, 3, 3, 1, 1, ..., 1]` | `llama.cpp` (marks control/unknown/normal tokens) |
| 22 | `tokenizer.ggml.padding_token_id` | `uint32` | `0` | `llama.cpp` |
| 23 | `tokenizer.ggml.unknown_token_id` | `uint32` | `1` (`[UNK]`) | `llama.cpp` (unseen words map here!) |
| 24 | `tokenizer.ggml.bos_token_id` | `uint32` | `2` (`[BOS]`) | `llama.cpp` |
| 25 | `tokenizer.ggml.seperator_token_id` | `uint32` | `3` (`[SEP]`) | `llama.cpp` (note: intentionally spelled `seperator` to match `llama.cpp`!) |
| 26 | `tokenizer.ggml.eos_token_id` | `uint32` | `4` (`[EOS]`) | `llama.cpp` & `ollama` (STOP generating when seen!) |
| 27 | `tokenizer.ggml.mask_token_id` | `uint32` | `5` (`[MASK]`) | `llama.cpp` |
| 28 | `tokenizer.ggml.normalizer.lowercase` | `bool` | `true` | `llama.cpp` (matches `unicode.ToLower` in `matcher.go`!) |
| 29 | `tokenizer.ggml.normalizer.strip_accents` | `bool` | `false` | `llama.cpp` (matches `matcher.go`!) |
| 30 | `tokenizer.chat_template` | string | `{% for message in messages %}{% if loop.last %}{{ message['content'] }}{% endif %}{% endfor %}` | `ollama` & `llama cli` (keeps only newest chat message!) |

> **Neat Detail:** `llama.cpp` safely ignores any unknown keys like `codegen.functions` or `codegen.declarations`! So the exact same file doubles as BOTH a standard Llama AI model AND a multi-function recipe library for `codegen`!

### Sections 3, 4, & 5: Tensor Info Table, 32-Byte Padding, & Raw Data (`gguf.go`, lines 221–236)

```go
	offset := 0
	for _, t := range tensors {
		w.str(t.name)
		w.num(uint32(len(t.dims)))
		for _, d := range t.dims { // GGUF lists fastest-changing dimension first!
			w.num(uint64(d))
		}
		w.num(uint32(0)) // Tensor type 0 = GGML_TYPE_F32 (4-byte IEEE-754 float)
		w.num(uint64(offset))
		offset += alignUp(4 * len(t.data))
	}
	for _, t := range tensors {
		w.pad()
		w.num(t.data)
	}
	w.pad()
	return w.Bytes()
```

- **Why are dimensions listed as `[32, 137]` instead of `[137, 32]`?**
  GGUF follows GGML's convention: **fastest-changing dimension (`ne[0]`) first**. In memory, token `0`'s 32 floats sit side-by-side (`embd[0..31]`), then token `1`'s 32 floats (`embd[32..63]`), ..., up to token `136`. The inner index (`0..31`) moves fastest, so `ne[0] = 32`, `ne[1] = 137`!
- **Why 32-byte alignment padding (`w.pad()`, `alignUp(n) = (n + 31) / 32 * 32`)?**
  *Grocery Warehouse Analogy:* Forklifts (CPU AVX/NEON vector instructions and `mmap` memory mapping) pick up pallets 32 bytes at a time. Right after the Tensor Info Table ends at byte **`16,364`**, `w.pad()` inserts **`20` zero bytes** (`16,364..16,383`) so the first tensor starts cleanly at byte **`16,384`** (`512 × 32`)!

Here is the **exact byte map of all 12 tensors** in `code-model.gguf`:

| Tensor | Dims | Floats | Bytes (`× 4`) | Relative Offset | File Byte Offset |
|---|---|---:|---:|---:|---:|
| `token_embd.weight` | `[32, 137]` | 4,384 | 17,536 | `0` | `16,384` |
| `blk.0.attn_norm.weight` | `[32]` | 32 | 128 | `17,536` | `33,920` |
| `blk.0.attn_q.weight` | `[32, 32]` | 1,024 | 4,096 | `17,664` | `34,048` |
| `blk.0.attn_k.weight` | `[32, 32]` | 1,024 | 4,096 | `21,760` | `38,144` |
| `blk.0.attn_v.weight` | `[32, 32]` | 1,024 | 4,096 | `25,856` | `42,240` |
| `blk.0.attn_output.weight` | `[32, 32]` | 1,024 | 4,096 | `29,952` | `46,336` |
| `blk.0.ffn_norm.weight` | `[32]` | 32 | 128 | `34,048` | `50,432` |
| `blk.0.ffn_gate.weight` | `[32, 32]` | 1,024 | 4,096 | `34,176` | `50,560` |
| `blk.0.ffn_up.weight` | `[32, 32]` | 1,024 | 4,096 | `38,272` | `54,656` |
| `blk.0.ffn_down.weight` | `[32, 32]` | 1,024 | 4,096 | `42,368` | `58,752` |
| `output_norm.weight` | `[32]` | 32 | 128 | `46,464` | `62,848` |
| `output.weight` | `[32, 137]` | 4,384 | 17,536 | `46,592` | `62,976` |
| **Total Tensor Data** | — | **16,032** | **64,128** | — | Ends at **`80,512`** |

### Unpacking `code-model.gguf` Back Into Go (`readModel`, `gguf.go` lines 292–437)

When you run `codegen write`, `codegen run`, `codegen chat`, or `codegen score`, `readModel("code-model.gguf")` opens the crate back up:
1. **Lines 357–365**: Verifies the `"GGUF"` magic bytes and version `3`, then reads `nTensors` (`12`) and `nKV` (`31`).
2. **Lines 367–382**: Loops through all 31 KV pairs into `meta`, then scans the 12 tensor headers looking specifically for `"token_embd.weight"` to grab its offset (`0`) and `dim` (`32`).
3. **Lines 387–417**: Pulls out `codegen.functions`, `codegen.parts`, `codegen.imports`, `codegen.declarations`, `tokenizer.ggml.tokens`, `codegen.word_count`, and `codegen.scale`, reconstructing the `code` struct so `codegen` can generate single- OR multi-function Go programs!
4. **Lines 419–436**: Strips the leading `"▁"` off tokens `6..123` to rebuild `vocab`, seeks directly to `alignUp(header_end) + embdAt` (`byte 16,384`), reads `token_embd.weight`, and recovers the exact original trained weights by dividing out `scale`:
   ```go
   m.weights[cl*len(vocab)+w] = float32(float64(embd[(numSpecial+w)*dim+cl]) / scale)
   ```

---

## 8. Part 6: Step-by-Step From Prompt to Output in `llama.cpp` (Real Numbers!)

Now let's watch what happens INSIDE **`llama.cpp`** when you type:

```bash
llama cli -m code-model.gguf -p "ask for a name and say hello" -st
```

*(Or when `llama serve -m code-model.gguf` receives a request on its local server!)*

`llama.cpp` has NO IDEA this file started as a tiny Go word-voter. To `llama.cpp`, `code-model.gguf` is just a regular **1-layer Llama Transformer** with `vocab_size = 137`, `embedding_length = 32`, `head_count = 1`.

Let's follow our prompt **step by step through every single matrix multiplication**, using the **REAL verified numbers** from `code-model.gguf`!

---

### Walkthrough A: Normal Prompt — `"ask for a name and say hello"`

#### Step 1: BERT WordPiece Tokenization (The Checkout Barcode Scanner)
`llama.cpp` reads `tokenizer.ggml.model = "bert"` and `normalizer.lowercase = true`.
It splits `"ask for a name and say hello"` into 7 lowercase words, adds the `"▁"` word-start marker, and looks up each token ID in `tokenizer.ggml.tokens`:

```text
Prompt: "ask for a name and say hello"

Position:    0       1       2        3        4       5        6
Word:       "ask"   "for"   "a"     "name"   "and"   "say"   "hello"
Token str:  "▁ask"  "▁for"  "▁a"    "▁name"  "▁and"  "▁say"  "▁hello"
Token ID:    56      57      11       58       45       6        7
```
Sequence length `T = 7`. *(Note: if a runner prepends `[BOS]` = ID `2`, making `T = 8`, `[BOS]` has all zeros in slots `0..11`, so every class average simply gets divided by `8` instead of `7` — the winner is 100% identical! We'll show both numbers below.)*

#### Step 2: Embedding Lookup (`token_embd.weight`)
For each of the 7 token IDs, `llama.cpp` grabs its **32-slot Bento Lunchbox** row from `token_embd.weight`:
- Position 0 (`▁ask`, ID 56): `e[0..11]` = scaled weights of `"ask"`, `e[12..24] = 0`, `e[25] (fill) = 5.4155`. Sum of squares = **`32.0`**.
- ...
- Position 3 (`▁name`, ID 58): `e[4]` (`greetByName`) = **`+3.8061`**, `e[0]` (`sayHello`) = **`-0.6086`**, `e[25] (fill) = 4.0000`. Sum of squares = **`32.0`**.
- ...
- Position 6 (`▁hello`, ID 7, the LAST prompt token `x_last`): `e[0]` (`sayHello`) = `+2.9764`, `e[4]` (`greetByName`) = `+0.4855`, `e[25] (fill) = 4.6551`. Sum of squares = **`32.0`**.

#### Step 3: Pre-Attention RMSNorm (`blk.0.attn_norm.weight = ones`)
`llama.cpp` puts each of the 7 lunchboxes on **Produce Scale #1**:

```text
mean_square = (∑ e_i²) / 32 = 32.0 / 32 = 1.000000
rms         = √(1.000000 + 0.00001) = 1.000005
N[t]        = e[t] / 1.000005 × 1.0 ≈ e[t]   (UNCHANGED!)
```

Because of our `fill` sandbag trick, **not a single word's vote was distorted by RMSNorm!**

#### Step 4: Self-Attention (`attn_q = 0`, `attn_k = 0`, RoPE, Softmax, `attn_v = I`)
Inside a Llama Transformer's attention block, `llama.cpp` computes Queries (`Q`), Keys (`K`), and Values (`V`) for every position `t = 0..6`:

1. **Compute Q and K:**
   ```text
   Q[t] = attn_q × N[t] = 0 × N[t] = [0, 0, ..., 0]
   K[t] = attn_k × N[t] = 0 × N[t] = [0, 0, ..., 0]
   ```
2. **Apply RoPE (Rotary Positional Embedding):**
   RoPE rotates pairs of numbers in `Q` and `K` by an angle depending on position `t`.
   *Middle-School Geometry Check:* What happens when you rotate the point `(0, 0)` by ANY angle? **It stays `(0, 0)`!**
3. **Compute Attention Scores at the last position (`t = 6`) looking at all positions `0..6`:**
   ```text
   attention_score(6 -> j) = (Q[6] · K[j]) / √32 = 0 / 5.6569 = 0.0   for every j = 0..6!
   ```
4. **Apply Softmax to `[0, 0, 0, 0, 0, 0, 0]`:**
   ```text
   e^0 = 1.0 for every token -> sum = 7.0
   attention_weights = [ 1/7, 1/7, 1/7, 1/7, 1/7, 1/7, 1/7 ] = [ 0.1429, ..., 0.1429 ]
   ```
   **Every single word in the prompt gets an EXACTLY EQUAL `1/7` share of the microphone!**
5. **Compute Values `V` and Weighted Average:**
   Since `attn_v = identity`, `V[j] = I × N[j] = N[j]`.
   Multiplying each token's `V[j]` by `1/7` and adding them up produces the **exact arithmetic average** `avg_v` of all 7 lunchboxes!
   For slots `0..11`, that average is:
   ```text
   avg_v[cl] = (1/7) × scale × (sum of raw weights for class cl across all 7 words)
   ```
   - For `greetByName` (class `4`): `(1/7) × 0.422197 × (+17.1987) = +1.0373`
   - For `sayHello` (class `0`): `(1/7) × 0.422197 × (+4.5558) = +0.2748`
   - For `addTwoNumbers` (class `5`): `(1/7) × 0.422197 × (-1.9254) = -0.1161`

#### Step 5: Attention Output Projection (`blk.0.attn_output.weight = toScore`)
Now the **Conveyor Diverter Arm** (`toScore`) multiplies `avg_v`:
- Remember `toScore` has `1`s ONLY at `(row = 12 + cl, col = cl)` for `cl = 0..11`, and `0`s everywhere else!
- So `attn_out` copies `avg_v[0..11]` cleanly into the **Result Tray slots `12..23`**, and sets slots `0..11` and `24..31` to `0`!

```text
attn_out = [ 0..0 (slots 0..11) | +0.2748, -0.3915, ..., +1.0373, ... (slots 12..23) | 0 (flag) | 0 (fill) | 0..0 ]
```

#### Step 6: Residual Connection #1 (`h1 = x_last + attn_out`)
In a Transformer, the attention output is **added** to the last token's original lunchbox `x_last` (`▁hello`):
- Slots `0..11`: keep `▁hello`'s scaled weights (we won't even read these at the cash register!).
- Slots `12..23`: `0 + attn_out[12..23]` = **our 12 pure averaged class scores!**
- Slot `24` (`flag`): `0 + 0 = 0.0` (we haven't answered yet!).
- Slot `25` (`fill`): `4.6551 + 0 = 4.6551` (still big and positive!).

#### Step 7: Feed-Forward Network (Closed Side-Aisle) & Residual Connection #2
Next, Llama runs its SwiGLU Feed-Forward Network:
```text
ffn_out = ffn_down × ( SiLU(ffn_gate × norm(h1)) ⊙ (ffn_up × norm(h1)) )
        = 0 × ( SiLU(0) ⊙ 0 )
        = [0, 0, ..., 0]
```
Residual Connection #2 adds zero: `h2 = h1 + 0 = h1`! Our lunchbox comes out untouched!

#### Step 8: Final RMSNorm (`output_norm.weight = ones`)
Before the Cash Register, `llama.cpp` puts `h2` onto **Produce Scale #3**:
- Sum of squares of `h2`: `32.0` (from `x_last`) + `1.5486` (from the 12 averaged scores) = **`33.5486`**.
- `mean_square = 33.5486 / 32 = 1.048392`.
- `rms = √(1.048392 + 0.00001) = 1.023915`.
- Divide every slot of `h2` by **`1.023915`**:
  - `h_final[score 0]` (`sayHello`): `+0.2748 / 1.0239 = +0.26836`
  - `h_final[score 4]` (`greetByName`): `+1.0373 / 1.0239 = +1.01309`
  - `h_final[flag 24]` = **`0.000000`**
  - `h_final[fill 25]` = `4.6551 / 1.0239` = **`4.546348`**

#### Step 9: Cash Register Dot Product (`logits = output.weight · h_final`)
Now `llama.cpp` computes the score (**logit**) for every single one of the **137 buttons** by taking the dot product of that button's `head` row with `h_final`:

- **Buttons `0..3` & `5..123` (normal words & special tokens):** `head` row is all zeros -> **`logit = 0.00`**
- **Button `4` (`[EOS]`):** `head[flag] = +100,000` -> `100,000 × 0.0` = **`0.00`**
- **Button `124..135` (Real Program `cl`):**
  ```text
  logit(program cl) = (200,000 × h_final[fill])  -  (1,000,000 × h_final[flag])  +  (100,000 × h_final[score + cl])
  ```
  - **Button `128` (`greetByName`, `cl = 4`):**
    ```text
    200,000 × 4.546348 - 0 + 100,000 × (+1.01309) = 909,269.5 + 101,308.6 = 1,010,578.07   <-- WINNER!!
    ```
  - **Button `124` (`sayHello`, `cl = 0`):**
    ```text
    200,000 × 4.546348 - 0 + 100,000 × (+0.26836) = 909,269.5 +  26,835.8 =   936,105.36   (2nd place)
    ```
  - **Button `132` (`reverseText`, `cl = 8`):** `912,308.19` (3rd place)
  - **Button `130` (`printTimesTable`, `cl = 6`):** `909,760.83` (4th place)
- **Button `136` (`unknownText`):**
  ```text
  (200,000 + 2.5) × 4.546348 = 909,269.5 + 11.4 = 909,280.88   (5th place — crushed by 101,297 points!)
  ```

*(And if `[BOS]` was prepended so `T = 8`, the exact logits are `1,003,356.56` for `greetByName` vs `937,837.57` for `sayHello` — still a massive +65,519-point landslide!)*

#### Step 10: Pick the Winner (`temperature = 0` Greedy Argmax) & Print!
With `temperature = 0` (or even normal temperature, because `e^(1,010,578 - 936,105) = e^74,473` is astronomically larger than `1`!), `llama.cpp` picks **Token `128`** and immediately prints its string from `tokenizer.ggml.tokens[128]`:

```go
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

// keyboard reads what the user types.
var keyboard = bufio.NewReader(os.Stdin)

// ask prints a question and returns the line the user types. The program
// ends if there is nothing left to read.
func ask(question string) string {
	fmt.Print(question)
	line, err := keyboard.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(line)
}
```

#### Step 11: Forward Pass 2 — The Automatic Red Checkout Stop Switch!
An LLM normally keeps generating token after token until it predicts `[EOS]` (`token 4`) or hits its token limit. Watch how our model **instantly hits the brakes** on Pass 2:

1. `llama.cpp` appends the newly generated **Token `128`** to the sequence (now `T = 8`: `[56, 57, 11, 58, 45, 6, 7, 128]`).
2. Look at Token `128`'s lunchbox (`x_last`):
   - `e[flag = 24]` = **`4.0000`** (THE RED CHECKOUT DIVIDER BAR IS UP!)
   - `e[fill = 25]` = **`4.0000`**
3. After Attention + Residual + Final RMSNorm (`output_norm`):
   - `hf2[flag = 24]` = **`3.927878`**
   - `hf2[fill = 25]` = **`3.927878`**
4. Now the Cash Register scans all 137 buttons:
   - **Button `4` (`[EOS]`):**
     ```text
     logit([EOS]) = +100,000 × 3.927878 = +392,787.81    <-- WINNER BY OVER 392,000 POINTS!!
     ```
   - **Buttons `0..3` & `5..123` (all words):** `0.00`
   - **Button `128` (and every other program `124..136`):**
     ```text
     logit(prog 128) = (+200,000 × 3.9279) - (1,000,000 × 3.9279) + (100,000 × 0.892)
                     =  +785,576           -  3,927,878           +  89,128
                     = -3,053,174.05   (SLAMMED THREE MILLION POINTS BELOW ZERO!!)
     ```
5. `llama.cpp` picks **Token `4` (`[EOS]`)** and **STOPS IMMEDIATELY!** Total generated tokens: **1 program token + 1 stop token!**

---

### Walkthrough B: Mixed Known + Unknown Words — `"please add two numbers"`

What if the student uses a polite word (`"please"`) that never appeared in any training label?

1. **Tokenization:** `"please"` -> **`[UNK]` (ID `1`)**, `"add"` -> `70`, `"two"` -> `67`, `"numbers"` -> `26`.
2. **What does `[UNK]` carry in its lunchbox?**
   All zeros in slots `0..24`, and `fill = √32 = 5.6569`! So `[UNK]` adds **`0.0`** to every recipe's vote tally!
3. **Attention averages all 4 tokens** (`1/4` each instead of `1/3`). Every recipe's sum is multiplied by the exact same positive factor `1/4`, so the ranking NEVER changes:
   - **Token `129` (`addTwoNumbers`):** **`946,330.48`** -> **WINNER!**
   - Token `125` (`countToTen`): `842,023.54`
   - Token `136` (`unknownText`): `801,000.53`
4. Pass 2 sees `flag = 3.8893` -> **`[EOS]` wins with `+388,933.18`** -> stops!

---

### Walkthrough C: Total Nonsense — `"xyzzy plugh"` (Zero Known Words!)

What if the student types gibberish with ZERO known words?

1. **Tokenization:** `"xyzzy"` -> `[UNK]` (ID `1`), `"plugh"` -> `[UNK]` (ID `1`).
2. **Attention average:** Every token has `0` in slots `0..11`, so ALL 12 averaged class scores `h_final[score 0..11]` are **EXACTLY `0.00000`**!
3. Meanwhile `h_final[flag] = 0.0` and `h_final[fill] = 5.656826`.
4. **Cash Register Dot Product:**
   - **Every real program (`124..135`):**
     ```text
     200,000 × 5.656826 + 100,000 × 0.0 = 1,131,365.19   (12-way tie!)
     ```
   - **Button `136` (`unknownText`):** Remember `h[fill] = 200,000 + unknownBy/half = 200,000 + 10/4.0 = 200,002.5`!
     ```text
     200,002.5 × 5.656826 = 1,131,365.19 + 14.14 = 1,131,379.34   <-- WINS BY +14.14 POINTS!!
     ```
5. `llama.cpp` emits **Token `136`**:
   ```go
   // I don't know how to write that yet.
   // Add an example function with labels to examples/functions.go, then train again.
   ```
6. Pass 2 sees Token `136`'s `flag = 4.0` -> **`[EOS]` wins with `+399,998.00`** -> stops!

---

### Mathematical Proof: Why `codegen` and `llama.cpp` ALWAYS Agree 100%

Let `S_c` be the raw sum of trained weights for recipe `c` across the known words in a prompt.

- **In `codegen` (`matcher.go`):**
  ```text
  codegen_score(c) = A × S_c
  ```
  where `A = 1 / √k` is a strictly positive number that is the **same for all 12 recipes**.

- **In `llama.cpp` (Forward Pass 1):**
  ```text
  llama_logit(c) = B × S_c  +  C
  ```
  where:
  - `B = gain × scale / (T × rms(h2))` is a strictly positive number (**same for all 12 recipes**), and
  - `C = programBase × h_final[fill]` is a constant offset (**same for all 12 recipes**)!

**Middle-School Algebra Rule:** If you have 12 test scores (`S_0 .. S_11`), multiply EVERY score by the same positive number (`B`), and add the same bonus points (`C`) to everyone, **whoever had the highest score before STILL has the highest score after!**

And because of our **Zero-Sum Conservation rule** (`∑ S_c = 0`), whenever at least one known word exists, the highest `S_c` is strictly positive (`> 0`), so `B × S_best` easily beats the tiny `~14`-point bonus of `unknownText`! Whenever ZERO known words exist, every `S_c = 0`, so `unknownText` wins cleanly in `llama.cpp` — matching `errUnknown` in `codegen`!

---

## 9. Part 7: How Ollama Runs & Checks `code-model.gguf` (`Modelfile`, `ollama-setup.sh`, `ollama.go`)

If `llama.cpp` is the **engine inside the delivery truck**, then **Ollama** is the **entire neighborhood grocery store**: it manages a shelf of named models (`code-writer`), applies chat templates, hosts a local web counter on `http://localhost:11434`, and gives you a one-line `ollama run` command!

### Step 7A: The Operating Manual (`Modelfile`, lines 1–8)

```dockerfile
# Loads the code writer that train made from examples/functions.go.
# After training again, run "ollama create" again to pick up the changes.
FROM ./code-model.gguf

# Always pick the best-matching function (0 = no randomness).
PARAMETER temperature 0
# The model answers with one stored program and then stops, so a small limit is enough.
PARAMETER num_predict 8
```

- **Line 3 (`FROM ./code-model.gguf`)**: Tells Ollama *"Open this GGUF shipping crate and stock a copy of it in Ollama's local blob warehouse."* (Important: Ollama **copies** the file into its own storage — so whenever you retrain `code-model.gguf`, you MUST run `ollama create` again!)
- **Line 6 (`PARAMETER temperature 0`)**: Sets randomness to **zero** ("greedy argmax"). The cash register NEVER rolls dice — it strictly picks the single highest-logit button every time.
- **Line 8 (`PARAMETER num_predict 8`)**: Caps generation at 8 tokens max. Our model only needs **1 program token + 1 `[EOS]` token = 2 tokens total**, so `8` is plenty of safety margin!

### Step 7B: The Setup Script (`ollama-setup.sh`, lines 1–17)

```bash
go build -o codegen .
./codegen train
ollama create "$NAME" -f Modelfile
./codegen check-ollama "$NAME"
```

1. Builds `codegen` and runs `./codegen train` to produce a fresh `code-model.gguf`.
2. Runs `ollama create code-writer -f Modelfile` — Ollama hashes `code-model.gguf`, stores the blob, attaches `temperature 0` and `num_predict 8`, and registers the name `code-writer`.
3. Runs `./codegen check-ollama code-writer` to **prove mathematically and experimentally** that Ollama gives the EXACT same output as `codegen` on every single test case!

### Step 7C: Clearing the Checkout Belt Between Chat Turns (`chatTemplate`)

Look back at `gguf.go:56`:

```jinja
{% for message in messages %}{% if loop.last %}{{ message['content'] }}{% endif %}{% endfor %}
```

**Why is this one-line Jinja template SO important in Ollama?**
Suppose in `ollama run code-writer` you type:
- **Turn 1:** `count to ten` -> Ollama answers with `countToTen`.
- **Turn 2:** `what time is it`

Normally, Ollama sends the **entire chat history** (Turn 1 prompt + Turn 1 Go code + Turn 2 prompt) into `llama.cpp`. If that happened, Turn 1's words (`count`, `to`, `ten`) AND Turn 1's program token (`flag = 4.0`!) would get mixed into Turn 2's attention average!
This `chat_template` tells Ollama: **loop through all messages, ignore everything except `loop.last` (the newest user message), and send ONLY that text to `llama.cpp`!**
*Grocery Analogy:* Wiping the checkout conveyor belt completely clean before scanning the next customer's basket!

### Step 7D: Line-by-Line Walkthrough of `ollama.go` (lines 1–84)

`ollama.go` automates the end-to-end verification against a live Ollama server:

- **Line 15**: `const ollamaURL = "http://localhost:11434"` — Ollama's default local HTTP port.
- **`runCheckOllama()` (`lines 20–52`)**:
  1. Loads `code-model.gguf` locally with `readModel(modelPath)` (`line 21`).
  2. Reads all 40 test requests from `requests.txt` (`line 25`), AND appends a 41st nonsense test `request{text: "xyzzy plugh"}` (`line 29`) to verify the `unknownText` fallback!
  3. For each of the 41 requests (`lines 32–45`):
     - Computes `want`: what `codegen` locally predicts (`c.program([]int{class})`, or `unknownText` if `m.pick` returns `errUnknown`).
     - Calls `ask(url, name, r.text)` to get `got` from Ollama.
     - Compares `strings.TrimSpace(got) == strings.TrimSpace(want)`.
  4. Prints: `Ollama check: 41 of 41 answers from code-writer are identical to this program's`. If even 1 differs, it warns that Ollama's copy is stale and tells you to run `ollama create` again!
- **`ask()` (`lines 55–84`)**:
  1. Marshals a JSON request body (`lines 56–60`):
     ```json
     {
       "model": "code-writer",
       "stream": false,
       "messages": [{"role": "user", "content": "ask for a name and say hello"}]
     }
     ```
  2. Sends an HTTP `POST` to `http://localhost:11434/api/chat` (`line 65`, with a 5-minute timeout in case Ollama is loading the model for the first time).
  3. Parses the JSON reply (`{"message": {"content": "package main\n..."}}`) and returns `reply.Message.Content`.

---

## 10. Part 8: Running, Chatting, Chaining Functions, and Scoring (`main.go` & `requests.txt`)

Let's finish walking through the rest of **`main.go`** so no line of the codebase is left unexplained!

### Command Dispatcher (`main.go`, lines 44–70)
`run(args)` routes the 6 CLI subcommands:
- `train` -> `runTrain` (parse, verify, train, save `code-model.gguf`)
- `write "req" [...]` -> `runWrite(..., alsoRun=false)` (print Go code to stdout)
- `run "req" [...]` -> `runWrite(..., alsoRun=true)` (print, save to `generated/main.go`, execute with `go run`)
- `chat` -> `runChat` (interactive REPL loop)
- `score` -> `runScore` (grade on `requests.txt`)
- `check-ollama <name>` -> `runCheckOllama` (verify Ollama matches `codegen`)

### Single & Multi-Function Program Building (`pick` & `build`, `main.go` lines 131–163)
- **`m.pick(request)` (`lines 135–142`)**: Tokenizes `request` with `words()`, looks up known IDs with `lookup()`, returns `errUnknown` if `len(feats) == 0`, otherwise computes `probs(feats)` and returns `best(p)` (highest probability index) plus all 12 shares.
- **`build(m, c, requests, log)` (`lines 145–163`)**: Loops over EVERY request argument!
  - Finds both the winner (`class`) AND runner-up (`second`) so it can log:
    ```text
    "ask for a name and say hello" -> greetByName, 98% match (next closest: sayHello, 1%)
    ```
  - Collects every winning index into `steps` and calls `c.program(steps)`!
  - **Superpower:** Running:
    ```bash
    ./run.sh "ask for a name and say hello" "add two numbers" "what time is it"
    ```
    creates ONE Go program whose `func main()` calls `greetByName()`, `addTwoNumbers()`, and `showDateAndTime()` in order — sharing the single `keyboard` reader cleanly!

### Saving, Executing, & Interactive Chat (`saveAndRun`, `runChat`, `readLine`, `main.go` lines 183–247)
- **`saveAndRun(text)` (`lines 183–199`)**: Creates `generated/`, writes `generated/main.go`, and runs `go run generated/main.go` with `os.Stdin`, `os.Stdout`, and `os.Stderr` attached directly to your terminal so interactive functions like `ask("What is your name? ")` work live!
- **`readLine()` (`lines 234–247`)**: Notice a super-clever detail! Instead of using `bufio.Scanner`, `readLine()` reads **`os.Stdin` ONE BYTE AT A TIME (`buf := make([]byte, 1)`)**! Why? Because a buffered reader would pre-read ahead and accidentally swallow piped keystrokes meant for the child `go run generated/main.go` program!

### Comparing the 3 Ways to Run `code-model.gguf`

| Feature | `codegen` (`run.sh`) | `llama.cpp` (`llama cli` / `llama serve`) | `Ollama` (`ollama run` / `/api/chat`) |
|---|---|---|---|
| Reads `code-model.gguf`? | Yes (`readModel` in `gguf.go`) | Yes (native GGUF v3 loader) | Yes (imported via `Modelfile`) |
| Uses Transformer math? | No (direct word-vote + softmax) | Yes (1-layer Llama forward pass) | Yes (calls embedded `llama.cpp`) |
| Single-request answer | Identical Go program | Identical Go program | Identical Go program |
| All-unknown prompt | Friendly error message | Emits `unknownText` (Token 136) | Emits `unknownText` (Token 136) |
| Chaining multiple functions in 1 `main.go`? | **Yes!** (uses `codegen.*` metadata) | No (1 pre-baked program token) | No (1 pre-baked program token) |
| Auto-saves & runs `go run`? | **Yes!** (`run` & `chat` modes) | No (prints text only) | No (prints text only) |
| Local REST API for apps? | No | Yes (`llama serve`) | Yes (`http://localhost:11434/api/chat`) |

### Measuring Generalization on Unseen Requests (`runScore` & `requests.txt`, `main.go` lines 251–304)

`readRequests()` (`lines 254–277`) reads `requests.txt` (skipping blank lines, `#` comments, and optional UTF-8 BOM `\ufeff`), splitting each line on a `<TAB>` into `{expected_function, prompt_text}`.

When `./codegen score` runs on the 40 unseen test prompts in `requests.txt`, it scores **`37 of 40 (92%)`**. Looking closely at the **3 misses** teaches you the exact boundaries of a word-vote model:

| Missed Request in `requests.txt` | Expected | Model Picked | Why It Missed (Grocery Store Explanation) |
|---|---|---|---|
| `calculator that adds` | `addTwoNumbers` | `(don't know)` | None of `"calculator"`, `"that"`, `"adds"` ever appeared in any label! (Labels have `"add"` and `"adding"`, NOT `"adds"`!) |
| `flip a string around` | `reverseText` | `printTriangle` | `"flip"`, `"string"`, `"around"` are all unknown! Only `"a"` was in the catalog — and `"a"` happened to vote slightly highest for `printTriangle`! |
| `parrot program that repeats me` | `echoUntilQuit` | `showDateAndTime` | `"repeats"` ≠ `"repeat"`! Only `"program"` and `"me"` were known, and `"me"` appeared in `"tell me the date"`! |

*Lesson:* Because each exact word string is its own SKU barcode, `"add"` and `"adds"` are two completely different products to the scanner — which is why `README.md` advises giving each function 4–6 varied labels using the words people actually type!

---

## 11. Part 9: Complete Catalog of Every Algorithm & Formula Used

| # | Algorithm / Technique | File & Lines | Exact Formula / Rule | School & Grocery Analogy |
|---:|---|---|---|---|
| 1 | **Go AST Parsing & Formatting** | `code.go:49–149` | `format.Source` + `parser.ParseFile` | Recopying recipes cleanly & checking every rule |
| 2 | **DFS Transitive Dependency Graph Walk** | `code.go:153–196` | Stack `todo` + visited set `seen` | Following recipe utensil chains until every tool is packed |
| 3 | **Automated Compile & I/O Verification** | `check.go:24–105` | `go vet` + `go build` + timed stdin/stdout match | Cooking and taste-testing all 12 dishes before opening |
| 4 | **BERT WordPiece Pre-Tokenization** | `matcher.go:48–80` | Lowercase, split space, isolate punct/ASCII sym/CJK | Checkout barcode scanner chopping lists identically |
| 5 | **Bag-of-Words L2 Normalization** | `matcher.go:95, 136` | `x = 1 / √k` | Fair shopping-cart volume equalizer |
| 6 | **Numerically Stable Softmax** | `matcher.go:98–114` | `p_c = e^(z_c - hi) / ∑ e^(z_j - hi)` | Converting raw points to 100% pizza slices without overflow |
| 7 | **Linear Congruential Generator (LCG)** | `matcher.go:120–124` | `seed = (seed × 1664525 + 1013904223) mod 2^32` | Deterministic card shuffler (same seed = same model) |
| 8 | **Fisher-Yates Shuffle** | `matcher.go:130–133` | Backwards random swap `order[i] <-> order[j]` | Fair shuffling of the 53 flashcards every epoch |
| 9 | **SGD + Cross-Entropy + L2 Decay** | `matcher.go:134–147` | `w -= 0.5 × ((p - y) × x + 1e-4 × w)` | Adjusting vote clipboard after each flashcard + anti-hoarding tax |
| 10 | **Unit-RMS Ballast Embedding** | `gguf.go:88–132` | `scale = 4 / longest`; `e[fill] = √(32 - ∑ e_i²)` | Sandbag ballast so every lunchbox weighs `RMS = 1.0` |
| 11 | **1-Layer Llama Attention Averaging** | `gguf.go:134–165` | `Q=0, K=0, V=I, W_o=toScore, FFN=0` | Group project where everyone gets `1/T` voice, shifted to Result Tray |
| 12 | **Flag-Gated 1-Shot Output & `[EOS]` Stop** | `gguf.go:110–126` | `programBase=2e5`, `gain=1e5`, `afterAnswer=1e6`, `unknownBy/half=2.5` | Pre-packaged combo buttons + red checkout stop divider |
| 13 | **GGUF v3 Little-Endian Serialization** | `gguf.go:180–289` | Header + 31 KVs + 12 Tensor Infos + 32-byte pad + F32 | Sealed shipping crate with manifest & forklift pallet spacers |
| 14 | **Jinja Chat-Template Isolation** | `gguf.go:56`, `ollama.go` | Keep only `loop.last` message | Wiping the checkout belt clean between customers |

---

## 12. Part 10: Try It Yourself (Mini Lab)

Open a terminal inside `code-training` and try each stage live:

```bash
# 1. Verify Go, build codegen, and run all automated tests (main_test.go)
bash setup.sh

# 2. Parse, compile-check, train 200 epochs, pack code-model.gguf, and score requests.txt
bash train.sh

# 3. Generate, save (generated/main.go), and run a single-function program
bash run.sh "ask for a name and say hello"

# 4. Chain THREE functions into ONE Go program!
bash run.sh "ask for a name and say hello" "add two numbers" "what time is it"

# 5. Start interactive chat mode
bash run.sh

# 6. Run the EXACT SAME GGUF file directly in llama.cpp (if installed)
llama cli -m code-model.gguf -p "ask for a name and say hello" -st

# 7. Load code-model.gguf into Ollama and verify 41/41 exact matches (if Ollama is running)
bash ollama-setup.sh
ollama run code-writer "ask for a name and say hello"
```

### Bonus Challenge: Teach It Recipe #13!
1. Open `examples/functions.go` and add a brand-new `func rollDice()` (or `func squareNumber()`) with 5 `// label:` lines, an `// input:` line (if it uses `askNumber`), and an `// output:` line.
2. Run `bash train.sh` — watch `check.go` compile and taste-test all 13 recipes, `matcher.go` expand the clipboard to `13 × vocab`, and `gguf.go` repack a fresh `code-model.gguf`!
3. If using Ollama, re-run `ollama create code-writer -f Modelfile` so Ollama refreshes its warehouse copy, then test your new recipe!
