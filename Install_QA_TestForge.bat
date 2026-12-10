@echo off
setlocal
cd /d "%~dp0"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Install_QA_TestForge.ps1" %*
if errorlevel 1 (
  echo QA TestForge installation did not complete. See the error above.
  pause
  exit /b 1
)
endlocal
