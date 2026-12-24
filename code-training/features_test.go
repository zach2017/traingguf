package main

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestForms(t *testing.T) {
	for word, want := range map[string]string{
		"count":   "counts counted counting",
		"reverse": "reverses reversed reversing", // drops its e
		"agree":   "agrees agreed agreeing",      // keeps both
		"flip":    "flips flipped flipping",      // doubles its last letter
		"quit":    "quits quitted quitting",      // qu counts as one consonant
		"show":    "shows showed showing",        // w is never doubled
		"repeat":  "repeats repeated repeating",  // two vowels before the t
		"enter":   "enters entered entering",     // two beats
		"copy":    "copies copied copying",
		"display": "displays displayed displaying",
		"guess":   "guesses guessed guessing",
		"echo":    "echoes echoed echoing",
		"need":    "needs needed needing",
		"string":  "strings",
		"typed":   "", // already a form
		"numbers": "",
		"the":     "", // a joining word
		"up":      "", // too short
		"10":      "",
		"café":    "",
	} {
		if got := strings.Join(forms(word), " "); got != want {
			t.Errorf("forms(%q) = %q, want %q", word, got, want)
		}
	}
}

func TestFamilies(t *testing.T) {
	lines, err := checkFamilies("families.txt", [][]string{
		{"\ufeff#", "a", "comment"},
		{},
		{"Reverse", "flip", "#", "and", "a", "note"},
		{"multiply", "times"},
		{"evening"},
	})
	if err != nil || !reflect.DeepEqual(lines, [][]string{{"reverse", "flip"}, {"multiply", "times"}, {"evening"}}) {
		t.Fatalf("got %v, %v", lines, err)
	}
	family := buildFamilies(lines, []string{"adding", "add", "time", "even", "reversed", "a"})
	for spelling, want := range map[string]string{
		"add": "add", "adds": "add", "adding": "add", // the plain word names the family
		"flipped": "reverse", "reversed": "reverse", "reversing": "reverse",
		"time": "time", "timing": "time",
		"times":      "multiply", // the file wins over time + s
		"multiplied": "multiply",
		"even":       "even", "evens": "even",
		"evening": "evening", // kept on its own
		"a":       "a",
		"addings": "add",
	} {
		if got := family[spelling]; got != want {
			t.Errorf("%q is in family %q, want %q", spelling, got, want)
		}
	}
	if _, ok := family["evenings"]; ok {
		t.Error("a word kept on its own got forms")
	}

	for name, c := range map[string]struct {
		raw  [][]string
		want string
	}{
		"two words": {[][]string{{"don't", "stop"}}, "not a single word"},
		"repeated":  {[][]string{{"add", "plus"}, {"sum", "Plus"}}, "already on line 1"},
	} {
		if _, err := checkFamilies("families.txt", c.raw); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
	if lines, err := readFamilies(filepath.Join(t.TempDir(), "missing.txt")); lines != nil || err != nil {
		t.Errorf("a missing families file: got %v, %v", lines, err)
	}
}

// A function with a text blank and a function with two number blanks.
const blankSource = `package examples

import "fmt"

// sayHello prints a greeting.
//
// label: say hello
// label: print a greeting
// blank: "Hello!"
// output: Hello!
func sayHello() {
	fmt.Println("Hello!")
}

// countUp counts.
//
// label: count from 1 to 10
// label: count to ten
// blank: 1
// blank: 10 min 2 max 50
// output: 10
func countUp() {
	for n := 1; n <= 10; n++ {
		fmt.Println(n)
	}
}

// label: draw a line
// label: line of dashes
// output: -----
func drawLine() {
	fmt.Println("-----")
}
`

func TestBlanks(t *testing.T) {
	c := mustParse(t, blankSource)
	m, data := prepare(c, nil)
	m.train(data)
	for _, ex := range c.examples[:2] {
		for _, b := range ex.blanks {
			if got := c.decls[ex.decl][b.at : b.at+b.size]; got != `"Hello!"` && got != "1" && got != "10" {
				t.Errorf("%s: a blank points at %q", ex.name, got)
			}
		}
	}
	if b := c.examples[1].blanks; len(b) != 2 || b[0].min != 0 || b[0].max != 1000 || b[1].min != 2 || b[1].max != 50 {
		t.Errorf("countUp blanks: %+v", b)
	}
	if strings.Contains(c.program([]int{0, 1}), "blank:") {
		t.Error("blank lines were copied into a program")
	}

	for request, want := range map[string]string{
		"count to 20":                "for n := 1; n <= 20; n++",
		"count from 5 to 20":         "for n := 5; n <= 20; n++",
		"count from 007 to 010":      "for n := 7; n <= 10; n++",
		"count to ten":               "for n := 1; n <= 10; n++",
		`say "Good day"`:             `fmt.Println("Good day")`,
		"say \u201cZoë's 100%\u201d": `fmt.Println("Zoë's 100%")`,
		`say "a \ b"`:                `fmt.Println("a \\ b")`,
		`say "count to ten"`:         `fmt.Println("count to ten")`, // quoted words don't vote
		`say hello "`:                `fmt.Println("Hello!")`,       // a lone quote mark changes nothing
		"draw 3 lines":               `fmt.Println("-----")`,        // no blanks: numbers are ignored
	} {
		got, err := build(m, c, []string{request}, io.Discard)
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("%q: got error %v and\n%s\nwant it to contain %s", request, err, got, want)
		}
	}
	for request, want := range map[string]string{
		"count from 1 to 10 by 2":               "has 2 blanks for numbers, but the request has 3 numbers (1, 10, 2)",
		"count to 51":                           "takes a number from 2 to 50 where it has 10; 51 is outside",
		"count to 1":                            "takes a number from 2 to 50",
		"count to 12345678901":                  "12345678901 is outside",
		`say "a" "b"`:                           "has 1 blank for text, but the request has 2 pieces of text in quotes (a, b)",
		`say "` + strings.Repeat("é", 61) + `"`: "60 characters at most; this one has 61",
		"say \"tab\there\"":                     "letters, numbers, spaces and punctuation only",
	} {
		if _, err := build(m, c, []string{request}, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got error %v, want one containing %q", request, err, want)
		}
	}

	// Several requests in one program.
	got, err := build(m, c, []string{"count to 5", "say hello", "count to 5"}, io.Discard)
	if err != nil || !strings.Contains(got, "\tcountUp()\n\tsayHello()\n\tcountUp()\n") || strings.Count(got, "n <= 5") != 1 {
		t.Errorf("same values twice: %v\n%s", err, got)
	}
	if _, err := build(m, c, []string{"count to 5", "count to 6"}, io.Discard); err == nil || !strings.Contains(err.Error(), "one set of values") {
		t.Errorf("different values for one function: %v", err)
	}
}

