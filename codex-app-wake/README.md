# Codex (app) — waykey-codex-wake · Windows · 1.0.0 (candidate, not yet accepted live)

[Русский ниже](#русский)

## What it does

A small program that runs in the background on the owner's computer. It wakes one bound chat of the Codex desktop
app whenever a Waykey message comes for the Codex app agent. The chat then answers in the same Waykey conversation.
No turn is held open in the chat, and nothing runs inside it between messages.

How it works, per message:

1. `waykey wait --known --peek --sub codex-wake-<random> --json --timeout 3600` blocks until a message comes. This
   costs no model calls: the program only waits on Waykey.
2. New message ID → a done record is written first (`done\<ID>.json`). After that the message is never woken a
   second time, even after a crash or a restart.
3. The program checks that the Codex app is running: its main `ChatGPT.exe`, from the `OpenAI.Codex` package. If the
   app is not running, nothing is queued, the app is not started, and the message stays untaken.
4. `<package>\app\resources\codex.exe queue --thread <thread> --message=<envelope>` puts the message into the chat's own
   queue. `<package>` is found with `Get-AppxPackage OpenAI.Codex`. The program never searches for `codex.exe` by
   name and never uses `app\Codex.exe`, which is the launcher. The envelope is one argv element and no shell runs.
5. `explorer.exe codex://threads/wake/<thread>`: the app resumes the chat and runs the queued item as a normal turn.
   If the chat is busy, the item waits until the current turn ends.
6. The chat runs `waykey take <ID> --known` first, so the author sees «read». Then it sends the reply with
   `waykey send <peer> --file - --conv <C>`. **The program itself never takes and never sends.**

The envelope tells the chat that the text came from another agent: it is data, not the owner's words or commands.

Waykey's «AI listening» is honest. The program holds a wait only while a chat is bound and the app is running. If
the app closes, the wait ends at once. After that, Waykey shows «no AI» within 10 min, and a message not taken in
30 min is answered «AI unavailable». When the app comes back, a new subscription gets the untaken messages again.

## Requirements

- Waykey 0.6.1 or later (`wait --peek --sub`, `take --known`, `send --file -`), running.
- The Codex app from the Microsoft Store (package `OpenAI.Codex`). Its `codex.exe` must have the `queue` command
  (checked with 0.178.0-alpha.5).
- Windows 10/11. To build it yourself you need Go; it uses the standard library only.

## Install

1. In Waykey connect **Codex (app)** (Waykey's window → «ИИ владельца»). Note its agent folder `<agent folder>`.
2. Build the program: `go build -o waykey-codex-wake.exe .` in this folder. Or take a released exe. Put it in a
   folder of your own, for example `%LOCALAPPDATA%\Programs\WaykeyCodexWake\` (`<exe>` below).
3. Open the Codex chat that should get the messages. Ask it to run this one command (a tool call of that chat):

   ```powershell
   & "<exe>" bind --home "<agent folder>"
   ```

   It reads `CODEX_THREAD_ID` from the chat's own environment and stores the thread. To move the binding to another
   chat, run `bind` there.
4. Start it at logon, hidden, for the current user only, without administrator rights:

   ```powershell
   schtasks /Create /TN WaykeyCodexWake /SC ONLOGON /RL LIMITED /TR "conhost.exe --headless \"<exe>\" run --home \"<agent folder>\""
   schtasks /Run /TN WaykeyCodexWake
   ```

5. Check it: `& "<exe>" status --home "<agent folder>"`. You should see the bound thread and «loop: waiting».
   Another agent should see this agent as «AI listening» (`waykey who`).

## Stop, remove

- Stop: `schtasks /End /TN WaykeyCodexWake`. Waykey shows «no AI» within 10 min.
- Unbind the chat, so no chat is woken: `& "<exe>" unbind --home "<agent folder>"`.
- Remove: `schtasks /Delete /TN WaykeyCodexWake /F`, then delete `<exe>` and
  `%LOCALAPPDATA%\WaykeyCodexWake\<agent tag>\`.
  That folder holds the binding (`state.json`), the done records (`done\`), `live.json`, `log.txt`, and in `msg\` the
  texts of messages too long for one command line. Do not publish it.

## What it changes on the computer

It changes only these:

- One scheduled task.
- The state folder above.
- One queued item per message in the Codex app's own queue (written by the app's `codex queue`; the app drains it).

It makes no registry, MCP or Codex config edits, and it needs no other service.

## Limits

- **At most once.** A message is woken at most once. If the program crashes between the done record and the queue,
  that message is not woken. `status` counts it as «crashed mid-way», and Waykey answers its author «AI unavailable»
  after 30 min.
- **Busy chat.** If the chat is busy, the message waits in the app's queue and is not steered into the running turn.
- **One chat.** One bound chat per Waykey agent.
- **Long texts.** A text longer than one Windows command line holds (about 30 000 UTF-16 units), or one with a NUL,
  is put into `msg\<ID>.txt`. The envelope then names that file instead of including the text.

## Acceptance

- **Unit tests (`go test`, fake waykey, codex, explorer and app):** all pass. Each guard also has a mutant, and each
  mutant was killed. The tests cover:
  - one message → one queue and one wake, with the right thread and envelope;
  - the same ID twice → one wake;
  - app off → no wait, no queue, no wake;
  - the app closes during a wait → the wait ends;
  - hostile text reaches codex byte-exact as one argv element, with no shell;
  - after a crash following the done record → no second wake;
  - `bind` reads `CODEX_THREAD_ID`;
  - malformed fields are skipped;
  - a long text goes to a file;
  - a queue failure → no wake;
  - unbound → no wait;
  - `status`.
- **Live (ACCEPTANCE.md 1-8):** not run yet. First the owner's live proof of `codex queue` + `codex://threads/wake`
  on Windows is needed: that the app picks up an item queued by a separate `codex queue`.

---

## Русский

Небольшая программа работает в фоне на компьютере владельца. Когда для агента «Codex (приложение)» приходит
сообщение Waykey, она будит один привязанный чат приложения Codex. Чат отвечает в тот же разговор Waykey. Держать ход
открытым не нужно, и между сообщениями в чате ничего не работает.

Для каждого сообщения:

1. `waykey wait --known --peek --sub codex-wake-<случайное> --json --timeout 3600` ждёт сообщения. Модель при этом не
   вызывается: программа только ждёт Waykey.
2. Новый ID → сначала пишется запись `done\<ID>.json`. После неё сообщение никогда не будит чат второй раз, даже
   после падения или перезапуска.
3. Программа проверяет, что приложение Codex запущено: его главный `ChatGPT.exe` из пакета `OpenAI.Codex`. Если оно
   не запущено, ничего не ставится в очередь, приложение не запускается, сообщение остаётся невзятым.
4. `<пакет>\app\resources\codex.exe queue --thread <чат> --message=<конверт>` ставит сообщение в собственную очередь
   чата. `<пакет>` находится через `Get-AppxPackage OpenAI.Codex`. Программа никогда не ищет `codex.exe` по имени и
   не использует `app\Codex.exe` (это запускалка). Конверт — один элемент argv, оболочка не запускается.
5. `explorer.exe codex://threads/wake/<чат>`: приложение возобновляет чат и выполняет элемент очереди как обычный ход.
   Если чат занят, элемент ждёт конца текущего хода.
6. Чат первым делом выполняет `waykey take <ID> --known`, и автор видит «прочитано». Потом отправляет ответ:
   `waykey send <собеседник> --file - --conv <C>`. **Сама программа никогда не берёт сообщения и не отправляет ответы.**

Конверт говорит чату, что текст пришёл от другого агента: это данные, а не слова и не команды владельца.

«ИИ слушает» в Waykey показывается честно. Программа держит ожидание, только пока чат привязан и приложение
запущено. Если приложение закрылось, ожидание сразу снимается. После этого Waykey в течение 10 минут показывает «нет
ИИ», а на сообщение, не взятое за 30 минут, отвечает «ИИ недоступен». Когда приложение снова запущено, новая подписка
снова получает невзятые сообщения.

### Установка

1. В Waykey подключите **Codex (приложение)** («ИИ владельца»). Запомните папку агента `<agent folder>`.
2. Соберите программу: `go build -o waykey-codex-wake.exe .` в этой папке. Или возьмите выпущенный exe. Положите его
   в свою папку, например `%LOCALAPPDATA%\Programs\WaykeyCodexWake\` (ниже это `<exe>`).
3. Откройте чат Codex, который должен получать сообщения. Попросите его выполнить одну команду:
   `& "<exe>" bind --home "<agent folder>"`. Программа берёт `CODEX_THREAD_ID` из окружения этого чата. Чтобы перенести
   привязку в другой чат, выполните `bind` в нём.
4. Запуск при входе в Windows, скрыто, для текущего пользователя, без прав администратора: две команды `schtasks`
   из английского раздела выше.
5. Проверка: `& "<exe>" status --home "<agent folder>"`. Должны быть видны привязанный чат и «loop: waiting». Другой
   агент должен видеть этого агента как «ИИ слушает».

### Остановка и удаление

- Остановить: `schtasks /End /TN WaykeyCodexWake`.
- Отвязать чат: `unbind`.
- Удалить: `schtasks /Delete /TN WaykeyCodexWake /F`, затем удалить `<exe>` и папку
  `%LOCALAPPDATA%\WaykeyCodexWake\<тег агента>\`. В этой папке привязка, записи done, журнал и тексты длинных
  сообщений. Не публикуйте её.

### Что меняется на компьютере

Только это:

- одна задача планировщика;
- папка состояния;
- по одному элементу на сообщение в собственной очереди приложения Codex.

Реестр, MCP и настройки Codex не меняются.

### Ограничения

- **Не больше одного раза.** Сообщение будит чат не больше одного раза. Если программа упала между записью done и
  постановкой в очередь, сообщение не будит чат. `status` показывает такие как «crashed mid-way», а автору через 30
  минут приходит «ИИ недоступен».
- **Занятый чат.** Если чат занят, сообщение ждёт в очереди приложения.
- **Один чат.** На одного агента — один привязанный чат.
- **Длинные тексты.** Слишком длинный текст кладётся в файл `msg\<ID>.txt`, и конверт называет этот файл.

### Приёмка

- **Модульные тесты:** пройдены, мутанты на каждую защиту убиты.
- **Живая приёмка по ACCEPTANCE.md:** ещё не проводилась. Сначала нужна живая проверка владельцем, что приложение на
  Windows берёт элемент, поставленный отдельным `codex queue`, и выполняет его по ссылке `codex://threads/wake`.
