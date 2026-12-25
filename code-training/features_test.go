package main

import (
	"go/format"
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
		"what":    "", // a small word that votes but gets no forms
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
		"count from 5":               "for n := 5; n <= 10; n++", // "from" stands before the first blank in the labels
		"count to 20 from 5":         "for n := 5; n <= 20; n++",
		"count 3 up to 9":            "for n := 3; n <= 9; n++", // the 3 has no cue word, so it takes the blank that is left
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
	c.trainPieces()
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
		vote, own := m2, i
		if ex.piece {
			vote, own = c2.pieceVote, i-c2.funcs
		}
		for _, label := range ex.labels {
			if got, _, err := vote.choose(label); err != nil || got != own {
				t.Errorf("%q should pick %s (%v)", label, ex.name, err)
			}
		}
	}
	if v, v2 := c.pieceVote, c2.pieceVote; v == nil || v2 == nil || c2.funcs != c.funcs ||
		!reflect.DeepEqual(v2.vocab, v.vocab) || !reflect.DeepEqual(v2.index, v.index) || !reflect.DeepEqual(v2.weights, v.weights) {
		t.Error("the pieces or their vote changed after saving and loading")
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

func TestJoiningWordsDoNotVote(t *testing.T) {
	if got := strings.Join(voteWords("Ask for a name, and then say it to me"), " "); got != "ask name , say" {
		t.Errorf("voteWords: %q", got)
	}
	if got := strings.Join(labelWords(`say "Hello, world" to the user`), " "); got != "say user" {
		t.Errorf("labelWords: %q", got)
	}
	c := mustParse(t, sampleSource)
	m, data := prepare(c, nil)
	m.train(data)
	for _, w := range []string{"a", "the", "is", "for", "and"} {
		if _, known := m.index[w]; known {
			t.Errorf("the joining word %q is in the model", w)
		}
	}
	if _, _, err := m.pick("a the of to"); err != errUnknown {
		t.Errorf("a request of joining words only: got %v", err)
	}
	bad := strings.Replace(sampleSource, "// label: say hello", "// label: to the", 1)
	if _, err := parseSource("functions.go", []byte(bad)); err == nil || !strings.Contains(err.Error(), "has no word that votes") {
		t.Errorf("a label of joining words only: got %v", err)
	}
}

func TestTextsIn(t *testing.T) {
	for request, want := range map[string]string{
		`say "A" and "B" now`:   "A|B / say | and | now",
		"ask \u201cName?\u201d": "Name? / ask |",
		`"" say "  " hello`:     " /   say   hello",
		`print "half done`:      ` / print "half done`,
		`"only"`:                "only / |",
		`say "a" "b"`:           "a|b / say | |",
	} {
		texts, gaps := textsIn(request)
		got := strings.Join(texts, "|") + " / " + strings.Join(gaps, "|")
		clean := func(s string) string { return strings.Join(strings.Fields(s), " ") }
		if clean(got) != clean(want) || len(gaps) != len(texts)+1 {
			t.Errorf("textsIn(%q) = %q, want %q", request, got, want)
		}
	}
}

// The shipped examples: what the writer makes of requests with text in
// quotes, and which requests it leaves to the chooser.
func TestNewCode(t *testing.T) {
	c, err := parseFile(filepath.FromSlash(examplesFile))
	if err != nil {
		t.Fatal(err)
	}
	lines, _ := readFamilies(filepath.FromSlash(familiesFile))
	m, data := prepare(c, lines)
	m.train(data)
	c.trainPieces()
	if c.funcs != 12 || len(c.examples) != 15 || !c.examples[14].piece || c.examples[11].piece {
		t.Fatalf("%d functions of %d examples", c.funcs, len(c.examples))
	}
	if cues := c.examples[1].blanks; c.examples[1].name != "countUp" || !reflect.DeepEqual(cues[0].cues, []string{"from"}) || !reflect.DeepEqual(cues[1].cues, []string{"to"}) {
		t.Errorf("countUp cues: %+v", cues)
	}

	say, ask, with := "\tfmt.Println(%s)\n", "\tanswer = ask(%s + \" \")\n", "\tfmt.Println(%s, answer)\n"
	line := func(format, text string) string { return strings.Replace(format, "%s", text, 1) }
	for request, want := range map[string]string{
		`say "Hi"`: line(say, `"Hi"`),
		`print "Roses are red" and "Violets are blue"`: line(say, `"Roses are red"`) + line(say, `"Violets are blue"`),
		`ask "Name?"`: line(ask, `"Name?"`),
		`say "Welcome" then ask "Name?" then say "Nice to meet you," with the answer`: line(say, `"Welcome"`) + line(ask, `"Name?"`) + line(with, `"Nice to meet you,"`),
		`ask "Name?" and say "Hi," with the answer and ask "Age?"`:                    line(ask, `"Name?"`) + line(with, `"Hi,"`) + line(ask, `"Age?"`),
		`ask "One?", "Two?" and "Three?"`:                                             line(ask, `"One?"`) + line(ask, `"Two?"`) + line(ask, `"Three?"`),
		`please SAY "It's 100% \ done" for me`:                                        line(say, `"It's 100% \\ done"`),
		"tell the user \u201cLunch is ready\u201d":                                    line(say, `"Lunch is ready"`),
		`can you ask the user "How old are you?"`:                                     line(ask, `"How old are you?"`),
		`print "You typed" and the answer`:                                            line(with, `"You typed"`),
	} {
		got, err := build(m, c, []string{request}, io.Discard)
		if err != nil || !strings.Contains(got, "func main() {\n"+want+"}\n") {
			t.Errorf("%s: got error %v and\n%s\nwant main to be\n%s", request, err, got, want)
		}
		if strings.Contains(got, "func sayText") || strings.Contains(got, "func askText") || strings.Contains(got, "piece:") {
			t.Errorf("%s: a piece was written as a function:\n%s", request, got)
		}
		if formatted, err := format.Source([]byte(got)); err != nil || string(formatted) != got {
			t.Errorf("%s: the program is not gofmt-clean (%v):\n%s", request, err, got)
		}
	}
	// The helpers come along only when a piece needs them.
	only, _ := build(m, c, []string{`say "Hi"`}, io.Discard)
	both, _ := build(m, c, []string{`ask "Name?" then say "Hi," with the answer`}, io.Discard)
	if strings.Contains(only, "var answer") || strings.Contains(only, "bufio") || !strings.Contains(both, "var answer string") || !strings.Contains(both, "func ask(") {
		t.Errorf("helpers:\n%s\n%s", only, both)
	}

	// Requests that stay with the chooser, although they have text in quotes.
	for request, want := range map[string]string{
		`reverse "hello"`:                "\treverseText()\n",
		`count the words in "a b c"`:     "\tcountWords()\n",
		`is "7" odd`:                     "\tcheckEvenOrOdd()\n",
		`show the time "now"`:            "\tshowDateAndTime()\n",
		`show a greeting "Good morning"`: "\tsayHello()\n",
		`say hello`:                      "\tsayHello()\n",
		`ask the user their name`:        "\tgreetByName()\n",
		`a calculator that adds`:         "\taddTwoNumbers()\n",
	} {
		var log strings.Builder
		got, err := build(m, c, []string{request}, &log)
		if err != nil || !strings.Contains(got, "func main() {\n"+want+"}\n") {
			t.Errorf("%s: got error %v and\n%s", request, err, got)
		}
		if strings.Contains(request, `"`) && !strings.Contains(got, "Good morning") && !strings.Contains(log.String(), "the text in quotes was not used") {
			t.Errorf("%s: no note about the unused text: %s", request, log.String())
		}
	}
	if !strings.Contains(func() string { s, _ := build(m, c, []string{`show a greeting "Good morning"`}, io.Discard); return s }(), `fmt.Println("Good morning")`) {
		t.Error("a function with a text blank no longer takes the text")
	}

	// New code and stored functions in one program.
	got, err := build(m, c, []string{`say "Ready?"`, "count to 3", `say "Done" and "Bye"`}, io.Discard)
	if err != nil || !strings.Contains(got, "func main() {\n\tfmt.Println(\"Ready?\")\n\tcountUp()\n\tfmt.Println(\"Done\")\n\tfmt.Println(\"Bye\")\n}\n") || !strings.Contains(got, "number <= 3") {
		t.Errorf("mixed program: %v\n%s", err, got)
	}
	for request, want := range map[string]string{
		`say "` + strings.Repeat("x", 61) + `"`: "60 characters at most",
		`"Just this"`:                           "I don't know how to write",
	} {
		if _, err := build(m, c, []string{request}, io.Discard); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got error %v, want one containing %q", request, err, want)
		}
	}
}

