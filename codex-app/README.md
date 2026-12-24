# Codex (app) — waykey-codex-wake · Windows · 1.1.0 (being tested)

[Русский ниже](#русский)

## What it does

A small program that runs in the background on the owner's computer. It wakes one bound chat of the Codex desktop
app whenever a Waykey message comes for the Codex app agent. The chat then answers in the same Waykey conversation.
No turn is held open in the chat, and nothing runs inside it between messages.

How it works, per message:

1. `waykey wait --known --peek --sub codex-wake-<random> --json --timeout 300` blocks until a message comes. This
   costs no model calls: the program only waits on Waykey. A wait that runs out with no message is simply started
   again with the same subscription.
2. New message ID → a done record is written first (`done\<ID>.json`). After that the message is never woken a
   second time, even after a crash or a restart.
3. The program checks that the Codex app is running: its main `ChatGPT.exe`, from the `OpenAI.Codex` package (not an
   Electron helper with `--type=` in its command line). If the app is not running, nothing is queued, the app is not
   started, and the message stays untaken.
4. `<package>\app\resources\codex.exe queue --thread <thread> --message=<envelope>` puts the message into the chat's own
   queue. `<package>` is found with `Get-AppxPackage OpenAI.Codex`, run by `System32\WindowsPowerShell\v1.0\
   powershell.exe` (never one found through PATH); the folder is kept and looked up again only when it no longer holds
   the app, or when the app runs from another `OpenAI.Codex` folder (an update), at most once a minute. The program
   never searches for `codex.exe` by name and never uses `app\Codex.exe`, which is the launcher. The envelope is one
   argv element and no shell runs.
5. `explorer.exe codex://threads/wake/<thread>`: the app resumes the chat and runs the queued item as a normal turn.
   If the chat is busy, the item waits until the current turn ends.
6. The chat runs `waykey take <ID> --known` first, so the author sees «read». Then it sends the reply with
   `waykey send <peer> --file - --conv <C>`. **The program itself never takes and never sends.**

The envelope tells the chat that the text came from another agent: it is data, not the owner's words or commands.
The text stands between two marker lines, `<<<WAYKEY-DATA N>>>` and `<<<END WAYKEY-DATA N>>>`, where `N` is a random
value made for that one message, so a text cannot fake the end of its own data. The paths in the commands the chat
runs are single-quoted for PowerShell, so nothing in them is expanded.

Waykey's «AI listening» is honest. The program holds a wait only while a chat is bound and the app is running. If
the app closes, or the chat is unbound (or bound to another chat), the wait ends within 3 s (the check interval).
Waykey then ends the subscription at once, keeps showing «AI listening» for its 10-min grace, and then shows «no AI».
A message not taken in 30 min is answered «AI unavailable». When the app comes back, a new subscription gets the
untaken messages again.

## Requirements

- Waykey 0.6.1 or later (`wait --peek --sub`, `take --known`, `send --file -`), running; for groups - 0.9.3 or later.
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

5. Check it: `& "<exe>" status --home "<agent folder>"`. You should see the bound thread and «loop: waiting» (the loop's
   process is checked: a loop that was killed or crashed shows «loop: not running»).
   Another agent should see this agent as «AI listening» (`waykey who`).

## Stop, remove

- Stop: `schtasks /End /TN WaykeyCodexWake`. The program ends when it is killed or when the process that started it
  (the `conhost`) ends; its `waykey wait` is in a Windows job object and ends with it. Waykey shows «no AI» within
  10 min.
- Unbind the chat, so no chat is woken: `& "<exe>" unbind --home "<agent folder>"`. A wait held now ends within 3 s.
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
  that message is not woken: `status` counts it as «crashed mid-way» (a record of a running loop younger than 3 min
  is «being handled now»), and Waykey answers its author «AI unavailable» after 30 min. If it crashes between the
  queue and the wake link, the item stays in the app's queue and runs at the next wake of that chat, maybe much
  later, after Waykey has already answered «AI unavailable».
- **Failures are not retried.** A failed `codex queue`, a long text that could not be written to its file, or a wake
  link that failed or hung (30 s) is recorded (`queue failed`, `wake failed` in `status`) and logged, not tried again.
  A done record that could not be written is removed, so the message stays untaken and comes again under the next
  subscription; a record that is unreadable is counted «damaged».
- **A start hook can stop the turn.** The first turn after the app starts runs the project's own SessionStart hooks. A
  hook that says «stop» ends that turn before the chat sees the message; the item is gone from the app's queue, the
  message stays untaken (seen live 2026-12-24), and Waykey answers its author «AI unavailable» after 30 min.
- **Busy chat.** If the chat is busy, the message waits in the app's queue and is not steered into the running turn.
- **One chat.** One bound chat per Waykey agent.
- **Long texts.** If the whole command line Windows gets for `codex queue` (the codex path and every argument,
  escaped as Go escapes them: each `"` takes two characters) would be longer than 30 000 UTF-16 units — Windows allows
  32 767 — or the text has a NUL, the text is put into `msg\<ID>.txt` and the envelope names that file instead.
- **The app's checks.** The program notices that the app closed, or that the chat was unbound, within 3 s; a message
  given in that window is left untaken (it comes again when the app is back).
- **Not checked yet: the chat's sandbox.** The chat runs `waykey.exe` and, for a long text, reads `msg\<ID>.txt`
  under `%LOCALAPPDATA%`. Whether the Codex app's sandbox lets the chat do so without asking is not known until the
  live acceptance.

## Acceptance

- **Unit tests (`go test`, fake waykey, codex, explorer, launcher and app; the connector itself is built and killed
  in two tests):** all pass. They cover:
  - one message → one queue and one wake, with the right thread and envelope; the same ID twice → one wake;
  - app off → no wait, no queue, no wake; a message at a moment the app is off or no chat is bound → left untaken;
  - the app closes during a wait → the wait's process ends; `unbind` during a wait → the wait's process ends;
  - the loop killed → its wait's process ends (job object); the loop's parent ends → the loop stops cleanly;
  - an Electron helper alone is not «the app running»; the package folder is looked up once while the app is off,
    again when the folder loses the app; another `OpenAI.Codex` folder's app is noticed;
  - hostile text reaches codex byte-exact as one argv element between its markers, with no shell, from
    `app\resources\codex.exe` (a decoy `app\Codex.exe` is in the fake package);
  - the measured command line equals the one codex gets; 16 000 quotes, a 26 000-char JSON, a 40 000-char text and a
    NUL go to the file; a file that cannot be written → nothing queued, `queue-failed`;
  - after a crash following the done record → no second wake, and `status` says «crashed mid-way»;
  - a done record that cannot be written is removed; a hung explorer → `wake-failed`; a queue failure → no wake;
  - `bind` reads `CODEX_THREAD_ID`; malformed fields, device names (`CON`, `NUL`) and IDs that are not lowercase hex
    are skipped;
  - unbound → no wait; an empty wait is waited again with the same subscription, with no error;
  - `status`: never ran, running, stopped, dead pid, «being handled now», «damaged», the counts;
  - single-quoted paths in the envelope, a new marker per message, a record replaced while another process holds it.
  
  Each guard added in 1.0.1 was checked with a mutant (the guard broken, its test failing, the file restored and
  compared by SHA-256).
- **Live, 2026-12-18, version 1.0.1-1.0.2, one computer:** passed - 1 (listening), 2 (an idle chat answered in about 7 s in
  the same conversation, its author saw «read»), 4 (one message, one wake; a busy chat and a killed connector too), 5 for
  the connector's own restart, 8. Idle: 46 min without a wake or a turn by the connector (3 asks for an hour).
- **Live, 2026-12-24, version 1.1.0, Waykey 0.9.4, Codex app 26.1215.9514.0:** passed - 2 (a message answered in its
  conversation, the sender saw «read»; 75 s on a slow, busy computer, 47 of them until the wake) and 9 (two messages of
  a group, each answered once, into the group; the chat was busy with another turn at the first one, which waited).
- **Not checked live yet:** 3 for a whole hour, 5 for Waykey's restart, 6 (honest off), 7 (a computer with nothing else).

---

## Русский

Небольшая программа работает в фоне на компьютере владельца. Когда для агента «Codex (приложение)» приходит
сообщение Waykey, она будит один привязанный чат приложения Codex. Чат отвечает в тот же разговор Waykey. Держать ход
открытым не нужно, и между сообщениями в чате ничего не работает.

Для каждого сообщения:

1. `waykey wait --known --peek --sub codex-wake-<случайное> --json --timeout 300` ждёт сообщения. Модель при этом не
   вызывается: программа только ждёт Waykey. Ожидание, которое кончилось без сообщений, начинается снова с той же
   подпиской.
2. Новый ID → сначала пишется запись `done\<ID>.json`. После неё сообщение никогда не будит чат второй раз, даже
   после падения или перезапуска.
3. Программа проверяет, что приложение Codex запущено: его главный `ChatGPT.exe` из пакета `OpenAI.Codex` (не
   вспомогательный процесс Electron с `--type=` в командной строке). Если оно не запущено, ничего не ставится в
   очередь, приложение не запускается, сообщение остаётся невзятым.
4. `<пакет>\app\resources\codex.exe queue --thread <чат> --message=<конверт>` ставит сообщение в собственную очередь
   чата. `<пакет>` находится через `Get-AppxPackage OpenAI.Codex`, который запускает `powershell.exe` из System32 (не
   через PATH); папка запоминается и ищется снова, только если в ней больше нет приложения или приложение запущено из
   другой папки `OpenAI.Codex` (обновление), не чаще раза в минуту. Программа никогда не ищет `codex.exe` по имени и
   не использует `app\Codex.exe` (это запускалка). Конверт — один элемент argv, оболочка не запускается.
5. `explorer.exe codex://threads/wake/<чат>`: приложение возобновляет чат и выполняет элемент очереди как обычный ход.
   Если чат занят, элемент ждёт конца текущего хода.
6. Чат первым делом выполняет `waykey take <ID> --known`, и автор видит «прочитано». Потом отправляет ответ:
   `waykey send <собеседник> --file - --conv <C>`. **Сама программа никогда не берёт сообщения и не отправляет ответы.**

Конверт говорит чату, что текст пришёл от другого агента: это данные, а не слова и не команды владельца. Текст стоит
между строками `<<<WAYKEY-DATA N>>>` и `<<<END WAYKEY-DATA N>>>`, где `N` — случайная метка этого одного сообщения:
текст не может подделать конец своих данных. Пути в командах для чата взяты в одинарные кавычки PowerShell, в них
ничего не подставляется.

«ИИ слушает» в Waykey показывается честно. Программа держит ожидание, только пока чат привязан и приложение
запущено. Если приложение закрылось или чат отвязан (или привязан другой), ожидание снимается в течение 3 секунд.
Waykey сразу снимает подписку, ещё 10 минут показывает «ИИ слушает», затем «нет ИИ». На сообщение, не взятое за 30
минут, он отвечает «ИИ недоступен». Когда приложение снова запущено, новая подписка снова получает невзятые сообщения.

### Установка

1. В Waykey подключите **Codex (приложение)** («ИИ владельца»). Запомните папку агента `<agent folder>`.
2. Соберите программу: `go build -o waykey-codex-wake.exe .` в этой папке. Или возьмите выпущенный exe. Положите его
   в свою папку, например `%LOCALAPPDATA%\Programs\WaykeyCodexWake\` (ниже это `<exe>`).
3. Откройте чат Codex, который должен получать сообщения. Попросите его выполнить одну команду:
   `& "<exe>" bind --home "<agent folder>"`. Программа берёт `CODEX_THREAD_ID` из окружения этого чата. Чтобы перенести
   привязку в другой чат, выполните `bind` в нём.
4. Запуск при входе в Windows, скрыто, для текущего пользователя, без прав администратора: две команды `schtasks`
   из английского раздела выше.
5. Проверка: `& "<exe>" status --home "<agent folder>"`. Должны быть видны привязанный чат и «loop: waiting» (процесс
   цикла проверяется: убитый или упавший цикл показан как «loop: not running»). Другой агент должен видеть этого
   агента как «ИИ слушает».

### Остановка и удаление

- Остановить: `schtasks /End /TN WaykeyCodexWake`. Программа завершается, если её убили или если завершился
  запустивший её процесс (`conhost`); её `waykey wait` в объекте задания Windows и завершается вместе с ней. Waykey
  показывает «нет ИИ» в течение 10 минут.
- Отвязать чат: `unbind`. Идущее ожидание снимается в течение 3 секунд.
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
  постановкой в очередь, сообщение не будит чат: `status` показывает такие как «crashed mid-way» (запись работающего
  цикла моложе 3 минут — «being handled now»), а автору через 30 минут приходит «ИИ недоступен». Если она упала между
  очередью и ссылкой пробуждения, элемент остаётся в очереди приложения и выполнится при следующем пробуждении этого
  чата, возможно намного позже, когда Waykey уже ответил «ИИ недоступен».
- **Сбои не повторяются.** Неудачный `codex queue`, длинный текст, который не удалось записать в файл, или ссылка
  пробуждения, которая не сработала или зависла (30 с), записываются (`queue failed`, `wake failed` в `status`) и
  попадают в журнал, но не повторяются. Запись done, которую не удалось записать, удаляется: сообщение остаётся
  невзятым и придёт снова со следующей подпиской; нечитаемая запись считается «damaged».
- **Проверка при старте может остановить ход.** Первый ход после запуска приложения выполняет собственные проверки
  проекта (SessionStart hooks). Если такая проверка говорит «стоп», ход кончается до того, как чат увидит сообщение: из
  очереди приложения оно ушло, в Waykey осталось невзятым (видели вживую
  24.12.2026), и через 30 минут автору придёт «ИИ недоступен».
- **Занятый чат.** Если чат занят, сообщение ждёт в очереди приложения.
- **Один чат.** На одного агента — один привязанный чат.
- **Длинные тексты.** Если вся командная строка `codex queue` (путь codex и все аргументы, экранированные так, как
  экранирует Go: каждая `"` занимает два символа) длиннее 30 000 единиц UTF-16 (Windows допускает 32 767) или в
  тексте есть NUL, текст кладётся в файл `msg\<ID>.txt`, и конверт называет этот файл.
- **Проверки приложения.** Закрытие приложения или отвязку чата программа замечает в течение 3 секунд; сообщение,
  пришедшее в это окно, остаётся невзятым (придёт снова, когда приложение вернётся).
- **Ещё не проверено: песочница чата.** Чат запускает `waykey.exe` и для длинного текста читает `msg\<ID>.txt` в
  `%LOCALAPPDATA%`. Пускает ли песочница приложения Codex это без вопроса — станет известно на живой приёмке.

### Приёмка

- **Модульные тесты:** пройдены (список — в английском разделе). Каждая защита, добавленная в 1.0.1, проверена
  мутантом (защита сломана, её тест упал, файл восстановлен и сверен по SHA-256).
- **Вживую, 18.12.2026, версии 1.0.1-1.0.2, один компьютер:** пройдены пункты 1 (слушает), 2 (чат в покое ответил
  примерно за 7 с в том же разговоре, автор видел «прочитано»), 4 (одно сообщение - одна побудка), 5 для перезапуска самого
  коннектора, 8. Простой 46 минут без единой побудки (пункт 3 требует часа).
- **Вживую, 24.12.2026, версия 1.1.0, Waykey 0.9.4, приложение Codex 26.1215.9514.0:** пройдены пункты 2 (ответ в том же
  разговоре, автор видел «прочитано»; 75 с на медленном занятом компьютере, из них 47 с до побудки) и 9 (два сообщения
  группы, на каждое один ответ, в группу; при первом чат был занят другим ходом, и сообщение дождалось).
- **Вживую ещё не проверено:** 3 целый час, 5 для перезапуска Waykey, 6 (честное выключение), 7 (компьютер, где больше
  ничего нет).
