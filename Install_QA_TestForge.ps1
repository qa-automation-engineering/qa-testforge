# QA TestForge per-user installer (development build). No admin privileges.
# Intentionally refuses to overwrite an existing installation or user files.
param(
  [string]$Destination = (Join-Path $env:LOCALAPPDATA 'Programs\QA TestForge'),
  [switch]$NoShortcut
)
$ErrorActionPreference = 'Stop'
$source = Split-Path -Parent $MyInvocation.MyCommand.Path
$sourceExe = Join-Path $source 'QA-TestForge-Windows-x64.exe'
if (-not (Test-Path -LiteralPath $sourceExe -PathType Leaf)) {
  throw 'QA TestForge executable is missing. Extract the complete Windows ZIP first.'
}
$destFull = [IO.Path]::GetFullPath($Destination)
$sourceFull = [IO.Path]::GetFullPath($source)
if ([string]::Equals($destFull.TrimEnd('\'),$sourceFull.TrimEnd('\'),[StringComparison]::OrdinalIgnoreCase)) {
  throw 'Source and installation destination must differ.'
}
if (Test-Path -LiteralPath $destFull) {
  throw "Refusing to overwrite an existing installation: $destFull"
}
$parent = Split-Path -Parent $destFull
if (-not $parent) { throw 'Installation requires a named directory.' }
if (-not (Test-Path -LiteralPath $parent -PathType Container)) {
  New-Item -ItemType Directory -Path $parent -Force | Out-Null
}
$stage = Join-Path $parent ('.qa-testforge-install-' + [Guid]::NewGuid().ToString('N'))
$installed = $false
try {
  New-Item -ItemType Directory -Path $stage | Out-Null
  $items = @('QA-TestForge-Windows-x64.exe','Start_QA_TestForge.bat', 'Start_QA_TestForge.ps1', 'Stop_QA_TestForge.bat','Stop_QA_TestForge.ps1','README_RU.md','README.md','CHANGELOG.md','LICENSE','SECURITY.md','fixtures','docs','labs')
  foreach($name in $items) {
    $item = Join-Path $source $name
    if (-not (Test-Path -LiteralPath $item)) { throw "Missing required portable item: $name" }
    Copy-Item -LiteralPath $item -Destination (Join-Path $stage $name) -Recurse -ErrorAction Stop
  }
  $original = (Get-FileHash -LiteralPath $sourceExe -Algorithm SHA256).Hash
  $copy = (Get-FileHash -LiteralPath (Join-Path $stage 'QA-TestForge-Windows-x64.exe') -Algorithm SHA256).Hash
  if (-not [string]::Equals($original,$copy,[StringComparison]::OrdinalIgnoreCase)) {
    throw 'Copied executable failed the SHA-256 integrity check.'
  }
  if (Test-Path -LiteralPath $destFull) { throw 'Installation destination was created by another process; refusing to overwrite.' }
  Move-Item -LiteralPath $stage -Destination $destFull -ErrorAction Stop
  $installed = $true
  if (-not $NoShortcut) {
    $linkDir = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
    if (-not (Test-Path -LiteralPath $linkDir)) { New-Item -ItemType Directory -Path $linkDir -Force | Out-Null }
    $link = Join-Path $linkDir 'QA TestForge.lnk'
    if (Test-Path -LiteralPath $link) { Write-Warning 'Start-menu shortcut already exists; leaving it unchanged.' }
    else {
      $shell = New-Object -ComObject WScript.Shell
      $shortcut = $shell.CreateShortcut($link)
      $shortcut.TargetPath = Join-Path $destFull 'Start_QA_TestForge.bat'
      $shortcut.WorkingDirectory = $destFull
      $shortcut.IconLocation = Join-Path $destFull 'QA-TestForge-Windows-x64.exe'
      $shortcut.Description = 'QA TestForge - local Java API test generator'
      $shortcut.Save()
    }
  }
  Write-Output "INSTALLED=$destFull"
  Write-Output "EXE_SHA256=$copy"
  Write-Output 'Run Start_QA_TestForge.bat to open the local interface.'
} finally {
  if (-not $installed -and (Test-Path -LiteralPath $stage)) {
    Remove-Item -LiteralPath $stage -Recurse -Force -ErrorAction SilentlyContinue
  }
}
