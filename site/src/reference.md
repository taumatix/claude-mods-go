## modgo

```text
usage: modgo build [-o dir] [-transport auto|daemon|once] [-targets os/arch,...] [package]
       modgo validate [dir]
```

| `build` flag | Default | Meaning |
|---|---|---|
| `-o` | `plugin` | Output plugin directory. |
| `-transport` | `auto` | `auto`, `daemon` or `once`. See [transports](/how-it-works/#transports). |
| `-targets` | the host's | Comma-separated `GOOS/GOARCH` list. |
| `-author` | `modgo` | Author name written to `plugin.json`. |

The package argument defaults to `.`. `modgo validate` runs `claude plugin validate` on the
directory, `plugin` unless you name one.

## App

| Method | Effect |
|---|---|
| `mods.New(name)` | The plugin name: letters, digits and hyphens, at most 64. Claude Code reserves names such as those starting `claude-` or `anthropic-`; `modgo build` accepts them and `modgo validate` rejects them. |
| `Version(v)` | Plugin version, `0.1.0` if unset. |
| `Describe(d)` | Plugin description. |
| `Uses(methods...)` | The mods API methods the handlers call. |
| `IdleTimeout(d)` | How long an idle daemon stays up. 30 minutes if unset, at least 1 second; `0` or less means never exit. |
| `On(event, handler, mods.Where(key, value))` | Register any event, with optional filters. |
| `Run()` | The whole of `main`. |

## What a handler returns

| Return | Claude Code gets |
|---|---|
| `c.Pass()` | The result of `next(e)` with the event unchanged. |
| `c.Next(ev)` | The result of `next(ev)`. |
| `nil, nil` | `next(e)`, or the result of the last `Next` if you already called it. |
| `mods.Text(s)` | For `command.run`: a line in the transcript. |
| `mods.Deny(reason)` | For `tool.call`: a refusal. |
| `mods.Allow`, `mods.Ask`, `mods.DenyCheck` | For `tool.check`: a decision. |
| any other JSON-encodable value | That value, as the hook's result. |
| an error | The hook fails. Claude Code skips it, or [refuses](/guides/#refuse-when-the-hook-fails) with `FailClosed`. |

## Events

Each typed method takes your handler. Those with a filter take it first, and `""` means all.

| Event | Method | Filter |
|---|---|---|
| `session.start` | `OnSessionStart` | |
| `session.end` | `OnSessionEnd` | |
| `session.stop` | `OnSessionStop` | |
| `session.compact` | `OnSessionCompact` | |
| `turn.start` | `OnTurnStart` | |
| `turn.complete` | `OnTurnComplete` | |
| `prompt.submit` | `OnPromptSubmit` | |
| `prompt.fill` | `OnPromptFill` | |
| `prompt.suggest` | `OnPromptSuggest` | |
| `command.run` | `OnCommand` | command name (required) |
| `command.describe` | `OnCommandDescribe` | command name |
| `tool.call` | `OnToolCall` | tool name |
| `tool.check` | `OnToolCheck` | tool name |
| `tool.describe` | `OnToolDescribe` | tool name |
| `tool.offer` | `OnToolOffer` | tool name |
| `config.set` | `OnConfigSet` | `/config` key |
| `agent.spawn` | `OnAgentSpawn` | subagent type |
| `agent.offer` | `OnAgentOffer` | subagent type |

The structs carry the fields most mods read. `c.Raw()` is the whole event.

Claude Code gives all `session.end` hooks together 1.5 seconds by default, so keep that handler
short.

## Mods API methods

These helpers exist on `Ctx`. Each needs its method declared with `Uses`.

| Helper | Methods |
|---|---|
| `c.UI` | `Toast`, `Status` (`""` clears it), `Log` |
| `c.Command` | `Register` |
| `c.Tool` | `Register` |
| `c.FS` | `Read`, `Write`, `Exists` |
| `c.Store` | `Get`, `Set`, `Delete`, `Keys` |
| `c.HTTP` | `Fetch` |
| `c.Process` | `Run` |
| `c.Model` | `Complete` (returns raw JSON, since the shape varies between Claude Code versions) |
| `c.Session` | `Cwd`, `ID` |

`c.Call(method, args...)` reaches every method below. Anthropic's
[mods reference](https://code.claude.com/docs/en/plugins/mods/reference) describes their arguments.

| Namespace | Methods |
|---|---|
| `ui` | `invalidate`, `close`, `panes`, `focus`, `scroll`, `toast`, `status`, `log`, `notice`, `ask`, `copy`, `selection` |
| `command` | `register`, `run`, `list` |
| `tool` | `register`, `call`, `check`, `list` |
| `agent` | `register`, `spawn`, `list` |
| `model` | `complete`, `fork`, `classify` |
| `prompt` | `submit`, `read`, `fill`, `suggest`, `compose` |
| `turn` | `abort` |
| `session` | `messages`, `cwd`, `root`, `model`, `turns`, `id`, `repo`, `surfaces`, `usage`, `version`, `compact`, `send`, `append`, `authorize` |
| `config` | `list`, `set` |
| `settings` | `read` |
| `fs` | `read`, `write`, `list`, `exists`, `stat`, `ancestors` |
| `store` | `get`, `set`, `delete`, `keys` |
| `clock` | `now`, `sleep` |
| `http` | `fetch` |
| `process` | `run` |
| `mcp` | `call`, `connect` |
| `audio` | `play`, `speak` |
| `telemetry` | `log`, `mark` |

A failed call, or a failed `next(e)`, returns a `*mods.HostError` with the `Method` and JavaScript's
`Message`.

## Error messages

| Message | Cause and fix |
|---|---|
| `modgo: reading the manifest: exit status 1` | The program could not describe itself. v0.2.0-beta.2 and earlier drop the reason: run `go run . manifest` to see it. |
| `mods: x registers no hooks` | Register at least one handler. |
| `mods: "ui.open" cannot be bridged` | `Uses` names a method that is not in the table above. |
| `mods: store.get is not declared; add it with App.Uses` | Add the method to `Uses` and rebuild. |
| `modgen: "x_y" is not a valid plugin name` | Use letters, digits and hyphens. |
| `target "windows": want os/arch` | Write `windows/amd64`. |
| `no build for linux-arm64 (have darwin-arm64)` | The plugin has several targets and none matches this machine. Add it to `-targets`. A plugin built for one platform does not check, and fails to start the binary. |
| `mods: handler is not deterministic` | Under `once`, a re-run made a different call. See [transports](/how-it-works/#transports). |
| `daemon exited before listening` | The binary did not start; the text after the colon is what it printed. |
| `daemon /resume answered 404: no run` | A `$` call or `next(e)` took over an hour and the daemon forgot the event. |
| `on("prompt.submit") is registered twice without a matcher` | Keep one unfiltered handler per event. |
| `the shim and the binary are from different builds` | Rebuild the plugin. |
