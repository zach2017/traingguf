@echo off
rem Checks for Go 1.21+, offers to install it with winget if missing, then builds.
rem Usage: setup.bat [/y]     (/y installs without asking)
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"

echo Checking for Go 1.21 or later...
call :check_go
if not errorlevel 1 goto build

echo Not found, or too old.
where winget >nul 2>nul
if errorlevel 1 (
  echo winget is not available. Install Go from https://go.dev/dl/ and run setup again.
  goto fail
)
if /i "%~1"=="/y" goto install
set "REPLY="
set /p "REPLY=Install Go with winget? [y/N] "
if /i "%REPLY%"=="y" goto install
echo Install it from https://go.dev/dl/ and run setup again.
goto fail

:install
winget install --exact --id GoLang.Go --source winget
set "PATH=%ProgramFiles%\Go\bin;%PATH%"
call :check_go
if errorlevel 1 (
  echo Go still isn't working. Open a new window and run setup again.
  goto fail
)

:build
go version
if exist training.txt (echo OK: training.txt found) else (echo Note: no training.txt here. See README.md for the format.)
echo Building...
go build -o txt2gguf.exe .
if errorlevel 1 goto fail
echo Setup complete. Next: run.bat
if "%~1"=="" pause
exit /b 0

:fail
if "%~1"=="" pause
exit /b 1

:check_go
where go >nul 2>nul
if errorlevel 1 exit /b 1
set "GOMAJOR="
set "GOMINOR=0"
for /f "tokens=1,2 delims=." %%a in ('go env GOVERSION 2^>nul') do (
  set "GOMAJOR=%%a"
  set "GOMINOR=%%b"
)
if not defined GOMAJOR exit /b 1
if not "%GOMAJOR%"=="go1" exit /b 0
if %GOMINOR% LSS 21 exit /b 1
exit /b 0
