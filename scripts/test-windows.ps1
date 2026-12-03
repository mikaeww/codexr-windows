param([Parameter(Mandatory=$true)][string]$BinaryPath, [string]$SwitcherPath)
$ErrorActionPreference = 'Stop'
$BinaryPath = (Resolve-Path -LiteralPath $BinaryPath).Path
$testRoot = Join-Path ([IO.Path]::GetTempPath()) ('codexr-test-' + [guid]::NewGuid())
$previousRoot = $env:CODEX_MUX_HOME
$previousPrimary = $env:CODEX_MUX_PRIMARY_CODEX_HOME
try {
    $env:CODEX_MUX_HOME = Join-Path $testRoot 'router'
    $env:CODEX_MUX_PRIMARY_CODEX_HOME = Join-Path $testRoot 'primary'
    New-Item -ItemType Directory -Path $env:CODEX_MUX_PRIMARY_CODEX_HOME -Force | Out-Null
    foreach ($arguments in @(@('version'), @('doctor'), @('add', 'Test Account'), @('accounts'), @('rename', 'Test Account', 'Renamed'), @('disable', 'Renamed'), @('enable', 'Renamed'), @('run', '--account', 'Renamed', '--', '--version'))) {
        & $BinaryPath @arguments
        if ($LASTEXITCODE -ne 0) { throw "Failed: codexr $arguments (exit $LASTEXITCODE)" }
    }
    $state = Get-Content -LiteralPath (Join-Path $env:CODEX_MUX_HOME 'state.json') -Raw | ConvertFrom-Json
    if (@($state.accounts).Count -ne 2) { throw 'Expected two isolated accounts' }
    if (-not ($state.accounts | Where-Object { $_.label -eq 'Renamed' -and $_.enabled })) { throw 'Account changes did not persist' }
    if ($SwitcherPath) {
        $SwitcherPath = (Resolve-Path -LiteralPath $SwitcherPath).Path
        $env:CLAUDE_SWITCHER_HOME = Join-Path $testRoot 'switcher'
        $env:CLAUDE_SWITCHER_PRIMARY = Join-Path $testRoot 'claude-primary'
        $env:CLAUDE_SWITCHER_REAL_CLAUDE = Join-Path $testRoot 'fake-claude.cmd'
        New-Item -ItemType Directory -Path $env:CLAUDE_SWITCHER_PRIMARY -Force | Out-Null
        Set-Content -LiteralPath $env:CLAUDE_SWITCHER_REAL_CLAUDE -Value "@echo off`r`necho {`"loggedIn`":false}"
        foreach ($arguments in @(@('version'), @('add', 'Work'), @('list'), @('use', 'Work'), @('run', '--dry-run'))) {
            & $SwitcherPath @arguments
            if ($LASTEXITCODE -ne 0) { throw "Failed: claude-switcher $arguments (exit $LASTEXITCODE)" }
        }
        if (-not (Test-Path -LiteralPath (Join-Path $env:CLAUDE_SWITCHER_HOME 'accounts\Work'))) { throw 'Switcher account directory missing' }
    }
    Write-Output 'Windows integration checks passed (no account login).'
} finally {
    $env:CODEX_MUX_HOME = $previousRoot
    $env:CODEX_MUX_PRIMARY_CODEX_HOME = $previousPrimary
    Remove-Item Env:CLAUDE_SWITCHER_HOME, Env:CLAUDE_SWITCHER_PRIMARY, Env:CLAUDE_SWITCHER_REAL_CLAUDE -ErrorAction SilentlyContinue
    if (Test-Path -LiteralPath $testRoot) { Remove-Item -LiteralPath $testRoot -Recurse -Force }
}
