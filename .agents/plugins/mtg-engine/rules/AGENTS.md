# Antigravity runtime notes

- Subagents (`designer`, `fixer`, `reviewer-combined`, `reviewer-rules`, `reviewer-standards`) mirror `.claude/agents/`. Spawn each with `invoke_subagent` using `Workspace: "share"` (or `"branch"`) for isolation, and resume it with `send_message`.
- Go, `task`, and `golangci-lint` are managed through `.tool-versions` (`mise`). When they are missing from `PATH`, prepend `$HOME/.local/share/mise/shims` to `PATH`.
- Commands that reach GitHub (`gh`, `scripts/ship.sh`, `task rules` on cache miss) require running outside the terminal sandbox.
