## Mods are JavaScript, and yours is in Go

A [Claude Code mod](https://code.claude.com/docs/en/plugins/mods/overview) is a plugin whose hooks
module runs inside Claude Code. That module is JavaScript with no Node APIs, so it cannot load Go.

claude-mods-go has two parts:

- the `mods` package, which your program imports to register handlers;
- the `modgo` tool, which compiles the program and writes a plugin around it, including a generated
  JavaScript module that passes events to the binary and carries out what your handler asks of
  Claude Code.

## A mod that refuses forced pushes

```go include=examples/guard/main.go
```

```sh
modgo build -o plugin .
claude --plugin-dir plugin
```

When Claude tries a Bash command containing `git push` and `--force`, the call is refused and Claude
reads `forced pushes are not allowed here`. The match is on the text of the command, so `git push -f`
gets through.

**A guard written this way fails open.** If the handler returns an error or panics, or the binary
cannot start, Claude Code skips the hook and the command runs. [Refuse when the handler
fails](/guides/#refuse-when-the-handler-fails) covers the first two. Nothing in this release covers
the third.

## What it does not do

- It cannot draw in the interface (`$.ui.open`), keep `$.state`, run timers (`$.clock.every`) or
  read `$.env`.
- It cannot hook `turn.step`, which streams.
- `claude plugin test` cannot exercise a Go mod, and there is no replacement test harness yet.
- The Go binary is an ordinary process with your user's permissions. The mod's declared calls do
  not describe what it can do.

The newest release, `v0.2.0-beta.1`, is a pre-release. [Limits and stability](/limits/) has the full
list.
