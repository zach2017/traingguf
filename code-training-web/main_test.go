package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	modelDir := defaultModelDir
	if _, err := os.Stat(modelDir); err != nil {
		t.Skipf("code-training model dir not found at %s: %v", modelDir, err)
	}
	s := &Server{modelDir: modelDir}
	return httptest.NewServer(s.routes())
}

func TestStatusEndpoint(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/api/status")
	if err != nil {
		t.Fatalf("GET /api/status failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var status StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !status.Ready {
		t.Fatalf("expected model ready=true, got error=%q", status.Error)
	}
	if status.ModelSize <= 0 {
		t.Fatalf("expected modelSize > 0, got %d", status.ModelSize)
	}
}

func TestChatGenerateTestAndRun(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	payload, _ := json.Marshal(ChatRequest{
		Prompt:   `say "Hello from Web" 2 times`,
		AutoTest: true,
		AutoRun:  true,
	})
	resp, err := http.Post(ts.URL+"/api/chat", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("POST /api/chat failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var chat ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if chat.Kind != "code" {
		t.Fatalf("expected kind=code, got %q (error: %s)", chat.Kind, chat.Error)
	}
	if !strings.Contains(chat.Code, "Hello from Web") {
		t.Fatalf("expected generated code to contain prompt text, got:\n%s", chat.Code)
	}
	if chat.TestResult == nil || !chat.TestResult.OK {
		t.Fatalf("expected tests to pass, got: %+v", chat.TestResult)
	}
	if chat.RunResult == nil || !chat.RunResult.OK {
		t.Fatalf("expected program run to succeed, got: %+v", chat.RunResult)
	}
	if strings.Count(chat.RunResult.Output, "Hello from Web") != 2 {
		t.Fatalf("expected 2 lines of output, got:\n%s", chat.RunResult.Output)
	}
}

func TestChatInteractiveProgramWithSampleInput(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	payload, _ := json.Marshal(ChatRequest{
		Prompt:   "ask for a name and say hello",
		AutoTest: true,
		AutoRun:  true,
	})
	resp, err := http.Post(ts.URL+"/api/chat", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("POST /api/chat failed: %v", err)
	}
	defer resp.Body.Close()

	var chat ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if chat.Kind != "code" {
		t.Fatalf("expected kind=code, got %q", chat.Kind)
	}
	if !chat.NeedsInput || len(chat.SampleInputs) == 0 {
		t.Fatalf("expected interactive program with sample inputs, got needsInput=%v sampleInputs=%v", chat.NeedsInput, chat.SampleInputs)
	}
	if chat.TestResult == nil || !chat.TestResult.OK {
		t.Fatalf("expected tests to pass, got %+v", chat.TestResult)
	}
	if chat.RunResult == nil || !chat.RunResult.OK {
		t.Fatalf("expected auto-run with sample input to succeed, got %+v", chat.RunResult)
	}
}

func TestChatCommandAndProcessEndpoint(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	// 1. Triggers command in chat
	payload, _ := json.Marshal(ChatRequest{Prompt: "triggers hello"})
	resp, err := http.Post(ts.URL+"/api/chat", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("POST /api/chat failed: %v", err)
	}
	var cmdResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&cmdResp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	resp.Body.Close()
	if cmdResp.Kind != "command" || !strings.Contains(cmdResp.CommandOutput, "sayHello") {
		t.Fatalf("expected triggers output with sayHello, got: %+v", cmdResp)
	}

	// 2. Process endpoint with custom stdin
	procPayload, _ := json.Marshal(ProcessRequest{
		Action: "run",
		Code: `package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	r := bufio.NewReader(os.Stdin)
	line, _ := r.ReadString('\n')
	fmt.Println("Hi,", strings.TrimSpace(line))
}`,
		Stdin: "Zach\n",
	})
	pResp, err := http.Post(ts.URL+"/api/process", "application/json", bytes.NewReader(procPayload))
	if err != nil {
		t.Fatalf("POST /api/process failed: %v", err)
	}
	defer pResp.Body.Close()

	var proc ProcessResponse
	if err := json.NewDecoder(pResp.Body).Decode(&proc); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if !proc.OK || proc.RunResult == nil || !strings.Contains(proc.RunResult.Output, "Hi, Zach") {
		t.Fatalf("expected Hi, Zach output, got: %+v", proc)
	}
}

func TestIndexHTMLServed(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestSchoolAndGroceryExamples(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	cases := []struct {
		name         string
		prompt       string
		wantInOutput string
	}{
		{
			name:         "school_quiz_average",
			prompt:       "average my three grades",
			wantInOutput: "",
		},
		{
			name:         "grocery_shop_change",
			prompt:       "how much change do I get at the shop",
			wantInOutput: "",
		},
		{
			name:         "grocery_total_math",
			prompt:       `print "Total cost:" 12 plus 30`,
			wantInOutput: "Total cost: 42",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload, _ := json.Marshal(ChatRequest{
				Prompt:   tc.prompt,
				AutoTest: true,
				AutoRun:  true,
			})
			resp, err := http.Post(ts.URL+"/api/chat", "application/json", bytes.NewReader(payload))
			if err != nil {
				t.Fatalf("POST /api/chat failed: %v", err)
			}
			defer resp.Body.Close()

			var chat ChatResponse
			if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
				t.Fatalf("decode failed: %v", err)
			}
			if chat.Kind != "code" {
				t.Fatalf("expected kind=code, got %q (error: %s)", chat.Kind, chat.Error)
			}
			if chat.TestResult == nil || !chat.TestResult.OK {
				t.Fatalf("expected tests to pass, got: %+v", chat.TestResult)
			}
			if chat.RunResult == nil || !chat.RunResult.OK {
				t.Fatalf("expected run to succeed, got: %+v", chat.RunResult)
			}
			if tc.wantInOutput != "" && !strings.Contains(chat.RunResult.Output, tc.wantInOutput) {
				t.Fatalf("expected output to contain %q, got:\n%s", tc.wantInOutput, chat.RunResult.Output)
			}
		})
	}
}
