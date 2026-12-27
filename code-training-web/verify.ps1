<#
.SYNOPSIS
  Verifies the entire Code Training Model Studio end-to-end using school and grocery store examples.
.DESCRIPTION
  Runs:
    1. Environment checks (Go, codegen.exe, code-model.gguf)
    2. Static code check (go vet)
    3. Go unit & HTTP integration tests (go test -v)
    4. Binary build (code-training-web.exe)
    5. Live temporary web server smoke tests using school & grocery store prompts
.EXAMPLE
  .\verify.ps1
  .\verify.ps1 -Port 18090
#>
param(
    [int]$Port = 18089,
    [string]$ModelDir = $(if ($env:CODE_MODEL_DIR) { $env:CODE_MODEL_DIR } else { "C:\Users\zcstr\traingguf\code-training" })
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (Test-Path "$env:ProgramFiles\Go\bin") {
    $env:PATH = "$env:PATH;$env:ProgramFiles\Go\bin"
}

$passed = 0
$failed = 0

function Pass-Check([string]$Message) {
    $script:passed++
    Write-Host "  [PASS] $Message" -ForegroundColor Green
}

function Fail-Check([string]$Message) {
    $script:failed++
    Write-Host "  [FAIL] $Message" -ForegroundColor Red
}

Write-Host "============================================================================" -ForegroundColor Cyan
Write-Host " Code Training Model Studio - Full Verification" -ForegroundColor Cyan
Write-Host " (Testing with School & Grocery Store Examples)" -ForegroundColor Cyan
Write-Host "============================================================================" -ForegroundColor Cyan
Write-Host ""

# 1. Check files & Go
Write-Host "[1/5] Checking Go and backend model files..."
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Fail-Check "Go is not installed. Run setup.ps1 or setup.bat first."
    exit 1
}
Pass-Check "Go found: $(& go version)"

$codegenExe = Join-Path $ModelDir "codegen.exe"
$modelFile  = Join-Path $ModelDir "code-model.gguf"
if (Test-Path $codegenExe) { Pass-Check "Found codegen.exe at $codegenExe" } else { Fail-Check "Missing $codegenExe"; exit 1 }
if (Test-Path $modelFile)  { Pass-Check "Found code-model.gguf at $modelFile" } else { Fail-Check "Missing $modelFile"; exit 1 }
Write-Host ""

# 2. go vet
Write-Host "[2/5] Running static safety check (go vet)..."
& go vet .
if ($LASTEXITCODE -eq 0) {
    Pass-Check "go vet passed with zero warnings"
} else {
    Fail-Check "go vet reported issues"
    exit 1
}
Write-Host ""

# 3. go test
Write-Host "[3/5] Running automated Go test suite (go test -v -count=1 ./...)..."
& go test -v -count=1 ./...
if ($LASTEXITCODE -eq 0) {
    Pass-Check "All Go tests passed"
} else {
    Fail-Check "Go test suite failed"
    exit 1
}
Write-Host ""

# 4. Build server binary
Write-Host "[4/5] Building code-training-web.exe..."
& go build -o code-training-web.exe .
if ($LASTEXITCODE -eq 0) {
    Pass-Check "Built code-training-web.exe"
} else {
    Fail-Check "Build failed"
    exit 1
}
Write-Host ""

# 5. Live HTTP smoke tests on a temporary port
$addr = "127.0.0.1:$Port"
$baseUrl = "http://$addr"
Write-Host "[5/5] Starting temporary server on $baseUrl for live School & Grocery tests..."

$proc = Start-Process -FilePath (Join-Path $PSScriptRoot "code-training-web.exe") `
    -ArgumentList @("-addr", $addr, "-model-dir", $ModelDir) `
    -PassThru -NoNewWindow

