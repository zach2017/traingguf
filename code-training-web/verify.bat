@echo off
rem ============================================================================
rem verify.bat - Runs all automated checks + live school & grocery store tests!
rem
rem Usage:
rem   verify.bat             Run verification and pause at the end
rem   verify.bat /nopause    Run verification without pausing
rem ============================================================================
setlocal
cd /d "%~dp0"

set "NOPAUSE=0"
if /i "%~1"=="/nopause" set "NOPAUSE=1"

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0verify.ps1"
set "EXITCODE=%errorlevel%"

if "%NOPAUSE%"=="0" pause
exit /b %EXITCODE%
