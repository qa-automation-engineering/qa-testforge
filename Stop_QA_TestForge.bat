@echo off
setlocal
cd /d "%~dp0"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Stop_QA_TestForge.ps1"
if errorlevel 1 pause
endlocal
