// codegen trains a small model that writes simple console programs in Go.
//
// It learns from examples/functions.go, where each example function carries
// "label:" lines: the requests that should produce it. Given a request, the
// model picks the best-matching function and adds it to a base main.
//
//	codegen train                        learn from the examples, write code-model.gguf
//	codegen write "request" [...]        print the program
//	codegen run "request" [...]          print it, save it as generated/main.go, run it
//	codegen chat                         ask for one program after another
//	codegen score                        test the model on requests.txt and new-code.txt
//	codegen words [word ...]             list the word families the model knows
//	codegen check-ollama <ollama model>  compare an Ollama model's answers with this program's
//
// matcher.go picks the function, families.go decides which spellings count
// as the same word, code.go writes the program, blanks.go fills in numbers
// and text from the request, writer.go writes new code for text in quotes
// (with numbers, and calls to helpers that take inputs), check.go proves
// the programs work, gguf.go stores it all in a file Ollama can load.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	examplesFile = "examples/functions.go"
	modelFile    = "code-model.gguf"
	requestsFile = "requests.txt"
	newCodeFile  = "new-code.txt"
	savedProgram = "generated/main.go"
)

const usage = `usage:
  codegen train                        learn from ` + examplesFile + `, write ` + modelFile + `
  codegen write "request" [...]        print the program
  codegen run "request" [...]          print it, save it as ` + savedProgram + `, run it
  codegen chat                         ask for one program after another
  codegen score                        test the model on ` + requestsFile + ` and ` + newCodeFile + `
  codegen words [word ...]             list the word families the model knows
  codegen check-ollama <ollama model>  compare an Ollama model's answers with this program's`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch rest := args[1:]; {
	case args[0] == "train" && len(rest) == 0:
		return runTrain(examplesFile, familiesFile, modelFile)
	case args[0] == "write" && len(rest) > 0:
		return runWrite(modelFile, rest, false)
	case args[0] == "run" && len(rest) > 0:
		return runWrite(modelFile, rest, true)
	case args[0] == "chat" && len(rest) == 0:
		return runChat(modelFile)
	case args[0] == "score" && len(rest) == 0:
		return runScore(modelFile, requestsFile, newCodeFile)
	case args[0] == "words":
		return runWords(modelFile, rest)
	case args[0] == "check-ollama" && len(rest) == 1:
		return runCheckOllama(ollamaURL, rest[0], modelFile, requestsFile)
	}
	return errors.New(usage)
}

// ---------- train ----------