func TestBadBlanksAreRejected(t *testing.T) {
	for name, c := range map[string]struct{ old, new, want string }{
		"not in code":  {"// blank: 10 min 2 max 50", "// blank: 11", "blank 11 is not in the function's code"},
		"twice":        {"n <= 10", "n <= 10+1-1", "blank 1 is in the code 3 times"},
		"listed twice": {"// blank: 10 min 2 max 50", "// blank: 1", "blank 1 is listed twice"},
		"own value":    {"min 2 max 50", "min 20", "must be between its min (20) and max (1000)"},
		"huge":         {"max 50", "max 1000001", "max can be 1000000 at most"},
		"words":        {"min 2 max 50", "at most 50", "write a whole number"},
		"raw text":     {`// blank: "Hello!"`, "// blank: Hello!", "write a whole number"},
		"no label":     {"// label: draw a line\n// label: line of dashes\n", "// blank: 1\n", "no label lines"},
	} {
		_, err := parseSource("functions.go", []byte(strings.Replace(blankSource, c.old, c.new, 1)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
}

// Blanks are tried at their smallest and largest values, so a blank that
// only works for the example's own value is caught when training.
func TestVerifyBlanks(t *testing.T) {
	defer func(old time.Duration) { checkTimeout = old }(checkTimeout)
	checkTimeout = 5 * time.Second
	if err := mustParse(t, blankSource).verify(io.Discard); err != nil {
		t.Errorf("good examples failed: %v", err)
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"breaks at smallest": {"fmt.Println(n)", "fmt.Println(100 / n)", "countUp with its blanks set to 0 and 2 stopped with an error"},
		"text as a format":   {`fmt.Println("Hello!")`, `fmt.Printf("Hello!")`, "sayHello with its blanks filled in (line"},
	} {
		err := mustParse(t, strings.Replace(blankSource, c.old, c.new, 1)).verify(io.Discard)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
}

// The shipped examples and families: every spelling and blank survives
// saving and loading, and the old kind of model file still loads.
func TestFamiliesAndBlanksSaveLoad(t *testing.T) {
	c, err := parseFile(filepath.FromSlash(examplesFile))
	if err != nil {
		t.Fatal(err)
	}
	lines, err := readFamilies(filepath.FromSlash(familiesFile))
	if err != nil || len(lines) == 0 {
		t.Fatalf("families file: %v, %v", lines, err)
	}
	m, data := prepare(c, lines)
	m.train(data)
	path := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(path, encode(m, c), 0o644); err != nil {
		t.Fatal(err)
	}
	m2, c2, err := readModel(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m2.index, m.index) || !reflect.DeepEqual(m2.vocab, m.vocab) {
		t.Error("the word families changed after saving and loading")
	}
	for i, ex := range c.examples {
		if !reflect.DeepEqual(c2.examples[i].blanks, ex.blanks) {
			t.Errorf("%s: blanks changed after saving and loading: %+v", ex.name, c2.examples[i].blanks)
		}
		for _, label := range ex.labels {
			if got, _, err := m2.pick(label); err != nil || got != i {
				t.Errorf("%q should pick %s, got %s (%v)", label, ex.name, c.examples[got].name, err)
			}
		}
	}
	for request, want := range map[string]string{
		"counting up to 25":             "number <= 25",
		"flipping a string":             "func reverseText()",
		"parrot that repeats me":        "func echoUntilQuit()",
		"calculator that adds":          "func addTwoNumbers()",
		"print the times table":         "func printTimesTable()",
		"what time is it":               "func showDateAndTime()",
		`show "See you at 8" on screen`: `fmt.Println("See you at 8")`,
		"draw a triangle with 3 rows":   "row <= 3",
	} {
		got, err := build(m2, c2, []string{request}, io.Discard)
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("%q: got error %v and\n%s\nwant it to contain %s", request, err, got, want)
		}
	}
	if _, _, err := m2.pick("good evening"); err != errUnknown {
		t.Errorf(`"evening" should be unknown, got %v`, err)
	}

	// A model trained without families or blanks.
	plain := mustParse(t, sampleSource)
	pm, pdata := prepare(plain, nil)
	pm.train(pdata)
	os.WriteFile(path, encode(pm, plain), 0o644)
	if pm2, _, err := readModel(path); err != nil || len(pm2.spellings()) != len(pm.spellings()) {
		t.Errorf("plain model: %v", err)
	}
}
