<#
.SYNOPSIS
  Sets up Code Training Model Studio (checks Go, backend model, and builds the web server).
.EXAMPLE
  .\setup.ps1
  .\setup.ps1 -ModelDir "C:\Users\zcstr\traingguf\code-training"
#>
param(
    [string]$ModelDir = $(if ($env:CODE_MODEL_DIR) { $env:CODE_MODEL_DIR } else { "C:\Users\zcstr\traingguf\code-training" })
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (Test-Path "$env:ProgramFiles\Go\bin") {
    $env:PATH = "$env:PATH;$env:ProgramFiles\Go\bin"
}

Write-Host "============================================================================" -ForegroundColor Cyan
Write-Host " Code Training Model Studio - Setup (PowerShell)" -ForegroundColor Cyan
Write-Host "============================================================================" -ForegroundColor Cyan
Write-Host ""

# Step 1: Check Go 1.21+
Write-Host "[Step 1/5] Checking that Go 1.21 or newer is installed..."
$goCmd = Get-Command go -ErrorAction SilentlyContinue
if (-not $goCmd) {
    Write-Host "ERROR: Go was not found. Install Go 1.21+ from https://go.dev/dl/ and try again." -ForegroundColor Red
    exit 1
}
$goVer = (& go env GOVERSION).Trim()
if ($goVer -match '^go(\d+)\.(\d+)') {
    $major = [int]$Matches[1]
    $minor = [int]$Matches[2]
    if ($major -lt 1 -or ($major -eq 1 -and $minor -lt 21)) {
        Write-Host "ERROR: Go $goVer is too old. Please install Go 1.21 or newer." -ForegroundColor Red
        exit 1
    }
}
Write-Host "           Found $(& go version)" -ForegroundColor Green
Write-Host ""

# Step 2: Check backend directory
Write-Host "[Step 2/5] Checking backend code-training model folder..."
Write-Host "           Folder: $ModelDir"
if (-not (Test-Path $ModelDir)) {
    Write-Host "ERROR: Model folder not found at $ModelDir" -ForegroundColor Red
    exit 1
}
Write-Host "           Found model folder!" -ForegroundColor Green
Write-Host ""

# Step 3: Check or build codegen.exe
Write-Host "[Step 3/5] Checking codegen.exe (the model helper program)..."
$codegenExe = Join-Path $ModelDir "codegen.exe"
if (-not (Test-Path $codegenExe)) {
    Write-Host "           codegen.exe is missing. Building it now..."
    Push-Location $ModelDir
    try {
        & go build -o codegen.exe .
        if ($LASTEXITCODE -ne 0) { throw "Failed to build codegen.exe" }
    } finally {
        Pop-Location
    }
    Write-Host "           Built codegen.exe!" -ForegroundColor Green
} else {
    Write-Host "           codegen.exe is already built!" -ForegroundColor Green
}
Write-Host ""

# Step 4: Check or train code-model.gguf
Write-Host "[Step 4/5] Checking code-model.gguf (the trained model brain)..."
$modelFile = Join-Path $ModelDir "code-model.gguf"
if (-not (Test-Path $modelFile)) {
    Write-Host "           code-model.gguf is missing. Training it now..."
    Push-Location $ModelDir
    try {
        & .\codegen.exe train
        if ($LASTEXITCODE -ne 0) { throw "Failed to train code-model.gguf" }
    } finally {
        Pop-Location
    }
    Write-Host "           Trained code-model.gguf!" -ForegroundColor Green
} else {
    $sizeKB = [math]::Round((Get-Item $modelFile).Length / 1KB, 1)
    Write-Host "           code-model.gguf is ready ($sizeKB KB)!" -ForegroundColor Green
}
Write-Host ""

# Step 5: Vet and build code-training-web.exe
Write-Host "[Step 5/5] Checking and building the web server (code-training-web.exe)..."
& go vet .
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: go vet failed." -ForegroundColor Red
    exit 1
}
& go build -o code-training-web.exe .
if ($LASTEXITCODE -ne 0) {
    Write-Host "ERROR: go build failed." -ForegroundColor Red
    exit 1
}
Write-Host "           Built code-training-web.exe!" -ForegroundColor Green
Write-Host ""
Write-Host "============================================================================" -ForegroundColor Green
Write-Host " SETUP COMPLETE!" -ForegroundColor Green
Write-Host " Next steps:"
Write-Host "   1. Run .\verify.ps1   (tests everything with school & grocery examples)"
Write-Host "   2. Run .\run.ps1      (starts the website at http://127.0.0.1:8080)"
Write-Host "============================================================================" -ForegroundColor Green
