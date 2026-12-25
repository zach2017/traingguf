package main

// Proving that the programs work: every example's program is compiled, then
// run with the example's input lines, and its output is compared with the
// example's output lines. A function with blanks is also compiled and run
// with every number at its smallest and at its largest, and with awkward
// text, so a filled-in program is not a leap of faith. The pieces are also
// run together in one main, each of them twice, because that is how the
// writer uses them.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// How long one program may run when it is checked.
var checkTimeout = 10 * time.Second

func (c *code) verify(log io.Writer) error {
	if _, err := exec.LookPath("go"); err != nil {
		return errors.New("the go command was not found, so the examples can't be compiled and run; run setup first")
	}
	dir, err := os.MkdirTemp("", "code-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// One small program per example, all in one throwaway module, plus two
	// more for each example with blanks.
	type try struct {
		ex     int
		name   string
		values []string // what the blanks are set to; nil for the example as written
	}
	var tries []try
	files := map[string]string{"go.mod": "module check\n\ngo 1.21\n"}
	for i, ex := range c.examples {
		name := fmt.Sprintf("p%02d_%s", i+1, ex.name)
		tries = append(tries, try{i, name, nil})
		files[filepath.Join(name, "main.go")] = c.program([]int{i})
		if len(ex.blanks) == 0 {
			continue
		}
		for j, values := range ex.edgeValues() {
			edge := name + []string{"-low", "-high"}[j]
			tries = append(tries, try{i, edge, values})
			files[filepath.Join(edge, "main.go")] = c.filled([]int{i}, map[int][]string{i: values})
		}
	}
	// All the pieces in one main, twice over, with awkward text.
	together := try{ex: -1, name: "p00_piecesTogether"}
	var typed []string
	if c.funcs < len(c.examples) {
		var steps []step
		for round := 0; round < 2; round++ {
			for e := c.funcs; e < len(c.examples); e++ {
				steps = append(steps, step{e, c.examples[e].edgeValues()[round]})
				typed = append(typed, c.examples[e].input...)
			}
		}
		tries = append(tries, together)
		files[filepath.Join(together.name, "main.go")] = c.write(steps)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		return err
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			return err
		}
	}

	fmt.Fprintf(log, "checking %d programs: compiling...\n", len(tries))
	for _, args := range [][]string{{"vet", "./..."}, {"build", "-o", bin, "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			hint := ""
			if strings.Contains(string(out), together.name) {
				hint = "\nThe pieces must work together in one main, each of them twice. A piece that makes a variable with := cannot run twice; set a variable declared outside it with = instead."
			}
			return fmt.Errorf("a program does not compile:\n%s%s\nTo see the line in the examples file, run: go vet ./examples", readable(string(out)), hint)
		}
	}

	fmt.Fprintf(log, "checking %d programs: running each with its input...\n", len(tries))
	for _, t := range tries {
		ex := example{name: "the pieces together in one main", input: typed}
		if t.ex >= 0 {
			ex = c.examples[t.ex]
		}
		exe := filepath.Join(bin, t.name)
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		stdin := ""
		if len(ex.input) > 0 {
			stdin = strings.Join(ex.input, "\n") + "\n"
		}
		ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
		cmd := exec.CommandContext(ctx, exe)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		timedOut := ctx.Err() != nil
		cancel()
		printed := strings.ReplaceAll(string(out), "\r\n", "\n")
		who := ex.name
		if t.values != nil {
			who += " with its blanks set to " + strings.Join(t.values, " and ")
		}
		switch {
		case timedOut:
			return fmt.Errorf("%s was still running after %v; check for a loop that never ends", who, checkTimeout)
		case err != nil:
			return fmt.Errorf("%s stopped with an error (%v). It printed:\n%s", who, err, tail(printed))
		case t.values != nil || t.ex < 0:
			continue // the output lines describe the example as written
		}
		typed, rest := "with nothing typed in", printed
		if len(ex.input) > 0 {
			typed = fmt.Sprintf("after typing %q", ex.input)
		}
		for j, want := range ex.output {
			at := strings.Index(rest, want)
			if at < 0 {
				after := ""
				if j > 0 {
					after = fmt.Sprintf(" after %q", ex.output[j-1])
				}
				return fmt.Errorf("%s failed its check: %s it should print %q%s, but it printed:\n%s", ex.name, typed, want, after, printed)
			}
			rest = rest[at+len(want):]
		}
	}
	return nil
}

var (
	packageLine = regexp.MustCompile(`(?m)^# .*\n`)
	programPath = regexp.MustCompile(`(?:\./)?p\d+_(\w+)(-\w+)?[/\\]main\.go:(\d+):(?:\d+:)?`)
)

// tail keeps the end of long output, where the error is.
func tail(printed string) string {
	if lines := strings.Split(printed, "\n"); len(lines) > 12 {
		return "...\n" + strings.Join(lines[len(lines)-12:], "\n")
	}
	return printed
}

// readable turns the compiler's file names into function names.
func readable(out string) string {
	out = packageLine.ReplaceAllString(out, "")
	return strings.TrimSpace(programPath.ReplaceAllStringFunc(out, func(found string) string {
		m := programPath.FindStringSubmatch(found)
		if m[2] != "" {
			return fmt.Sprintf("  %s with its blanks filled in (line %s of its program):", m[1], m[3])
		}
		return fmt.Sprintf("  %s (line %s of its program):", m[1], m[3])
	}))
}