func TestBadPiecesAreRejected(t *testing.T) {
	piece := "\n// say prints a text.\n//\n// piece: yes\n// label: say \"Hi\"\n// label: print \"Hi\"\n// blank: \"Hi\"\n// output: Hi\nfunc say() {\n\tfmt.Println(\"Hi\")\n}\n"
	if c := mustParse(t, sampleSource+piece); c.funcs != 2 || len(c.examples) != 3 || !c.examples[2].piece {
		t.Fatalf("a good piece: %d functions of %d examples", c.funcs, len(c.examples))
	}
	for name, c := range map[string]struct{ old, new, want string }{
		"not yes":      {"// piece: yes", "// piece: maybe", `write the piece line as "piece: yes"`},
		"no blank":     {"// blank: \"Hi\"\n", "", "needs exactly one blank"},
		"number blank": {"// blank: \"Hi\"\n// output: Hi\nfunc say() {\n\tfmt.Println(\"Hi\")", "// blank: 3\n// output: 3\nfunc say() {\n\tfmt.Println(3)", "must be text in double quotes"},
		"only joining": {`// label: print "Hi"`, `// label: to the "Hi"`, "has no word that votes"},
	} {
		_, err := parseSource("functions.go", []byte(sampleSource+strings.Replace(piece, c.old, c.new, 1)))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
	// Two functions are still needed, however many pieces there are.
	if _, err := parseSource("functions.go", []byte("package examples\n\nimport \"fmt\"\n"+piece+strings.NewReplacer("say", "tell", "print", "show").Replace(piece))); err == nil || !strings.Contains(err.Error(), "at least 2 functions") {
		t.Errorf("pieces only: got %v", err)
	}

	// A piece that makes a variable cannot run twice in one main.
	defer func(old time.Duration) { checkTimeout = old }(checkTimeout)
	checkTimeout = 5 * time.Second
	if err := mustParse(t, sampleSource+piece).verify(io.Discard); err != nil {
		t.Errorf("a good piece failed its checks: %v", err)
	}
	twice := strings.Replace(piece, "\tfmt.Println(\"Hi\")", "\ttext := \"Hi\"\n\tfmt.Println(text)", 1)
	err := mustParse(t, sampleSource+twice).verify(io.Discard)
	if err == nil || !strings.Contains(err.Error(), "piecesTogether") || !strings.Contains(err.Error(), "each of them twice") {
		t.Errorf("a piece that cannot run twice: got %v", err)
	}
}
