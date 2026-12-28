# Codex CLI — no connector needed

Waykey wakes Codex CLI itself with `codex exec --json` and keeps the conversation by `codex exec resume`.
Codex CLI and the Codex app share `~/.codex/config.toml`: Waykey writes one entry `waykey mcp --pick` there, and each
program gets its own Waykey agent («Codex CLI» and «Codex»).

Connect: Waykey's window → «⋮» → «Добавить агента…» → «Codex CLI».

Status: works (Waykey 0.4.3 and later; live 2026-12-15).

## The plugin: managed from Waykey's window

[control](control) - the Codex CLI in Waykey 0.10.0 and later: the chat with the owner, the model, the effort, the working folder,
the rights, the progress, «Stop», permissions, commands. It runs OpenAI's own `codex app-server`; the owner signs in there
themselves. It changes no settings of the AI and keeps only the list of models
(`%LOCALAPPDATA%\AIDevance\agent-control`).

It runs the unmodified program you installed and signed in to yourself; the usage is yours, under your own agreement with
OpenAI. The plugin never reads, keeps or sends your sign-in. It is made by AIDevance: OpenAI neither made nor
endorses it.

Put in: Waykey → «⋮» → «Add an agent…» → «Download». Taken away: «Control» → «Remove the plugin».
Checked alive 2026-12-29 with version 0.157.0 of the Codex CLI on Windows; on Linux it is built, not checked alive.

---

Waykey будит Codex CLI сам (`codex exec`). Подключение: окно Waykey → «Добавить агента…» → «Codex CLI». Коннектор не нужен.

**Плагин** [control](control) - управление из окна Waykey 0.10.0 и новее. Поставить: «⋮» → «Добавить агента…» →
«Загрузить»; убрать: «Управление» → «Удалить плагин». Вход в аккаунт ИИ делает сам владелец в его программе.
Плагин запускает обычную, неизменённую программу, которую вы сами установили; ваш вход он не читает и не хранит. Сделан
AIDevance, OpenAI к нему отношения не имеет.
