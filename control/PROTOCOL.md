# The control language, version 1

How a host (Waykey, or any other program) works with one kind of AI through a **plugin**: a small program that knows
that AI. The host knows nothing of the AI; everything it shows comes from the plugin.

- The host starts the plugin without arguments, in a folder of its own, with no window.
- Lines of JSON (UTF-8, one object a line, ended by `\n`): the host's go to the plugin's standard input, the plugin's
  come from its standard output. Anything for people who look for a fault goes to standard error: when the plugin
  falls, its last lines are shown to the owner as the reason. Never put a key, a token or an account's address there.
- A field or a `t` you do not know is passed over. So a newer side talks to an older one.
- The end of the input means the same as `bye`: end everything you started and leave.
- `plugin version` (one argument, the word `version`) prints the plugin's version, three numbers, and leaves.

The same in Go, ready to use: `wire.go` (the lines), `serve.go` (the reading, the writing, the conversations),
`help.go`, `proc/` (an AI's program run so that all it started ends with it).

## What the host says

| `t` | Fields | Meaning |
|---|---|---|
| `hello` | `v`, `host`, `lang` | The first line. `lang` (`ru`, `en`) - the language of your texts for people. |
| `open` | `chat`, `folder`, `model`, `effort`, `rights`, `resume` | A conversation is wanted. `chat` - the host's name of it, in every line of it from then on. An empty `model` or `effort` is the AI's own choice. An empty `rights` is the first of yours. `resume` - what you gave for this conversation before; empty - a new one. |
| `order` | `chat`, `id`, `text`, `option` | The owner's words. `id` - a UUID. With `option` it is a command: one of your `actions`, `text` - what was typed after it. The next order comes only after the turn of this one has ended. |
| `answer` | `chat`, `id`, `option`, `text` | The owner answered your `ask`: one of its options, or words of their own. |
| `set` | `chat`, `model`, `effort`, `rights` | What changes; an empty one does not. |
| `stop` | `chat` | The turn that goes on is ended, the conversation stays. It may come before the turn has begun: do not lose it. |
| `close` | `chat` | The AI of this conversation may go; `open` with `resume` brings it back. |
| `bye` | | Everything is ended. |

## What the plugin says

| `t` | Fields | Meaning |
|---|---|---|
| `about` | `v`: 1, `block`, `version`, `ai`, `aiver`, `ready`, `why`, `models`, `rights`, `actions`, `commands`, `tells` | The answer to `hello`, **at once**, with what you know; say it again when you know more. `ready` false - the AI is not here or not signed in, `why` tells the owner what to do. `tells`: `full`, `limits` - what your `usage` will bring; what is not in it the host says is not told. `commands` - what the AI's own program takes after «/», for the host's list. |
| `chat` | `chat`, `state`, `resume`, `why`, `busy` | `starting`; `ready` with `resume`; `closed` (`why`, when it was not asked for); `lost` - the AI no longer has the conversation of `resume`, the host opens a new one. `busy` - works of the AI that go on by themselves in the background. |
| `taken` | `chat`, `id` | The AI has this order in its memory. |
| `known` | `chat`, `id` | This order was given before and is not done again. |
| `begin` | `chat`, `id`, `model` | A turn began. No `id` - the AI went on by itself. |
| `act` | `chat`, `id`, `kind`, `title`, `text`, `state` | A step: `kind` is `read`, `edit`, `run`, `search`, `web`, `tool` or `think`; `title` - a line (a file, a command); `state` - `going`, then `ok`, `failed` or `refused` with the same `id`. |
| `say` | `chat`, `text` | The AI's words on the way, whole. |
| `part` | `chat`, `text` | More of the words being written now: `text` goes on from the `part` before it. The `say` (or the `end`) that has them whole takes their place. The host keeps what was written when the turn ends without that. |
| `usage` | `chat`, `full`, `limits` | What is spent, as soon as you know it and each time it changes. `full` - how full the conversation is, in percent. `limits` - those of the account: `{"id":"five_hour","name":"5 hours","used":42,"renew":1798539600}`, `used` in percent, `renew` in unix seconds. What is not in the line stays as it was said before. |
| `ask` | `chat`, `id`, `kind`, `title`, `text`, `what`, `options` | The AI waits for the owner. `kind`: `permission` (`what` - the kind of the step), `choice`, `plan`. The options of a permission: `allow`, others of yours, `deny` last. |
| `askgone` | `chat`, `id` | The question is over without an answer. |
| `end` | `chat`, `id`, `how`, `why`, `text`, `model`, `tokens`, `ms` | The turn is over: `finished`, `stopped`, `limit`, `login` or `broken`. `text` - the answer. `tokens`: `in`, `out`, `cache`. |
| `done` | `chat`, `what`: `set`, `when`, `why` | A change is in force `now` or from the `next` order; `why` - it was refused. |

A model: `{"id":"opus","name":"Opus 5.5","note":"...","efforts":["low","high"]}`, no `efforts` - it takes none.
A right and an action: `{"id":"ask","name":"asks","note":"about each change"}`. **The first right is the default, the
last one is the most careful**: the host takes the last one by itself when nobody vouches for the owner's words. An
action with the `id` `raw` is «a command as the AI's own program takes it»: the owner writes `/word more` and, when `word`
is not one of your `actions`, it comes with `option` `raw` and `text` as written - **any** word, one that is not in
`commands` too: give it to the AI, and let its answer or its refusal be the `end`. One with the `id` `compact` makes the conversation
shorter: the host offers it when the conversation is nearly full.
A command: `{"id":"review","hint":"[what to look at]","note":"reviews the changes"}` - `id` the word itself, `hint` what may
follow it, `note` one line in the owner's language. Take them from the AI's program when it can list them, so that they are
renewed with it.

## What must hold

1. **Every order ends with exactly one `end`** with its `id`, whatever happened: the AI fell, was stopped, is not
   signed in, does not know the command.
2. An order given is never done twice by you. After a fall say `end` `broken` and wait: the owner decides.
3. `stop` works in ten seconds at the latest: ask the AI, then end its program. The conversation stays. The commands that
   turn started are really gone when you say `end`: an AI may call its turn stopped and leave them running.
4. What you started ends with you, also when you are killed. On Windows - a job object, elsewhere - a process group.
5. A question still open when its turn ends is closed with `askgone` or by the `end`.
6. You never answer a question for the owner, and never widen the rights they chose.
7. A command that begins a new conversation says `chat` `ready` with the new `resume` **before** its `end`: the host keeps the
   one before, and may open it again by its `resume` later.
8. You keep nothing of the account and write nothing into the AI's settings.

## A short conversation

```
> {"t":"hello","v":1,"host":"Waykey","lang":"en"}
< {"t":"about","v":1,"block":"sample","version":"1.0.0","ai":"Sample","ready":true,"models":[...],"rights":[...],"actions":[...]}
> {"t":"open","chat":"c1","folder":"C:\\work"}
< {"t":"chat","chat":"c1","state":"starting"}
< {"t":"chat","chat":"c1","state":"ready","resume":"s-81"}
> {"t":"order","chat":"c1","id":"7d0e...","text":"run the tests"}
< {"t":"begin","chat":"c1","id":"7d0e...","model":"big"}
< {"t":"taken","chat":"c1","id":"7d0e..."}
< {"t":"ask","chat":"c1","id":"q1","kind":"permission","what":"run","title":"npm test","options":[{"id":"allow","name":"Allow"},{"id":"deny","name":"Deny"}]}
> {"t":"answer","chat":"c1","id":"q1","option":"allow"}
< {"t":"act","chat":"c1","id":"a1","kind":"run","title":"npm test","state":"going"}
< {"t":"act","chat":"c1","id":"a1","kind":"run","title":"npm test","state":"ok"}
< {"t":"end","chat":"c1","id":"7d0e...","how":"finished","text":"All 14 tests pass.","tokens":{"in":900,"out":12},"ms":5200}
```