try {
    # Wait up to 8 seconds for server to listen
    $ready = $false
    for ($i = 0; $i -lt 32; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $status = Invoke-RestMethod -Uri "$baseUrl/api/status" -Method Get -TimeoutSec 2
            if ($status.ready) {
                $ready = $true
                break
            }
        } catch {
            # still starting up
        }
    }

    if (-not $ready) {
        Fail-Check "Temporary server did not become ready on $baseUrl"
        exit 1
    }
    Pass-Check "GET /api/status -> ready=true (modelSize=$($status.modelSize) bytes)"

    # 5a. Webpage HTML loads
    $homeResp = Invoke-WebRequest -Uri "$baseUrl/" -UseBasicParsing -TimeoutSec 5
    if ($homeResp.StatusCode -eq 200 -and $homeResp.Content -match "Code Training Model Studio") {
        Pass-Check "GET / -> served webpage HTML (200 OK)"
    } else {
        Fail-Check "GET / -> unexpected webpage response"
    }

    # 5b. School Example 1: Average 3 grades
    $school1Body = @{ prompt = "average my three grades"; autoTest = $true; autoRun = $true } | ConvertTo-Json
    $school1 = Invoke-RestMethod -Uri "$baseUrl/api/chat" -Method Post -ContentType "application/json" -Body $school1Body -TimeoutSec 30
    if ($school1.kind -eq "code" -and $school1.testResult.ok -and $school1.runResult.ok) {
        Pass-Check "School Chat #1 ('average my three grades') -> generated, tested, and ran!"
    } else {
        Fail-Check "School Chat #1 failed: kind=$($school1.kind) err=$($school1.error)"
    }

    # 5c. School Example 2: Custom stdin via /api/process (quiz scores 85, 90, 95 -> average 90)
    $procBody = @{
        action   = "run"
        code     = $school1.code
        testCode = $school1.testCode
        stdin    = "85`n90`n95`n"
    } | ConvertTo-Json
    $procRes = Invoke-RestMethod -Uri "$baseUrl/api/process" -Method Post -ContentType "application/json" -Body $procBody -TimeoutSec 30
    if ($procRes.ok -and $procRes.runResult.output -match "90") {
        Pass-Check "School Process (stdin 85/90/95 -> average 90) -> matched!"
    } else {
        Fail-Check "School Process failed: $($procRes.runResult.output) $($procRes.error)"
    }

    # 5d. School Example 3: Quoted new-code reminder
    $school2Body = @{ prompt = 'say "Homework done!" 3 times'; autoTest = $true; autoRun = $true } | ConvertTo-Json
    $school2 = Invoke-RestMethod -Uri "$baseUrl/api/chat" -Method Post -ContentType "application/json" -Body $school2Body -TimeoutSec 30
    $hwMatches = ([regex]::Matches($school2.runResult.output, "Homework done!")).Count
    if ($school2.kind -eq "code" -and $school2.testResult.ok -and $hwMatches -eq 3) {
        Pass-Check "School Chat #2 ('say ""Homework done!"" 3 times') -> printed 3 times!"
    } else {
        Fail-Check "School Chat #2 failed (count=$hwMatches)"
    }

    # 5e. Grocery Example 1: Cash register change calculator
    $grocery1Body = @{ prompt = "how much change do I get at the shop"; autoTest = $true; autoRun = $true } | ConvertTo-Json
    $grocery1 = Invoke-RestMethod -Uri "$baseUrl/api/chat" -Method Post -ContentType "application/json" -Body $grocery1Body -TimeoutSec 30
    if ($grocery1.kind -eq "code" -and $grocery1.testResult.ok -and $grocery1.runResult.ok) {
        Pass-Check "Grocery Chat #1 ('how much change do I get at the shop') -> generated, tested, and ran!"
    } else {
        Fail-Check "Grocery Chat #1 failed: kind=$($grocery1.kind) err=$($grocery1.error)"
    }

    # 5f. Grocery Example 2: Adding two grocery item prices
    $grocery2Body = @{ prompt = 'print "Total cost:" 12 plus 30'; autoTest = $true; autoRun = $true } | ConvertTo-Json
    $grocery2 = Invoke-RestMethod -Uri "$baseUrl/api/chat" -Method Post -ContentType "application/json" -Body $grocery2Body -TimeoutSec 30
    if ($grocery2.kind -eq "code" -and $grocery2.testResult.ok -and $grocery2.runResult.output -match "Total cost:\s*42") {
        Pass-Check "Grocery Chat #2 ('print ""Total cost:"" 12 plus 30') -> printed 'Total cost: 42'!"
    } else {
        Fail-Check "Grocery Chat #2 failed: $($grocery2.runResult.output)"
    }

    # 5g. Trigger lookup endpoint
    $trig = Invoke-RestMethod -Uri "$baseUrl/api/triggers?q=grade" -Method Get -TimeoutSec 10
    if ($trig.ok -and $trig.output -match "gradeLetter") {
        Pass-Check "GET /api/triggers?q=grade -> found gradeLetter!"
    } else {
        Fail-Check "GET /api/triggers?q=grade failed"
    }
} finally {
    if ($proc -and -not $proc.HasExited) {
        Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
        Write-Host "  (Stopped temporary test server cleanly.)" -ForegroundColor DarkGray
    }
}

Write-Host ""
Write-Host "============================================================================" -ForegroundColor Cyan
if ($failed -eq 0) {
    Write-Host " ALL VERIFICATION CHECKS PASSED! ($passed passed, 0 failed)" -ForegroundColor Green
    Write-Host " Ready to launch! Run .\run.ps1 or run.bat to open http://127.0.0.1:8080" -ForegroundColor Green
    Write-Host "============================================================================" -ForegroundColor Cyan
    exit 0
} else {
    Write-Host " VERIFICATION FAILED ($passed passed, $failed failed)" -ForegroundColor Red
    Write-Host "============================================================================" -ForegroundColor Cyan
    exit 1
}
