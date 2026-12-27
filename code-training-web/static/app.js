(() => {
  const state = {
    selectedMsgId: null,
    messages: [],
    traffic: [],
    activeCodeTab: "main",
    modalMode: null,
    busy: false,
  };

  // DOM elements
  const statusBadge = document.getElementById("statusBadge");
  const statusText = document.getElementById("statusText");
  const chatMessages = document.getElementById("chatMessages");
  const welcomeCard = document.getElementById("welcomeCard");
  const chatForm = document.getElementById("chatForm");
  const promptInput = document.getElementById("promptInput");
  const btnSend = document.getElementById("btnSend");
  const chkAutoTest = document.getElementById("chkAutoTest");
  const chkAutoRun = document.getElementById("chkAutoRun");
  const btnClearChat = document.getElementById("btnClearChat");

  const activeLabel = document.getElementById("activeLabel");
  const editorMain = document.getElementById("editorMain");
  const editorTest = document.getElementById("editorTest");
  const stdinInput = document.getElementById("stdinInput");
  const stdinBadge = document.getElementById("stdinBadge");
  const processOutput = document.getElementById("processOutput");
  const processMeta = document.getElementById("processMeta");

  const btnCopyActiveCode = document.getElementById("btnCopyActiveCode");
  const btnClearStdin = document.getElementById("btnClearStdin");
  const btnRunTests = document.getElementById("btnRunTests");
  const btnRunProgram = document.getElementById("btnRunProgram");
  const btnTestAndRun = document.getElementById("btnTestAndRun");

  const trafficCount = document.getElementById("trafficCount");
  const trafficList = document.getElementById("trafficList");
  const btnClearTraffic = document.getElementById("btnClearTraffic");

  const modalOverlay = document.getElementById("modalOverlay");
  const modalTitle = document.getElementById("modalTitle");
  const modalSearchRow = document.getElementById("modalSearchRow");
  const modalSearchInput = document.getElementById("modalSearchInput");
  const btnModalLookup = document.getElementById("btnModalLookup");
  const modalOutput = document.getElementById("modalOutput");
  const btnCloseModal = document.getElementById("btnCloseModal");

  const btnTriggers = document.getElementById("btnTriggers");
  const btnWords = document.getElementById("btnWords");
  const btnScore = document.getElementById("btnScore");
  const btnTrain = document.getElementById("btnTrain");

  // Helpers
  function escapeHtml(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function formatBytes(bytes) {
    if (!bytes) return "0 B";
    if (bytes < 1024) return bytes + " B";
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
    return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  }

  function nowTime() {
    return new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }

  async function apiFetch(method, url, body) {
    const started = performance.now();
    const opts = { method, headers: {} };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    const res = await fetch(url, opts);
    const data = await res.json();
    const elapsed = Math.round(performance.now() - started);

    recordTraffic({
      time: nowTime(),
      method,
      url,
      status: res.status,
      elapsed,
      request: body,
      response: data,
    });
    return data;
  }

  function recordTraffic(entry) {
    state.traffic.unshift(entry);
    if (state.traffic.length > 50) state.traffic.pop();
    trafficCount.textContent = String(state.traffic.length);
    renderTraffic();
  }

  function renderTraffic() {
    if (state.traffic.length === 0) {
      trafficList.innerHTML = `<div class="terminal-placeholder">No backend requests yet.</div>`;
      return;
    }
    trafficList.innerHTML = state.traffic
      .map((t) => {
        const badgeClass = t.status >= 200 && t.status < 300 ? "pass" : "fail";
        const reqJson = t.request ? escapeHtml(JSON.stringify(t.request, null, 2)) : "(none)";
        const resJson = escapeHtml(JSON.stringify(t.response, null, 2));
        return `
          <div class="traffic-entry">
            <div class="traffic-head">
              <span><strong>${escapeHtml(t.method)}</strong> ${escapeHtml(t.url)}</span>
              <span>
                <span class="mini-badge ${badgeClass}">${t.status}</span>
                <span class="muted">${t.elapsed} ms · ${escapeHtml(t.time)}</span>
              </span>
            </div>
            <div class="traffic-body">
              <details>
                <summary>Request Payload</summary>
                <pre>${reqJson}</pre>
              </details>
              <details>
                <summary>Response JSON</summary>
                <pre>${resJson}</pre>
              </details>
            </div>
          </div>
        `;
      })
      .join("");
  }

  // Load status
  async function refreshStatus() {
    try {
      const s = await apiFetch("GET", "/api/status");
      if (s.ready) {
        statusBadge.className = "status-badge status-ready";
        statusText.textContent = `Model Ready (${formatBytes(s.modelSize)}) · ${s.goVersion}`;
        statusBadge.title = `Model: ${s.modelFile}\nCodegen: ${s.codegenPath}`;
      } else {
        statusBadge.className = "status-badge status-error";
        statusText.textContent = s.error || "Model not ready";
      }
    } catch (err) {
      statusBadge.className = "status-badge status-error";
      statusText.textContent = "Backend unreachable";
    }
  }

  // Pane tabs
  document.querySelectorAll("[data-pane-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const target = btn.getAttribute("data-pane-tab");
      document.querySelectorAll("[data-pane-tab]").forEach((b) => b.classList.toggle("active", b === btn));
      document.getElementById("paneTabRunner").classList.toggle("active", target === "runner");
      document.getElementById("paneTabTraffic").classList.toggle("active", target === "traffic");
    });
  });

  // Editor code tabs
  document.querySelectorAll("[data-code-tab]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const target = btn.getAttribute("data-code-tab");
      state.activeCodeTab = target;
      document.querySelectorAll("[data-code-tab]").forEach((b) => b.classList.toggle("active", b === btn));
      editorMain.classList.toggle("hidden", target !== "main");
      editorTest.classList.toggle("hidden", target !== "test");
    });
  });

  // Load a chat response into the Process Window
  function loadIntoProcessWindow(msg) {
    state.selectedMsgId = msg.id;
    highlightSelectedCard();

    const resp = msg.response;
    activeLabel.textContent = (resp.requests || []).join(" + ").slice(0, 40) || "Program";
    editorMain.value = resp.code || "";
    editorTest.value = resp.testCode || "";

    if (resp.sampleInputs && resp.sampleInputs.length > 0) {
      stdinInput.value = resp.sampleInputs.join("\n");
      stdinBadge.textContent = "Interactive (sample input loaded)";
      stdinBadge.className = "mini-badge info";
    } else if (resp.needsInput) {
      stdinInput.value = "";
      stdinBadge.textContent = "Interactive (enter stdin)";
      stdinBadge.className = "mini-badge info";
    } else {
      stdinInput.value = "";
      stdinBadge.textContent = "No stdin needed";
      stdinBadge.className = "mini-badge";
    }

    renderProcessOutput({
      planLog: resp.planLog,
      testResult: resp.testResult,
      runResult: resp.runResult,
      durationMs: resp.durationMs,
    });
  }

  function highlightSelectedCard() {
    document.querySelectorAll(".response-card").forEach((el) => {
      el.classList.toggle("selected", el.dataset.msgId === state.selectedMsgId);
    });
  }

  function renderProcessOutput({ planLog, testResult, runResult, error, durationMs }) {
    const blocks = [];

    if (planLog) {
      blocks.push(`
        <div class="term-block">
          <div class="term-block-head">
            <span>Model Match &amp; Plan</span>
            <span class="mini-badge">code-model.gguf</span>
          </div>
          <pre>${escapeHtml(planLog)}</pre>
        </div>
      `);
    }

    if (testResult) {
      const cls = testResult.ok ? "pass" : "fail";
      const label = testResult.ok ? "TESTS PASSED" : "TESTS FAILED";
      blocks.push(`
        <div class="term-block">
          <div class="term-block-head">
            <span>go test -v</span>
            <span class="mini-badge ${cls}">${label} (${testResult.durationMs} ms)</span>
          </div>
          <pre>${escapeHtml(testResult.output || testResult.error || "(no output)")}</pre>
        </div>
      `);
    }

    if (runResult) {
      const cls = runResult.ok ? "pass" : "fail";
      const label = runResult.timedOut
        ? "TIMED OUT"
        : runResult.ok
        ? `EXIT 0 (${runResult.durationMs} ms)`
        : `EXIT ${runResult.exitCode} (${runResult.durationMs} ms)`;
      const body = runResult.output || (runResult.error ? runResult.error : "(program exited with no output)");
      const extraErr = runResult.output && runResult.error ? `\n\n[error] ${runResult.error}` : "";
      blocks.push(`
        <div class="term-block">
          <div class="term-block-head">
            <span>Program Output</span>
            <span class="mini-badge ${cls}">${label}</span>
          </div>
          <pre>${escapeHtml(body + extraErr)}</pre>
        </div>
      `);
    }

    if (error) {
      blocks.push(`
        <div class="term-block">
          <div class="term-block-head">
            <span>Process Error</span>
            <span class="mini-badge fail">ERROR</span>
          </div>
          <pre>${escapeHtml(error)}</pre>
        </div>
      `);
    }

    if (blocks.length === 0) {
      processOutput.innerHTML = `<div class="terminal-placeholder">Ready. Click Run Tests or Run Program above.</div>`;
    } else {
      processOutput.innerHTML = blocks.join("");
    }
    processMeta.textContent = durationMs !== undefined ? `${durationMs} ms` : "";
  }

  // Send chat prompt
  async function sendPrompt(rawText) {
    const prompt = rawText.trim();
    if (!prompt || state.busy) return;

    if (welcomeCard) welcomeCard.classList.add("hidden");

    const msgId = "m_" + Date.now() + "_" + Math.random().toString(36).slice(2, 6);
    appendUserBubble(prompt);
    const pendingEl = appendPendingBubble();

    state.busy = true;
    btnSend.disabled = true;
    promptInput.value = "";

    try {
      const resp = await apiFetch("POST", "/api/chat", {
        prompt,
        autoTest: chkAutoTest.checked,
        autoRun: chkAutoRun.checked,
      });
      pendingEl.remove();

      const msg = { id: msgId, prompt, response: resp };
      state.messages.push(msg);
      appendAssistantCard(msg);

      if (resp.kind === "code") {
        loadIntoProcessWindow(msg);
      }
    } catch (err) {
      pendingEl.remove();
      appendAssistantCard({
        id: msgId,
        prompt,
        response: {
          kind: "error",
          error: "Network error communicating with backend: " + err.message,
          durationMs: 0,
        },
      });
    } finally {
      state.busy = false;
      btnSend.disabled = false;
      promptInput.focus();
      chatMessages.scrollTop = chatMessages.scrollHeight;
    }
  }

  function appendUserBubble(text) {
    const div = document.createElement("div");
    div.className = "msg msg-user";
    div.innerHTML = `
      <div class="msg-meta"><span>You</span> · <span>${escapeHtml(nowTime())}</span></div>
      <div class="msg-bubble">${escapeHtml(text)}</div>
    `;
    chatMessages.appendChild(div);
    chatMessages.scrollTop = chatMessages.scrollHeight;
  }

  function appendPendingBubble() {
    const div = document.createElement("div");
    div.className = "msg msg-assistant";
    div.innerHTML = `
      <div class="msg-meta"><span>Code Training Model</span></div>
      <div class="response-card">
        <div class="response-header">
          <span class="muted">Processing request with code-model.gguf...</span>
        </div>
      </div>
    `;
    chatMessages.appendChild(div);
    chatMessages.scrollTop = chatMessages.scrollHeight;
    return div;
  }

  function appendAssistantCard(msg) {
    const resp = msg.response;
    const wrapper = document.createElement("div");
    wrapper.className = "msg msg-assistant";

    let innerHtml = "";

    if (resp.kind === "error") {
      innerHtml = `
        <div class="response-card" data-msg-id="${msg.id}">
          <div class="response-header">
            <span class="mini-badge fail">Could not generate</span>
            <span class="muted">${resp.durationMs || 0} ms</span>
          </div>
          <div class="error-box">${escapeHtml(resp.error || "Unknown error")}</div>
          <div class="response-footer">
            <span class="muted">Tip: Check known trigger words to see supported functions.</span>
            <button class="btn btn-sm btn-ghost js-open-triggers" type="button">Browse Triggers</button>
          </div>
        </div>
      `;
    } else if (resp.kind === "command") {
      innerHtml = `
        <div class="response-card" data-msg-id="${msg.id}">
          <div class="response-header">
            <span class="plan-log">codegen ${escapeHtml(resp.commandName || "command")}</span>
            <span class="mini-badge pass">${resp.durationMs || 0} ms</span>
          </div>
          <pre class="command-output">${escapeHtml(resp.commandOutput || "(empty)")}</pre>
        </div>
      `;
    } else {
      const testBadge = resp.testResult
        ? `<span class="mini-badge ${resp.testResult.ok ? "pass" : "fail"}">Tests: ${resp.testResult.ok ? "PASS" : "FAIL"}</span>`
        : "";
      const runBadge = resp.runResult
        ? `<span class="mini-badge ${resp.runResult.ok ? "pass" : "fail"}">Run: ${resp.runResult.ok ? "OK" : "ERR"}</span>`
        : "";
      const inputBadge = resp.needsInput ? `<span class="mini-badge info">Interactive</span>` : "";

      const inlineRunSection = resp.runResult
        ? `
          <div class="inline-output">
            <div class="inline-output-label">Program Output ${resp.sampleInputs && resp.sampleInputs.length ? `(sample stdin: ${escapeHtml(resp.sampleInputs.join(", "))})` : ""}</div>
            <pre>${escapeHtml(resp.runResult.output || resp.runResult.error || "(no output)")}</pre>
          </div>
        `
        : "";

      innerHtml = `
        <div class="response-card" data-msg-id="${msg.id}">
          <div class="response-header">
            <div class="plan-log">${escapeHtml(resp.planLog || "Generated Go program")}</div>
            <div class="status-pills">${inputBadge}${testBadge}${runBadge}</div>
          </div>
          <div class="code-block-wrap">
            <div class="code-tabs-bar">
              <div class="tab-group">
                <button class="tab-btn active js-card-tab" data-tab="code" type="button">main.go</button>
                <button class="tab-btn js-card-tab" data-tab="test" type="button">main_test.go</button>
              </div>
              <button class="btn btn-sm btn-ghost js-card-copy" type="button">Copy</button>
            </div>
            <pre class="code-pre js-code-view">${escapeHtml(resp.code || "")}</pre>
            <pre class="code-pre js-test-view hidden">${escapeHtml(resp.testCode || "// No tests generated")}</pre>
          </div>
          ${inlineRunSection}
          <div class="response-footer">
            <span class="muted">Processed in ${resp.durationMs || 0} ms</span>
            <div class="response-actions">
              <button class="btn btn-sm btn-ghost js-card-test" type="button">Test</button>
              <button class="btn btn-sm btn-ghost js-card-run" type="button">Run</button>
              <button class="btn btn-sm btn-secondary js-card-inspect" type="button">Open in Process Window</button>
            </div>
          </div>
        </div>
      `;
    }

    wrapper.innerHTML = `
      <div class="msg-meta"><span>Code Training Model</span> · <span>${escapeHtml(nowTime())}</span></div>
      ${innerHtml}
    `;

    // Wire card events
    const card = wrapper.querySelector(".response-card");
    const codeView = wrapper.querySelector(".js-code-view");
    const testView = wrapper.querySelector(".js-test-view");

    wrapper.querySelectorAll(".js-card-tab").forEach((btn) => {
      btn.addEventListener("click", () => {
        const tab = btn.dataset.tab;
        wrapper.querySelectorAll(".js-card-tab").forEach((b) => b.classList.toggle("active", b === btn));
        if (codeView) codeView.classList.toggle("hidden", tab !== "code");
        if (testView) testView.classList.toggle("hidden", tab !== "test");
      });
    });

    const copyBtn = wrapper.querySelector(".js-card-copy");
    if (copyBtn) {
      copyBtn.addEventListener("click", async () => {
        const showingTest = testView && !testView.classList.contains("hidden");
        const content = showingTest ? resp.testCode || "" : resp.code || "";
        await navigator.clipboard.writeText(content);
        copyBtn.textContent = "Copied!";
        setTimeout(() => (copyBtn.textContent = "Copy"), 1200);
      });
    }

    const inspectBtn = wrapper.querySelector(".js-card-inspect");
    if (inspectBtn) {
      inspectBtn.addEventListener("click", () => {
        loadIntoProcessWindow(msg);
        switchToRunnerTab();
      });
    }

    const testBtn = wrapper.querySelector(".js-card-test");
    if (testBtn) {
      testBtn.addEventListener("click", () => {
        loadIntoProcessWindow(msg);
        switchToRunnerTab();
        runProcessAction("test");
      });
    }

    const runBtn = wrapper.querySelector(".js-card-run");
    if (runBtn) {
      runBtn.addEventListener("click", () => {
        loadIntoProcessWindow(msg);
        switchToRunnerTab();
        runProcessAction("run");
      });
    }

    const openTriggersBtn = wrapper.querySelector(".js-open-triggers");
    if (openTriggersBtn) {
      openTriggersBtn.addEventListener("click", () => openModal("triggers"));
    }

    if (card && resp.kind === "code") {
      card.addEventListener("dblclick", () => loadIntoProcessWindow(msg));
    }

    chatMessages.appendChild(wrapper);
    chatMessages.scrollTop = chatMessages.scrollHeight;
  }

  function switchToRunnerTab() {
    document.querySelector('[data-pane-tab="runner"]').click();
  }

  // Process Window Actions
  async function runProcessAction(action) {
    const code = editorMain.value;
    const testCode = editorTest.value;
    const stdin = stdinInput.value;

    if (!code.trim()) {
      renderProcessOutput({ error: "No Go code in the Process Window yet. Send a chat request first." });
      return;
    }

    setProcessButtonsDisabled(true);
    processOutput.innerHTML = `<div class="terminal-placeholder">Running ${escapeHtml(action)} in isolated Go sandbox...</div>`;
    processMeta.textContent = "Processing...";

    try {
      const res = await apiFetch("POST", "/api/process", {
        action,
        code,
        testCode,
        stdin,
      });
      renderProcessOutput({
        testResult: res.testResult,
        runResult: res.runResult,
        error: res.error,
        durationMs: res.durationMs,
      });
    } catch (err) {
      renderProcessOutput({ error: "Process request failed: " + err.message });
    } finally {
      setProcessButtonsDisabled(false);
    }
  }

  function setProcessButtonsDisabled(disabled) {
    btnRunTests.disabled = disabled;
    btnRunProgram.disabled = disabled;
    btnTestAndRun.disabled = disabled;
  }

  btnRunTests.addEventListener("click", () => runProcessAction("test"));
  btnRunProgram.addEventListener("click", () => runProcessAction("run"));
  btnTestAndRun.addEventListener("click", () => runProcessAction("test_and_run"));

  btnCopyActiveCode.addEventListener("click", async () => {
    const text = state.activeCodeTab === "test" ? editorTest.value : editorMain.value;
    if (!text) return;
    await navigator.clipboard.writeText(text);
    btnCopyActiveCode.textContent = "Copied!";
    setTimeout(() => (btnCopyActiveCode.textContent = "Copy"), 1200);
  });

  btnClearStdin.addEventListener("click", () => {
    stdinInput.value = "";
    stdinInput.focus();
  });

  btnClearTraffic.addEventListener("click", () => {
    state.traffic = [];
    trafficCount.textContent = "0";
    renderTraffic();
  });

  btnClearChat.addEventListener("click", () => {
    state.messages = [];
    state.selectedMsgId = null;
    chatMessages.innerHTML = "";
    if (welcomeCard) {
      welcomeCard.classList.remove("hidden");
      chatMessages.appendChild(welcomeCard);
    }
  });

  // Composer events
  chatForm.addEventListener("submit", (e) => {
    e.preventDefault();
    sendPrompt(promptInput.value);
  });

  promptInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.shiftKey) {
      e.preventDefault();
      sendPrompt(promptInput.value);
    }
  });

  // Example chips
  document.querySelectorAll(".chip").forEach((chip) => {
    chip.addEventListener("click", () => {
      const p = chip.getAttribute("data-prompt");
      sendPrompt(p);
    });
  });

  // Modal Inspector (Triggers, Words, Score, Retrain)
  async function openModal(mode) {
    state.modalMode = mode;
    modalOverlay.classList.remove("hidden");
    modalSearchInput.value = "";

    const showSearch = mode === "triggers" || mode === "words";
    modalSearchRow.classList.toggle("hidden", !showSearch);

    const titles = {
      triggers: "Model Trigger Words",
      words: "Known Word Families",
      score: "Model Accuracy Score (requests.txt & new-code.txt)",
      train: "Retrain code-model.gguf",
    };
    modalTitle.textContent = titles[mode] || "Model Inspector";
    modalOutput.textContent = mode === "train" ? "Training model from examples/functions.go (compiling & verifying all examples)..." : "Loading...";

    await fetchModalContent("");
  }

  async function fetchModalContent(query) {
    try {
      let data;
      if (state.modalMode === "triggers") {
        const qs = query ? "?q=" + encodeURIComponent(query) : "";
        data = await apiFetch("GET", "/api/triggers" + qs);
      } else if (state.modalMode === "words") {
        const qs = query ? "?q=" + encodeURIComponent(query) : "";
        data = await apiFetch("GET", "/api/words" + qs);
      } else if (state.modalMode === "score") {
        data = await apiFetch("POST", "/api/score");
      } else if (state.modalMode === "train") {
        data = await apiFetch("POST", "/api/train");
        await refreshStatus();
      }
      if (!data) return;
      modalOutput.textContent = data.output || data.error || "(no output)";
    } catch (err) {
      modalOutput.textContent = "Request failed: " + err.message;
    }
  }

  btnTriggers.addEventListener("click", () => openModal("triggers"));
  btnWords.addEventListener("click", () => openModal("words"));
  btnScore.addEventListener("click", () => openModal("score"));
  btnTrain.addEventListener("click", () => openModal("train"));

  btnModalLookup.addEventListener("click", () => fetchModalContent(modalSearchInput.value.trim()));
  modalSearchInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      fetchModalContent(modalSearchInput.value.trim());
    }
  });

  btnCloseModal.addEventListener("click", () => modalOverlay.classList.add("hidden"));
  modalOverlay.addEventListener("click", (e) => {
    if (e.target === modalOverlay) modalOverlay.classList.add("hidden");
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && !modalOverlay.classList.contains("hidden")) {
      modalOverlay.classList.add("hidden");
    }
  });

  // Init
  refreshStatus();
  promptInput.focus();
})();
