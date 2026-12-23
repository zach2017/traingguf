package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelfile(t *testing.T) {
	rows := []row{{label: "good", sentence: `"wow"`}, {label: "bad", sentence: "it broke"}}
	for i := 0; i < 20; i++ {
		rows = append(rows, row{label: "good", sentence: "fine"})
	}
	text, used, err := buildModelfile(rows, "llama3.2")
	if err != nil {
		t.Fatal(err)
	}
	if used != examplesPerLabel+1 {
		t.Errorf("used %d examples, want %d", used, examplesPerLabel+1)
	}
	for _, want := range []string{"FROM llama3.2\n", "- bad\n- good\n", `MESSAGE user """ "wow" """`, `MESSAGE assistant """bad"""`} {
		if !strings.Contains(text, want) {
			t.Errorf("Modelfile is missing %q", want)
		}
	}
	if _, _, err := buildModelfile(rows[2:], "llama3.2"); err == nil {
		t.Error("expected an error with only one label")
	}
}

func TestAsk(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Model string }
		json.NewDecoder(r.Body).Decode(&req)
		if r.URL.Path != "/api/chat" || req.Model != "m" {
			http.Error(w, "model not found", http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"message":{"role":"assistant","content":" Good.\n"}}`))
	}))
	defer srv.Close()
	if got, err := ask(srv.URL, "m", "hi"); err != nil || got != "Good" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := ask(srv.URL, "missing", "hi"); err == nil {
		t.Error("expected an error for a missing model")
	}
}

func TestGGUFBase(t *testing.T) {
	dir := t.TempDir()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	os.WriteFile("llm.gguf", append([]byte("GGUF"), make([]byte, 64)...), 0o644)
	os.WriteFile("mine.gguf", newModel([]string{"a", "b"}, []string{"x"}).encode(), 0o644)
	os.WriteFile("old.gguf", []byte("GGUF....general.architecture...."+oldArch), 0o644)
	os.WriteFile("text.gguf", []byte("hello"), 0o644)

	if from, own, err := ggufBase("llm.gguf"); err != nil || own || from != "./llm.gguf" {
		t.Errorf("got %q, %v, %v", from, own, err)
	}
	abs := filepath.Join(dir, "mine.gguf")
	if from, own, err := ggufBase(abs); err != nil || !own || from != abs {
		t.Errorf("got %q, %v, %v", from, own, err)
	}
	for _, bad := range []string{"old.gguf", "text.gguf", "missing.gguf"} {
		if _, _, err := ggufBase(bad); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}

	// A model made here gets a Modelfile that loads it directly.
	if err := runModelfile("unused.txt", "Modelfile", "mine.gguf"); err != nil {
		t.Fatal(err)
	}
	text, _ := os.ReadFile("Modelfile")
	if !strings.Contains(string(text), "FROM ./mine.gguf\n") {
		t.Errorf("Modelfile does not load the model:\n%s", text)
	}
}

// A .gguf name is scored by this program, with no Ollama involved.
func TestScoreModelFile(t *testing.T) {
	dir := t.TempDir()
	m := newModel([]string{"bad", "good"}, []string{"broke", "great"})
	m.train([]example{{0, []int{0}}, {1, []int{1}}})
	model, labeled := filepath.Join(dir, "m.gguf"), filepath.Join(dir, "test.txt")
	os.WriteFile(model, m.encode(), 0o644)
	os.WriteFile(labeled, []byte("good\tIt works great!\nbad\tit BROKE\nbad\tzzz\n"), 0o644)
	if err := runScore("http://127.0.0.1:1", model, labeled); err != nil {
		t.Fatal(err)
	}
	if err := runScore("", filepath.Join(dir, "missing.gguf"), labeled); err == nil {
		t.Error("expected an error for a missing model file")
	}
}
