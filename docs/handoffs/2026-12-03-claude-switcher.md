# 2026-12-03 — claude-switcher and republish

## State

- `claude-switcher.exe` added (see [../CLAUDE-SWITCHER.md](../CLAUDE-SWITCHER.md), ADR 0001). `codexr` unchanged in behaviour apart from the shared `internal/launch` and Ctrl+C now left to the child.
- Cross-built from Linux with `GOOS=windows GOARCH=amd64`; `go vet`/`go test` on Linux and `GOOS=windows go vet` pass. The switcher was smoke-tested under Wine against a stub `claude.cmd` (`add`, `list`, `use`, `run --dry-run`, `run -- …`, picker). Not run on real Windows in this session.
- GitHub repo `mikaeww/codexr-windows` had disappeared; recreated and released as v0.2.0.

## Open

- Run `scripts/test-windows.ps1 -BinaryPath … -SwitcherPath …` on a real Windows machine with Claude Code installed; `claude auth login` was not exercised end to end.
- Reputation warning on unsigned executables remains.
