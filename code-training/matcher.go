package main

// The matcher decides which example function a request is asking for. It is
// the same word-vote labeler as the main txt2gguf program: every word in the
// labels gets a weight for every function, and the function with the highest
// total wins. Here a "word" is a word family: all its spellings share one
// row of weights (see families.go).

import (
	"math"
	"unicode"
)

const (
	epochs    = 200
	learnRate = 0.5
	l2        = 1e-4
)

// sample is one label, as word ids, with the function it belongs to.
type sample struct {
	class int
	feats []int
}

type matcher struct {
	vocab   []string       // the name of each word family
	index   map[string]int // every known spelling -> its family
	classes int
	weights []float32 // classes rows of len(vocab)
}

func newMatcher(classes int, vocab []string) *matcher {
	m := &matcher{
		vocab:   vocab,
		index:   make(map[string]int, len(vocab)),
		classes: classes,
		weights: make([]float32, classes*len(vocab)),
	}
	for i, w := range vocab {
		m.index[w] = i
	}
	return m
}

// words splits text the way llama.cpp's word-piece tokenizer does, so this
// program and Ollama see the same words: lowercase, split on spaces, with each
// punctuation mark, ASCII symbol and CJK character as a word of its own.
func words(s string) []string {
	var out []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		switch {
		case unicode.IsSpace(r):
			flush()
		case r == 0 || r == unicode.ReplacementChar || unicode.Is(unicode.C, r):
			// dropped
		case unicode.IsPunct(r) || (r < 0x7F && unicode.IsSymbol(r)) || isCJK(r):
			flush()
			out = append(out, string(r))
		default:
			cur = append(cur, unicode.ToLower(r))
		}
	}
	flush()
	return out
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) ||
		(r >= 0x20000 && r <= 0x2A6DF) || (r >= 0x2A700 && r <= 0x2B73F) ||
		(r >= 0x2B740 && r <= 0x2B81F) || (r >= 0x2B920 && r <= 0x2CEAF) ||
		(r >= 0xF900 && r <= 0xFAFF) || (r >= 0x2F800 && r <= 0x2FA1F)
}

// lookup returns the known words of a request. A repeated word counts twice.
func (m *matcher) lookup(toks []string) []int {
	var out []int
	for _, t := range toks {
		if i, ok := m.index[t]; ok {
			out = append(out, i)
		}
	}
	return out
}

// probs returns how strongly the words point at each function, as shares
// that add up to 1.
func (m *matcher) probs(feats []int) []float64 {
	x := 1 / math.Sqrt(float64(max(len(feats), 1)))
	p := make([]float64, m.classes)
	hi := math.Inf(-1)
	for c := range p {
		sum := 0.0
		for _, f := range feats {
			sum += float64(m.weights[c*len(m.vocab)+f]) * x
		}
		p[c] = sum
		hi = math.Max(hi, sum)
	}
	total := 0.0
	for c := range p {
		p[c] = math.Exp(p[c] - hi)
		total += p[c]
	}
	for c := range p {
		p[c] /= total
	}
	return p
}

// train fits the weights. The shuffle uses a fixed seed, so the same examples
// always give the same model. snippets.html uses the same steps.
func (m *matcher) train(data []sample) {
	seed := uint32(1)
	random := func() float64 {
		seed = seed*1664525 + 1013904223
		return float64(seed) / (1 << 32)
	}
	order := make([]int, len(data))
	for i := range order {
		order[i] = i
	}
	for e := 0; e < epochs; e++ {
		for i := len(order) - 1; i > 0; i-- {
			j := int(random() * float64(i+1))
			order[i], order[j] = order[j], order[i]
		}
		for _, i := range order {
			ex := data[i]
			x := 1 / math.Sqrt(float64(len(ex.feats)))
			for c, p := range m.probs(ex.feats) {
				grad := p
				if c == ex.class {
					grad--
				}
				for _, f := range ex.feats {
					w := &m.weights[c*len(m.vocab)+f]
					*w = float32(float64(*w) - learnRate*(grad*x+l2*float64(*w)))
				}
			}
		}
	}
}

func best(p []float64) int {
	b := 0
	for i := range p {
		if p[i] > p[b] {
			b = i
		}
	}
	return b
}
