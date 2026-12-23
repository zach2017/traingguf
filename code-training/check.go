package main

// Proving that the programs work: every example's program is compiled, then
// run with the example's input lines, and its output is compared with the
// example's output lines.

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

	// One small program per example, all in one throwaway module.
	files := map[string]string{"go.mod": "module check\n\ngo 1.21\n"}
	names := make([]string, len(c.examples))
	for i, ex := range c.examples {
		names[i] = fmt.Sprintf("p%02d_%s", i+1, ex.name)
		files[filepath.Join(names[i], "main.go")] = c.program([]int{i})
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

	fmt.Fprintf(log, "checking %d programs: compiling...\n", len(c.examples))
	for _, args := range [][]string{{"vet", "./..."}, {"build", "-o", bin, "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("a program does not compile:\n%s\nTo see the line in the examples file, run: go vet ./examples", readable(string(out)))
		}
	}

	fmt.Fprintf(log, "checking %d programs: running each with its input...\n", len(c.examples))
	for i, ex := range c.examples {
		exe := filepath.Join(bin, names[i])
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
		switch {
		case timedOut:
			return fmt.Errorf("%s was still running after %v; check for a loop that never ends", ex.name, checkTimeout)
		case err != nil:
			return fmt.Errorf("%s stopped with an error (%v). It printed:\n%s", ex.name, err, printed)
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
	programPath = regexp.MustCompile(`(?:\./)?p\d+_(\w+)[/\\]main\.go:(\d+):(?:\d+:)?`)
)

// readable turns the compiler's file names into function names.
func readable(out string) string {
	out = packageLine.ReplaceAllString(out, "")
	return strings.TrimSpace(programPath.ReplaceAllString(out, "  $1 (line $2 of its program):"))
}
