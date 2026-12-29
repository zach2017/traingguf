<#
.SYNOPSIS
  Builds and starts the Code Training Model Studio web server.
.EXAMPLE
  .\run.ps1
  .\run.ps1 -Addr "127.0.0.1:9090"
#>
param(
    [string]$Addr = $(if ($env:ADDR) { $env:ADDR } else { "127.0.0.1:8080" }),
    [string]$ModelDir = $(if ($env:CODE_MODEL_DIR) { $env:CODE_MODEL_DIR } else { "C:\Users\zcstr\traingguf\code-training" })
)

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

if (Test-Path "$env:ProgramFiles\Go\bin") {
    $env:PATH = "$env:PATH;$env:ProgramFiles\Go\bin"
}

Write-Host "Building latest code-training-web.exe..." -ForegroundColor Cyan
& go build -o code-training-web.exe .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host ""
Write-Host "Starting Code Training Model Studio..." -ForegroundColor Green
Write-Host "Open your web browser to: http://$Addr" -ForegroundColor Yellow
Write-Host "Press Ctrl+C to stop the server."
Write-Host ""

& .\code-training-web.exe -addr $Addr -model-dir $ModelDir
