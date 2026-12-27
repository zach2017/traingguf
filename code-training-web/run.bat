@echo off
rem ============================================================================
rem run.bat - Starts the Code Training Model web server!
rem
rem Usage:
rem   run.bat
rem   run.bat -addr 127.0.0.1:9090
rem   run.bat -model-dir C:\Users\zcstr\traingguf\code-training
rem ============================================================================
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"

where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first. 1>&2
  exit /b 1
)

echo Building latest code-training-web.exe...
go build -o code-training-web.exe .
if errorlevel 1 exit /b 1

echo.
echo Starting Code Training Model Studio...
echo Open your web browser to: http://127.0.0.1:8080
echo Press Ctrl+C in this window to stop the server.
echo.
code-training-web.exe %*
