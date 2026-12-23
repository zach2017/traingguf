package main

// The GGUF file holds the labeler as a one-layer language model in the "llama"
// architecture, so Ollama and llama.cpp can load it:
//
//   - Tokenizer: one token per training word, so a sentence becomes its words.
//     Words the model has not seen become [UNK].
//   - Embedding: each word token carries its weight for every label.
//   - Attention: every position looks at all tokens equally, which averages
//     those weights into one score per label.
//   - Output: the token for the label with the highest score wins, and after a
//     label token the model ends its reply.
//
// A sentence therefore gets the same label here and in Ollama.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

const (
	alignment = 32

	// GGUF metadata value types.
	typeUint32  = 4
	typeInt32   = 5
	typeFloat32 = 6
	typeBool    = 7
	typeString  = 8
	typeArray   = 9

	// Token types.
	tokenNormal  = 1
	tokenUnknown = 2
	tokenControl = 3

	// Special token ids. Word tokens follow, then label tokens.
	tokPad, tokUnk, tokBos, tokSep, tokEos, tokMask = 0, 1, 2, 3, 4, 5
	numSpecial                                      = 6

	wordMark = "\u2581" // llama.cpp marks the start of a word with this

	// What Ollama answers when it knows none of the words in a sentence.
	fallback = "unknown"

	// Shows the model only the newest message, so earlier chat turns don't
	// leak into the label.
	chatTemplate = `{% for message in messages %}{% if loop.last %}{{ message['content'] }}{% endif %}{% endfor %}`

	// Output scales. Label scores are multiplied by gain so the best label
	// wins clearly; the rest keep every other token far behind.
	gain       = 1e5
	labelBase  = 2 * gain // lifts every label above the non-label tokens
	afterLabel = 10 * gain
	fallbackBy = 10 // how far "unknown" leads when no word is known
)

