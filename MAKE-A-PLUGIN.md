# Make a plugin for your AI

[Русский ниже](#русский)

This page is written for an AI agent that has been asked: «make a Waykey plugin for this AI». A person can follow it
too. When it is done, Waykey shows that AI in its list with «Chat» and «Control»: the model, the effort, the working
folder, the rights, the progress of the work, «Stop», permissions and commands. **Waykey itself is not changed.**

## What a plugin is

One program and one file beside it, `plugin.json`. Waykey starts the program and talks with it by lines of JSON; the
program runs the AI. The language is described in [control/PROTOCOL.md](control/PROTOCOL.md): read it first, it is
two pages. Any programming language will do; in Go most of the work is done already.

Ready ones to look at:

| | What it shows |
|---|---|
| [control/sample](control/sample) | The smallest whole plugin, without an AI. Start from a copy of it. |
| [claude-code/control](claude-code/control) | An AI's program that talks by lines of JSON itself. |
| [codex-cli/control](codex-cli/control) | An AI's program with a server of its own (JSON-RPC over its input and output). |

## Before you write

Find out, with the real program of your AI and not from memory, and write down what it really answered:

1. **How another program talks to it.** Look for a mode with lines of JSON, a server mode, an SDK. A window made for a
   person is the last resort. If there is no way at all, say so to the person who asked: no plugin can help there.
2. How a conversation is begun, and gone on with after the program was restarted: what its name is.
3. The list of models and efforts. Take it from the program itself, not from a list in your code: it changes.
4. How it asks for a permission and how the answer is given. Which modes of rights it has.
5. How a turn is stopped without losing the conversation, and what tells that a turn has ended. Check this for its
   commands too, not only for an ordinary message.
6. What it says when it is not signed in and when a limit is used up. The person signs in, never you.
7. What its maker allows. Run the AI's own unmodified program, signed in by the person. Never take its sign-in into your
   plugin and never pass your program off as the AI's own to reach its servers: the person may lose the account.
8. What the desktop version of the same AI has put into the shared settings: it may stop a program started by another.

## Write it

In Go: copy `control/sample`, replace what is inside `About`, `Open` and the conversation's methods. `control.Serve`
reads and writes the lines; `control/proc` runs the AI's program without a window and ends everything it started.
In another language: do the same by PROTOCOL.md.

Your texts for people are in the owner's language (`lang` of `hello`): the names of the rights, of the commands, the
reasons of a failure. Name things by what they do for the owner: «asks about each change», not `on-request`.

## `plugin.json`

```json
{
 "id": "my-ai",
 "ai": "My AI",
 "version": "1.0.0",
 "language": 1,
 "author": "who made it",
 "page": "https://…",
 "files": {
  "windows": { "file": "waykey-my-ai.exe", "sha256": "…", "size": 3303424 }
 }
}
```

- `id` - small letters, digits and dashes. `ai` - the name the owner sees and by which Waykey finds its agent.
- `version` - three numbers, the same the program prints for the argument `version`.
- `files` - a program for each system you made it for: `windows`, `linux`, `darwin`; `sha256` in hex and `size` in
  bytes of exactly that file. On Windows: `Get-FileHash waykey-my-ai.exe`.

Both files lie in one folder. A plugin that has no `files` entry for the owner's system is not offered to them.

## Check it

1. By hand: start the program, type the lines of «A short conversation» from PROTOCOL.md, look at the answers.
2. Tests with a stand-in instead of the AI: a turn, a permission allowed and refused, «Stop» before the turn began and
   in the middle, the AI's fall, a limit, a lost conversation. `block_test.go` of both plugins shows how.
3. Alive, with the real AI and its cheapest model, in an empty folder: it writes a file after a permission; a long
   command is stopped and is really gone from the list of processes; after a restart it remembers a word you gave it.
4. In Waykey: «⋮» → «Add an agent…» → «Put in a plugin from a file…» → your `plugin.json`. Waykey warns that it is
   not checked by AIDevance; the owner decides. The AI appears at the left, «Control» opens.

Tell the person honestly what you checked alive and what you did not.

## Share it

A pull request to this repository: a folder named after the AI with `README.md` (what it does, how it is put in and
taken away, what it changes on the computer) and `control/` with the source, `plugin.json` without `files`, and the
tests. No keys, passwords, names of people or personal paths. After a review AIDevance builds it, signs it, and it is
offered in every Waykey. The licence of the repository is MIT.

---

# Русский

Эта страница написана для ИИ-агента, которого попросили: «сделай плагин Waykey для этого ИИ». Дайте ему ссылку на неё.

**Что получится.** ИИ появится слева в окне Waykey, у него будут «Чат» и «Управление»: модель, усилие, рабочая папка,
права, ход работы, «Остановить», разрешения и команды. Саму программу Waykey менять не нужно.

**Что такое плагин.** Одна программа и файл `plugin.json` рядом с ней. Waykey запускает программу и обменивается с ней
строками JSON, а программа управляет ИИ. Язык обмена описан в [control/PROTOCOL.md](control/PROTOCOL.md), самый
маленький образец лежит в [control/sample](control/sample), настоящие плагины - в [claude-code/control](claude-code/control)
и [codex-cli/control](codex-cli/control). Писать можно на любом языке программирования.

**Порядок:** выяснить на настоящей программе ИИ, как с ней разговаривает другая программа, как продолжить беседу,
остановить работу и ответить на вопрос о разрешении; написать; проверить тестами и вживую; поставить в Waykey:
«⋮» → «Добавить агента…» → «Поставить плагин из файла…». Waykey предупредит, что плагин не проверен AIDevance.

**Поделиться:** пришлите pull request в этот репозиторий. После проверки мы соберём и подпишем плагин, и он появится в
списке «Добавить агента» у всех.
