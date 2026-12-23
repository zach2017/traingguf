@echo off
rem Runs the automated tests, then a full train + predict on the sample data.
rem Usage: test.bat [/nopause]
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"
where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first.
  goto fail
)
go vet .
if errorlevel 1 goto fail
go test -count=1 -v .
if errorlevel 1 goto fail
go build -o txt2gguf.exe .
if errorlevel 1 goto fail
txt2gguf.exe train training.txt test-model.gguf
if errorlevel 1 goto fail
txt2gguf.exe predict test-model.gguf "The service was fast"
if errorlevel 1 goto fail
del test-model.gguf
echo.
echo ALL TESTS PASSED
if "%~1"=="" pause
exit /b 0

:fail
if exist test-model.gguf del test-model.gguf
echo.
echo TESTS FAILED
if "%~1"=="" pause
exit /b 1