// encode packs the model into a GGUF file.
func (m *model) encode() []byte {
	nl, nv := len(m.labels), len(m.vocab)

	// Embedding layout: word weights, then label scores, then two helpers.
	dim := (2*nl + 2 + 7) / 8 * 8
	score, flag, fill := nl, 2*nl, 2*nl+1

	tokens := []string{"[PAD]", "[UNK]", "[BOS]", "[SEP]", "[EOS]", "[MASK]"}
	types := []int32{tokenControl, tokenUnknown, tokenControl, tokenControl, tokenControl, tokenControl}
	for _, w := range m.vocab {
		tokens = append(tokens, wordMark+w)
	}
	tokens = append(tokens, m.labels...)
	hasFallback := true
	for _, l := range m.labels {
		hasFallback = hasFallback && l != fallback
	}
	if hasFallback {
		tokens = append(tokens, fallback)
	}
	for len(types) < len(tokens) {
		types = append(types, tokenNormal)
	}

	// Scale the weights so no word uses more than half of a vector's length.
	longest := 0.0
	for w := 0; w < nv; w++ {
		sq := 0.0
		for l := 0; l < nl; l++ {
			sq += sqr(m.weights[l*nv+w])
		}
		longest = math.Max(longest, math.Sqrt(sq))
	}
	half := math.Sqrt(float64(dim) / 2)
	scale := float32(1)
	if longest > 0 {
		scale = float32(half / longest)
	}

	// Every embedding gets the same length, so the model's normalization
	// treats all tokens alike; the "fill" entry makes up the difference.
	embd := make([]float32, len(tokens)*dim)
	head := make([]float32, len(tokens)*dim)
	firstLabel := numSpecial + nv
	for t := range tokens {
		e, h := embd[t*dim:(t+1)*dim], head[t*dim:(t+1)*dim]
		used := 0.0
		switch {
		case t == tokEos:
			h[flag] = gain // wins right after a label
		case t >= firstLabel:
			e[flag] = float32(half)
			used = sqr(e[flag])
			h[fill] = labelBase
			h[flag] = -afterLabel
			l := t - firstLabel
			if l < nl {
				h[score+l] = gain
			}
			if tokens[t] == fallback { // also when "unknown" is one of the labels
				h[fill] += float32(fallbackBy / half)
			}
		case t >= numSpecial:
			for l := 0; l < nl; l++ {
				e[l] = scale * m.weights[l*nv+t-numSpecial]
				used += sqr(e[l])
			}
		}
		e[fill] = float32(math.Sqrt(float64(dim) - used))
	}

	ones := make([]float32, dim)
	identity := make([]float32, dim*dim)
	toScore := make([]float32, dim*dim) // moves averaged word weights into the score entries
	for i := range ones {
		ones[i] = 1
		identity[i*dim+i] = 1
	}
	for l := 0; l < nl; l++ {
		toScore[(score+l)*dim+l] = 1
	}
	zeros := make([]float32, dim*dim)

	tensors := []struct {
		name string
		dims []int
		data []float32
	}{
		{"token_embd.weight", []int{dim, len(tokens)}, embd},
		{"blk.0.attn_norm.weight", []int{dim}, ones},
		{"blk.0.attn_q.weight", []int{dim, dim}, zeros},
		{"blk.0.attn_k.weight", []int{dim, dim}, zeros},
		{"blk.0.attn_v.weight", []int{dim, dim}, identity},
		{"blk.0.attn_output.weight", []int{dim, dim}, toScore},
		{"blk.0.ffn_norm.weight", []int{dim}, ones},
		{"blk.0.ffn_gate.weight", []int{dim, dim}, zeros},
		{"blk.0.ffn_up.weight", []int{dim, dim}, zeros},
		{"blk.0.ffn_down.weight", []int{dim, dim}, zeros},
		{"output_norm.weight", []int{dim}, ones},
		{"output.weight", []int{dim, len(tokens)}, head},
	}

	w := &writer{}
	w.WriteString("GGUF")
	w.num(uint32(3))
	w.num(uint64(len(tensors)))
	countAt := w.Len()
	w.num(uint64(0)) // metadata count, filled in below

	w.kv("general.architecture", "llama")
	w.kv("general.name", "txt2gguf sentence labeler")
	w.kv("txt2gguf.labels", m.labels)
	w.kv("txt2gguf.word_count", uint32(nv))
	w.kv("txt2gguf.scale", scale)
	w.kv("general.file_type", uint32(0)) // all F32
	w.kv("general.alignment", uint32(alignment))
	w.kv("llama.context_length", uint32(4096))
	w.kv("llama.embedding_length", uint32(dim))
	w.kv("llama.feed_forward_length", uint32(dim))
	w.kv("llama.block_count", uint32(1))
	w.kv("llama.attention.head_count", uint32(1))
	w.kv("llama.attention.head_count_kv", uint32(1))
	w.kv("llama.attention.layer_norm_rms_epsilon", float32(1e-5))
	w.kv("llama.rope.dimension_count", uint32(dim))
	w.kv("llama.vocab_size", uint32(len(tokens)))
	w.kv("tokenizer.ggml.model", "bert")
	w.kv("tokenizer.ggml.tokens", tokens)
	w.kv("tokenizer.ggml.token_type", types)
	w.kv("tokenizer.ggml.padding_token_id", uint32(tokPad))
	w.kv("tokenizer.ggml.unknown_token_id", uint32(tokUnk))
	w.kv("tokenizer.ggml.bos_token_id", uint32(tokBos))
	w.kv("tokenizer.ggml.seperator_token_id", uint32(tokSep)) // llama.cpp's spelling
	w.kv("tokenizer.ggml.eos_token_id", uint32(tokEos))
	w.kv("tokenizer.ggml.mask_token_id", uint32(tokMask))
	w.kv("tokenizer.ggml.normalizer.lowercase", true)
	w.kv("tokenizer.ggml.normalizer.strip_accents", false)
	w.kv("tokenizer.chat_template", chatTemplate)
	binary.LittleEndian.PutUint64(w.Bytes()[countAt:], uint64(w.kvs))

	offset := 0
	for _, t := range tensors {
		w.str(t.name)
		w.num(uint32(len(t.dims)))
		for _, d := range t.dims { // GGUF lists the fastest-changing dimension first
			w.num(uint64(d))
		}
		w.num(uint32(0)) // F32
		w.num(uint64(offset))
		offset += alignUp(4 * len(t.data))
	}
	for _, t := range tensors {
		w.pad()
		w.num(t.data)
	}
	w.pad()
	return w.Bytes()
}

func sqr(v float32) float64 { return float64(v) * float64(v) }

