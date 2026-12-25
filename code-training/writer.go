package main

// Writing new code.
//
// The chooser can only hand back a function it was given. The writer builds
// a program that was never stored: for every text in double quotes it writes
// one piece into main, in the order of the request.
//
// A piece is a tiny example marked "piece: yes" that has one blank for text:
// print a text, ask a question, print a text with the last answer. Which
// piece a text gets is decided by a second small vote, among the pieces
// only, on the words that stand around that text. Word order matters here:
// in 'ask "Name?" and say "Hi"', "ask" belongs to the first text and "say"
// to the second.
//
// The model file run by Ollama or llama.cpp holds the chooser only, so new
// code is written by this program and by the two pages.

import (
	"fmt"
	"strings"
)

// A divider ends the words that belong to the text on its left.
var dividers = wordSet("then and , ; .")

// wantsNewCode reports whether a request is one for the writer: it has text
// in quotes, a word outside the quotes is a word of the pieces, and no word
// outside the quotes points to a stored function alone. "reverse" in
// 'reverse "hello"' is such a word, so that request stays with the chooser.
func (c *code) wantsNewCode(m *matcher, request string) bool {
	texts, rest := quotedIn(request)
	if c.pieceVote == nil || len(texts) == 0 {
		return false
	}
	found := false
	for _, w := range words(rest) {
		_, ofPieces := c.pieceVote.index[w]
		if _, ofFunctions := m.index[w]; ofFunctions && !ofPieces {
			return false
		}
		found = found || ofPieces
	}
	return found
}

// newCode turns a request into steps, one piece for every text in quotes,
// and a note that lists them.
func (c *code) newCode(request string) ([]step, string, error) {
	texts, gaps := textsIn(request)

	// The words around each text: those after the last divider in front of
	// it, and those behind it up to the next divider.
	around := make([][]string, len(texts))
	for i, gap := range gaps {
		ws := words(gap)
		switch {
		case i == 0:
			around[0] = append(around[0], ws...)
		case i == len(texts):
			around[i-1] = append(around[i-1], ws...)
		default:
			cut := -1
			for k, w := range ws {
				if dividers[w] {
					cut = k
				}
			}
			if cut >= 0 {
				around[i-1] = append(around[i-1], ws[:cut]...)
			}
			around[i] = append(around[i], ws[cut+1:]...)
		}
	}

	// A text whose own words say nothing gets the piece of the text before
	// it; the first one gets what the request as a whole asks for.
	piece, _, _ := c.pieceVote.pick(strings.Join(gaps, " "))
	var steps []step
	var listed []string
	for i, text := range texts {
		if own, _, err := c.pieceVote.pick(strings.Join(around[i], " ")); err == nil {
			piece = own
		}
		e := c.funcs + piece
		value, err := textValue(c.examples[e].name, text)
		if err != nil {
			return nil, "", err
		}
		steps = append(steps, step{e, []string{value}})
		listed = append(listed, c.examples[e].name+" "+value)
	}
	return steps, fmt.Sprintf("new code, one piece for each text: %s", strings.Join(listed, ", ")), nil
}

// trainPieces trains the vote among the pieces, if there are any.
func (c *code) trainPieces() {
	if c.pieceVote != nil {
		c.pieceVote.train(c.pieceData)
	}
}
