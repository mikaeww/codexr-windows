# 0001: Claude switcher as a separate binary without routing

**Status:** accepted
**Date:** 2026-12-03

## Context

Claude Code reads its account from `CLAUDE_CONFIG_DIR`, exactly as Codex reads `CODEX_HOME`. Switching Claude accounts is wanted on Windows next to `codexr`. Claude Code exposes no app-server protocol and no per-account quota API, so the Codex routing engine (`internal/mux`) has nothing to work with.

## Options

1. Teach `codexr` a second backend behind `internal/mux`: large seam, invents a quota model the CLI does not provide.
2. Separate binary that only isolates config directories and pins directories: small, no false routing claims.
3. PowerShell script setting `CLAUDE_CONFIG_DIR`: no state, no picker, no ACL.

## Decision

Option 2. `cmd/claude-switcher` is a thin CLI over `internal/claudeswitch`. Process launch and environment handling move into `internal/launch`, shared with `codexr`; `internal/state` exports `SecureDirectory` and `ProjectKey` for the same ACL and path identity rules.

## Consequences

- One release zip and one installer carry both executables.
- Account status costs one `claude auth status` process per account; acceptable for a handful, parallelised.
- If Claude Code ever exposes usage per account, routing would be a new decision, not an extension of this one.
