// txt2gguf trains a small text classifier from labeled sentences and stores it
// as a GGUF v3 file.
//
//	go run main.go train training.txt model.gguf
//	go run main.go predict model.gguf "some sentence"
//
// Each line of the training file is: label<TAB>sentence
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"sort"
	"strings"
	"unicode"
)

const (
	arch      = "text-classifier"
	alignment = 32
	epochs    = 200
	learnRate = 0.5
	l2        = 1e-4

	// GGUF metadata value types used here.
	typeUint32 = 4
	typeString = 8
	typeArray  = 9

	// GGML tensor type.
	tensorF32 = 0
)

type example struct {
	label int
	feats []int
}

// model is a softmax classifier: score[label] = weights[label]·x + bias[label].
type model struct {
	labels  []string
	vocab   []string
	index   map[string]int
	weights []float32 // len(labels) rows of len(vocab)
	bias    []float32
}

func main() {
	var err error
	switch {
	case len(os.Args) == 4 && os.Args[1] == "train":
		err = runTrain(os.Args[2], os.Args[3])
	case len(os.Args) == 4 && os.Args[1] == "predict":
		err = runPredict(os.Args[2], os.Args[3])
	default:
		err = fmt.Errorf("usage:\n  txt2gguf train <training.txt> <model.gguf>\n  txt2gguf predict <model.gguf> \"sentence\"")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func runTrain(in, out string) error {
	m, data, err := load(in)
	if err != nil {
		return err
	}
	fmt.Printf("%d sentences, %d labels %v, %d features\n", len(data), len(m.labels), m.labels, len(m.vocab))
	m.train(data)

	correct := 0
	for _, ex := range data {
		if best(m.probs(ex.feats)) == ex.label {
			correct++
		}
	}
	fmt.Printf("training accuracy: %.1f%%\n", 100*float64(correct)/float64(len(data)))

	if err := os.WriteFile(out, m.encode(), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", out)
	return nil
}

func runPredict(path, sentence string) error {
	m, err := readGGUF(path)
	if err != nil {
		return err
	}
	feats := m.lookup(tokens(sentence))
	if len(feats) == 0 {
		return fmt.Errorf("none of those words appeared in the training file")
	}
	p := m.probs(feats)
	fmt.Printf("prediction: %s\n", m.labels[best(p)])
	for i, l := range m.labels {
		fmt.Printf("  %-15s %.1f%%\n", l, 100*p[i])
	}
	return nil
}

// ---------- reading the text file ----------

func load(path string) (*model, []example, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	type row struct {
		label string
		toks  []string
	}
	var rows []row
	labelSet, vocabSet := map[string]bool{}, map[string]bool{}

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if n == 1 {
			line = strings.TrimPrefix(line, "\ufeff") // Windows byte-order mark
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		label, sentence, ok := strings.Cut(line, "\t")
		label = strings.TrimSpace(label)
		if !ok || label == "" {
			return nil, nil, fmt.Errorf("line %d: expected label<TAB>sentence, got %q", n, line)
		}
		toks := tokens(sentence)
		if len(toks) == 0 {
			return nil, nil, fmt.Errorf("line %d: sentence has no words", n)
		}
		rows = append(rows, row{label, toks})
		labelSet[label] = true
		for _, t := range toks {
			vocabSet[t] = true
		}
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}
	if len(labelSet) < 2 {
		return nil, nil, fmt.Errorf("need at least 2 different labels, found %d", len(labelSet))
	}

	m := newModel(sortedKeys(labelSet), sortedKeys(vocabSet))
	labelIndex := map[string]int{}
	for i, l := range m.labels {
		labelIndex[l] = i
	}
	var data []example
	for _, r := range rows {
		data = append(data, example{labelIndex[r.label], m.lookup(r.toks)})
	}
	return m, data, nil
}

// tokens returns the unique lowercase words and word pairs in s.
func tokens(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '\''
	})
	seen := map[string]bool{}
	for i, w := range words {
		seen[w] = true
		if i > 0 {
			seen[words[i-1]+" "+w] = true
		}
	}
	return sortedKeys(seen)
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---------- the classifier ----------

func newModel(labels, vocab []string) *model {
	m := &model{
		labels:  labels,
		vocab:   vocab,
		index:   make(map[string]int, len(vocab)),
		weights: make([]float32, len(labels)*len(vocab)),
		bias:    make([]float32, len(labels)),
	}
	for i, t := range vocab {
		m.index[t] = i
	}
	return m
}

func (m *model) lookup(toks []string) []int {
	var out []int
	for _, t := range toks {
		if i, ok := m.index[t]; ok {
			out = append(out, i)
		}
	}
	return out
}

func (m *model) probs(feats []int) []float64 {
	x := 1 / math.Sqrt(float64(max(len(feats), 1)))
	p := make([]float64, len(m.labels))
	hi := math.Inf(-1)
	for l := range p {
		sum := float64(m.bias[l])
		for _, f := range feats {
			sum += float64(m.weights[l*len(m.vocab)+f]) * x
		}
		p[l] = sum
		hi = math.Max(hi, sum)
	}
	total := 0.0
	for l := range p {
		p[l] = math.Exp(p[l] - hi)
		total += p[l]
	}
	for l := range p {
		p[l] /= total
	}
	return p
}

func (m *model) train(data []example) {
	rng := rand.New(rand.NewSource(1))
	for e := 0; e < epochs; e++ {
		for _, i := range rng.Perm(len(data)) {
			ex := data[i]
			x := 1 / math.Sqrt(float64(len(ex.feats)))
			for l, p := range m.probs(ex.feats) {
				grad := p
				if l == ex.label {
					grad--
				}
				m.bias[l] -= float32(learnRate * grad)
				for _, f := range ex.feats {
					w := &m.weights[l*len(m.vocab)+f]
					*w -= float32(learnRate * (grad*x + l2*float64(*w)))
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

// ---------- writing GGUF ----------

type writer struct{ bytes.Buffer }

func (w *writer) num(v any) { binary.Write(&w.Buffer, binary.LittleEndian, v) }
func (w *writer) str(s string) {
	w.num(uint64(len(s)))
	w.WriteString(s)
}
func (w *writer) kvString(k, v string) { w.str(k); w.num(uint32(typeString)); w.str(v) }
func (w *writer) kvUint32(k string, v uint32) {
	w.str(k)
	w.num(uint32(typeUint32))
	w.num(v)
}
func (w *writer) kvStrings(k string, vs []string) {
	w.str(k)
	w.num(uint32(typeArray))
	w.num(uint32(typeString))
	w.num(uint64(len(vs)))
	for _, v := range vs {
		w.str(v)
	}
}
func (w *writer) tensorInfo(name string, offset uint64, dims ...int) {
	w.str(name)
	w.num(uint32(len(dims)))
	for _, d := range dims {
		w.num(uint64(d))
	}
	w.num(uint32(tensorF32))
	w.num(offset)
}
func (w *writer) pad() {
	for w.Len()%alignment != 0 {
		w.WriteByte(0)
	}
}

func alignUp(n int) int { return (n + alignment - 1) / alignment * alignment }

func (m *model) encode() []byte {
	w := &writer{}
	w.WriteString("GGUF")
	w.num(uint32(3)) // version
	w.num(uint64(2)) // tensor count
	w.num(uint64(5)) // metadata count

	w.kvString("general.architecture", arch)
	w.kvString("general.name", "txt2gguf classifier")
	w.kvUint32("general.alignment", alignment)
	w.kvStrings(arch+".labels", m.labels)
	w.kvStrings(arch+".vocab", m.vocab)

	// GGUF lists the fastest-changing dimension first.
	w.tensorInfo("classifier.weight", 0, len(m.vocab), len(m.labels))
	w.tensorInfo("classifier.bias", uint64(alignUp(4*len(m.weights))), len(m.labels))

	w.pad()
	w.num(m.weights)
	w.pad()
	w.num(m.bias)
	w.pad()
	return w.Bytes()
}

// ---------- reading back GGUF files made by this program ----------

type reader struct {
	*bytes.Reader
	err error
}

func (r *reader) num(v any) {
	if r.err == nil {
		r.err = binary.Read(r.Reader, binary.LittleEndian, v)
	}
}
func (r *reader) u32() (v uint32) { r.num(&v); return }
func (r *reader) u64() (v uint64) { r.num(&v); return }
func (r *reader) str() string {
	n := r.u64()
	if r.err == nil && n > uint64(r.Len()) {
		r.err = io.ErrUnexpectedEOF
	}
	if r.err != nil {
		return ""
	}
	b := make([]byte, n)
	_, r.err = io.ReadFull(r.Reader, b)
	return string(b)
}

func readGGUF(path string) (*model, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(raw, []byte("GGUF")) {
		return nil, fmt.Errorf("%s is not a GGUF file", path)
	}
	r := &reader{Reader: bytes.NewReader(raw[4:])}
	if v := r.u32(); v != 3 {
		return nil, fmt.Errorf("unsupported GGUF version %d", v)
	}
	nTensors, nKV := r.u64(), r.u64()

	strs, lists := map[string]string{}, map[string][]string{}
	for i := uint64(0); i < nKV && r.err == nil; i++ {
		key := r.str()
		switch t := r.u32(); t {
		case typeUint32:
			r.u32()
		case typeString:
			strs[key] = r.str()
		case typeArray:
			if et := r.u32(); et != typeString {
				return nil, fmt.Errorf("%s was not made by txt2gguf", path)
			}
			for n := r.u64(); n > 0 && r.err == nil; n-- {
				lists[key] = append(lists[key], r.str())
			}
		default:
			return nil, fmt.Errorf("%s was not made by txt2gguf", path)
		}
	}
	if r.err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, r.err)
	}
	if strs["general.architecture"] != arch {
		return nil, fmt.Errorf("%s was not made by txt2gguf", path)
	}

	offsets := map[string]uint64{}
	for i := uint64(0); i < nTensors && r.err == nil; i++ {
		name := r.str()
		for d := r.u32(); d > 0 && r.err == nil; d-- {
			r.u64()
		}
		r.u32() // tensor type, always F32 here
		offsets[name] = r.u64()
	}

	m := newModel(lists[arch+".labels"], lists[arch+".vocab"])
	start := int64(alignUp(len(raw) - r.Len()))
	r.Reader = bytes.NewReader(raw)
	r.Seek(start+int64(offsets["classifier.weight"]), io.SeekStart)
	r.num(m.weights)
	r.Seek(start+int64(offsets["classifier.bias"]), io.SeekStart)
	r.num(m.bias)
	if r.err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, r.err)
	}
	return m, nil
}
