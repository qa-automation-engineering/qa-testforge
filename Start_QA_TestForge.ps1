# QA TestForge portable launcher. No installation or external network required.
# Intentionally refuses a busy port to avoid opening somebody else's service.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$exe = Join-Path $root 'QA-TestForge-Windows-x64.exe'
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) {
    throw 'QA TestForge binary is missing. Extract the entire ZIP archive first.'
}
$port = 19090
$probe = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, $port)
try {
    $probe.Start()
} catch {
    throw "Port $port is already occupied. Close the other service or start with: QA-TestForge-Windows-x64.exe serve --addr 127.0.0.1:0"
} finally {
    $probe.Stop()
}
$info = [Diagnostics.ProcessStartInfo]::new()
$info.FileName = $exe
$info.Arguments = "serve --addr 127.0.0.1:$port"
$info.WorkingDirectory = $root
$info.UseShellExecute = $false
$info.CreateNoWindow = $true
$process = [Diagnostics.Process]::Start($info)
if ($null -eq $process) { throw 'Failed to launch QA TestForge.' }
$started = $false
for ($i = 0; $i -lt 50; $i++) {
    if ($process.HasExited) { throw "QA TestForge exited with code $($process.ExitCode)." }
    try {
        $response = Invoke-WebRequest -Uri "http://127.0.0.1:$port/" -UseBasicParsing -TimeoutSec 1
        if ($response.StatusCode -eq 200 -and $response.Content -like '*QA TestForge*') {
            $started = $true
            break
        }
    } catch { }
    Start-Sleep -Milliseconds 150
}
if (-not $started) {
    try { $process.Kill() } catch { }
    throw 'QA TestForge did not respond to the local health check.'
}
try { Set-Content -LiteralPath (Join-Path $root '.qa-testforge.pid') -Value $process.Id -Encoding ASCII } catch {
    Write-Warning 'Cannot save PID file; use Task Manager to stop QA TestForge.'
}
Start-Process "http://127.0.0.1:$port/"
Write-Host "QA TestForge running locally at http://127.0.0.1:$port/ (PID $($process.Id))"
