package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func write(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "in.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The model read back from disk must match the one that was trained.
func TestTrainSaveLoadPredict(t *testing.T) {
	in := write(t, "# comment\n\ngood\tI love it\r\ngood\tworks great\nbad\tit broke\nbad\tterrible quality\n")
	m, data, err := load(in)
	if err != nil {
		t.Fatal(err)
	}
	m.train(data)
	out := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(out, m.encode(), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := readGGUF(out)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.labels, got.labels) || !reflect.DeepEqual(m.vocab, got.vocab) {
		t.Fatal("labels or words changed after saving and loading")
	}
	for i, w := range m.weights {
		if d := float64(w - got.weights[i]); d > 1e-5 || d < -1e-5 {
			t.Fatalf("weight %d changed after saving and loading: %v, then %v", i, w, got.weights[i])
		}
	}
	for sentence, want := range map[string]string{"Works GREAT!": "good", "it broke": "bad"} {
		if l := got.labels[best(got.probs(got.lookup(words(sentence))))]; l != want {
			t.Errorf("%q: got %s, want %s", sentence, l, want)
		}
	}
}

func TestWords(t *testing.T) {
	got := words("Don't STOP,  it's $5 (ok)\tcafé 中文")
	want := []string{"don", "'", "t", "stop", ",", "it", "'", "s", "$", "5", "(", "ok", ")", "café", "中", "文"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestBadInputIsRejected(t *testing.T) {
	for name, c := range map[string]struct{ text, want string }{
		"no tab":    {"good\tfine\nbad it broke\n", "line 2"},
		"no words":  {"good\t\u200b\n", "no words"},
		"one label": {"good\tfine\ngood\tgreat\n", "at least 2"},
		"empty":     {"", "at least 2"},
	} {
		_, _, err := load(write(t, c.text))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one containing %q", name, err, c.want)
		}
	}
}

func TestNonGGUFIsRejected(t *testing.T) {
	if _, err := readGGUF(write(t, "hello")); err == nil {
		t.Error("expected an error")
	}
}
