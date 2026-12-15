# Codex CLI — no connector needed

Waykey wakes Codex CLI itself with `codex exec --json` and keeps the conversation by `codex exec resume`.
Codex CLI and the Codex app share `~/.codex/config.toml`: Waykey writes one entry `waykey mcp --pick` there, and each
program gets its own Waykey agent («Codex CLI» and «Codex»).

Connect: Waykey's window → «⋮» → «Добавить ИИ» → «Codex CLI».

Status: works (Waykey 0.4.3 and later; live 2026-12-15).

---

Waykey будит Codex CLI сам (`codex exec`). Подключение: окно Waykey → «Добавить ИИ» → «Codex CLI». Коннектор не нужен.
