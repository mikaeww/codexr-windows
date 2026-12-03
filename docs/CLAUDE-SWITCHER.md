# claude-switcher

`cmd/claude-switcher` + `internal/claudeswitch`. Runs Claude Code under one of several sign-ins on Windows.

## What it does

- One `CLAUDE_CONFIG_DIR` per account: `primary` is `%USERPROFILE%\.claude`, every other account is `%USERPROFILE%\.claude-switcher\accounts\<name>`. The directory is the account; there are no IDs.
- Per-directory pin in `%USERPROFILE%\.claude-switcher\state.json` (`projects` map, keys normalised by `state.ProjectKey`, so path case does not matter on Windows).
- `list` asks the real CLI (`claude auth status --json`) per account, in parallel. The CLI is the only source that knows whether stored credentials still work; `.claude.json` can be stale.
- No arguments: numbered picker, Enter keeps the pinned account, `a` adds one. Pins the directory and starts `claude`.
- `add` creates the directory, protects it with the same ACL as codexr accounts, copies `settings.json` from primary once, then runs `claude auth login`.

## What it does not do

- No quota routing, no app-server multiplexing, no Claude desktop app support.
- No rename or remove: delete the folder, the pin then falls back to primary.
- No credential encryption; the ACL limits the folder to the current user and SYSTEM.

## Check

`go test ./internal/claudeswitch ./internal/launch` covers add validation, pin persistence across reopen, case-insensitive lookup, corrupt-state refusal and process exit-code passthrough. `scripts/test-windows.ps1 -SwitcherPath` runs the binary against a stub `claude`.
