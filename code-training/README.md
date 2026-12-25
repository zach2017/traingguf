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

**Upgrades.** Each one is explained below.

- [Word families](#word-families): "counting" counts as "count", and "flip" as "reverse". Small joining words such as "a" and "the" do not vote.
- [Blanks](#blanks-numbers-and-text-from-the-request): `"count to 20 from 5"` puts 5 and 20 into the counting function. The word in front of each number says where it goes.
- [New code](#new-code-for-text-in-quotes): `say "Hi" then ask "Your name?"` gives a program that is not stored anywhere. It is written from your texts, one line each.
- [Numbers in new code](#numbers-in-new-code): `say "Hi" 3 times` is written as `sayTimes("Hi", 3)`, a call to a helper function with two inputs. Both values come from your request. [Teach it a new line](#teach-it-a-new-line) shows how to add a line of your own, with training data only.

New to all of this? Open [`tutorial.html`](../tutorial.html) in the folder above. It explains code training for beginners, with live demos, a lab for tuning labels, and a quiz.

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
12 example functions and 7 pieces, 95 labels, 15 blanks
86 word families, known in 315 spellings
checking 40 programs: compiling...
checking 40 programs: running each with its input...
every program compiles and passes its input/output check
every function with blanks also runs with its smallest and largest values
the pieces also run together in one main, each of them twice
training accuracy: 95 of 95 labels pick their own example
wrote code-model.gguf
...
score: 96 of 96 requests get the expected function (100%)
...
new code: 67 of 68 requests get the expected pieces (99%)
```

1. Reads the functions and the pieces, with their labels and blanks, from `examples/functions.go`.
2. Groups the words of the labels into word families, using the spelling rules and `examples/families.txt`. Joining words are left out.
3. Builds the program for every function and every piece, compiles it, and runs it with its `input:` lines. Training stops if any program fails to compile, crashes, or does not print its `output:` lines.
4. Builds two more programs for each example that has blanks, one with every number at its smallest and one with every number at its largest, and runs those too.
5. Builds one program with all the pieces in one `main`, each of them twice, and runs it. That makes 40 programs from 19 examples.
6. Learns which word families point to which function, and, in a second small vote, which point to which piece.
7. Writes `code-model.gguf`.
8. Scores the model on `requests.txt`, a list of requests it was not trained on, and the writer on `new-code.txt`. One request in `new-code.txt` is left wrong on purpose: [Teach it a new line](#teach-it-a-new-line) uses it as an exercise.

On a 2-core machine with no graphics card it took about 12 seconds the first time and about 4 seconds after that.

## Using it

On Windows, use `run.bat` in place of `bash run.sh`.

```
bash run.sh "count to ten"                         # write the program, save it, run it
bash run.sh write "count to ten" > count.go        # only write the program
bash run.sh                                        # chat: describe a program, see it, run it
```

`run.sh` saves the program as `generated/main.go` before running it. It also shows which function matched and how sure the match is:

```
"count to ten" -> countUp, 100% match (next closest: countWords, 0%)
  blanks: 1 kept, 10 kept
```

### Blanks: numbers and text from the request

Three of the sample functions have blanks: values that a request can change.

```
bash run.sh "count to 20"
bash run.sh "count to 20 from 5"
bash run.sh "draw a triangle 8 rows tall"
bash run.sh write 'show a greeting "Good morning"'
```

The second line under the match shows what went where:

```
"count to 20 from 5" -> countUp, 94% match (next closest: countWords, 5%)
  blanks: 1 -> 5, 10 -> 20
```

The rules:

- A number goes in when it is written in digits. `20` works, `twenty` does not.
- **The word in front of a number says where it goes.** The labels of `countUp` say "count from 1 to 10", so the trainer knows that the first blank follows "from" and the second follows "to". "count to 20 from 5" and "count from 5 to 20" give the same program, and "count from 5" changes only the start.
- A number with no such word in front of it goes in from the back: it fills the last blank that is still free.
- Text goes in when it is inside double quotes and the function has a blank for text. Words inside the quotes are not used to choose the function.
- A request with more numbers than the function has blanks is refused. Guessing which ones you meant would give a wrong program without a warning.
- A number with a minus sign, a point or a comma in it, such as `-5`, `3.14` or `1,000`, is refused. A blank takes a whole number in digits, so the minus sign would be lost and the other two would arrive as two numbers.
- Every number blank has a smallest and a largest value. A number outside them is refused.
- A function with no blanks ignores numbers. "is 7 odd" still gives the program that asks for a number. If such a request has text in quotes, the program says that the text was not used.

```
$ bash run.sh write "count from 1 to 10 by 2"
error: countUp has 2 blanks for numbers, but the request has 3 numbers (1, 10, 2); leave only what should go into the program

$ bash run.sh write "triangle with 500 rows"
error: printTriangle takes a number from 1 to 40 where it has 5; 500 is outside that
```

The model only chooses the function. Filling a blank is ordinary program code that runs after the choice. That matters for [Ollama and llama.cpp](#use-it-in-ollama), which run the model file and nothing else.

### New code for text in quotes

Put texts in double quotes and say what to do with each one. The program then writes code that is not stored anywhere: one line in `main` for every text, in your order.

```
$ bash run.sh write 'say "Welcome to the quiz" then ask "What is your name?" then say "Nice to meet you," with the answer'
"say \"Welcome to the quiz\" then ask \"What is your name?\" then say \"Nice to meet you,\" with the answer" -> new code, one piece for each text: sayText "Welcome to the quiz", askText "What is your name?", sayAnswer "Nice to meet you,"
...
func main() {
	fmt.Println("Welcome to the quiz")
	answer = ask("What is your name?" + " ")
	fmt.Println("Nice to meet you,", answer)
}
...
```

The lines come from [pieces](#pieces) in the examples file. The sample has seven. The first three take a text and nothing else:

| Piece | What its line does | Words that choose it |
|---|---|---|
| `sayText` | Prints the text | say, print, show, display, write, tell, echo |
| `askText` | Asks the text as a question, waits for a typed line, and remembers it as the answer | ask, prompt, question |
| `sayAnswer` | Prints the text, followed by the last answer | say or print, together with "the answer" |
| `sayTextTimes` | Prints the text a number of times | a number and "times" |
| `sayTextCounted` | Prints the text a number of times, with the count in front of each line | "count" or "number each line", with a number and "times" |
| `sayTextNumber` | Prints the text, followed by a number | a number without "times" |
| `sayAnswerTimes` | Prints the text and the last answer, a number of times | "the answer", a number and "times" |

The last four also take a number. [Numbers in new code](#numbers-in-new-code) shows them.

How a request is read:

- **The words around a text choose its piece**, so the order of your words matters. In `ask "Name?" and say "Hi," with the answer`, "ask" belongs to the first text and "say ... with the answer" to the second.
- A text with no telling word of its own gets the same piece as the text before it: `print "Roses are red" and "Violets are blue"` prints both.
- Use "then", "and" or a comma between the texts. Words after a text count for that text up to the next one of those.
- "The answer" is always the last answer. To use two answers, say each one back right after its question: `ask "Name?" then say "Hello," with the answer then ask "Town?" then say "Nice place:" with the answer`.
- A text can be 60 characters long.
- Only your pieces can be written. A request for a line of code that no piece has, such as a sum, still needs a stored function.

When is new code written, and when is a function chosen? New code is written when the request has text in quotes, a word outside the quotes is a word of the pieces, and no word outside the quotes points to a stored function alone. A number never decides this. `reverse "hello"` goes to the chooser, because "reverse" belongs to `reverseText`:

```
"reverse \"hello\"" -> reverseText, 100% match (next closest: checkEvenOrOdd, 0%)
  the text in quotes was not used, because reverseText has no blank for text
```

New code and stored functions can share a program. Give them as separate requests:

```
bash run.sh 'say "Ready?"' "count to 3" 'say "Done"'
```

On Windows, quoting text inside a command is awkward. Start the chat with `run.bat` and type the request there.

### Numbers in new code

Put a number next to a text, and say what it is for. The number goes into the line that is written.

```
$ bash run.sh write 'say "Hi" 3 times'
"say \"Hi\" 3 times" -> new code, one piece for each text: sayTextTimes "Hi" 3
package main

import "fmt"

func main() {
	sayTimes("Hi", 3)
}

// sayTimes prints a text a number of times. It has two inputs: the text,
// and how many times to print it.
func sayTimes(text string, times int) {
	for count := 1; count <= times; count++ {
		fmt.Println(text)
	}
}
```

The line in `main` is the new code: a call with two inputs, and both come from your request. `sayTimes` is a helper from the training file. Its inputs are named in its brackets: `text string` is a text and `times int` is a whole number. The call hands it "Hi" and 3, in that order. The helper is added to the program because the new line calls it.

| Request | Written into `main` | The program prints |
|---|---|---|
| `say "Hi" 3 times` | `sayTimes("Hi", 3)` | Hi, three times |
| `count "sheep" 4 times` | `sayCounted("sheep", 4)` | 1 sheep, 2 sheep, 3 sheep, 4 sheep |
| `print "Total:" 5` | `fmt.Println("Total:", 5)` | Total: 5 |
| `ask "Your name?" then say "Hello," with the answer 2 times` | `answer = ask("Your name?" + " ")` and `sayTimes("Hello,"+" "+answer, 2)` | The question. After you type Ada: Hello, Ada, twice |

`sayCounted` uses the count in what it writes: its loop prints the count in front of the text. In the last row, the first input of `sayTimes` is put together from your text and the typed answer.

How a number is read:

- **A number belongs to the text it stands next to**, the same way the words do. `say "A" 2 times and "B" 5 times` writes `sayTimes("A", 2)` and `sayTimes("B", 5)`.
- A text that brings only a number of its own is written like the text before it, with its own number: `print "Total:" 5 and "Count:" 7` writes two lines of the same kind.
- A text with nothing of its own is written just like the text before it, number and all: `print "A" 3 times and "B"` prints both three times. In `say "A" and "B" 3 times`, "say" belongs to A and "3 times" to B, so A is printed once and B three times.
- To the vote among the pieces, every number is the same word. `3 times` and `50 times` choose the same piece, and the number then goes into that piece's blank.
- `1 time` is read like `1 times`.
- A number is a whole number in digits, from 0 up. A number written as a word is not read: `say "Hi" three times` keeps the piece's own 3, and the first line shows that as `sayTextTimes "Hi" (3 kept)`.

What is refused, here and for the stored functions:

```
$ bash run.sh write 'say "Hi" 2 3 times'
error: sayTextTimes takes 1 number, but the words around "Hi" have 2 (2, 3). Leave only the numbers for that text. If one is for a stored function, such as counting, ask for that in a request of its own

$ bash run.sh write 'print "Temp:" -5'
error: the request has the number -5, which cannot go into a program here: write whole numbers from 0 up, in digits only, such as 5 or 1000

$ bash run.sh write 'say "Hi" 5000 times'
error: sayTextTimes takes a number from 1 to 1000 where it has 3; 5000 is outside that
```

`-5`, `3.14` and `1,000` are refused because a blank takes digits only: the minus sign would be lost, and the other two would arrive as two numbers. A number for a piece that has no blank for one is refused too.

What it gets wrong without a message:

- The pieces are chosen by a word vote, like the functions, and a vote always picks the closest one. `ask "Name?" 3 times` writes `sayTimes("Name?", 3)`. It prints the question three times and asks nothing, because no piece asks three times. Read the first line: it names every piece.
- One word that only the stored functions know sends the whole request to the chooser. `repeat the text "Clap" 12 times` gets the times table, because of the word "text". [Teach it a new line](#teach-it-a-new-line) fixes that one with a single label.
- "twice" and "once" are not numbers to it.

### Looking up word families

```
bash run.sh words flipping times      # which family is each word in?
bash run.sh words                     # every family the model knows
```

```
reverse        backward backwarded backwarding backwards flip flipped flipping flips reversed reverses reversing
               used by: the functions
multiply       multiplication multiplicationed multiplicationing multiplications multiplied multiplies multiplying times
               used by: the functions and the pieces
```

Every spelling in a family shares the same points. See [Word families](#word-families) below for where they come from.

The second line says which vote uses the word: the one among the functions, the one among the [pieces](#pieces), or both. It explains where a request with text in quotes goes. A word that only the functions use keeps the request with the chooser, so no new code is written. "times" is listed under "multiply" because `families.txt` puts those words in one family. The pieces know it through that family too, from their labels with "3 times".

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
| `// blank:` | A number or a piece of text in the code that a request can change. Optional. |
| `// piece: yes` | Makes the example a piece for writing new code. Optional. See [Pieces](#pieces). |
| `// input:` | One line that training types into the program. Use one `input:` line per typed line. |
| `// output:` | Text the program must then print. Several `output:` lines must appear in that order. |
| The rest of the comment | Stays above the function in the programs. |

Rules for an example function:

- Write it as `func name()`, with nothing in the brackets and no result. `main` calls it that way.
- It asks the user for what it needs, using the base helpers.
- One label can only belong to one function.

A base helper is different. It has no labels, and it may have inputs in its brackets. A [piece](#pieces) can call it with values from a request.

Your editor may mark the functions as unused. That is expected: the trainer copies them into programs.

### Blank lines

```go
// countUp prints the whole numbers from a first number up to a last
// number, one per line.
//
// label: count from 1 to 10
// label: count to ten
// blank: 1
// blank: 10
// output: 1
// output: 10
func countUp() {
	for number := 1; number <= 10; number++ {
		fmt.Println(number)
	}
}
```

| Blank line | Meaning |
|---|---|
| `// blank: 10` | The number 10 in the code can be replaced by a number from 0 to 1000. |
| `// blank: 5 min 1 max 40` | The same, with your own smallest and largest number. `max` can be 1000000 at most. |
| `// blank: "Hello, world!"` | That text in the code can be replaced by quoted text of up to 60 characters. |

Rules for a blank:

- The value must be in the function's code exactly once. If the code needs it twice, put it in a variable.
- Write the function's own numbers into a label, as in "count from 1 to 10". The trainer learns from it which word stands in front of each blank, and uses that to place the numbers of a request.
- List the blanks in the order people say them. Numbers that have no telling word in front of them fill the blanks from the back.
- Mark a blank only where a value in a request can mean one thing. In "show the 5 times table up to 12", is 5 the table or the last row? That is why `printTimesTable` has no blank and asks for its number when it runs.
- Do not use a text blank as a `Printf` format. Training fills text blanks with a percent sign, quote marks and a backslash, and refuses the function if that breaks it.

Training runs each function with its blanks at both ends of their range, so a function that only works for its own value is caught. If `countUp` divided 100 by each number, for example, training would stop like this:

```
error: countUp with its blanks set to 0 and 0 stopped with an error (exit status 2). It printed:
panic: runtime error: integer divide by zero
```

That checks the two ends, not every number in between.

### Pieces

A piece is an example that is never handed back as a function. Its lines are written straight into `main`, once for every text in quotes.

```go
// askText asks a question, waits for the user to type a line, and remembers
// it as the answer.
//
// piece: yes
// label: ask "What is your name?"
// label: ask the user "What is your name?"
// label: prompt the user with "What is your name?"
// blank: "What is your name?"
// input: Ada
// output: What is your name?
func askText() {
	answer = ask("What is your name?" + " ")
}
```

Rules for a piece:

- It has exactly one blank for text. It can have blanks for numbers as well.
- Each label has a sample text in quotes where a request will carry its own. The words outside the quotes are what the piece learns from, so give each piece words the other pieces do not have.
- A piece with a number blank has its own number in every label, as in `say "Hello" 3 times`. To the vote among the pieces every number is the same word, so that one 3 stands for all numbers. A number in the label of a piece that has no number blank is refused.
- Its line can call a base helper and hand it the text and the number. Put anything that takes more than one line, such as a loop, into the helper.
- It must be able to run twice in a row in the same `main`. Set a variable that a helper declares (`answer = ...`) instead of making a new one (`answer := ...`). Training runs all the pieces together, each of them twice, and stops if that fails.
- The pieces have a small vote of their own, trained the same way as the chooser. `bash run.sh words` lists its words at the end.

You still need at least two ordinary functions, however many pieces there are.

A piece with a number, from the sample:

```go
// sayTextTimes prints a text a number of times. Its line is a call with two
// inputs, and both come from the request.
//
// piece: yes
// label: say "Hello" 3 times
// label: repeat "Hello" 3 times
// label: "Hello" 3 times
// blank: "Hello"
// blank: 3 min 1
// output: Hello
// output: Hello
// output: Hello
func sayTextTimes() {
	sayTimes("Hello", 3)
}
```

### Teach it a new line

The program has no rule for "3 times" or for "count". What a request can write is decided by the examples. To teach it a new kind of line, you add training data: a helper if the line needs one, a piece, and a few test requests. Here is a line of dashes under a text.

**1. Write the helper.** Put it with the other base helpers in `examples/functions.go`. Give it inputs in its brackets, a comment, and no `label:` lines.

```go
// sayUnderlined prints a text with a line of dashes under it.
func sayUnderlined(text string, width int) {
	fmt.Println(text)
	fmt.Println(strings.Repeat("-", width))
}
```

**2. Write the piece.** Its one line calls the helper with a sample text and a sample number. Mark both as blanks, and put both into every label.

```go
// sayTextUnderlined prints a text with a line of dashes under it.
//
// piece: yes
// label: underline "Hello" with 5 dashes
// label: print "Hello" with a line of 5 dashes
// blank: "Hello"
// blank: 5 min 1 max 60
// output: Hello
// output: -----
func sayTextUnderlined() {
	sayUnderlined("Hello", 5)
}
```

"underline" and "dashes" are words no other piece has. They are what will choose this piece.

**3. Write the tests.** Add requests to `new-code.txt`, in wording that is not in your labels. On the left are the pieces that should be written, with their values. Between the two parts is a tab.

```
sayTextUnderlined "Menu" 4	underline "Menu" with 4 dashes
sayTextUnderlined "Prices" 6	print "Prices" and under it a line of 6 dashes
```

**4. Train.** `bash train.sh` compiles the piece and runs it: as written, with its number at 1 and at 60, with awkward text, and together with all the other pieces. Then it prints the score.

```
12 example functions and 8 pieces, 97 labels, 17 blanks
...
ok     underline "Menu" with 4 dashes  ->  sayTextUnderlined "Menu" 4
ok     print "Prices" and under it a line of 6 dashes  ->  sayTextUnderlined "Prices" 6
```

**5. Use it.**

```
$ bash run.sh 'underline "Menu" with 4 dashes'
...
func main() {
	sayUnderlined("Menu", 4)
}
...
Menu
----
```

**An exercise: one label for a missed word.** The shipped `new-code.txt` has one request that goes wrong:

```
WRONG  repeat the text "Clap" 12 times  ->  (not new code: the stored function printTimesTable)   (expected sayTextTimes "Clap" 12)
new code: 67 of 68 requests get the expected pieces (99%)
```

"Not new code" means the request went to the chooser. Look the words up to see why:

```
$ bash run.sh words text
text           string strings texted texting texts
               used by: the functions
```

"text" is a word that only the stored functions use, so the request never reaches the writer. Teach the pieces that word. Add one label to `sayText`:

```go
// label: print the text "Hello"
```

Train again, and the score reads `new code: 68 of 68`. The new label is not a copy of the test request. It teaches the missing word in other words, which is what makes the fix carry over to requests you have not tested.

### Word families

The model matches whole words. Word families decide which spellings count as the same word. They come from two places.

**Word forms, made for you.** For every word in a label, the trainer adds the regular -s, -ed and -ing spellings, using the spelling rules from school:

| Rule | Example |
|---|---|
| Add the ending | count: counts, counted, counting |
| Drop the e | reverse: reversed, reversing |
| Double the last letter of a short word | flip: flipped, flipping |
| Change y to ie | copy: copies, copied |
| Add es after s, x, z, ch, sh and o | echo: echoes |

The rules have no dictionary. They also make words nobody uses, such as "helloed". Those cost a few hundred bytes each in the model file and do no harm. Forms are made from the word you wrote, so write the plain form in a label: from "count" you get "counting", but from "counting" you only get "countings". Words of one or two letters get no forms.

**Joining words do not vote.** These words are left out of the labels and of every request:

```
a an the of to and for in on it is me my i that this with at by from as be are then
```

They stand in the labels of most functions, so their votes say little, and sometimes they outvoted the word that mattered. "a calculator that adds" used to pick the hello function, because "a" is in the labels of nine of the twelve functions and in none of the labels for adding. A label needs at least one word that is not on this list.

**`examples/families.txt`, written by you.** One family per line. The first word names the family.

```
# Words that mean the same in requests for these examples
reverse flip backwards backward
quit stop exit

# "times" would be taken for a form of "time" (the clock). Here it means
# multiply, so it goes in that family.
multiply times multiplication

# "evening" would be taken for "even" + "ing". It stays on its own.
evening
```

- A word in the file is never moved by the spelling rules. The file always wins.
- A line with one word keeps that word on its own.
- A word can be in one family only.
- Lines that start with `#` are comments.

Two warnings. The spelling rules sometimes join words that only look alike, as the comments above show. Run `bash run.sh words` after training and read the list. And every word you add to a family is a new way to be wrong: with "flip" in the reverse family, "flip a coin" picks `reverseText` with a 100% match.

### The base main and helpers

Every program starts from the same base: `package main`, the imports the chosen functions need, and a `main` that calls them.

Declarations in `functions.go` that have no labels are the base helpers. A helper is added to a program only when a chosen function or piece uses it. A helper may have inputs: the values in its brackets, which the caller hands over. The sample has six:

| Helper | What it does |
|---|---|
| `keyboard` | One shared reader for typed input, so several functions can take turns reading |
| `ask(question)` | Prints a question and returns the typed line |
| `askNumber(question)` | Asks until the user types a whole number |
| `answer` | Holds the last line the user typed when a piece asked a question |
| `sayTimes(text, times)` | Prints a text a number of times |
| `sayCounted(text, times)` | Prints a text a number of times, with the count in front of each line |

### Adding a function

1. Edit `examples/functions.go` in your editor, or open `snippets.html` in a browser, add the function there, and export the file into the `examples` folder.
2. Run `bash train.sh`. It tells you if the function does not compile or fails its check.
3. Try it: `bash run.sh "your request"`.

## The snippets page

Open `snippets.html` by double-clicking it. Nothing is installed or uploaded. The page needs an internet connection for its styling.

- **Edit:** import `functions.go`, change labels, blanks, checks and code, add functions and pieces, export the file.
- **Word families:** edit, import and export `families.txt`, and look up which family a word is in and whether the functions, the pieces or both use it.
- **Try a request:** trains inside the page and shows the program you would get, with blanks filled in or new code written, including programs with several functions.
- **Check the labels:** lists labels that pick the wrong function.
- **How to label a function:** the labeling guide, with examples.

The page picks the same function as the Go program, fills blanks the same way and writes the same new code. It cannot compile Go, so only training proves that a new function works.

## Labeling in short

The model counts words. Each word in a label votes for that label's function.

- Write labels the way people ask: "ask for a name and say hello".
- Say it several ways, with the plain form of each word. The trainer adds "counts", "counted" and "counting" to "count". It does not know that "reverse" and "backwards" mean the same until a label or the families file says so.
- Small joining words such as "a", "the" and "to" do not vote, so they cannot set a function apart.
- Put a function's own numbers into a label ("count from 1 to 10"). That teaches which word comes before each blank.
- For a piece with a number, put the piece's own number into every label (`say "Hello" 3 times`), and give it a word the plain pieces do not have, such as "times".
- Put the word that sets the function apart, such as "sum" or "even", in most of its labels.
- Keep labels short, and give the functions a similar number of labels.
- Keep `requests.txt` and `new-code.txt` separate. When a test request fails, add a label that says it differently. Do not copy the test request.

The full guide is at the bottom of `snippets.html`.

## Measuring it

`requests.txt` holds requests that are not labels, each with the function it should get:

```
countWords	how many words are in a sentence
```

`bash train.sh` prints the score after training. `requests.txt` has 96 requests, in three groups: the first 40, then 24 that were written before word families and blanks were built, then 32 that wrap a request in small words the way people really ask ("please make me a program that adds two numbers").

| Model | First 40 | Next 24 | Last 32 | All 96 |
|---|---|---|---|---|
| Exact words only, as it was at first | 37 | 22 | 30 | 89 |
| With word forms | 38 | 24 | 29 | 91 |
| With word forms and `families.txt` | 40 | 24 | 31 | 95 |
| With joining words left out of the vote | 40 | 24 | 32 | 96 |

What the rows show:

- Word forms fixed four requests and broke two. One of the two: "show me the 5 times table" picked the clock function, because "times" looked like "time" with an s.
- `families.txt` fixed four requests and broke none. Its `multiply times` line fixed the times table, and its `reverse flip` line fixed "flip a string around".
- Leaving out the joining words fixed the last one, "a calculator that adds".

Read the 96 of 96 with care. The `families.txt` lines and the joining-word change were made after seeing requests fail, which is tuning to the test list. The labels and the test requests also have the same author. Requests that are not on the list still go wrong:

| Request | What happens | Why |
|---|---|---|
| flip a coin | Picks `reverseText`, 100% match | "flip" carries all the points of "reverse". There is no coin function to pick. |
| print the time 3 times | Picks `printTimesTable`, 78% match | "times" is in the multiply family. The vote does not see that "3 times" means: do it three times. |
| say hello and count to ten | Picks `countUp`, 76% match | One request gives one function. Give two requests instead. |

**Word pairs were tested and left out.** A common way to give a vote a sense of word order is to count pairs of neighbouring words, so that "times table" counts as one thing. Two ways were tried on the sample data: a bonus for every pair that a function's labels have, and pairs trained together with the single words. Both got 94 or 95 of the 96 test requests, where single words get 96. The request they lost: "multiplying a number by one through ten" moved from the times table to the counting function. On 50 other requests the pairs changed 1 to 6 answers, with one clear gain: "ask for a sentence" moved to the function that counts words.

The reason is the amount of data. The 53 labels of the functions hold 143 different pairs, and 129 of them appear once. Word order is used where it is safe instead: the word in front of a number, and the words around a text in quotes.

Your own requests are the real test. When one fails, add a label that says it differently, then run the whole list again: the second row of the first table shows how a fix can break something else.

### Measuring new code

`new-code.txt` does for the writer what `requests.txt` does for the chooser. Each line has the pieces a request should be written with, a tab, and the request:

```
sayTextTimes "Hi" 3	say "Hi" 3 times
askText "Your name?", sayAnswerTimes "Hello," 3	ask "Your name?" then say "Hello," with the answer 3 times
```

The left side is what `run.sh` prints after "one piece for each text:": each piece by name, followed by what goes into its blanks. `(3 kept)` stands for a number blank that keeps the example's own 3.

`bash train.sh` prints this score under the first one. The file has 68 requests, and 67 are written as it says. How those were made matters for what the number means:

| Requests | When they were written | Score |
|---|---|---|
| 44 | Before the four pieces with numbers existed. The labels were then tuned on them: one label was reworded and one was added. | 44 of 44 |
| 24 | At the same time. They were scored once at the end, and no label was changed for them. | 23 of 24 |

The 23 of 24 is the more honest number. The miss is `repeat the text "Clap" 12 times`, and it is still in the file: see the exercise in [Teach it a new line](#teach-it-a-new-line). Both sets have the same author as the labels, who knows how the vote works. Requests from other people will do worse. [Numbers in new code](#numbers-in-new-code) lists requests that go wrong.

## Use it in Ollama

```
bash ollama-setup.sh
ollama run code-writer "ask for a name and say hello"
```

The script trains, loads `code-model.gguf` into Ollama as `code-writer`, and checks that Ollama gives the same program as this one for every test request. The check compares the programs as the model stores them, before any blank is filled. To save a program to a file:

```
ollama run code-writer "count to ten" > count.go
go run count.go
```

By hand, after training: `ollama create code-writer -f Modelfile`. Run `ollama create` again after every retrain, because Ollama keeps its own copy of the file.

In Ollama, one message gives a program with one function. For several functions in one program, use `run.sh`.

**What Ollama does and does not do.** Word families are inside the model file: every spelling is one of its tokens, so Ollama knows "flipping" too, and joining words are simply not among its tokens. Two things are not done in Ollama:

- Blanks are not filled. The model's whole answer is one stored program, and it cannot write a new number into it. `ollama run code-writer "count to 20"` gives the counting function with its own numbers, 1 and 10.
- New code is not written. The model file holds the chooser only. `ollama run code-writer 'say "Hi"'` answers with a stored function, and the words inside the quotes take part in the vote.

For both, ask through `run.sh`.

## Use it in llama.cpp

```
llama cli -m code-model.gguf
```

Then type a request. For one answer and exit:

```
llama cli -m code-model.gguf -p "ask for a name and say hello" -st
```

To install llama.cpp and run it as a server, see [TUTORIAL.md](../TUTORIAL.md#step-4-load-it-in-llamacpp) in the folder above. The steps are the same for this model. With `llama serve -m code-model.gguf`, the model's name in requests is `code-model`.

As in Ollama, llama.cpp knows the word families. It does not fill blanks and does not write new code.

## In a team

- Review a change to `examples/functions.go` the way you review any code. It is ordinary Go.
- Review `examples/families.txt` the same way. A new family changes which function a word votes for.
- Let `bash train.sh` be the gate. It fails when a function does not compile or does not pass its check, and it prints the scores on `requests.txt` and `new-code.txt`.
- Keep `requests.txt` and `new-code.txt` out of the labels, and agree on the scores a change must keep.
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
| `has 2 blanks for numbers, but the request has 3 numbers` | Leave only the numbers that should go into the program, written in digits. |
| `takes a number from 1 to 40` | The number in the request is outside the blank's range. Change the request, or the blank's `min` and `max`. |
| `blank 10 is not in the function's code` | A `blank:` line must name a number or a text that the code uses. |
| `blank 1 is in the code 3 times` | Put the value in a variable so that it is written once. |
| `with its blanks set to ... stopped with an error` | The function breaks at the smallest or largest value of a blank. Fix the code, or narrow `min` and `max`. |
| `with its blanks filled in (line ...)` | A filled-in program does not compile. A common cause is a text blank used as a `Printf` format. |
| `is already on line` | A word is in `families.txt` twice. A word can be in one family only. |
| `has no word that votes` | The label is made of joining words and quoted text only. Add a word that says what the function does. |
| `is a piece, so it needs exactly one blank for text` | Give the piece one `blank:` line with text in double quotes. It can have `blank:` lines for numbers as well. |
| `has a number in it, but ... has no blank for a number` | A label of a piece has a number, and the piece has no place for one. Add a `blank:` line for the number, or take it out of the label. |
| `has no blank for a number, so it cannot use` | The request has a number next to a text, and the piece chosen for that text takes none. Leave the number out, or say what it is for, as in "3 times". |
| `takes 1 number, but the words around ... have 2` | Leave only the number that belongs to that text. Ask for a stored function, such as counting, in a request of its own. |
| `the request has the number -5, which cannot go into a program here` | Write whole numbers from 0 up, in digits only: no minus sign, no point and no comma. |
| `(not new code: the stored function ...)` in the score | A word outside the quotes is used by the functions only. `bash run.sh words` followed by the words of the request shows which one. Give a piece a label with that word. |
| `The pieces must work together in one main` | A piece cannot run twice in a row, usually because it makes a variable with `:=`. Set a variable that a helper declares. |
| `the text in quotes was not used` | The chosen function has no blank for text. To print or ask a text, start the request with a word such as "say" or "ask". |
| `one program can use ... with one set of values` | Two requests for the same function gave different numbers. Ask for it once. |
| `the Ollama model is out of date or was changed` | Run `ollama create code-writer -f Modelfile` again. |

## Files

| File | Purpose |
|---|---|
| `examples/functions.go` | The training data: example functions and pieces with labels and blanks, and the base helpers |
| `examples/families.txt` | Words that mean the same, one family per line |
| `requests.txt` | Requests the model is not trained on, for scoring |
| `new-code.txt` | Requests for new code, each with the pieces it should be written with, for scoring the writer |
| `main.go` | The commands: train, write, run, chat, score, words |
| `matcher.go` | Picks the function for a request |
| `families.go` | Word forms and word families: which spellings count as one word |
| `blanks.go` | Puts numbers and quoted text from a request into a function |
| `writer.go` | Writes new code: one piece for every text in quotes, with its numbers |
| `code.go` | Reads the examples and writes programs |
| `check.go` | Compiles and runs every program during training |
| `gguf.go` | Stores the model as a GGUF file that Ollama and llama.cpp can load |
| `ollama.go` | Compares Ollama's answers with this program's |
| `main_test.go`, `features_test.go` | Automated tests |
| `code-model.gguf` | The model trained from the sample functions |
| `Modelfile` | Loads `code-model.gguf` into Ollama |
| `snippets.html` | Browser page for editing functions, labels, blanks and word families, with the labeling guide |
| `TUTORIAL.md` | How full-size models learn to write code, and how this folder compares |
| `setup`, `train`, `run`, `ollama-setup` | `.sh` for Mac / Linux, `.bat` for Windows |
