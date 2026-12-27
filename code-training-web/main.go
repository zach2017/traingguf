package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed static/*
var staticFS embed.FS

const (
	defaultAddr     = "127.0.0.1:8080"
	defaultModelDir = `C:\Users\zcstr\traingguf\code-training`
	cmdTimeout      = 15 * time.Second
	trainTimeout    = 2 * time.Minute
	scoreTimeout    = 30 * time.Second
)

type Server struct {
	modelDir string
	trainMu  sync.RWMutex
}

type StatusResponse struct {
	OK           bool   `json:"ok"`
	Ready        bool   `json:"ready"`
	ModelDir     string `json:"modelDir"`
	CodegenPath  string `json:"codegenPath"`
	ModelFile    string `json:"modelFile"`
	ModelSize    int64  `json:"modelSize"`
	ModelModTime string `json:"modelModTime,omitempty"`
	GoVersion    string `json:"goVersion"`
	Error        string `json:"error,omitempty"`
}

type ChatRequest struct {
	Prompt   string   `json:"prompt"`
	Requests []string `json:"requests"`
	AutoTest bool     `json:"autoTest"`
	AutoRun  bool     `json:"autoRun"`
	Stdin    string   `json:"stdin"`
}

type ExecResult struct {
	OK         bool   `json:"ok"`
	ExitCode   int    `json:"exitCode"`
	Output     string `json:"output"`
	TimedOut   bool   `json:"timedOut,omitempty"`
	DurationMs int64  `json:"durationMs"`
	Error      string `json:"error,omitempty"`
}

type ChatResponse struct {
	Kind          string      `json:"kind"` // "code", "command", "error"
	Requests      []string    `json:"requests"`
	PlanLog       string      `json:"planLog,omitempty"`
	Code          string      `json:"code,omitempty"`
	TestCode      string      `json:"testCode,omitempty"`
	NeedsInput    bool        `json:"needsInput"`
	SampleInputs  []string    `json:"sampleInputs,omitempty"`
	TestResult    *ExecResult `json:"testResult,omitempty"`
	RunResult     *ExecResult `json:"runResult,omitempty"`
	CommandName   string      `json:"commandName,omitempty"`
	CommandOutput string      `json:"commandOutput,omitempty"`
	Error         string      `json:"error,omitempty"`
	DurationMs    int64       `json:"durationMs"`
}

type ProcessRequest struct {
	Action   string `json:"action"` // "test", "run", "test_and_run"
	Code     string `json:"code"`
	TestCode string `json:"testCode"`
	Stdin    string `json:"stdin"`
}

type ProcessResponse struct {
	OK         bool        `json:"ok"`
	TestResult *ExecResult `json:"testResult,omitempty"`
	RunResult  *ExecResult `json:"runResult,omitempty"`
	Error      string      `json:"error,omitempty"`
	DurationMs int64       `json:"durationMs"`
}

type CommandResponse struct {
	OK         bool   `json:"ok"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
	DurationMs int64  `json:"durationMs"`
}

func main() {
	addrDefault := os.Getenv("ADDR")
	if addrDefault == "" {
		addrDefault = defaultAddr
	}
	modelDirDefault := os.Getenv("CODE_MODEL_DIR")
	if modelDirDefault == "" {
		modelDirDefault = defaultModelDir
	}

	addr := flag.String("addr", addrDefault, "HTTP listen address")
	modelDir := flag.String("model-dir", modelDirDefault, "Path to code-training model directory")
	flag.Parse()

	srv := &Server{modelDir: *modelDir}
	mux := srv.routes()

	log.Printf("Code Training Web Server listening on http://%s", *addr)
	log.Printf("Using code-training backend directory: %s", *modelDir)

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/process", s.handleProcess)
	mux.HandleFunc("/api/triggers", s.handleTriggers)
	mux.HandleFunc("/api/words", s.handleWords)
	mux.HandleFunc("/api/score", s.handleScore)
	mux.HandleFunc("/api/train", s.handleTrain)

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return mux
}

func (s *Server) codegenBinary() string {
	name := "codegen"
	if runtime.GOOS == "windows" {
		name = "codegen.exe"
	}
	return filepath.Join(s.modelDir, name)
}

func (s *Server) modelPath() string {
	return filepath.Join(s.modelDir, "code-model.gguf")
}

func (s *Server) runCodegen(ctx context.Context, args ...string) (stdout, stderr string, err error) {
	bin := s.codegenBinary()
	if _, statErr := os.Stat(bin); statErr != nil {
		return "", "", fmt.Errorf("codegen binary not found at %s: %w", bin, statErr)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = s.modelDir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err = cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.trainMu.RLock()
	defer s.trainMu.RUnlock()

	resp := StatusResponse{
		OK:          true,
		ModelDir:    s.modelDir,
		CodegenPath: s.codegenBinary(),
		ModelFile:   s.modelPath(),
		GoVersion:   runtime.Version(),
	}
	if _, err := os.Stat(resp.CodegenPath); err != nil {
		resp.Error = fmt.Sprintf("codegen executable missing: %v", err)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	info, err := os.Stat(resp.ModelFile)
	if err != nil {
		resp.Error = fmt.Sprintf("code-model.gguf missing: %v", err)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	resp.ModelSize = info.Size()
	resp.ModelModTime = info.ModTime().Format(time.RFC3339)
	resp.Ready = true
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	start := time.Now()
	var req ChatRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ChatResponse{
			Kind:       "error",
			Error:      "Invalid JSON request: " + err.Error(),
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}

	// Build normalized requests slice.
	var requests []string
	if len(req.Requests) > 0 {
		for _, item := range req.Requests {
			if t := strings.TrimSpace(item); t != "" {
				requests = append(requests, t)
			}
		}
	} else if trimmed := strings.TrimSpace(req.Prompt); trimmed != "" {
		for _, line := range strings.Split(trimmed, "\n") {
			if t := strings.TrimSpace(line); t != "" {
				requests = append(requests, t)
			}
		}
	}

	if len(requests) == 0 {
		writeJSON(w, http.StatusBadRequest, ChatResponse{
			Kind:       "error",
			Error:      "Please enter a request describing the Go program to generate.",
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}

	s.trainMu.RLock()
	defer s.trainMu.RUnlock()

	// Check for built-in inspection commands (matching codegen chat UX).
	if len(requests) == 1 {
		fields := strings.Fields(requests[0])
		if len(fields) > 0 {
			cmdName := strings.ToLower(fields[0])
			if cmdName == "triggers" || cmdName == "/triggers" || cmdName == "words" || cmdName == "/words" || cmdName == "score" || cmdName == "/score" {
				cleanCmd := strings.TrimPrefix(cmdName, "/")
				args := []string{cleanCmd}
				if cleanCmd != "score" && len(fields) > 1 {
					args = append(args, fields[1:]...)
				}
				timeout := cmdTimeout
				if cleanCmd == "score" {
					timeout = scoreTimeout
				}
				ctx, cancel := context.WithTimeout(r.Context(), timeout)
				defer cancel()
				out, errOut, err := s.runCodegen(ctx, args...)
				combined := strings.TrimSpace(out)
				if errOut = strings.TrimSpace(errOut); errOut != "" {
					if combined != "" {
						combined += "\n"
					}
					combined += errOut
				}
				if err != nil {
					writeJSON(w, http.StatusOK, ChatResponse{
						Kind:        "error",
						Requests:    requests,
						CommandName: cleanCmd,
						Error:       firstNonEmpty(combined, err.Error()),
						DurationMs:  time.Since(start).Milliseconds(),
					})
					return
				}
				writeJSON(w, http.StatusOK, ChatResponse{
					Kind:          "command",
					Requests:      requests,
					CommandName:   cleanCmd,
					CommandOutput: combined,
					DurationMs:    time.Since(start).Milliseconds(),
				})
				return
			}
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), cmdTimeout)
	defer cancel()

	// 1. Generate Go code
	writeArgs := append([]string{"write"}, requests...)
	codeOut, planLog, err := s.runCodegen(ctx, writeArgs...)
	if err != nil {
		errMsg := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(planLog), "error:"))
		if errMsg == "" {
			errMsg = err.Error()
		}
		writeJSON(w, http.StatusOK, ChatResponse{
			Kind:       "error",
			Requests:   requests,
			PlanLog:    strings.TrimSpace(planLog),
			Error:      errMsg,
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}

	// 2. Generate Go tests
	testArgs := append([]string{"tests"}, requests...)
	testOut, _, testErr := s.runCodegen(ctx, testArgs...)
	if testErr != nil {
		testOut = ""
	}

	sampleInputs := extractSampleInputs(testOut)
	needsInput := len(sampleInputs) > 0 || strings.Contains(codeOut, "os.Stdin") || strings.Contains(codeOut, "ask(") || strings.Contains(codeOut, "askNumber(")

	resp := ChatResponse{
		Kind:         "code",
		Requests:     requests,
		PlanLog:      strings.TrimSpace(planLog),
		Code:         codeOut,
		TestCode:     testOut,
		NeedsInput:   needsInput,
		SampleInputs: sampleInputs,
	}

	// 3. Optional auto-test
	if req.AutoTest && testOut != "" {
		res := executeGoTests(r.Context(), codeOut, testOut)
		resp.TestResult = &res
	}

	// 4. Optional auto-run
	if req.AutoRun && (resp.TestResult == nil || resp.TestResult.OK) {
		stdin := req.Stdin
		if stdin == "" && len(sampleInputs) > 0 {
			stdin = strings.Join(sampleInputs, "\n") + "\n"
		}
		res := executeGoProgram(r.Context(), codeOut, stdin)
		resp.RunResult = &res
	}

	resp.DurationMs = time.Since(start).Milliseconds()
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleProcess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	start := time.Now()
	var req ProcessRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ProcessResponse{
			OK:         false,
			Error:      "Invalid JSON request: " + err.Error(),
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}
	if strings.TrimSpace(req.Code) == "" {
		writeJSON(w, http.StatusBadRequest, ProcessResponse{
			OK:         false,
			Error:      "No Go code provided to process.",
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}

	resp := ProcessResponse{OK: true}
	switch req.Action {
	case "test":
		if strings.TrimSpace(req.TestCode) == "" {
			resp.OK = false
			resp.Error = "No test code provided."
		} else {
			res := executeGoTests(r.Context(), req.Code, req.TestCode)
			resp.TestResult = &res
			resp.OK = res.OK
		}
	case "run":
		res := executeGoProgram(r.Context(), req.Code, req.Stdin)
		resp.RunResult = &res
		resp.OK = res.OK
	case "test_and_run", "":
		if strings.TrimSpace(req.TestCode) != "" {
			tRes := executeGoTests(r.Context(), req.Code, req.TestCode)
			resp.TestResult = &tRes
			if !tRes.OK {
				resp.OK = false
				resp.DurationMs = time.Since(start).Milliseconds()
				writeJSON(w, http.StatusOK, resp)
				return
			}
		}
		rRes := executeGoProgram(r.Context(), req.Code, req.Stdin)
		resp.RunResult = &rRes
		resp.OK = rRes.OK
	default:
		writeJSON(w, http.StatusBadRequest, ProcessResponse{
			OK:         false,
			Error:      "Unknown action: " + req.Action,
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}
	resp.DurationMs = time.Since(start).Milliseconds()
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleTriggers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.handleSimpleCodegen(w, r, "triggers", strings.Fields(r.URL.Query().Get("q")), cmdTimeout)
}

func (s *Server) handleWords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.handleSimpleCodegen(w, r, "words", strings.Fields(r.URL.Query().Get("q")), cmdTimeout)
}

func (s *Server) handleScore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.handleSimpleCodegen(w, r, "score", nil, scoreTimeout)
}

func (s *Server) handleTrain(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	start := time.Now()
	s.trainMu.Lock()
	defer s.trainMu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), trainTimeout)
	defer cancel()
	out, errOut, err := s.runCodegen(ctx, "train")
	combined := combineOut(out, errOut)
	if err != nil {
		writeJSON(w, http.StatusOK, CommandResponse{
			OK:         false,
			Output:     combined,
			Error:      err.Error(),
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}
	writeJSON(w, http.StatusOK, CommandResponse{
		OK:         true,
		Output:     combined,
		DurationMs: time.Since(start).Milliseconds(),
	})
}

func (s *Server) handleSimpleCodegen(w http.ResponseWriter, r *http.Request, subcmd string, extra []string, timeout time.Duration) {
	start := time.Now()
	s.trainMu.RLock()
	defer s.trainMu.RUnlock()

	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()
	args := append([]string{subcmd}, extra...)
	out, errOut, err := s.runCodegen(ctx, args...)
	combined := combineOut(out, errOut)
	if err != nil {
		writeJSON(w, http.StatusOK, CommandResponse{
			OK:         false,
			Output:     combined,
			Error:      err.Error(),
			DurationMs: time.Since(start).Milliseconds(),
		})
		return
	}
	writeJSON(w, http.StatusOK, CommandResponse{
		OK:         true,
		Output:     combined,
		DurationMs: time.Since(start).Milliseconds(),
	})
}

// executeGoTests writes main.go, main_test.go, and go.mod into an isolated temp dir and runs `go test -v -count=1 .`.
func executeGoTests(parentCtx context.Context, code, testCode string) ExecResult {
	start := time.Now()
	tmpDir, err := os.MkdirTemp("", "codetrain-test-*")
	if err != nil {
		return ExecResult{OK: false, ExitCode: -1, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTempProject(tmpDir, code, testCode); err != nil {
		return ExecResult{OK: false, ExitCode: -1, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}

	ctx, cancel := context.WithTimeout(parentCtx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-v", "-count=1", ".")
	cmd.Dir = tmpDir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	res := ExecResult{
		OK:         err == nil,
		ExitCode:   exitCodeFromErr(err),
		Output:     normalizeNewlines(string(out)),
		TimedOut:   errors.Is(ctx.Err(), context.DeadlineExceeded),
		DurationMs: time.Since(start).Milliseconds(),
	}
	if err != nil {
		if res.TimedOut {
			res.Error = "Tests timed out after 20 seconds."
		} else {
			res.Error = err.Error()
		}
	}
	return res
}

// executeGoProgram compiles main.go into a temp binary and runs it with the given stdin and a 10s timeout.
func executeGoProgram(parentCtx context.Context, code, stdin string) ExecResult {
	start := time.Now()
	tmpDir, err := os.MkdirTemp("", "codetrain-run-*")
	if err != nil {
		return ExecResult{OK: false, ExitCode: -1, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}
	defer os.RemoveAll(tmpDir)

	if err := writeTempProject(tmpDir, code, ""); err != nil {
		return ExecResult{OK: false, ExitCode: -1, Error: err.Error(), DurationMs: time.Since(start).Milliseconds()}
	}

	exeName := "program"
	if runtime.GOOS == "windows" {
		exeName = "program.exe"
	}
	exePath := filepath.Join(tmpDir, exeName)

	buildCtx, buildCancel := context.WithTimeout(parentCtx, 15*time.Second)
	defer buildCancel()
	buildCmd := exec.CommandContext(buildCtx, "go", "build", "-o", exePath, ".")
	buildCmd.Dir = tmpDir
	buildCmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	if buildOut, err := buildCmd.CombinedOutput(); err != nil {
		return ExecResult{
			OK:         false,
			ExitCode:   exitCodeFromErr(err),
			Output:     normalizeNewlines(string(buildOut)),
			DurationMs: time.Since(start).Milliseconds(),
			Error:      "Compilation failed: " + err.Error(),
		}
	}

	runCtx, runCancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer runCancel()
	runCmd := exec.CommandContext(runCtx, exePath)
	runCmd.Dir = tmpDir
	if stdin != "" && !strings.HasSuffix(stdin, "\n") {
		stdin += "\n"
	}
	runCmd.Stdin = strings.NewReader(stdin)
	out, err := runCmd.CombinedOutput()
	res := ExecResult{
		OK:         err == nil,
		ExitCode:   exitCodeFromErr(err),
		Output:     normalizeNewlines(string(out)),
		TimedOut:   errors.Is(runCtx.Err(), context.DeadlineExceeded),
		DurationMs: time.Since(start).Milliseconds(),
	}
	if err != nil {
		if res.TimedOut {
			res.Error = "Program timed out after 10 seconds (it may be waiting for more stdin input)."
		} else {
			res.Error = err.Error()
		}
	}
	return res
}

func writeTempProject(dir, code, testCode string) error {
	files := map[string]string{
		"go.mod":  "module generated\n\ngo 1.21\n",
		"main.go": code,
	}
	if strings.TrimSpace(testCode) != "" {
		files["main_test.go"] = testCode
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

var (
	typedBlockRe = regexp.MustCompile(`(?s)typed\s*:=\s*\[\]string\{(.*?)\}`)
	goStringRe   = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
)

// extractSampleInputs reads the generated test's `typed := []string{...}` slice so the UI can pre-fill sample stdin.
func extractSampleInputs(testCode string) []string {
	m := typedBlockRe.FindStringSubmatch(testCode)
	if len(m) < 2 {
		return nil
	}
	matches := goStringRe.FindAllStringSubmatch(m[1], -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, sm := range matches {
		var unquoted string
		if err := json.Unmarshal([]byte(`"`+sm[1]+`"`), &unquoted); err == nil {
			out = append(out, unquoted)
		} else {
			out = append(out, sm[1])
		}
	}
	return out
}

func exitCodeFromErr(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func combineOut(stdout, stderr string) string {
	a, b := strings.TrimSpace(stdout), strings.TrimSpace(stderr)
	if a != "" && b != "" {
		return a + "\n" + b
	}
	if a != "" {
		return a
	}
	return b
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
