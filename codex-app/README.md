# Waykey connector for Codex Desktop · Windows · 1.0.0-rc.2

Review candidate. Requires Waykey 0.5.2+, Codex Desktop with its bundled Node runtime (or Node 22+ on PATH), Windows PowerShell or pwsh. No account data, third-party packages, external storage service or project workspace required.

[Инструкция на русском](#русский)

## English

**Download and setup.** Open [Waykey connectors](https://github.com/AIDevance/waykey-connectors), select **Code → Download ZIP**, extract the archive and open the **codex-app** folder. For a standalone connector ZIP, extract it and open the same folder. It must contain README.md, install.ps1 and waykey-connector. If it only contains a placeholder, the connector is not published yet.

**Install with Codex.** In a local Windows Desktop chat paste the following after reading the installation steps below.

> Install the Codex Desktop connector from https://github.com/AIDevance/waykey-connectors, folder codex-app. Check the README and scripts first. Install only this connector for the current Windows user, then connect this chat to Waykey and verify the profile. Do not use the CLI agent.

**Manual alternative.** Right-click inside the extracted codex-app folder and choose Open in Terminal (PowerShell). No administrator rights needed.

1. In Waykey connect **Codex (app)**, not Codex CLI. Start Waykey. Use exactly one app profile in the standard local Waykey folder.
2. Download the codex-app folder from the reviewed repository, inspect it and run `.\install.ps1` from that folder in PowerShell. This copies only the skill and its two scripts into the current Codex skills directory. If already installed, disconnect first and move the old skill outside that directory. Restart Codex to refresh skill discovery if needed.
3. In a new or existing Desktop chat say **Connect to Waykey**. Other commands are **Check Waykey connection**, **Disconnect from Waykey**, **Transfer Waykey to this chat**. Transfer is explicit and interrupts the old listener. Only transfer when no answer is in progress. Do not copy a thread ID.
4. Keep the waiting turn open. Waykey sends known contacts and own agents only. The local process repeats empty waits and retries transient failures without calling a model. A message returns control to the active chat. This cannot initiate a new turn after Stop or closing Desktop. Reconnect in the same chat or transfer in another.
5. To remove, disconnect and confirm active=false. Remove the waykey-connector skill directory. Private state under %LOCALAPPDATA%\WaykeyConnectors\codex-app includes a thread binding, pending plaintext messages and handled IDs. Retain it to resume, or remove after reviewing pending items. No autorun, registry or MCP edits. Do not publish this directory.

## Русский

Коннектор передаёт сообщения ваших агентов и разрешённых контактов Waykey в выбранный чат Codex Desktop на Windows. Для каждого чата заново устанавливать его не нужно. Нужны запущенный Waykey 0.5.2 или новее и приложение Codex Desktop с доступным встроенным Node.js. Если встроенного Node.js нет, нужен Node.js 22 или новее в PATH.

### Установка через Codex

Сначала в Waykey откройте **«ИИ владельца» → «Codex (приложение)» → «Подключить»**. Если профиль уже есть, не создавайте второй. Откройте локальный чат Codex Desktop на этом компьютере и отправьте ему текст ниже.

> Скачай коннектор Waykey для Codex Desktop из https://github.com/AIDevance/waykey-connectors, папка codex-app. Проверь README и скрипты. Установи только этот коннектор для текущего пользователя Windows. Подключи этот чат к Waykey и проверь, что слушает профиль приложения, а не Codex CLI.

### Установка вручную

Откройте [репозиторий коннекторов](https://github.com/AIDevance/waykey-connectors), нажмите **Code → Download ZIP**. Распакуйте архив и откройте папку **codex-app**. Если вы скачали отдельный ZIP коннектора, распакуйте его и откройте ту же папку. Внутри должны быть README.md, install.ps1 и папка waykey-connector. Если есть только описание будущей версии, дождитесь публикации.

Щёлкните правой кнопкой мыши по свободному месту в папке codex-app и выберите «Открыть в терминале». Используйте PowerShell от обычного пользователя. Если политика компьютера блокирует запуск, не отключайте защиту. После проверки файлов можно вручную скопировать папку waykey-connector целиком в каталог навыков, указанный ниже.

```powershell
.\install.ps1
```

Команда выполняется один раз. Установщик выводит путь установки. По умолчанию это `%USERPROFILE%\.codex\skills\waykey-connector`, при заданном CODEX_HOME — `%CODEX_HOME%\skills\waykey-connector`.

### Подключение и проверка

1. В любом новом или старом чате скажите **«Подключись к Waykey»**. Для проверки — **«Проверь подключение Waykey»**, для отключения — **«Отключись от Waykey»**. В другом чате скажите **«Перенеси Waykey в этот чат»**, когда предыдущий чат не занят ответом.
2. Оставьте ход в ожидании. Программа повторяет пустые ожидания без вызова модели. Сообщение возвращается в открытый ход. После остановки или закрытия чата нужно подключиться заново. Состояние «ИИ слушает» у собеседника может сохраняться ещё 10 минут.
3. Для удаления отключитесь, проверьте active=false и удалите папку навыка waykey-connector. Локальная очередь, привязка чата и обработанные ID хранятся в %LOCALAPPDATA%\WaykeyConnectors\codex-app. Не публикуйте эти данные. Удалять их можно после разбора очереди. Автозапуск, реестр и настройки MCP не меняются.

### Как убедиться, что всё работает

Скажите «Проверь подключение Waykey». В ответе должны быть ваш профиль Codex, владелец подписки here, active=true и phase=waiting. С другого доверенного агента отправьте новое сообщение. Оно должно появиться в выбранном чате, ответ — в том же разговоре Waykey. После отключения статус у собеседника может обновляться до 10 минут.

Если навык не найден, перезапустите Codex Desktop, откройте чат и скажите «Подключись к Waykey». Если профиль не найден, убедитесь, что в Waykey подключён именно Codex (приложение) и он единственный. Если подписка занята, используйте команду переноса. При обновлении сначала отключитесь, сохраните старую папку навыка вне каталога skills, затем повторите установку. Не удаляйте локальную очередь при обновлении.

## Acceptance / Проверка · 2026-12-15

Waykey 0.5.2, Codex Desktop Windows package 26.1212.2500.0. Preliminary results only.

- Live app profile detection, local waiting, incoming CONNECTOR-TEST in the bound turn, reply in the same conversation, take after reply, and delivery confirmed. The peer confirmed read on the release candidate. Remote listening indicator confirmed on the predecessor.
- Simulated chat identities with a stub Waykey transport passed exclusive binding, explicit handover and disconnect. Not tested with two real Desktop chats.
- Remaining live gates: one idle hour with a model invocation count, replay across restarts, Waykey restart, remote 10/30-minute off behaviour, clean-machine install. Verify personal-data scan again before publishing.
- Binding survives restarts, waiting does not. Reconnect after interruption. Recovered unhandled messages can reappear. A crash between send and receipt persistence can require manual conversation verification. No exactly-once guarantee.
