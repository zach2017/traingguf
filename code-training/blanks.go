package main

// Blanks: values in an example function that a request can change.
//
// A "blank:" line in a function's comment names a number or a piece of text
// in the function's code:
//
//	// blank: 10
//	// blank: 5 min 1 max 40
//	// blank: "Hello, world!"
//
// The model still only chooses the function. Filling a blank is ordinary
// program code: it copies a number written in digits, or text written in
// double quotes, from the request into the function.

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	blankMin     = 0       // the smallest number a blank takes unless it says "min"
	blankMax     = 1000    // the largest number a blank takes unless it says "max"
	blankCeiling = 1000000 // the largest "max" a blank may ask for
	textMax      = 60      // the longest text a blank takes, in characters
)

// blank is one value a request can replace.
type blank struct {
	text     bool     // a piece of text; otherwise a whole number
	at, size int      // where the value is in the function's source
	min, max int      // the numbers allowed
	cues     []string // words that stand right before this number in the labels
}

// parseBlank reads the value of a "blank:" line. It returns the value as it
// is written in the code and, for numbers, the smallest and largest allowed.
func parseBlank(line string) (literal string, b blank, err error) {
	bad := fmt.Errorf("blank %q: write a whole number, such as 10 or 5 min 1 max 40, or text in double quotes, such as \"Hello\"", line)
	if strings.HasPrefix(line, `"`) {
		if text, err := strconv.Unquote(line); err != nil || text == "" {
			return "", b, bad
		}
		return line, blank{text: true}, nil
	}
	fields := strings.Fields(line)
	if len(fields) == 0 || len(fields)%2 == 0 {
		return "", b, bad
	}
	b = blank{min: blankMin, max: blankMax}
	value, ok := wholeNumber(fields[0])
	if !ok {
		return "", b, bad
	}
	for i := 1; i < len(fields); i += 2 {
		limit, ok := wholeNumber(fields[i+1])
		switch {
		case ok && fields[i] == "min":
			b.min = limit
		case ok && fields[i] == "max":
			b.max = limit
		default:
			return "", b, bad
		}
	}
	switch {
	case b.max > blankCeiling:
		return "", b, fmt.Errorf("blank %q: max can be %d at most", line, blankCeiling)
	case value < b.min || value > b.max:
		return "", b, fmt.Errorf("blank %q: the function's own number must be between its min (%d) and max (%d)", line, b.min, b.max)
	}
	return strconv.Itoa(value), b, nil
}

// wholeNumber reads a number written in digits. Anything over nine digits
// is reported as too large to use.
func wholeNumber(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	s = strings.TrimLeft(s, "0")
	if len(s) > 9 {
		return blankCeiling + 1, true
	}
	n, _ := strconv.Atoi("0" + s)
	return n, true
}

// findBlanks locates each blank of a function in its code. offset turns a
// position in the examples file into a position in the function's source.
func findBlanks(fn *ast.FuncDecl, lines []string, offset func(token.Pos) int) ([]blank, error) {
	var blanks []blank
	listed := map[string]bool{}
	for _, line := range lines {
		literal, b, err := parseBlank(line)
		if err != nil {
			return nil, err
		}
		if listed[literal] {
			return nil, fmt.Errorf("blank %s is listed twice", literal)
		}
		listed[literal] = true
		kind, found := token.INT, 0
		if b.text {
			kind = token.STRING
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == kind && lit.Value == literal {
				found++
				b.at, b.size = offset(lit.Pos()), len(literal)
			}
			return true
		})
		switch {
		case found == 0:
			return nil, fmt.Errorf("blank %s is not in the function's code; a blank must be a value the code uses", literal)
		case found > 1:
			return nil, fmt.Errorf("blank %s is in the code %d times; put it in a variable so it is written once", literal, found)
		}
		blanks = append(blanks, b)
	}
	return blanks, nil
}

// learnCues finds, for every number blank, the words that stand right
// before its number in the labels: in "count from 1 to 10" that is "from"
// for the 1 and "to" for the 10. This is how word order tells the numbers of
// a request apart. A word that stands before two different blanks is no help
// and is dropped.
func (ex *example) learnCues(source string) {
	owner := map[string]int{} // cue word -> its blank, or -1 when it has two
	for _, label := range ex.labels {
		_, rest := quotedIn(label) // a sample text in quotes is not a word in front of a number
		ws := words(rest)
		for i := 1; i < len(ws); i++ {
			n, isNumber := wholeNumber(ws[i])
			if _, afterNumber := wholeNumber(ws[i-1]); !isNumber || afterNumber {
				continue
			}
			for b, bl := range ex.blanks {
				if bl.text || source[bl.at:bl.at+bl.size] != strconv.Itoa(n) {
					continue
				}
				if old, seen := owner[ws[i-1]]; seen && old != b {
					owner[ws[i-1]] = -1
				} else {
					owner[ws[i-1]] = b
				}
			}
		}
	}
	for word, b := range owner {
		if b >= 0 {
			ex.blanks[b].cues = append(ex.blanks[b].cues, word)
		}
	}
	for b := range ex.blanks {
		sort.Strings(ex.blanks[b].cues)
	}
}

