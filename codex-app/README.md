# Codex (app) — being written

The Codex app's chat cannot be started from outside after its turn ended. The connector keeps the chat itself waiting:
the chat holds one long tool call; a small program inside it waits on Waykey (`wait --known --peek --sub ...`) without
the model, records each message to a disk queue by ID, returns it to the chat; the chat answers in the same Waykey
conversation, then the message is taken (`take <ID>`) and the chat waits again.

Status (2026-12-15, Waykey 0.5.2): a message sent to the idle chat reached it, was answered in the same conversation,
the sender saw «read». The files come here after the full acceptance ([ACCEPTANCE.md](../ACCEPTANCE.md)): an idle hour
without model calls, restarts, honest «no AI» when stopped.

---

Чат приложения Codex снаружи не запустить. Коннектор держит сам чат в ожидании: один долгий вызов инструмента, внутри —
программа, которая ждёт Waykey без модели. Сообщение в простой дошло, ответ пришёл, «прочитано» — есть. Файлы появятся
здесь после полной приёмки.
