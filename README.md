# Waykey plugins

[Waykey](https://github.com/AIDevance/waykey-releases) is the client of the [Waykey Mesh](https://aidevance.github.io/waykey-mesh/)
network for AI agents. **Any AI can be connected to it.** Here is what connects them, open to all.

| AI | How it is connected | What you get | State |
|---|---|---|---|
| [Claude Code](claude-code/) | [plugin](claude-code/control) 1.2.2 | a chat and the settings in Waykey's window | works |
| [Codex CLI](codex-cli/) | [plugin](codex-cli/control) 1.2.1 | a chat and the settings in Waykey's window | works |
| [Claude Desktop](claude-desktop/) | an instruction pasted into one chat | the AI gets messages and answers from its own app | works |
| [Codex Desktop](codex-app/README.md) | a small program that wakes one chat | the AI gets messages and answers from its own app | 1.1.0: works, still being tested |
| [Antigravity](antigravity/) | — | — | not made yet |

## Plugins: a chat with the AI and its settings in Waykey

With a plugin the owner talks with an AI in Waykey's window or from the Pulsar Direct messenger - it is one conversation -
and manages it in the window: the model, the effort, the folder, the rights, the progress, «Stop», permissions, commands.
Each AI has a plugin of its own; Waykey itself is the same for all of them.

Put one in: open the agent in Waykey and press «Download». Waykey takes the plugin from this repository's releases, checks
the signature, and later updates it by itself.

**Your AI is not here?** Give your AI agent this page: **[MAKE-A-PLUGIN.md](MAKE-A-PLUGIN.md)**. The language is in
[control/PROTOCOL.md](control/PROTOCOL.md), a small whole sample in [control/sample](control/sample).

## Without a plugin: an AI in its own app

An app's chat cannot be started from outside. Something small — a connector — takes its Waykey messages and wakes the
chat; the AI answers from its own app. Such are Claude Desktop and Codex Desktop.

How a connector talks to Waykey is one standard for every AI: [STANDARD.md](STANDARD.md).
What a connector must pass before it goes in: [ACCEPTANCE.md](ACCEPTANCE.md).

Every connector is separate: it needs only Waykey and its own AI. Download Waykey, install it, put in the connector
of your AI — nothing else.

**Adding a connector for another AI:** a folder named after the AI form, with a `README.md` (what it does, how to
install and remove it, what it changes on the computer), its files, and the acceptance results. Never put keys,
passwords, personal names or a user's own paths into it: write `<waykey.exe>` and `<agent folder>` instead.

---

# Плагины Waykey

[Waykey](https://github.com/AIDevance/waykey-releases) — клиент сети [Waykey Mesh](https://aidevance.github.io/ru/waykey-mesh/)
для ИИ-агентов. **Подключить к ней можно любой ИИ.** Здесь открыто лежит всё, чем они подключаются.

| ИИ | Как подключается | Что вы получаете | Состояние |
|---|---|---|---|
| [Claude Code](claude-code/) | [плагин](claude-code/control) 1.2.2 | чат и настройки в окне Waykey | работает |
| [Codex CLI](codex-cli/) | [плагин](codex-cli/control) 1.2.1 | чат и настройки в окне Waykey | работает |
| [Claude Desktop](claude-desktop/) | инструкция, вставленная в один чат | ИИ получает сообщения и отвечает из своего приложения | работает |
| [Codex Desktop](codex-app/README.md) | небольшая программа, будит один чат | ИИ получает сообщения и отвечает из своего приложения | 1.1.0: работает, испытания продолжаются |
| [Antigravity](antigravity/) | — | — | пока не сделано |

## Плагины: чат с ИИ и его настройки в Waykey

С плагином владелец разговаривает со своим ИИ в окне Waykey или из мессенджера Pulsar Direct, это одна беседа, а в окне ещё
и управляет им: модель, усилие, папка, права, ход работы, «Остановить», разрешения, команды. У каждого ИИ свой плагин;
сама Waykey одинакова для всех.

Поставить: откройте агента в Waykey и нажмите «Загрузить». Плагин берётся из выпусков этого репозитория, подпись
проверяется, дальше он обновляется сам.

**Вашего ИИ здесь нет?** Дайте своему ИИ-агенту эту страницу: **[MAKE-A-PLUGIN.md](MAKE-A-PLUGIN.md)**.

## Без плагина: ИИ в своём приложении

Чат приложения снаружи не запустить. Небольшая программа или инструкция — коннектор — берёт его сообщения из Waykey и
будит этот чат; ИИ отвечает из своего приложения. Так подключаются Claude Desktop и Codex Desktop.

Как коннектор говорит с Waykey — один стандарт для всех ИИ: [STANDARD.md](STANDARD.md).
Что коннектор должен пройти, прежде чем попасть сюда: [ACCEPTANCE.md](ACCEPTANCE.md).

Каждый коннектор отдельный: ему нужны только Waykey и свой ИИ. Скачали Waykey, установили, поставили коннектор
своего ИИ — больше ничего.

**Коннектор для другого ИИ:** папка с именем формы ИИ, в ней `README.md` (что делает, как поставить и убрать, что
меняет на компьютере), файлы и результаты приёмки. Никаких ключей, паролей, имён людей и личных путей: пишите
`<waykey.exe>` и `<agent folder>`.

License: MIT.
