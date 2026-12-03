param(
    [string]$SourceDir = $PSScriptRoot,
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA 'Programs\codexr')
)
$ErrorActionPreference = 'Stop'
$binaries = @('codexr.exe', 'claude-switcher.exe') | Where-Object { Test-Path -LiteralPath (Join-Path $SourceDir $_) -PathType Leaf }
if (-not $binaries) {
    throw "No codexr.exe or claude-switcher.exe in $SourceDir. Extract a release or build into dist\ and pass -SourceDir."
}
$InstallDir = [IO.Path]::GetFullPath($InstallDir)
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
foreach ($binary in $binaries) {
    Copy-Item -LiteralPath (Join-Path $SourceDir $binary) -Destination (Join-Path $InstallDir $binary) -Force
}
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
$entries = @($userPath -split ';' | Where-Object { $_ })
if ($entries -notcontains $InstallDir) {
    [Environment]::SetEnvironmentVariable('Path', (($entries + $InstallDir) -join ';'), 'User')
}
Write-Output "Installed $($binaries -join ', ') to $InstallDir. Open a new terminal and run: codexr doctor / claude-switcher list"
