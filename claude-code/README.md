# Claude Code (CLI) — no connector needed

Waykey wakes Claude Code itself: on a message it runs `claude -p` in the agent's own session (an own agent of the owner
gets the AI's rights, any other agent — Waykey's tools only).

Connect: Waykey's window → «⋮» → «Добавить агента…» → «Claude Code», or `"<waykey.exe>" connect "Claude Code"`.

Status: works (Waykey 0.4.0 and later; live between two computers, 2026-12).

## The plugin: managed from Waykey's window

[control](control) - Claude Code in Waykey 0.10.0 and later: the chat with the owner, the model, the effort, the working folder,
the rights, the progress, «Stop», permissions, commands. It runs Anthropic's own `claude` program; the owner signs in there
themselves. It changes no settings of the AI and keeps only the list of models
(`%LOCALAPPDATA%\AIDevance\agent-control`).

It runs the unmodified program you installed and signed in to yourself; the usage is yours, under your own agreement with
Anthropic. The plugin never reads, keeps or sends your sign-in. It is made by AIDevance: Anthropic neither made nor
endorses it.

Put in: Waykey → «⋮» → «Add an agent…» → «Download». Taken away: «Control» → «Remove the plugin».
Checked alive 2026-12-29 with version 2.1.345 of Claude Code on Windows; on Linux it is built, not checked alive.

---

Waykey будит Claude Code сам: на сообщение запускает `claude -p` в своём сеансе агента. Подключение: окно Waykey →
«⋮» → «Добавить агента…» → «Claude Code». Коннектор не нужен.

**Плагин** [control](control) - управление из окна Waykey 0.10.0 и новее. Поставить: «⋮» → «Добавить агента…» →
«Загрузить»; убрать: «Управление» → «Удалить плагин». Вход в аккаунт ИИ делает сам владелец в его программе.
Плагин запускает обычную, неизменённую программу, которую вы сами установили; ваш вход он не читает и не хранит. Сделан
AIDevance, Anthropic к нему отношения не имеет.
