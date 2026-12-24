package main

// Checking the model after it has been loaded into Ollama.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const ollamaURL = "http://localhost:11434"

// runCheckOllama sends every test request, every label-free nonsense request
// included, to an Ollama model and compares each answer with the program this
// code's model picks for the same text. Both are the stored program, as the
// example is written: blanks are filled later, outside the model.
func runCheckOllama(url, name, modelPath, requestsPath string) error {
	m, c, err := readModel(modelPath)
	if err != nil {
		return err
	}
	requests, err := readRequests(requestsPath)
	if err != nil {
		return err
	}
	requests = append(requests, request{text: "xyzzy plugh"}) // no known words

	same := 0
	for _, r := range requests {
		want := unknownText
		if class, _, err := m.pick(r.text); err == nil {
			want = c.program([]int{class})
		}
		got, err := ask(url, name, r.text)
		if err != nil {
			return err
		}
		if strings.TrimSpace(got) == strings.TrimSpace(want) {
			same++
		} else {
			fmt.Printf("DIFFERENT for %q\n--- Ollama answered ---\n%s\n--- expected ---\n%s\n", r.text, got, want)
		}
	}
	fmt.Printf("Ollama check: %d of %d answers from %s are identical to this program's\n", same, len(requests), name)
	if same != len(requests) {
		return fmt.Errorf("the Ollama model is out of date or was changed; run ollama create again")
	}
	return nil
}

// ask sends one message to an Ollama model and returns its reply.
func ask(url, name, message string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":    name,
		"stream":   false,
		"messages": []map[string]string{{"role": "user", "content": message}},
	})
	if err != nil {
		return "", err
	}
	client := http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Post(url+"/api/chat", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("can't reach Ollama, is it running? %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama: %s: %s", resp.Status, raw)
	}
	var reply struct {
		Message struct{ Content string }
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return "", err
	}
	return reply.Message.Content, nil
}
