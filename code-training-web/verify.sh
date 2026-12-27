#!/usr/bin/env bash
# ============================================================================
# verify.sh - Runs all checks + live School & Grocery Store HTTP verification
# ============================================================================
set -euo pipefail

cd "$(dirname "$0")"

PORT="${VERIFY_PORT:-18089}"
MODEL_DIR="${CODE_MODEL_DIR:-../traingguf/code-training}"
EXE_SUFFIX=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE_SUFFIX=".exe" ;;
esac

echo "============================================================================"
echo " Code Training Model Studio - Full Verification"
echo "============================================================================"
echo

echo "[1/5] Checking Go and backend files..."
go version
test -f "$MODEL_DIR/codegen${EXE_SUFFIX}"
test -f "$MODEL_DIR/code-model.gguf"

echo "[2/5] Running go vet..."
go vet .

echo "[3/5] Running Go unit & integration tests..."
go test -v -count=1 ./...

echo "[4/5] Building code-training-web${EXE_SUFFIX}..."
go build -o "code-training-web${EXE_SUFFIX}" .

echo "[5/5] Running live School & Grocery HTTP smoke tests on 127.0.0.1:${PORT}..."
"./code-training-web${EXE_SUFFIX}" -addr "127.0.0.1:${PORT}" -model-dir "$MODEL_DIR" >/tmp/codetrain-web-verify.log 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" >/dev/null 2>&1 || true' EXIT

BASE_URL="http://127.0.0.1:${PORT}"
for _ in $(seq 1 30); do
  if curl -fsS "$BASE_URL/api/status" | grep -q '"ready":true'; then
    break
  fi
  sleep 0.25
done

curl -fsS "$BASE_URL/" | grep -q "Code Training Model Studio"
echo "  [PASS] GET / served webpage"

curl -fsS -X POST "$BASE_URL/api/chat" -H "Content-Type: application/json" \
  -d '{"prompt":"average my three grades","autoTest":true,"autoRun":true}' | grep -q '"ok":true'
echo "  [PASS] School example: average my three grades"

curl -fsS -X POST "$BASE_URL/api/chat" -H "Content-Type: application/json" \
  -d '{"prompt":"print \"Total cost:\" 12 plus 30","autoTest":true,"autoRun":true}' | grep -q 'Total cost: 42'
echo "  [PASS] Grocery example: print \"Total cost:\" 12 plus 30"

curl -fsS "$BASE_URL/api/triggers?q=grade" | grep -q "gradeLetter"
echo "  [PASS] GET /api/triggers?q=grade"

echo
echo "ALL VERIFICATION CHECKS PASSED!"
