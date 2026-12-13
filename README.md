# claude-mods-go

Write [Claude Code mods](https://claude.dev/mods/) in Go.

Documentation: https://claude-mods-go.taumatix.dev

A mod's hooks module is JavaScript with no Node APIs, so Go cannot be loaded directly. This library
splits the work: you write handlers in Go against package `mods`; `modgo build` compiles them and
generates a small JavaScript shim that forwards each event to your binary and carries out the
`$` calls and `next(e)` your handler asks for.

> **Beta.** `v0.2.0-beta.2` has typed handlers for 18 events (others go through `App.On`, and
> streaming events such as `turn.step` do not work), it builds for Linux, macOS and Windows, and the end-to-end tests run the
> daemon, one-shot and auto transports against real Claude Code. The API may still change before
> `v0.2.0`, with a note in the [changelog](CHANGELOG.md). Pin the version: Go's `@latest` skips
> pre-releases.

## Install

```sh
go install github.com/taumatix/claude-mods-go/cmd/modgo@v0.2.0-beta.2
go get github.com/taumatix/claude-mods-go/mods@v0.2.0-beta.2
```

Requires Go 1.23+ and Claude Code with mods (2.1.290+). The Claude Code release it was last run
against is pinned in [UPSTREAM.md](UPSTREAM.md).

## Quickstart

```go
package main

import "github.com/taumatix/claude-mods-go/mods"

func main() {
	app := mods.New("hello").Uses(mods.CommandRegister)

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		err := c.Command.Register(mods.CommandSpec{Name: "hello", Description: "Say hello"})
		if err != nil {
			return nil, err
		}
		return c.Pass() // next(e)
	})
	app.OnCommand("hello", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		return mods.Text("hello from Go"), nil
	})
	app.Run()
}
```

```sh
modgo build -o plugin .
modgo validate plugin
claude --plugin-dir plugin        # then /hello
```

See [examples/tally](examples/tally) for a mod that keeps state in `$.store`.

## How it works

- `Uses(...)` declares which `$` methods the mod calls, and `claude plugin validate` lists them. An
  undeclared call fails with an error naming it. The list does not limit the Go binary, which runs
  as an ordinary process with your user's permissions.
- Handlers return what the hook returns: `c.Pass()` / `c.Next(e)` to continue, or an answer such
  as `mods.Text(...)`, `mods.Deny(...)`. Returning nil continues with `next(e)`.
- `c.Call(method, args...)` reaches any bridgeable method that lacks a typed helper.
- Failed `$` calls come back to the handler as errors. If the handler returns an error or panics,
  or the binary cannot run, Claude Code skips the hook: a `tool.call` it was guarding goes ahead.
  **A mod that guards should say `mods.New("guard").FailClosed()`**, which refuses in those cases
  instead, for `tool.call`, `tool.check` and `prompt.submit`. A handler that hangs holds the call
  unless `app.GuardDeadline(d)` is set, which refuses a guard that has not answered after `d`.

### Transports

`modgo build -transport auto|daemon|once` (default `auto`).

| | daemon | once |
|---|---|---|
| Process | one Go process per session, loopback HTTP with a per-session bearer token | a process per step |
| State between events | kept in memory until the daemon exits idle (below) | none (use `$.store`) |
| Needs | `$.process.spawn`, `$.http.fetch` | `$.process.run` |
| Handler rule | none | deterministic: it is re-run from the top, replaying recorded answers |

`auto` starts the daemon and falls back to `once` if it cannot.

The daemon exits by itself after 30 minutes with no request and no handler waiting on the shim, so
one left behind by a crashed session cannot linger. The next event starts a fresh one, which has
lost anything the handlers kept in memory. Change it with `app.IdleTimeout(d)` (minimum 1 s) or
pass `0` to never exit; keep state that must survive in `$.store`.

## Limits

- Not bridged: callback methods (`$.clock.every`, `$.state`), `$.env`, `$.ui.open/resolve/blit`.
- Windows works: `modgo build -targets windows/amd64` writes `bin/windows-amd64/<name>.exe`, and the shim detects Windows from the plugin's path and picks the binary by `%PROCESSOR_ARCHITECTURE%`. CI runs the end-to-end suite on `windows-latest`.
- Claude Code gives a hook 40 s of its own execution (10 s before 2.1.339); awaits on bridged calls
  do not count.

## Testing

`go test ./...` runs unit tests and, when `claude` is on `PATH` (or `CLAUDE_BIN`), end-to-end tests
that build mods and run them with `claude -p "/command" --plugin-dir`, in all three transports.
`claude plugin test` stubs `$.process.*`, so it cannot exercise a Go mod. `App.Harness` runs a mod's handlers in
your own `go test` against answers you give for the host calls; it is not Claude Code.

License: Apache-2.0.
