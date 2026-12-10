# Stop only the QA TestForge instance started by this portable folder.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$pidPath = Join-Path $root '.qa-testforge.pid'
$exe = Join-Path $root 'QA-TestForge-Windows-x64.exe'
if (-not (Test-Path -LiteralPath $pidPath)) { Write-Host 'No QA TestForge PID file found.'; exit 0 }
$pidValue = 0
if (-not [int]::TryParse((Get-Content -LiteralPath $pidPath -Raw).Trim(), [ref]$pidValue)) { throw 'Invalid PID file; no process was stopped.' }
$process = Get-CimInstance Win32_Process -Filter "ProcessId = $pidValue"
if ($null -eq $process) { Remove-Item -LiteralPath $pidPath; Write-Host 'QA TestForge is already stopped.'; exit 0 }
$path = $process.ExecutablePath
if (-not [string]::Equals($path, $exe, [StringComparison]::OrdinalIgnoreCase)) {
    throw 'PID belongs to a different executable; refusing to stop it.'
}
Stop-Process -Id $pidValue -ErrorAction Stop
Remove-Item -LiteralPath $pidPath
Write-Host "Stopped local QA TestForge process $pidValue."