func runTrain(examplesPath, familiesPath, modelPath string) error {
	c, err := parseFile(examplesPath)
	if err != nil {
		return err
	}
	families, err := readFamilies(familiesPath)
	if err != nil {
		return err
	}
	m, data := prepare(c, families)
	blanks := 0
	for _, ex := range c.examples {
		blanks += len(ex.blanks)
	}
	labels, pieces := len(data)+len(c.pieceData), len(c.examples)-c.funcs
	if pieces > 0 {
		fmt.Printf("%d example functions and %d pieces, %d labels, %d blanks\n", c.funcs, pieces, labels, blanks)
	} else {
		fmt.Printf("%d example functions, %d labels, %d blanks\n", c.funcs, labels, blanks)
	}
	fmt.Printf("%d word families, known in %d spellings\n", len(m.vocab), len(m.index))
	if err := c.verify(os.Stdout); err != nil {
		return err
	}
	fmt.Println("every program compiles and passes its input/output check")
	if blanks > 0 {
		fmt.Println("every function with blanks also runs with its smallest and largest values")
	}
	if pieces > 0 {
		fmt.Println("the pieces also run together in one main, each of them twice")
	}

	m.train(data)
	c.trainPieces()
	wrong := 0
	for i, ex := range c.examples {
		pick, own := m.choose, i
		if ex.piece {
			pick, own = c.choosePiece, i-c.funcs
		}
		for _, label := range ex.labels {
			if got, _, _ := pick(label); got != own {
				wrong++
				other := c.examples[got].name
				if ex.piece {
					other = c.examples[c.funcs+got].name
				}
				fmt.Printf("  confused: %q is a label of %s but picks %s\n", label, ex.name, other)
			}
		}
	}
	fmt.Printf("training accuracy: %d of %d labels pick their own example\n", labels-wrong, labels)

	if err := os.WriteFile(modelPath, encode(m, c), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", modelPath)
	return nil
}

// prepare builds the untrained matcher that chooses among the functions,
// and its training data. When the examples have pieces it also prepares the
// vote among the pieces and keeps it with the code. families holds the lines
// of the families file.
func prepare(c *code, families [][]string) (*matcher, []sample) {
	c.pieceVote, c.pieceData = nil, nil
	if c.funcs < len(c.examples) {
		c.pieceVote, c.pieceData = prepareVote(c.examples[c.funcs:], families, pieceWords)
	}
	return prepareVote(c.examples[:c.funcs], families, labelWords)
}

// prepareVote builds an untrained matcher over the given examples from their
// labels. It gets one row of points per word family, named after the family,
// and knows every spelling in it. wordsOf gives the words of a label that
// vote: joining words and text in quotes are left out, and for the pieces
// every number counts as the same word.
func prepareVote(examples []example, families [][]string, wordsOf func(string) []string) (*matcher, []sample) {
	seen := map[string]bool{}
	var written []string
	for _, ex := range examples {
		for _, label := range ex.labels {
			for _, w := range wordsOf(label) {
				if !seen[w] {
					seen[w] = true
					written = append(written, w)
				}
			}
		}
	}
	family := buildFamilies(families, written)
	seen = map[string]bool{}
	var vocab []string
	for _, w := range written {
		if name := family[w]; !seen[name] {
			seen[name] = true
			vocab = append(vocab, name)
		}
	}
	m := newMatcher(len(examples), vocab)
	m.useFamilies(family)
	var data []sample
	for i, ex := range examples {
		for _, label := range ex.labels {
			data = append(data, sample{i, m.lookup(wordsOf(label))})
		}
	}
	return m, data
}

// ---------- write, run, chat ----------

var errUnknown = errors.New("none of its words appear in the labels")

// pick returns the function a text matches best and how sure the match is
// for every function. This is the model's own choice: Ollama gives the same
// one for the same text.
func (m *matcher) pick(request string) (int, []float64, error) {
	return m.pickWords(words(request))
}

// pickWords is pick for a text that is already cut into words.
func (m *matcher) pickWords(ws []string) (int, []float64, error) {
	feats := m.lookup(ws)
	if len(feats) == 0 {
		return 0, nil, errUnknown
	}
	p := m.probs(feats)
	return best(p), p, nil
}

// choose is pick with text in quotes left out of the vote. Quoted words are
// something to print, not something to do.
func (m *matcher) choose(request string) (int, []float64, error) {
	_, rest := quotedIn(request)
	return m.pick(rest)
}

// build turns requests into one program. A request is either handed to the
// chooser, which picks one function and fills its blanks from the numbers
// and quoted text of the request, or to the writer, which writes new code
// from the texts in quotes.
func build(m *matcher, c *code, requests []string, log io.Writer) (string, error) {
	var steps []step
	values := map[int][]string{}
	for _, request := range requests {
		if c.wantsNewCode(m, request) {
			written, listed, err := c.newCode(request)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(log, "%q -> new code, one piece for each text: %s\n", request, strings.Join(listed, ", "))
			steps = append(steps, written...)
			continue
		}
		class, p, err := m.choose(request)
		if err != nil {
			return "", fmt.Errorf("I don't know how to write %q yet: %v. Add an example to %s and train again", request, err, examplesFile)
		}
		second := (class + 1) % len(p)
		for i := range p {
			if i != class && p[i] > p[second] {
				second = i
			}
		}
		fmt.Fprintf(log, "%q -> %s, %.0f%% match (next closest: %s, %.0f%%)\n",
			request, c.examples[class].name, 100*p[class], c.examples[second].name, 100*p[second])
		filled, note, err := c.fill(class, request)
		if err != nil {
			return "", err
		}
		if earlier, used := values[class]; used && strings.Join(earlier, "\n") != strings.Join(filled, "\n") {
			return "", fmt.Errorf("one program can use %s with one set of values, but %q asks for different ones", c.examples[class].name, request)
		}
		values[class] = filled
		if note != "" {
			fmt.Fprintln(log, "  "+note)
		}
		steps = append(steps, step{class, filled})
	}
	return c.write(steps), nil
}

func runWrite(modelPath string, requests []string, alsoRun bool) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	text, err := build(m, c, requests, os.Stderr)
	if err != nil {
		return err
	}
	fmt.Print(text)
	if !alsoRun {
		return nil
	}
	return saveAndRun(text)
}

