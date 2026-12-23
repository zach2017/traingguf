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
//	codegen score                        test the model on requests.txt
//	codegen check-ollama <ollama model>  compare an Ollama model's answers with this program's
//
// matcher.go picks the function, code.go writes the program, check.go proves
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
	savedProgram = "generated/main.go"
)

const usage = `usage:
  codegen train                        learn from ` + examplesFile + `, write ` + modelFile + `
  codegen write "request" [...]        print the program
  codegen run "request" [...]          print it, save it as ` + savedProgram + `, run it
  codegen chat                         ask for one program after another
  codegen score                        test the model on ` + requestsFile + `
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
		return runTrain(examplesFile, modelFile)
	case args[0] == "write" && len(rest) > 0:
		return runWrite(modelFile, rest, false)
	case args[0] == "run" && len(rest) > 0:
		return runWrite(modelFile, rest, true)
	case args[0] == "chat" && len(rest) == 0:
		return runChat(modelFile)
	case args[0] == "score" && len(rest) == 0:
		return runScore(modelFile, requestsFile)
	case args[0] == "check-ollama" && len(rest) == 1:
		return runCheckOllama(ollamaURL, rest[0], modelFile, requestsFile)
	}
	return errors.New(usage)
}

// ---------- train ----------

func runTrain(examplesPath, modelPath string) error {
	c, err := parseFile(examplesPath)
	if err != nil {
		return err
	}
	m, data := prepare(c)
	fmt.Printf("%d example functions, %d labels, %d different words\n", len(c.examples), len(data), len(m.vocab))
	if err := c.verify(os.Stdout); err != nil {
		return err
	}
	fmt.Println("every program compiles and passes its input/output check")

	m.train(data)
	wrong := 0
	for i, ex := range c.examples {
		for _, label := range ex.labels {
			if got, _, _ := m.pick(label); got != i {
				wrong++
				fmt.Printf("  confused: %q is a label of %s but picks %s\n", label, ex.name, c.examples[got].name)
			}
		}
	}
	fmt.Printf("training accuracy: %d of %d labels pick their own function\n", len(data)-wrong, len(data))

	if err := os.WriteFile(modelPath, encode(m, c), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", modelPath)
	return nil
}

// prepare builds an untrained matcher and its training data from the labels.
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

// ---------- write, run, chat ----------

var errUnknown = errors.New("none of its words appear in the labels")

// pick returns the function a request matches best and how sure the match is
// for every function.
func (m *matcher) pick(request string) (int, []float64, error) {
	feats := m.lookup(words(request))
	if len(feats) == 0 {
		return 0, nil, errUnknown
	}
	p := m.probs(feats)
	return best(p), p, nil
}

// build turns requests into one program, one function per request.
func build(m *matcher, c *code, requests []string, log io.Writer) (string, error) {
	var steps []int
	for _, request := range requests {
		class, p, err := m.pick(request)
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
		steps = append(steps, class)
	}
	return c.program(steps), nil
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
			return nil, fmt.Errorf("%s line %d: expected function name<TAB>request, got %q", path, n, line)
		}
		out = append(out, request{name, text})
	}
	if len(out) == 0 && sc.Err() == nil {
		return nil, fmt.Errorf("%s has no requests", path)
	}
	return out, sc.Err()
}

// runScore tests the model on requests it was not trained on.
func runScore(modelPath, requestsPath string) error {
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
		if class, _, err := m.pick(r.text); err == nil {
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
	return nil
}