// textsIn splits a request at its texts in double quotes, straight or
// curly. gaps has one more entry than texts: the words before the first
// text, between each two, and after the last.
func textsIn(request string) (texts, gaps []string) {
	open, start, last, gap := false, 0, 0, ""
	for i, r := range request {
		if r != '"' && r != '\u201c' && r != '\u201d' {
			continue
		}
		if open {
			if text := strings.TrimSpace(request[start:i]); text != "" {
				texts, gaps, gap = append(texts, text), append(gaps, gap), ""
			}
			last = i + utf8.RuneLen(r)
		} else {
			gap += request[last:i] + " "
			start, last = i+utf8.RuneLen(r), i
		}
		open = !open
	}
	// A quote mark that never closes is left as it is.
	return texts, append(gaps, gap+request[last:])
}

// quotedIn returns the texts a request puts in double quotes, and the
// request without them.
func quotedIn(request string) (quoted []string, rest string) {
	texts, gaps := textsIn(request)
	return texts, strings.Join(gaps, " ")
}

// quote writes text as a Go string. The text is known to be printable.
func quote(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text) + `"`
}

// textValue checks a text from a request and writes it as Go source.
func textValue(name, text string) (string, error) {
	if n := utf8.RuneCountInString(text); n > textMax {
		return "", fmt.Errorf("the text for %s can be %d characters at most; this one has %d", name, textMax, n)
	}
	if strings.IndexFunc(text, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return "", fmt.Errorf("the text for %s can have letters, numbers, spaces and punctuation only", name)
	}
	return quote(text), nil
}

// misread finds a number that would lose a part of itself on the way into a
// blank: a minus sign in front, or a point or a comma inside. A blank takes
// a whole number written in digits and nothing else, so -5 would arrive as
// 5 and 3.14 as two numbers.
var misread = regexp.MustCompile(`(?:^|[^0-9A-Za-z])(-[0-9]+)|([0-9]+[.,][0-9]+)`)

// wholeNumbersOnly refuses text with a number that would be misread.
func wholeNumbersOnly(text string) error {
	if found := misread.FindStringSubmatch(text); found != nil {
		return fmt.Errorf("the request has the number %s, which cannot go into a program here: write whole numbers from 0 up, in digits only, such as 5 or 1000", found[1]+found[2])
	}
	return nil
}

// fill works out what goes into a function's blanks for one request. It
// returns the new source text for each blank, or "" where the blank keeps
// its own value, and a note that says what happened.
//
// A number that follows one of a blank's cue words goes into that blank:
// "from 5" fills the blank that the labels show after "from". The other
// numbers go in from the back: the last one fills the last free blank. Text
// goes in from the back too. A request with more values than the function
// has blanks is refused, because there is no safe way to guess which ones
// were meant.
func (c *code) fill(e int, request string) ([]string, string, error) {
	ex := c.examples[e]
	quoted, rest := quotedIn(request)
	unused := ""
	if len(quoted) > 0 && !ex.takes(true) {
		unused = fmt.Sprintf("the text in quotes was not used, because %s has no blank for text", ex.name)
	}
	if len(ex.blanks) == 0 {
		return nil, unused, nil
	}
	if ex.takes(false) {
		if err := wholeNumbersOnly(rest); err != nil {
			return nil, "", err
		}
	}
	values, err := c.place(e, words(rest), quoted)
	if err != nil {
		return nil, "", err
	}
	source := c.decls[ex.decl]
	notes := make([]string, len(ex.blanks))
	for i, b := range ex.blanks {
		was := source[b.at : b.at+b.size]
		if values[i] == "" || values[i] == was {
			values[i] = ""
			notes[i] = was + " kept"
		} else {
			notes[i] = was + " -> " + values[i]
		}
	}
	note := "blanks: " + strings.Join(notes, ", ")
	if unused != "" {
		note += "; " + unused
	}
	return values, note, nil
}