func alignUp(n int) int { return (n + alignment - 1) / alignment * alignment }

type writer struct {
	bytes.Buffer
	kvs int
}

func (w *writer) num(v any) { binary.Write(&w.Buffer, binary.LittleEndian, v) }

func (w *writer) str(s string) {
	w.num(uint64(len(s)))
	w.WriteString(s)
}

func (w *writer) pad() {
	for w.Len()%alignment != 0 {
		w.WriteByte(0)
	}
}

// kv writes one metadata entry.
func (w *writer) kv(key string, value any) {
	w.kvs++
	w.str(key)
	switch v := value.(type) {
	case string:
		w.num(uint32(typeString))
		w.str(v)
	case uint32:
		w.num(uint32(typeUint32))
		w.num(v)
	case float32:
		w.num(uint32(typeFloat32))
		w.num(v)
	case bool:
		w.num(uint32(typeBool))
		w.num(v)
	case []string:
		w.num(uint32(typeArray))
		w.num(uint32(typeString))
		w.num(uint64(len(v)))
		for _, s := range v {
			w.str(s)
		}
	case []int32:
		w.num(uint32(typeArray))
		w.num(uint32(typeInt32))
		w.num(uint64(len(v)))
		w.num(v)
	default:
		panic(fmt.Sprintf("unsupported metadata type %T", value))
	}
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

// value reads a metadata value: a string, a []string, or a number as float64.
// Other values are skipped and returned as nil.
func (r *reader) value(t uint32) any {
	sizes := map[uint32]int64{0: 1, 1: 1, 2: 2, 3: 2, typeInt32: 4, typeBool: 1, 10: 8, 11: 8, 12: 8}
	switch t {
	case typeString:
		return r.str()
	case typeUint32:
		return float64(r.u32())
	case typeFloat32:
		var v float32
		r.num(&v)
		return float64(v)
	case typeArray:
		var out []string
		elem := r.u32()
		for n := r.u64(); n > 0 && r.err == nil; n-- {
			if s, ok := r.value(elem).(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	if sizes[t] == 0 && r.err == nil {
		r.err = fmt.Errorf("unknown metadata type %d", t)
	}
	r.Seek(sizes[t], io.SeekCurrent)
	return nil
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

	meta := map[string]any{}
	for i := uint64(0); i < nKV && r.err == nil; i++ {
		key := r.str()
		meta[key] = r.value(r.u32())
	}
	embdAt, dim := -1, 0
	for i := uint64(0); i < nTensors && r.err == nil; i++ {
		name := r.str()
		dims := make([]uint64, r.u32()%8)
		r.num(dims)
		r.u32() // tensor type, always F32 here
		if offset := r.u64(); name == "token_embd.weight" && len(dims) == 2 {
			embdAt, dim = int(offset), int(dims[0])
		}
	}
	if r.err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, r.err)
	}

	labels, _ := meta["txt2gguf.labels"].([]string)
	tokens, _ := meta["tokenizer.ggml.tokens"].([]string)
	nv, _ := meta["txt2gguf.word_count"].(float64)
	scale, _ := meta["txt2gguf.scale"].(float64)
	if meta["general.architecture"] == oldArch {
		return nil, fmt.Errorf("%s was made by an older version of txt2gguf; train it again", path)
	}
	if len(labels) < 2 || scale <= 0 || embdAt < 0 || dim < len(labels) || numSpecial+int(nv) > len(tokens) {
		return nil, fmt.Errorf("%s was not made by txt2gguf", path)
	}

	vocab := make([]string, int(nv))
	for i := range vocab {
		vocab[i] = strings.TrimPrefix(tokens[numSpecial+i], wordMark)
	}
	m := newModel(labels, vocab)
	embd := make([]float32, len(tokens)*dim)
	dataAt := alignUp(len(raw) - r.Len())
	r.Reader = bytes.NewReader(raw)
	r.Seek(int64(dataAt+embdAt), io.SeekStart)
	r.num(embd)
	if r.err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, r.err)
	}
	for w := range vocab {
		for l := range labels {
			m.weights[l*len(vocab)+w] = float32(float64(embd[(numSpecial+w)*dim+l]) / scale)
		}
	}
	return m, nil
}

// Architecture name used by the first version of this program, whose files
// Ollama could not load.
const oldArch = "text-classifier"
