@echo off
rem Builds an Ollama model from training.txt, then scores it on test.txt.
rem ollama-setup.bat              train model.gguf and load that into Ollama
rem ollama-setup.bat llama3.2     instead, add your labels and examples to a base
rem                               model from ollama.com (llama3.2 is about 2 GB)
rem ollama-setup.bat --keep       use the Modelfile as it is, with your own edits
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin;%LOCALAPPDATA%\Programs\Ollama"
set "NAME=sentence-labeler"
set "BASE=%~1"
if not defined BASE set "BASE=model.gguf"

where go >nul 2>nul
if errorlevel 1 (
  echo Go not found. Run setup.bat first.
  goto fail
)
where ollama >nul 2>nul
if errorlevel 1 (
  echo Ollama not found. Install it from https://ollama.com/download
  goto fail
)
ollama list >nul 2>nul
if errorlevel 1 (
  echo Ollama isn't running. Open the Ollama app and try again.
  goto fail
)

go build -o txt2gguf.exe .
if errorlevel 1 goto fail
if /i "%BASE%"=="--keep" goto create
if /i not "%BASE%"=="model.gguf" goto modelfile
txt2gguf.exe train training.txt model.gguf
if errorlevel 1 goto fail
:modelfile
txt2gguf.exe modelfile training.txt Modelfile "%BASE%"
if errorlevel 1 goto fail

:create
ollama create %NAME% -f Modelfile
if errorlevel 1 goto fail
if not exist test.txt goto done
txt2gguf.exe score %NAME% test.txt
if errorlevel 1 goto fail

:done
echo.
echo Ready. Try: ollama run %NAME% "It broke and I want a refund"
if "%~1"=="" pause
exit /b 0

:fail
if "%~1"=="" pause
exit /b 1
