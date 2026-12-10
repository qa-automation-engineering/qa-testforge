@echo off
setlocal
cd /d "%~dp0"
if not exist "%~dp0QA-TestForge-Windows-x64.exe" (
  echo QA TestForge executable is missing in the extracted folder.
  pause
  exit /b 1
)
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Start_QA_TestForge.ps1"
if errorlevel 1 (
  echo QA TestForge did not start. See the error above.
  pause
  exit /b 1
)
endlocal