// saveAndRun writes the program to generated/main.go and runs it with the
// keyboard and screen attached.
func saveAndRun(text string) error {
	path := filepath.FromSlash(savedProgram)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Printf("\n--- saved as %s; running it now ---\n", savedProgram)
	cmd := exec.Command("go", "run", path)
	cmd.Env = append(os.Environ(), "GOFLAGS=")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("running %s: %w", savedProgram, err)
	}
	return nil
}

func runChat(modelPath string) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	fmt.Println("Describe what the program should do, for example: ask for a name and say hello")
	fmt.Println(`For new code, put the text in double quotes, for example: say "Hi" 3 times`)
	fmt.Println("Press Enter on an empty line to quit.")
	for {
		fmt.Print("\n> ")
		request, ok := readLine()
		if !ok || request == "" {
			return nil
		}
		text, err := build(m, c, []string{request}, os.Stdout)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("\n%s\nRun it now? [Y/n] ", text)
		answer, ok := readLine()
		if !ok {
			return nil
		}
		if answer = strings.ToLower(answer); answer == "" || answer == "y" || answer == "yes" {
			if err := saveAndRun(text); err != nil {
				fmt.Println(err)
			}
		}
	}
}

// readLine reads one typed line a byte at a time. Reading ahead would take
// input meant for a program started from the chat.
func readLine() (string, bool) {
	var line []byte
	buf := make([]byte, 1)
	for {
		n, err := os.Stdin.Read(buf)
		if n == 1 && buf[0] == '\n' {
			return strings.TrimSpace(string(line)), true
		}
		line = append(line, buf[:n]...)
		if err != nil {
			return strings.TrimSpace(string(line)), len(line) > 0
		}
	}
}

// ---------- score ----------

type request struct{ function, text string }

// readRequests reads lines of: function name<TAB>request
func readRequests(path string) ([]request, error) {
	return readPairs(path, "function name")
}

// readPairs reads a test file: on each line what is expected, a tab, and
// the request. Lines that start with # are comments.
func readPairs(path, expected string) ([]request, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []request
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, text, ok := strings.Cut(line, "\t")
		if name, text = strings.TrimSpace(name), strings.TrimSpace(text); !ok || name == "" || text == "" {
			return nil, fmt.Errorf("%s line %d: expected %s<TAB>request, got %q", path, n, expected, line)
		}
		out = append(out, request{name, text})
	}
	if len(out) == 0 && sc.Err() == nil {
		return nil, fmt.Errorf("%s has no requests", path)
	}
	return out, sc.Err()
}

// runScore tests the model on requests it was not trained on: the chooser on
// the requests file and, when there is one, the writer on the new-code file.
func runScore(modelPath, requestsPath, newCodePath string) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	requests, err := readRequests(requestsPath)
	if err != nil {
		return err
	}
	correct := 0
	for _, r := range requests {
		got := "(don't know)"
		if class, _, err := m.choose(r.text); err == nil {
			got = c.examples[class].name
		}
		if got == r.function {
			correct++
			fmt.Printf("ok     %-18s %s\n", got, r.text)
		} else {
			fmt.Printf("WRONG  %-18s %s   (expected %s)\n", got, r.text, r.function)
		}
	}
	fmt.Printf("score: %d of %d requests get the expected function (%.0f%%)\n", correct, len(requests), 100*float64(correct)/float64(len(requests)))

	// The writer has its own test file: what should be written for requests
	// with text in quotes. It is optional.
	if _, err := os.Stat(newCodePath); c.pieceVote == nil || os.IsNotExist(err) {
		return nil
	}
	requests, err = readPairs(newCodePath, "pieces")
	if err != nil {
		return err
	}
	fmt.Println()
	correct = 0
	for _, r := range requests {
		// In the file the expected pieces are in the function field.
		if got := c.written(m, r.text); got == r.function {
			correct++
			fmt.Printf("ok     %s  ->  %s\n", r.text, got)
		} else {
			fmt.Printf("WRONG  %s  ->  %s   (expected %s)\n", r.text, got, r.function)
		}
	}
	fmt.Printf("new code: %d of %d requests get the expected pieces (%.0f%%)\n", correct, len(requests), 100*float64(correct)/float64(len(requests)))
	return nil
}