// takes reports whether an example has a blank for text, or one for a
// number.
func (ex *example) takes(text bool) bool {
	for _, b := range ex.blanks {
		if b.text == text {
			return true
		}
	}
	return false
}

// place puts the values of a request into an example's blanks. ws holds the
// request's words outside its quotes and quoted its texts. It returns the
// new source text for each blank, or "" for a blank the request has nothing
// for. The writer uses it too, with the words and the one text of a piece.
func (c *code) place(e int, ws, quoted []string) ([]string, error) {
	ex := c.examples[e]
	var numberSlots, textSlots []int
	for i, b := range ex.blanks {
		if b.text {
			textSlots = append(textSlots, i)
		} else {
			numberSlots = append(numberSlots, i)
		}
	}
	source := c.decls[ex.decl]
	values := make([]string, len(ex.blanks))
	tooMany := func(slots int, one string, found []string, many string) error {
		room := "1 blank"
		if slots > 1 {
			room = fmt.Sprintf("%d blanks", slots)
		}
		return fmt.Errorf("%s has %s for %s, but the request has %d %s (%s); leave only what should go into the program",
			ex.name, room, one, len(found), many, strings.Join(found, ", "))
	}

	// Numbers: first by the word in front of them, then from the back.
	var numbers, before []string
	for i, w := range ws {
		if _, ok := wholeNumber(w); ok {
			numbers, before = append(numbers, w), append(before, strings.Join(ws[max(i-1, 0):i], ""))
		}
	}
	if len(numberSlots) > 0 && len(numbers) > len(numberSlots) {
		return nil, tooMany(len(numberSlots), "numbers", numbers, "numbers")
	}
	if len(numberSlots) > 0 {
		place := make([]int, len(numbers)) // the blank each number goes into
		taken := map[int]bool{}
		waiting := 0
		for j := range numbers {
			place[j] = -1
			for _, slot := range numberSlots {
				if !taken[slot] && contains(ex.blanks[slot].cues, before[j]) {
					place[j], taken[slot] = slot, true
					break
				}
			}
			if place[j] < 0 {
				waiting++
			}
		}
		var free []int
		for _, slot := range numberSlots {
			if !taken[slot] {
				free = append(free, slot)
			}
		}
		free = free[len(free)-waiting:]
		for j, text := range numbers {
			if place[j] < 0 {
				place[j], free = free[0], free[1:]
			}
			b := ex.blanks[place[j]]
			n, _ := wholeNumber(text)
			if n < b.min || n > b.max {
				return nil, fmt.Errorf("%s takes a number from %d to %d where it has %s; %s is outside that",
					ex.name, b.min, b.max, source[b.at:b.at+b.size], text)
			}
			values[place[j]] = strconv.Itoa(n)
		}
	}

	// Text: from the back.
	if len(textSlots) > 0 && len(quoted) > len(textSlots) {
		return nil, tooMany(len(textSlots), "text", quoted, "pieces of text in quotes")
	}
	if len(textSlots) > 0 {
		textSlots = textSlots[len(textSlots)-len(quoted):]
		for i, text := range quoted {
			value, err := textValue(ex.name, text)
			if err != nil {
				return nil, err
			}
			values[textSlots[i]] = value
		}
	}
	return values, nil
}

func contains(list []string, word string) bool {
	for _, w := range list {
		if w == word {
			return true
		}
	}
	return false
}

// fillIn returns a function's source with new values in its blanks.
func (ex *example) fillIn(source string, values []string) string {
	// Work from the end of the source so earlier positions stay right.
	done := make([]bool, len(values))
	for range values {
		next := -1
		for i, b := range ex.blanks {
			if !done[i] && (next < 0 || b.at > ex.blanks[next].at) {
				next = i
			}
		}
		done[next] = true
		if b := ex.blanks[next]; values[next] != "" {
			source = source[:b.at] + values[next] + source[b.at+b.size:]
		}
	}
	return source
}

// edgeValues returns the two sets of values a function is tried with when
// it is checked: every number at its smallest, then every number at its
// largest. Text blanks get awkward text both times.
func (ex *example) edgeValues() [2][]string {
	var out [2][]string
	for _, b := range ex.blanks {
		low, high := strconv.Itoa(b.min), strconv.Itoa(b.max)
		if b.text {
			low = quote(`Zoë said "hi" \ 100%`)
			high = quote(strings.Repeat("0123456789", textMax/10))
		}
		out[0], out[1] = append(out[0], low), append(out[1], high)
	}
	return out
}
