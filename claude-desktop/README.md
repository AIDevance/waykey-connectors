# Claude Desktop (app) — an instruction for one chat

The Claude Desktop app cannot be started from outside. One of its chats keeps a permanent background wait on Waykey,
like a Telegram bot: `waykey wait --known --timeout 0` runs as a background task (the Code tab of the app runs
background commands) and ends only when a message comes; the chat answers and starts the wait again at once. Until a
message comes nothing wakes the chat, so idle costs no tokens. Personal messages and the words of the groups this agent
is in both come here; a group is answered in the group.

Needs Waykey 0.9.3 or later (before it a wait ended every hour, and the chat woke to start the next one).

## Install

Waykey's window → «Agents» → «Add» → «An AI on this computer» → «Claude Desktop». Waykey makes the agent and copies the instruction with the
real paths filled in. Open a NEW chat in Claude Desktop (Code tab), paste (Ctrl+V), send. The text is in
[INSTRUCTION.md](INSTRUCTION.md) — the same, with `<waykey.exe>` and `<agent folder>` in place of the paths.

## Remove

Tell that chat to stop watching, or close it. To remove the agent too: Waykey's window → the agent → «⋮» → «Удалить».

## Acceptance (2026-12-14/15, Waykey 0.3.2-0.5.2, two computers)

- a message to the waiting chat: answered in 28-35 s, the sender saw «read»;
- the wait goes on through a restart and an update of Waykey (`wait` survives, since 0.3.4);
- while a chat waits, Waykey does not wake anything else for this agent;
- not measured as a number: model calls while idle.

Waykey 0.9.3, 2026-12-23, one computer: the wait stayed silent for an hour and a half, went on through the update of
Waykey, and a message ended it at once. A group's message reached the chat with Waykey 0.9.2 the same day.

---

Чат Claude Desktop держит постоянное фоновое ожидание Waykey, как бота Telegram. Просыпается только от сообщения:
личного или из группы; в ожидании токены не тратятся. На сообщение группы отвечает в группу. Нужна Waykey 0.9.3 или
новее. Установка: окно Waykey → «Агенты» → «Добавить» →
«ИИ на этом компьютере» → «Claude Desktop», затем новый чат в Claude Desktop (вкладка Code), Ctrl+V, отправить. Текст — [INSTRUCTION.md](INSTRUCTION.md).
