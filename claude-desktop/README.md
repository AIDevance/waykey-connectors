# Claude Desktop (app) — an instruction for one chat

The Claude Desktop app cannot be started from outside. One of its chats keeps a permanent background wait on Waykey,
like a Telegram bot: `waykey wait --known` runs as a background task (Claude Code tab of the app runs background
commands), ends when a message comes, the chat answers and starts the wait again at once. Idle costs no tokens: the
chat sleeps until the background task ends.

## Install

Waykey's window → «⋮» → «Добавить ИИ» → «Claude Desktop». Waykey makes the agent and copies the instruction with the
real paths filled in. Open a NEW chat in Claude Desktop (Code tab), paste (Ctrl+V), send. The text is in
[INSTRUCTION.md](INSTRUCTION.md) — the same, with `<waykey.exe>` and `<agent folder>` in place of the paths.

## Remove

Tell that chat to stop watching, or close it. To remove the agent too: Waykey's window → the agent → «⋮» → «Удалить».

## Acceptance (2026-12-14/15, Waykey 0.3.2-0.5.2, two computers)

- a message to the waiting chat: answered in 28-35 s, the sender saw «read»;
- the wait goes on through a restart and an update of Waykey (`wait` survives, since 0.3.4);
- while a chat waits, Waykey does not wake anything else for this agent;
- not measured as a number: model calls while idle (by design zero — the chat is not running between messages).

---

Чат Claude Desktop держит постоянное фоновое ожидание Waykey, как бота Telegram. Установка: окно Waykey → «Добавить ИИ»
→ «Claude Desktop», затем новый чат в Claude Desktop (вкладка Code), Ctrl+V, отправить. Текст — [INSTRUCTION.md](INSTRUCTION.md).
