package main

import (
	"encoding/json"
	"go/format"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// A small examples file: two helpers, two labeled functions, one of which
// uses the helpers.
const sampleSource = `package examples

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// keyboard reads what the user types.
var keyboard = bufio.NewReader(os.Stdin)

// ask prints a question and returns the answer.
func ask(question string) string {
	fmt.Print(question)
	line, _ := keyboard.ReadString('\n')
	return strings.TrimSpace(line)
}

// unused is never needed.
const unused = 1

// sayHello prints a greeting.
//
// label: say hello
// label: print a greeting
// output: Hello!
func sayHello() {
	fmt.Println("Hello!")
}

//
// label: ask for a name and greet the person
// label: what is your name
// input: Ada
// output: Hi, Ada
func greet() {
	fmt.Println("Hi,", ask("Name? "))
}
`

func mustParse(t *testing.T, src string) *code {
	t.Helper()
	c, err := parseSource("functions.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestParse(t *testing.T) {
	c := mustParse(t, strings.ReplaceAll(sampleSource, "\n", "\r\n")) // Windows line endings are fine
	if len(c.examples) != 2 || len(c.decls) != 5 {
		t.Fatalf("got %d examples and %d declarations", len(c.examples), len(c.decls))
	}
	hello, greet := c.examples[0], c.examples[1]
	want := example{name: "sayHello", labels: []string{"say hello", "print a greeting"}, output: []string{"Hello!"}, decl: 3, imports: []string{`"fmt"`}}
	if !reflect.DeepEqual(hello, want) {
		t.Errorf("sayHello: got %+v", hello)
	}
	if !reflect.DeepEqual(greet.needs, []int{0, 1}) || !reflect.DeepEqual(greet.imports, []string{`"bufio"`, `"fmt"`, `"os"`, `"strings"`}) {
		t.Errorf("greet: needs %v, imports %v", greet.needs, greet.imports)
	}
	if !reflect.DeepEqual(greet.input, []string{"Ada"}) {
		t.Errorf("greet: input %q", greet.input)
	}
	// Label, input and output lines stay out of the programs.
	if got := c.decls[3]; got != "// sayHello prints a greeting.\nfunc sayHello() {\n\tfmt.Println(\"Hello!\")\n}" {
		t.Errorf("sayHello source:\n%s", got)
	}
	if got := c.decls[4]; !strings.HasPrefix(got, "func greet() {") {
		t.Errorf("greet source:\n%s", got)
	}
}

func TestProgram(t *testing.T) {
	c := mustParse(t, sampleSource)
	one := `package main

import "fmt"

func main() {
	sayHello()
}

// sayHello prints a greeting.
func sayHello() {
	fmt.Println("Hello!")
}
`
	if got := c.program([]int{0}); got != one {
		t.Errorf("one function:\n%s", got)
	}

	// Several steps: main calls them in order, each function appears once,
	// and helpers come last.
	got := c.program([]int{1, 0, 1})
	for _, want := range []string{
		"import (\n\t\"bufio\"\n\t\"fmt\"\n\t\"os\"\n\t\"strings\"\n)\n",
		"func main() {\n\tgreet()\n\tsayHello()\n\tgreet()\n}\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("program is missing:\n%s\nin:\n%s", want, got)
		}
	}
	order := []string{"func main()", "func greet()", "func sayHello()", "var keyboard", "func ask("}
	last := -1
	for _, piece := range order {
		at := strings.Index(got, piece)
		if at <= last || strings.Count(got, piece) != 1 {
			t.Errorf("%q is out of place or repeated in:\n%s", piece, got)
		}
		last = at
	}
	if strings.Contains(got, "unused") {
		t.Error("a helper nobody uses was included")
	}
	if formatted, err := format.Source([]byte(got)); err != nil || string(formatted) != got {
		t.Errorf("program is not gofmt-clean (%v):\n%s", err, got)
	}
}

func TestBadExamplesAreRejected(t *testing.T) {
	two := "// label: one\nfunc one() {}\n\n// label: two\nfunc two() {}\n"
	for name, c := range map[string]struct{ src, want string }{
		"syntax":         {"package examples\n\nfunc broken( {\n", "not valid Go"},
		"too few":        {"package examples\n\n// label: one\nfunc one() {}\n", "at least 2"},
		"parameters":     {"package examples\n\n// label: add\nfunc add(a int) {}\n\n" + two, "nothing in the brackets"},
		"result":         {"package examples\n\n// label: get\nfunc get() int { return 1 }\n\n" + two, "no result"},
		"shared label":   {"package examples\n\n// label: ONE\nfunc other() {}\n\n" + two, "share the label"},
		"empty label":    {"package examples\n\n// label:\nfunc other() {}\n\n" + two, "empty label"},
		"main":           {"package examples\n\nfunc main() {}\n\n" + two, "remove func main"},
		"method":         {"package examples\n\ntype T int\n\nfunc (T) m() {}\n\n" + two, "method"},
		"check no label": {"package examples\n\n// input: 1\nfunc other() {}\n\n" + two, "no label lines"},
		"label on var":   {"package examples\n\n// label: x\nvar x = 1\n\n" + two, "belong on functions"},
	} {
		_, err := parseSource("functions.go", []byte(c.src))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
}

// The shipped examples must train, survive saving and loading, and give
// every label its own function.
func TestTrainSaveLoad(t *testing.T) {
	c, err := parseFile(filepath.FromSlash(examplesFile))
	if err != nil {
		t.Fatal(err)
	}
	m, data := prepare(c, nil)
	m.train(data)
	path := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(path, encode(m, c), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, c2, err := readModel(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, ex := range c.examples {
		for _, label := range ex.labels {
			if got, _, err := m2.choose(label); !ex.piece && (err != nil || got != i) {
				t.Errorf("%q should pick %s, got %s (%v)", label, ex.name, c.examples[got].name, err)
			}
		}
		if c2.program([]int{i}) != c.program([]int{i}) {
			t.Errorf("the program for %s changed after saving and loading", ex.name)
		}
	}
	all := make([]int, len(c.examples))
	for i := range all {
		all[i] = len(all) - 1 - i
	}
	if c2.program(all) != c.program(all) {
		t.Error("a program with every function changed after saving and loading")
	}
	if _, _, err := m2.pick("xyzzy, plugh?"); err != errUnknown {
		t.Errorf("unknown words: got %v", err)
	}

	if _, _, err := readModel(filepath.FromSlash(examplesFile)); err == nil {
		t.Error("a file that is not a model was accepted")
	}
}

// verify really compiles and runs the programs, so these take a few seconds.
func TestVerify(t *testing.T) {
	defer func(old time.Duration) { checkTimeout = old }(checkTimeout)
	checkTimeout = 2 * time.Second
	if err := mustParse(t, sampleSource).verify(io.Discard); err != nil {
		t.Errorf("good examples failed: %v", err)
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"wrong output":   {"// output: Hello!", "// output: Goodbye!", `sayHello failed its check`},
		"does not build": {`fmt.Println("Hello!")`, `fmt.Println(missing)`, "sayHello (line 11 of its program): undefined: missing"},
		"vet finds bug":  {`fmt.Println("Hello!")`, `fmt.Printf("%d\n", "Hello!")`, "sayHello (line 11 of its program)"},
		"never ends":     {`fmt.Println("Hello!")`, `for {}`, "still running"},
		"crashes":        {`fmt.Println("Hello!")`, `panic("oops")`, "stopped with an error"},
	} {
		err := mustParse(t, strings.Replace(sampleSource, c.old, c.new, 1)).verify(io.Discard)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
}

func TestReadRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.txt")
	os.WriteFile(path, []byte("\ufeff# comment\r\n\r\nsayHello\tsay hi \r\n"), 0o644)
	got, err := readRequests(path)
	if err != nil || !reflect.DeepEqual(got, []request{{"sayHello", "say hi"}}) {
		t.Errorf("got %v, %v", got, err)
	}
	for _, bad := range []string{"no tab here\n", "name\t\n", "# only a comment\n"} {
		os.WriteFile(path, []byte(bad), 0o644)
		if _, err := readRequests(path); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

// check-ollama passes when the server answers with this program's own
// output and fails when it answers with anything else.
func TestCheckOllama(t *testing.T) {
	dir := t.TempDir()
	c := mustParse(t, sampleSource)
	m, data := prepare(c, nil)
	m.train(data)
	model, requests := filepath.Join(dir, "m.gguf"), filepath.Join(dir, "r.txt")
	os.WriteFile(model, encode(m, c), 0o644)
	os.WriteFile(requests, []byte("sayHello\tsay hello please\ngreet\twhat is your name\n"), 0o644)

	stale := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []struct{ Content string } }
		json.NewDecoder(r.Body).Decode(&req)
		answer := unknownText
		if class, _, err := m.pick(req.Messages[0].Content); err == nil && !stale {
			answer = c.program([]int{class}) + "\n\n" // Ollama may add blank lines
		}
		json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": answer}})
	}))
	defer srv.Close()

	if err := runCheckOllama(srv.URL, "code-writer", model, requests); err != nil {
		t.Errorf("matching answers: %v", err)
	}
	stale = true
	if err := runCheckOllama(srv.URL, "code-writer", model, requests); err == nil {
		t.Error("different answers were not reported")
	}
}
