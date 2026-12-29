@echo off
rem ============================================================================
rem setup.bat - Gets everything ready before you start the web server!
rem Like packing your school backpack before the first day of class.
rem
rem Usage:
rem   setup.bat              Run setup and pause at the end
rem   setup.bat /nopause     Run setup without pausing (handy for automation)
rem ============================================================================
setlocal
cd /d "%~dp0"
set "PATH=%PATH%;%ProgramFiles%\Go\bin"

if not defined CODE_MODEL_DIR set "CODE_MODEL_DIR=C:\Users\zcstr\traingguf\code-training"
set "NOPAUSE=0"
if /i "%~1"=="/nopause" set "NOPAUSE=1"

echo ============================================================================
echo  Code Training Model Studio - Setup
echo ============================================================================
echo.

echo [Step 1/5] Checking that Go 1.21 or newer is installed...
call :check_go
if errorlevel 1 (
  echo.
  echo Go 1.21 or newer was not found on this computer.
  echo Please install Go from https://go.dev/dl/ then open a new terminal and run setup.bat again.
  goto fail
)
go version
echo.

echo [Step 2/5] Checking the backend code-training model folder...
echo            Folder: %CODE_MODEL_DIR%
if not exist "%CODE_MODEL_DIR%" (
  echo ERROR: Could not find the model folder at: %CODE_MODEL_DIR%
  echo Set CODE_MODEL_DIR to your code-training folder and try again.
  goto fail
)
echo            Found model folder!
echo.

echo [Step 3/5] Checking codegen.exe (the model helper program)...
if not exist "%CODE_MODEL_DIR%\codegen.exe" (
  echo            codegen.exe is missing. Building it now from %CODE_MODEL_DIR%...
  pushd "%CODE_MODEL_DIR%"
  go build -o codegen.exe .
  if errorlevel 1 (
    popd
    echo ERROR: Failed to build codegen.exe.
    goto fail
  )
  popd
  echo            Built codegen.exe!
) else (
  echo            codegen.exe is already built!
)
echo.

echo [Step 4/5] Checking code-model.gguf (the trained AI model brain)...
if not exist "%CODE_MODEL_DIR%\code-model.gguf" (
  echo            code-model.gguf is missing. Training the model now...
  pushd "%CODE_MODEL_DIR%"
  codegen.exe train
  if errorlevel 1 (
    popd
    echo ERROR: Training code-model.gguf failed.
    goto fail
  )
  popd
  echo            Trained code-model.gguf!
) else (
  echo            code-model.gguf is ready!
)
echo.

echo [Step 5/5] Checking and building the web server (code-training-web.exe)...
go vet .
if errorlevel 1 (
  echo ERROR: go vet found a problem in the web server code.
  goto fail
)
go build -o code-training-web.exe .
if errorlevel 1 (
  echo ERROR: Building code-training-web.exe failed.
  goto fail
)
echo            Built code-training-web.exe!
echo.
echo ============================================================================
echo  SETUP COMPLETE!
echo  Next steps:
echo    1. Run verify.bat   (tests everything with school & grocery examples)
echo    2. Run run.bat      (starts the website at http://127.0.0.1:8080)
echo ============================================================================
if "%NOPAUSE%"=="0" pause
exit /b 0

:fail
echo.
echo ============================================================================
echo  SETUP FAILED - see the error message above.
echo ============================================================================
if "%NOPAUSE%"=="0" pause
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
